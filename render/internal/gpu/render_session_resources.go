//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

//go:build !nogpu

package gpu

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"unsafe"

	"github.com/energye/gpui/gpu/hal"
	"github.com/energye/gpui/gpu/types"
	"github.com/energye/gpui/render"
)

// releaseDepthClipResources frees per-group owned depth clip buffers.
// releasePendingBindGroups frees bind groups that were deferred during
// multi-pass rendering. Called after command buffer submit or at frame end.
func (s *GPURenderSession) releasePendingBindGroups() {
	for _, bg := range s.pendingBindGroupRelease {
		if bg != nil {
			bg.Destroy()
		}
	}
	s.pendingBindGroupRelease = s.pendingBindGroupRelease[:0]
}

func (s *GPURenderSession) releaseDepthClipResources(grpRes []groupResources) {
	for i := range grpRes {
		if grpRes[i].depthClipRes != nil {
			grpRes[i].depthClipRes.Release()
			grpRes[i].depthClipRes = nil
		}
	}
	if s.depthClipPipeline != nil {
		s.depthClipPipeline.releaseFrameGeom()
	}
}

// prepareTextResources builds text GPU resources if there are text batches.
// Text pipeline failure is non-fatal: logs and skips text rendering.
func (s *GPURenderSession) prepareTextResources(textBatches []TextBatch) (*textFrameResources, error) {
	if len(textBatches) == 0 {
		return nil, nil //nolint:nilnil // no text to render
	}
	if err := s.ensureTextPipeline(); err != nil {
		slogger().Warn("text pipeline init failed", "err", err)
		return nil, nil //nolint:nilnil // non-fatal, skip text
	}
	res, err := s.buildTextResources(textBatches)
	if err != nil {
		return nil, fmt.Errorf("build text resources: %w", err)
	}
	return res, nil
}

// sdfFrameResources holds per-frame GPU resources for SDF rendering.
type sdfFrameResources struct {
	vertBuf     hal.Buffer
	uniformBuf  hal.Buffer
	bindGroup   hal.BindGroup
	vertCount   uint32
	firstVertex uint32 // offset into shared vertex buffer (for scissor group sub-ranges)
}

// buildSDFResources updates persistent vertex buffer, uniform buffer, and bind
// group for rendering SDF shapes. Buffers are only reallocated when the data
// exceeds current capacity.
func (s *GPURenderSession) buildSDFResources(shapes []SDFRenderShape, w, h uint32) (*sdfFrameResources, error) {
	var vertexData []byte
	s.sdfVertexStaging, vertexData = buildSDFRenderVerticesReuse(shapes, w, h, s.sdfVertexStaging)
	vertexCount := uint32(len(shapes) * 6) //nolint:gosec // shape count fits uint32
	vertSize := uint64(len(vertexData))

	if s.sdfVertBuf == nil || s.sdfVertBufCap < vertSize {
		if s.sdfBindGroup != nil {
			s.sdfBindGroup.Destroy()
			s.sdfBindGroup = nil
		}
		if s.sdfVertBuf != nil {
			s.RetireBuffer(s.sdfVertBuf) // grow fix: previous frame's CBs may still reference it
		}
		allocSize := vertSize * 2
		buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
			Label: "session_sdf_verts",
			Size:  allocSize,
			Usage: types.BufferUsageVertex | types.BufferUsageCopyDst,
		})
		if err != nil {
			s.sdfVertBuf = nil
			s.sdfVertBufCap = 0
			return nil, fmt.Errorf("create vertex buffer: %w", err)
		}
		s.sdfVertBuf = buf
		s.sdfVertBufCap = allocSize
		s.sdfVertLastValid = false
	}
	// Content fingerprint (image/stencil parity): unchanged vertex bytes
	// skip the native WriteBuffer entirely.
	vertHash := indexBytesFingerprint(vertexData)
	if !s.sdfVertLastValid || s.sdfVertLastLen != len(vertexData) || s.sdfVertLastHash != vertHash {
		if err := s.queueWriteBuffer(s.sdfVertBuf, 0, vertexData); err != nil {
			return nil, fmt.Errorf("write vertex buffer: %w", err)
		}
		s.sdfVertLastHash = vertHash
		s.sdfVertLastLen = len(vertexData)
		s.sdfVertLastValid = true
	} else {
		s.queueWriteBufferSkipped(len(vertexData))
	}

	needSDFUniform := !s.sdfUniformValid || s.sdfUniformW != w || s.sdfUniformH != h || s.sdfUniformAA != s.antiAlias || s.sdfUniformBuf == nil
	uniformData := s.uniformBytesScratch
	if needSDFUniform {
		uniformData = makeSDFRenderUniformInto(s.uniformBytesScratch, w, h, s.antiAlias)
		s.uniformBytesScratch = uniformData
	}
	if s.sdfUniformBuf == nil {
		buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
			Label: "session_sdf_uniform",
			Size:  sdfRenderUniformSize,
			Usage: types.BufferUsageUniform | types.BufferUsageCopyDst,
		})
		if err != nil {
			return nil, fmt.Errorf("create uniform buffer: %w", err)
		}
		s.sdfUniformBuf = buf
		// Bind group must be recreated with the new uniform buffer.
		if s.sdfBindGroup != nil {
			s.sdfBindGroup.Destroy()
			s.sdfBindGroup = nil
		}
		needSDFUniform = true
		s.sdfUniLastValid = false
	}
	if needSDFUniform {
		uniHash := indexBytesFingerprint(uniformData)
		if !s.sdfUniLastValid || s.sdfUniLastLen != len(uniformData) || s.sdfUniLastHash != uniHash {
			if err := s.queueWriteBuffer(s.sdfUniformBuf, 0, uniformData); err != nil {
				return nil, fmt.Errorf("write uniform buffer: %w", err)
			}
			s.sdfUniLastHash = uniHash
			s.sdfUniLastLen = len(uniformData)
			s.sdfUniLastValid = true
		} else {
			s.queueWriteBufferSkipped(len(uniformData))
		}
		s.sdfUniformW, s.sdfUniformH, s.sdfUniformAA = w, h, s.antiAlias
		s.sdfUniformValid = true
	}

	if s.sdfBindGroup == nil {
		bg, err := s.device.CreateBindGroup(&hal.BindGroupDescriptor{
			Label:  "session_sdf_bind",
			Layout: s.sdfPipeline.uniformLayout,
			Entries: []hal.BindGroupEntry{
				{Binding: 0, Buffer: s.sdfUniformBuf, Offset: 0, Size: sdfRenderUniformSize},
			},
		})
		if err != nil {
			return nil, fmt.Errorf("create bind group: %w", err)
		}
		s.sdfBindGroup = bg
	}

	return &sdfFrameResources{
		vertBuf:    s.sdfVertBuf,
		uniformBuf: s.sdfUniformBuf,
		bindGroup:  s.sdfBindGroup,
		vertCount:  vertexCount,
	}, nil
}

// buildConvexResources updates persistent vertex buffer, uniform buffer, and
// bind group for rendering convex polygons. Buffers are only reallocated when
// the data exceeds current capacity.
func (s *GPURenderSession) buildConvexResources(commands []ConvexDrawCommand, w, h uint32) (*convexFrameResources, error) {
	var vertexData []byte
	meshCompact := allConvexCommandsMeshCompact(commands)
	// Mixed frames expand mesh→16B AA layout via buildConvexVerticesReuse.
	if meshCompact {
		if data, ok := packedMeshVertsContiguous(commands); ok {
			vertexData = data
		} else {
			total := 0
			for i := range commands {
				nb := len(commands[i].PackedVerts)
				total += nb - (nb % convexMeshVertexStride)
			}
			if cap(s.convexVertexStaging) < total {
				s.convexVertexStaging = make([]byte, total)
			} else {
				s.convexVertexStaging = s.convexVertexStaging[:total]
			}
			off := 0
			for i := range commands {
				nb := len(commands[i].PackedVerts)
				nb = nb - (nb % convexMeshVertexStride)
				copy(s.convexVertexStaging[off:off+nb], commands[i].PackedVerts[:nb])
				off += nb
			}
			vertexData = s.convexVertexStaging[:off]
		}
	} else {
		s.convexVertexStaging, vertexData = buildConvexVerticesReuse(commands, s.convexVertexStaging)
	}
	if len(vertexData) == 0 {
		return nil, nil //nolint:nilnil // empty vertex data is a valid no-op, not an error
	}
	vertexCount := convexVertexCount(commands)
	vertSize := uint64(len(vertexData))

	// Ring slot: avoid WriteBuffer onto a buffer still used by deferred CBs.
	slot := s.allocConvexVertSlot()
	if s.convexVertBufs[slot] == nil || s.convexVertBufCaps[slot] < vertSize {
		if s.convexVertBufs[slot] != nil {
			s.convexVertBufs[slot].Destroy()
			s.convexVertBufs[slot] = nil
			s.convexVertBufCaps[slot] = 0
		}
		allocSize := vertSize * 2
		buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
			Label: "session_convex_verts",
			Size:  allocSize,
			Usage: types.BufferUsageVertex | types.BufferUsageCopyDst,
		})
		if err != nil {
			return nil, fmt.Errorf("create convex vertex buffer: %w", err)
		}
		s.convexVertBufs[slot] = buf
		s.convexVertBufCaps[slot] = allocSize
		s.convexVertSlotHash[slot] = 0
		s.convexVertSlotLen[slot] = 0
	}
	vertBuf := s.convexVertBufs[slot]
	// sticky WriteBuffer for classic (non-meshCompact) convex only.
	// Animated packed mesh (meshCompact) almost always misses; fingerprint would
	// be pure O(n) tax on the layer path before the unavoidable WriteBuffer.
	if meshCompact {
		if err := s.queueWriteBuffer(vertBuf, 0, vertexData); err != nil {
			return nil, fmt.Errorf("write convex vertex buffer: %w", err)
		}
		s.convexVertSlotHash[slot] = 0
		s.convexVertSlotLen[slot] = 0
	} else {
		vertHash := indexBytesFingerprint(vertexData)
		vertLen := len(vertexData)
		if s.convexVertSlotLen[slot] != vertLen || s.convexVertSlotHash[slot] != vertHash {
			if err := s.queueWriteBuffer(vertBuf, 0, vertexData); err != nil {
				return nil, fmt.Errorf("write convex vertex buffer: %w", err)
			}
			s.convexVertSlotHash[slot] = vertHash
			s.convexVertSlotLen[slot] = vertLen
		}
	}

	const convexAA = true // Same 16-byte viewport layout; convex AA is per-vertex.
	needUniform := !s.convexUniformValid || s.convexUniformW != w || s.convexUniformH != h || s.convexUniformAA != convexAA || s.convexUniformBuf == nil
	uniformData := s.uniformBytesScratch
	if needUniform {
		uniformData = makeSDFRenderUniformInto(s.uniformBytesScratch, w, h, convexAA)
		s.uniformBytesScratch = uniformData
	}
	if s.convexUniformBuf == nil {
		buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
			Label: "session_convex_uniform",
			Size:  sdfRenderUniformSize,
			Usage: types.BufferUsageUniform | types.BufferUsageCopyDst,
		})
		if err != nil {
			return nil, fmt.Errorf("create convex uniform buffer: %w", err)
		}
		s.convexUniformBuf = buf
		if s.convexBindGroup != nil {
			s.convexBindGroup.Destroy()
			s.convexBindGroup = nil
		}
		needUniform = true
	}
	if needUniform {
		if err := s.queueWriteBuffer(s.convexUniformBuf, 0, uniformData); err != nil {
			return nil, fmt.Errorf("write convex uniform buffer: %w", err)
		}
		s.convexUniformW, s.convexUniformH, s.convexUniformAA = w, h, convexAA
		s.convexUniformValid = true
	}

	if s.convexBindGroup == nil {
		bg, err := s.device.CreateBindGroup(&hal.BindGroupDescriptor{
			Label:  "session_convex_bind",
			Layout: s.convexRenderer.uniformLayout,
			Entries: []hal.BindGroupEntry{
				{Binding: 0, Buffer: s.convexUniformBuf, Offset: 0, Size: sdfRenderUniformSize},
			},
		})
		if err != nil {
			return nil, fmt.Errorf("create convex bind group: %w", err)
		}
		s.convexBindGroup = bg
	}

	// LE hosts: WriteBuffer directly from []uint16 (zero-copy). Multi-cmd
	// still concatenates into convexIndexStaging.
	var indexBuf hal.Buffer
	var indexCount uint32
	totalIdx := 0
	for i := range commands {
		totalIdx += convexCmdIndexCount(&commands[i])
	}
	if totalIdx > 0 {
		need := totalIdx * 2
		var indexBytes []byte
		if data, n, ok := packedMeshIndicesContiguous(commands); ok && n == totalIdx {
			indexBytes = data
		} else if len(commands) == 1 && convexCmdIndexCount(&commands[0]) == totalIdx && totalIdx > 0 {
			idx := commands[0].Indices[:totalIdx]
			indexBytes = unsafe.Slice((*byte)(unsafe.Pointer(&idx[0])), need) //nolint:gosec
		} else {
			if cap(s.convexIndexStaging) < need {
				s.convexIndexStaging = make([]byte, need)
			} else {
				s.convexIndexStaging = s.convexIndexStaging[:need]
			}
			off := 0
			for i := range commands {
				n := convexCmdIndexCount(&commands[i])
				if n == 0 {
					continue
				}
				src := commands[i].Indices[:n]
				// LE: memcpy uint16 payload as bytes.
				copy(s.convexIndexStaging[off:off+n*2], unsafe.Slice((*byte)(unsafe.Pointer(&src[0])), n*2)) //nolint:gosec
				off += n * 2
			}
			indexBytes = s.convexIndexStaging
		}
		// WebGPU Queue.WriteBuffer requires a 4-byte multiple. uint16 index
		// bytes are aligned only for an even index count (6 bytes for one
		// triangle fails), so pad the upload with a non-indexed zero tail;
		// indexCount below stays the real count.
		uploadBytes := indexBytes
		if len(uploadBytes)%4 != 0 {
			uploadLen := len(uploadBytes) + 4 - len(uploadBytes)%4
			if cap(s.convexIndexStaging) < uploadLen {
				s.convexIndexStaging = make([]byte, uploadLen)
			} else {
				s.convexIndexStaging = s.convexIndexStaging[:uploadLen]
			}
			copy(s.convexIndexStaging, indexBytes)
			clear(s.convexIndexStaging[len(indexBytes):])
			uploadBytes = s.convexIndexStaging
		}
		// Word-mix fingerprint avoids hash.Hash heap/interface overhead (pprof fnv.Write).
		sum := indexBytesFingerprint(indexBytes)
		reused := false
		for i := 0; i < len(s.convexIndexBufs); i++ {
			if s.convexIndexBufs[i] != nil && s.convexIndexSlotLen[i] == totalIdx &&
				s.convexIndexSlotHash[i] == sum && s.convexIndexBufCaps[i] >= uint64(len(uploadBytes)) {
				indexBuf = s.convexIndexBufs[i]
				indexCount = uint32(totalIdx) //nolint:gosec
				reused = true
				break
			}
		}
		if !reused {
			s.convexIndexSlot = (s.convexIndexSlot + 1) % len(s.convexIndexBufs)
			slotI := s.convexIndexSlot
			idxSize := uint64(len(uploadBytes))
			if s.convexIndexBufs[slotI] == nil || s.convexIndexBufCaps[slotI] < idxSize {
				if s.convexIndexBufs[slotI] != nil {
					s.convexIndexBufs[slotI].Destroy()
					s.convexIndexBufs[slotI] = nil
					s.convexIndexBufCaps[slotI] = 0
				}
				alloc := idxSize * 2
				if alloc < 4096 {
					alloc = 4096
				}
				buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
					Label: "session_convex_indices",
					Size:  alloc,
					Usage: types.BufferUsageIndex | types.BufferUsageCopyDst,
				})
				if err != nil {
					return nil, fmt.Errorf("create convex index buffer: %w", err)
				}
				s.convexIndexBufs[slotI] = buf
				s.convexIndexBufCaps[slotI] = alloc
			}
			indexBuf = s.convexIndexBufs[slotI]
			if err := s.queueWriteBuffer(indexBuf, 0, uploadBytes); err != nil {
				return nil, fmt.Errorf("write convex index buffer: %w", err)
			}
			s.convexIndexSlotHash[slotI] = sum
			s.convexIndexSlotLen[slotI] = totalIdx
			indexCount = uint32(totalIdx) //nolint:gosec
		}
	}

	if meshCompact {
		if err := s.convexRenderer.ensureMeshPipelineWithStencil(); err != nil {
			return nil, fmt.Errorf("convex mesh pipeline: %w", err)
		}
	}
	return &convexFrameResources{
		vertBuf:     vertBuf,
		indexBuf:    indexBuf,
		uniformBuf:  s.convexUniformBuf,
		bindGroup:   s.convexBindGroup,
		vertCount:   vertexCount,
		indexCount:  indexCount,
		ranges:      buildConvexBlendRangesIndexed(commands, 0, 0),
		meshCompact: meshCompact,
	}, nil
}

// spanEntry stages one pack span: path index + stream kind + byte view.
// Session-owned scratch element (see stencilSpanScratch): views alias the
// queued command slices, never outlive the pack call.
type spanEntry struct {
	idx  int
	kind int // 0 fan, 1 band, 2 inner
	data []byte
}

// packStencilVertexSlabs packs fan (vec2, 8B/vert) + bands (vec3,
// 12B/vert) contiguously into the session vertex slab and uploads once.
// Returns per-path byte offsets into the slab (missing key = empty
// mesh, entry keeps its own buffer). 4B alignment suffices.
func (s *GPURenderSession) packStencilVertexSlabs(paths []StencilPathCommand) (fanOff, bandOff, innerOff map[int]uint64) {
	fanOff, bandOff, innerOff = map[int]uint64{}, map[int]uint64{}, map[int]uint64{}
	var total uint64
	// Reuse the session span staging: the per-flush list growth was a
	// steady alloc source (profile). Views alias command slices; the list
	// itself is the only thing reused — safe: consumed below before return.
	spans := s.stencilSpanScratch[:0]
	for i := range paths {
		if b := float32SliceToBytes(paths[i].Vertices); len(b) > 0 {
			spans = append(spans, spanEntry{i, 0, b})
			total += uint64(len(b))
		}
		if b := float32SliceToBytes(paths[i].BandAA); len(b) > 0 {
			spans = append(spans, spanEntry{i, 1, b})
			total += uint64(len(b))
		}
		if b := float32SliceToBytes(paths[i].InnerBandAA); len(b) > 0 {
			spans = append(spans, spanEntry{i, 2, b})
			total += uint64(len(b))
		}
	}
	s.stencilSpanScratch = spans[:0]
	if total == 0 {
		return fanOff, bandOff, innerOff
	}
	if s.stencilVertSlab == nil || s.stencilVertSlabCap < total {
		if s.stencilVertSlab != nil {
			// Keep the replaced slab alive: entries cache slab views across
			// frames and a later frame may still draw it. Destroy at session
			// Destroy (after WaitIdle) instead of at this submission's
			// SubmitDone.
			s.stencilVertOld = append(s.stencilVertOld, s.stencilVertSlab)
			s.stencilVertSlab = nil
		}
		alloc := total * 2
		if alloc < 64*1024 {
			alloc = 64 * 1024
		}
		buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
			Label: "stencil_vert_slab",
			Size:  alloc,
			Usage: types.BufferUsageVertex | types.BufferUsageCopyDst,
		})
		if err != nil {
			return fanOff, bandOff, innerOff // fall back: per-entry path
		}
		s.stencilVertSlab = buf
		s.stencilVertSlabCap = alloc
	}
	if uint64(cap(s.stencilVertScratch)) < total {
		s.stencilVertScratch = make([]byte, total)
	} else {
		s.stencilVertScratch = s.stencilVertScratch[:total]
	}
	var off uint64
	for _, sp := range spans {
		copy(s.stencilVertScratch[off:], sp.data)
		switch sp.kind {
		case 0:
			fanOff[sp.idx] = off
		case 1:
			bandOff[sp.idx] = off
		case 2:
			innerOff[sp.idx] = off
		}
		off += uint64(len(sp.data))
	}
	if err := s.queueWriteBuffer(s.stencilVertSlab, 0, s.stencilVertScratch[:total]); err != nil {
		return map[int]uint64{}, map[int]uint64{}, map[int]uint64{}
	}
	return fanOff, bandOff, innerOff
}

// slabViewOf returns a slab view for path idx, or nil when the span is
// empty (entry keeps its own per-entry buffer).
func slabViewOf(buf hal.Buffer, off map[int]uint64, idx int) *slabVertView {
	v, ok := off[idx]
	if !ok {
		return nil
	}
	return &slabVertView{buf: buf, off: v}
}

// buildStencilResourcesBatch builds stencil GPU buffers for all paths,
// reusing pooled buffer sets where possible. Unused pool entries beyond the
// current path count are kept alive for future frames.
func (s *GPURenderSession) buildStencilResourcesBatch(paths []StencilPathCommand, w, h uint32) ([]*stencilCoverBuffers, error) {
	if len(paths) == 0 {
		return nil, nil //nolint:nilnil
	}
	if err := s.ensureStencilPipelines(); err != nil {
		return nil, err
	}
	// Slab bind groups reference sr.uniformLayout: drop them when pipelines
	// were recreated (same rule as the per-entry layoutEpoch check).
	if s.stencilUniBGEpoch != s.stencilRenderer.pipelineEpoch {
		for i, bg := range s.stencilUniBindGroups {
			if bg != nil {
				s.pendingBindGroupRelease = append(s.pendingBindGroupRelease, bg)
				s.stencilUniBindGroups[i] = nil
			}
		}
		s.stencilUniBGEpoch = s.stencilRenderer.pipelineEpoch
	}

	// Vertex slab offsets are packed above; pool grows to path count.
	// Grow pool if needed.
	for len(s.stencilBufPool) < len(paths) {
		s.stencilBufPool = append(s.stencilBufPool, nil)
	}
	// Sticky uploads are tracked per pool index (see struct fields).
	if cap(s.stencilFanLastHash) < len(paths) {
		nh := make([]uint64, len(paths))
		copy(nh, s.stencilFanLastHash)
		s.stencilFanLastHash = nh
		nl := make([]int, len(paths))
		copy(nl, s.stencilFanLastLen)
		s.stencilFanLastLen = nl
	} else {
		s.stencilFanLastHash = s.stencilFanLastHash[:len(paths)]
		s.stencilFanLastLen = s.stencilFanLastLen[:len(paths)]
	}

	result := make([]*stencilCoverBuffers, len(paths))
	// Slab setup (same pattern as imageUniformSlab): one buffer, 256B
	// stride, per-slot bind groups with baked offsets. Grows with headroom;
	// bind groups are dropped on realloc (below) and epoch change (above).
	nSlot := len(paths)
	needSlab := uint64(nSlot) * stencilUniSlabStride
	slabRecreated := false
	if s.stencilUniSlab == nil || s.stencilUniSlabCap < needSlab {
		if s.stencilUniSlab != nil {
			s.RetireBuffer(s.stencilUniSlab) // old BGs may still be in-flight
			s.stencilUniSlab = nil
		}
		alloc := needSlab * 2
		if alloc < stencilUniSlabStride*16 {
			alloc = stencilUniSlabStride * 16
		}
		buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
			Label: "stencil_uni_slab",
			Size:  alloc,
			Usage: types.BufferUsageUniform | types.BufferUsageCopyDst,
		})
		if err != nil {
			return nil, fmt.Errorf("create stencil uniform slab: %w", err)
		}
		s.stencilUniSlab = buf
		s.stencilUniSlabCap = alloc
		slabRecreated = true
		for i, bg := range s.stencilUniBindGroups {
			if bg != nil {
				s.pendingBindGroupRelease = append(s.pendingBindGroupRelease, bg)
				s.stencilUniBindGroups[i] = nil
			}
		}
	}
	for len(s.stencilUniBindGroups) < nSlot {
		s.stencilUniBindGroups = append(s.stencilUniBindGroups, nil)
	}
	for len(s.stencilUniLast) < nSlot {
		s.stencilUniLast = append(s.stencilUniLast, nil)
	}
	packBytes := uint64(nSlot) * stencilUniSlabStride
	if uint64(cap(s.stencilUniScratch)) < packBytes {
		s.stencilUniScratch = make([]byte, packBytes)
	} else {
		s.stencilUniScratch = s.stencilUniScratch[:packBytes]
	}
	// NOTE: only the 64B payload per 256B slot is shader-visible (bind
	// Size); padding is never read, so no zeroing — stale pad is harmless.
	fanOff, bandOff, innerOff := s.packStencilVertexSlabs(paths)
	for i := range paths {
		cmd := &paths[i]
		color := render.RGBA{
			R: float64(cmd.Color[0]),
			G: float64(cmd.Color[1]),
			B: float64(cmd.Color[2]),
			A: float64(cmd.Color[3]),
		}

		// Sticky uploads: fan skips when bytes match the entry fingerprint;
		// bands and cover compare per-entry inside the renderer; stencil
		// fill uniforms pack into the session slab (single upload below).
		fanBytes := float32SliceToBytes(cmd.Vertices)
		skipFan := false
		if h0, l0 := s.stencilFanLastHash[i], s.stencilFanLastLen[i]; l0 == len(fanBytes) && h0 == indexBytesFingerprint(fanBytes) {
			skipFan = true
		}
		// Slab pack: stencil fill uniform bytes for this slot. cmd.Color is
		// already premultiplied (StencilPathCommand contract); pass it through
		// unchanged. Zero-alloc: fill the slab slot directly, skipping the
		// per-path heap slice that makeStencilUniform used to return (the slot
		// only carries the 64B payload; padding stays zero from slab growth).
		fillStencilUniformInto(s.stencilUniScratch[i*stencilUniSlabStride:], w, h, cmd.Matrix, cmd.Color)
		fanView := slabViewOf(s.stencilVertSlab, fanOff, i)
		bandView := slabViewOf(s.stencilVertSlab, bandOff, i)
		innerView := slabViewOf(s.stencilVertSlab, innerOff, i)
		bufs, err := s.stencilRenderer.updateRenderBuffersSticky(s.stencilBufPool[i], w, h, cmd.Vertices, cmd.CoverQuad, color, cmd.Matrix, skipFan, true, fanView, bandView, innerView)
		if err != nil {
			// Clean up buffers created in this batch.
			for j := 0; j < i; j++ {
				if s.stencilBufPool[j] != nil {
					s.stencilBufPool[j].destroy()
					s.stencilBufPool[j] = nil
				}
			}
			return nil, fmt.Errorf("build stencil resources for path %d: %w", i, err)
		}
		if err := s.stencilRenderer.updateAACoverBuffers(bufs, cmd.BandAA, cmd.InnerBandAA, bandView, innerView); err != nil {
			for j := 0; j < i; j++ {
				if s.stencilBufPool[j] != nil {
					s.stencilBufPool[j].destroy()
					s.stencilBufPool[j] = nil
				}
			}
			bufs.destroy()
			return nil, fmt.Errorf("build stencil AA resources for path %d: %w", i, err)
		}
		if cmd.PatW > 0 && cmd.PatH > 0 && len(cmd.PatTile) >= cmd.PatW*cmd.PatH*4 {
			if err := s.stencilRenderer.updatePatternCoverResources(bufs, w, h, cmd); err != nil {
				for j := 0; j < i; j++ {
					if s.stencilBufPool[j] != nil {
						s.stencilBufPool[j].destroy()
						s.stencilBufPool[j] = nil
					}
				}
				bufs.destroy()
				return nil, fmt.Errorf("build pattern cover for path %d: %w", i, err)
			}
		} else if cmd.RampN > 0 {
			if err := s.stencilRenderer.updateTexturedCoverResources(bufs, w, h, cmd); err != nil {
				for j := 0; j < i; j++ {
					if s.stencilBufPool[j] != nil {
						s.stencilBufPool[j].destroy()
						s.stencilBufPool[j] = nil
					}
				}
				bufs.destroy()
				return nil, fmt.Errorf("build textured cover for path %d: %w", i, err)
			}
		} else {
			bufs.isTextured = false
			bufs.isPattern = false
		}
		s.stencilBufPool[i] = bufs
		result[i] = bufs
		// Record fingerprint only on success (pool entry holds the data).
		if !skipFan {
			fanBytes2 := float32SliceToBytes(cmd.Vertices)
			s.stencilFanLastHash[i], s.stencilFanLastLen[i] = indexBytesFingerprint(fanBytes2), len(fanBytes2)
		}
	}

	// Single slab upload when any slot changed (last holds last-uploaded
	// bytes; untouched on error above, so a failed frame can never poison
	// the next frame into a false skip).
	needUpload := slabRecreated || s.stencilUniSlots != nSlot
	if !needUpload {
		for i := range paths {
			slot := s.stencilUniScratch[i*stencilUniSlabStride : i*stencilUniSlabStride+stencilFillUniformSize]
			if len(s.stencilUniLast[i]) != stencilFillUniformSize || !equalBytes(s.stencilUniLast[i], slot) {
				needUpload = true
				break
			}
		}
	}
	s.stencilUniSlots = nSlot
	if needUpload {
		if err := s.queueWriteBuffer(s.stencilUniSlab, 0, s.stencilUniScratch[:packBytes]); err != nil {
			return nil, fmt.Errorf("upload stencil uniform slab: %w", err)
		}
		for i := range paths {
			slot := s.stencilUniScratch[i*stencilUniSlabStride : i*stencilUniSlabStride+stencilFillUniformSize]
			if s.stencilUniLast[i] == nil {
				s.stencilUniLast[i] = make([]byte, stencilFillUniformSize)
			}
			copy(s.stencilUniLast[i], slot)
		}
	}

	// Bind groups (reused across frames; recreated only after slab realloc
	// or epoch change, both of which nilled them above) then assign to
	// entries. Session-owned: entries must not release (slabStencilBG).
	for i, bufs := range result {
		bg := s.stencilUniBindGroups[i]
		if bg == nil {
			var err error
			off := uint64(i) * stencilUniSlabStride
			bg, err = s.device.CreateBindGroup(&hal.BindGroupDescriptor{
				Label:  fmt.Sprintf("stencil_uni_slab_%d", i),
				Layout: s.stencilRenderer.uniformLayout,
				Entries: []hal.BindGroupEntry{
					{Binding: 0, Buffer: s.stencilUniSlab, Offset: off, Size: stencilFillUniformSize},
				},
			})
			if err != nil {
				return nil, fmt.Errorf("create stencil slab bind group %d: %w", i, err)
			}
			s.stencilUniBindGroups[i] = bg
		}
		bufs.stencilBindGroup = bg
		bufs.slabStencilBG = true
	}

	return result, nil
}

// buildTextResources updates persistent vertex, index, and per-batch uniform
// buffers for MSDF text rendering. Each batch gets its own uniform buffer and
// bind group so that different text colors/transforms render correctly.
// Vertex and index buffers are shared across all batches. Buffers are grow-only.
func (s *GPURenderSession) buildTextResources(batches []TextBatch) (*textFrameResources, error) { //nolint:gocyclo,cyclop,funlen // sequential buffer management
	if len(batches) == 0 {
		return nil, nil //nolint:nilnil // empty batch list is a valid no-op, not an error
	}

	// The bind group requires at least one atlas texture view.
	if len(s.textAtlasViews) == 0 {
		slogger().Warn("text atlas views are empty, skipping text rendering")
		return nil, nil //nolint:nilnil // no atlas uploaded yet
	}

	// Aggregate all quads into shared vertex/index buffers.
	totalQuads := 0
	for i := range batches {
		totalQuads += len(batches[i].Quads)
	}
	if totalQuads == 0 {
		return nil, nil //nolint:nilnil // no quads to render
	}

	if cap(s.textQuadScratch) < totalQuads {
		s.textQuadScratch = make([]TextQuad, 0, totalQuads)
	} else {
		s.textQuadScratch = s.textQuadScratch[:0]
	}
	for i := range batches {
		s.textQuadScratch = append(s.textQuadScratch, batches[i].Quads...)
	}
	allQuads := s.textQuadScratch

	// Build and upload shared vertex data (4 vertices per quad, 16 bytes per vertex).
	vertexData := buildTextVertexDataInto(s.textVertStaging, allQuads)
	s.textVertStaging = vertexData
	vertSize := uint64(len(vertexData))

	if s.textVertBuf == nil || s.textVertBufCap < vertSize {
		s.invalidateTextBindGroups()
		if s.textVertBuf != nil {
			s.RetireBuffer(s.textVertBuf) // grow fix
		}
		allocSize := vertSize * 2
		buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
			Label: "session_text_verts",
			Size:  allocSize,
			Usage: types.BufferUsageVertex | types.BufferUsageCopyDst,
		})
		if err != nil {
			s.textVertBuf = nil
			s.textVertBufCap = 0
			s.textVertLastValid = false
			return nil, fmt.Errorf("create text vertex buffer: %w", err)
		}
		s.textVertBuf = buf
		s.textVertBufCap = allocSize
		s.textVertLastValid = false
	}
	// Content fingerprint (image/stencil parity): static labels rebuild
	// identical vertex bytes every frame — skip the native WriteBuffer.
	textVertHash := indexBytesFingerprint(vertexData)
	if !s.textVertLastValid || s.textVertLastLen != len(vertexData) || s.textVertLastHash != textVertHash {
		if err := s.queue.WriteBuffer(s.textVertBuf, 0, vertexData); err != nil {
			return nil, fmt.Errorf("write text vertex buffer: %w", err)
		}
		s.textVertLastHash = textVertHash
		s.textVertLastLen = len(vertexData)
		s.textVertLastValid = true
	} else {
		// Stats parity with queueWriteBuffer accounting (see
		// queueWriteBufferSkipped): the direct s.queue.WriteBuffer above
		// bypasses the session counter, so record the elided bytes here.
		s.lastSubmitStats.WriteBuffers++
		s.lastSubmitStats.WriteBytes += int64(len(vertexData))
	}

	// Index pattern is pure function of quad count — grow-only upload.
	idxSize := uint64(totalQuads * 6 * 2) //nolint:gosec // bounded
	if s.textIdxBuf == nil || s.textIdxBufCap < idxSize {
		s.invalidateTextBindGroups()
		if s.textIdxBuf != nil {
			s.RetireBuffer(s.textIdxBuf) // grow fix
		}
		allocSize := idxSize * 2
		if allocSize < 256 {
			allocSize = 256
		}
		buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
			Label: "session_text_indices",
			Size:  allocSize,
			Usage: types.BufferUsageIndex | types.BufferUsageCopyDst,
		})
		if err != nil {
			s.textIdxBuf = nil
			s.textIdxBufCap = 0
			s.textIdxUploadedQuads = 0
			return nil, fmt.Errorf("create text index buffer: %w", err)
		}
		s.textIdxBuf = buf
		s.textIdxBufCap = allocSize
		s.textIdxUploadedQuads = 0
	}
	if totalQuads > s.textIdxUploadedQuads {
		indexData := buildTextIndexDataInto(s.textIdxStaging, totalQuads)
		s.textIdxStaging = indexData
		if err := s.queue.WriteBuffer(s.textIdxBuf, 0, indexData); err != nil {
			return nil, fmt.Errorf("write text index buffer: %w", err)
		}
		s.textIdxUploadedQuads = totalQuads
	}

	// Grow bind group pool to match batch count; uniforms ride the slab.
	s.ensureTextBatchPools(len(batches))
	if err := s.ensureTextUniformSlab(len(batches)); err != nil {
		return nil, err
	}

	// Pack every batch uniform (stable i-based offsets, empty batches
	// included) and upload once when the packed bytes changed
	// (imageUniformSlab parity: N WriteBuffers collapse into one).
	nBatch := len(batches)
	packBytes := nBatch * textUniformSlotStride
	if cap(s.textUniformStaging) < packBytes {
		s.textUniformStaging = make([]byte, packBytes)
	} else {
		s.textUniformStaging = s.textUniformStaging[:packBytes]
	}
	// Compose ortho projection once per flush (frameW/H fixed for the frame).
	ortho := render.Matrix{
		A: 2.0 / float64(s.frameW), B: 0, C: -1.0,
		D: 0, E: -2.0 / float64(s.frameH), F: 1.0,
	}
	for i := range batches {
		finalTransform := ortho.Multiply(batches[i].Transform)
		slot := s.textUniformStaging[i*textUniformSlotStride : i*textUniformSlotStride+textUniformSlotStride]
		_ = makeTextUniformInto(slot, batches[i].Color, finalTransform, batches[i].PxRange, batches[i].AtlasSize)
	}
	uniHash := indexBytesFingerprint(s.textUniformStaging)
	if !s.textUniformLastValid || s.textUniformLastLen != len(s.textUniformStaging) || s.textUniformLastHash != uniHash {
		if err := s.queueWriteBuffer(s.textUniformSlab, 0, s.textUniformStaging); err != nil {
			return nil, fmt.Errorf("upload text uniform slab: %w", err)
		}
		s.textUniformLastHash = uniHash
		s.textUniformLastLen = len(s.textUniformStaging)
		s.textUniformLastValid = true
	} else {
		s.queueWriteBufferSkipped(len(s.textUniformStaging))
	}
	s.textUniformSlots = nBatch

	// Build per-batch draw calls with slab-offset uniforms.
	drawCalls := make([]textDrawCall, 0, len(batches))
	quadOffset := 0

	for i, batch := range batches {
		nQuads := len(batch.Quads)
		if nQuads == 0 {
			continue
		}

		// Ensure bind group exists for this batch. The batch binds the
		// atlas page matching its AtlasIndex; fall back to the first
		// uploaded page if that index hasn't synced yet. View-identity
		// rule (same as image/glyph/gpuTex): rebuild only when the
		// resolved view differs — a rebuilt atlas page resolves to a
		// different view, invalidating the entry naturally. Uniforms
		// address the shared slab by slot offset.
		view := s.textAtlasViews[batch.AtlasIndex]
		if view == nil {
			for _, v := range s.textAtlasViews {
				view = v
				break
			}
		}
		if view == nil {
			return nil, nil //nolint:nilnil // atlas map emptied concurrently
		}
		for len(s.textBGViews) <= i {
			s.textBGViews = append(s.textBGViews, nil)
		}
		if s.textBindGroups[i] == nil || s.textBGViews[i] != view {
			if old := s.textBindGroups[i]; old != nil {
				// Defer release until after Submit (BG may still be
				// referenced by in-flight CBs — same rule as image/glyph).
				s.pendingBindGroupRelease = append(s.pendingBindGroupRelease, old)
			}
			off := uint64(i) * textUniformSlotStride //nolint:gosec // bounded by batch count
			bg, err := s.device.CreateBindGroup(&hal.BindGroupDescriptor{
				Label:  fmt.Sprintf("session_text_bind_%d", i),
				Layout: s.textPipeline.uniformLayout,
				Entries: []hal.BindGroupEntry{
					{Binding: 0, Buffer: s.textUniformSlab, Offset: off, Size: textUniformSize},
					{Binding: 1, TextureView: view},
					{Binding: 2, Sampler: s.textPipeline.sampler},
				},
			})
			if err != nil {
				return nil, fmt.Errorf("create text bind group[%d]: %w", i, err)
			}
			s.textBindGroups[i] = bg
			s.textBGViews[i] = view
		}

		indexOffset := uint32(quadOffset * 6) //nolint:gosec // bounded by MaxQuadCapacity
		indexCount := uint32(nQuads * 6)      //nolint:gosec // bounded by MaxQuadCapacity

		drawCalls = append(drawCalls, textDrawCall{
			indexOffset: indexOffset,
			indexCount:  indexCount,
			bindGroup:   s.textBindGroups[i],
		})

		quadOffset += nQuads
	}

	return &textFrameResources{
		vertBuf:   s.textVertBuf,
		idxBuf:    s.textIdxBuf,
		drawCalls: drawCalls,
	}, nil
}

// prepareGlyphMaskResources builds glyph mask GPU resources if there are batches.
// Pipeline failure is non-fatal: logs and skips glyph mask rendering.
func (s *GPURenderSession) prepareGlyphMaskResources(batches []GlyphMaskBatch) (*glyphMaskFrameResources, error) {
	if len(batches) == 0 {
		return nil, nil //nolint:nilnil // no glyph mask text to render
	}

	// Check if any batch uses LCD mode.
	hasLCD := false
	for i := range batches {
		if batches[i].IsLCD {
			hasLCD = true
			break
		}
	}

	if err := s.ensureGlyphMaskPipeline(hasLCD); err != nil {
		slogger().Warn("glyph mask pipeline init failed", "err", err)
		return nil, nil //nolint:nilnil // non-fatal, skip glyph mask text
	}
	// Create bind groups from deferred atlas views NOW — after pipeline
	// stabilization. ensureGlyphMaskPipeline above may have triggered
	// destroyPipeline + recreate (clip layout change on first frame).
	// Bind groups created before this point would reference the destroyed
	// uniformLayout.
	s.materializeGlyphMaskBindGroups()
	res, err := s.buildGlyphMaskResources(batches)
	if err != nil {
		return nil, fmt.Errorf("build glyph mask resources: %w", err)
	}
	return res, nil
}

// buildImageResources creates GPU resources for all image draw commands in the
// current frame. Vertices for every quad are packed into one buffer. Consecutive
// commands with the same texture/opacity/filter coalesce into a single bind
// group + multi-quad Draw, except where batchSeal[i] is true (cannot
// merge command i with the previous one — typically a scissor-group boundary).
func (s *GPURenderSession) buildImageResources(cmds []ImageDrawCommand, w, h uint32, batchSeal []bool) (*imageFrameResources, error) {
	// Ensure the image pipeline + cache before use (campaign): standalone
	// sessions (tests) may reach the GetOrUpload/bind-group path without
	// ensureImagePipeline having run — production reaches it via the encode
	// path's ensure ordering.
	if err := s.ensureImagePipeline(); err != nil {
		return nil, err
	}
	if len(cmds) == 0 {
		return nil, nil //nolint:nilnil // no images
	}

	// Material-command guards (材质×透视专项 2026-11-07 放行透视)
	// the composed leg rides the 36B emission with Normal blending only. The
	// combinations below are named rejections (never silent
	// re-interpretation); the public entries enforce the same contract at
	// queue time. Perspective material draws are now legal — their per-corner
	// weights ride the command into the 36B material buffer (the composed
	// module's engine vertex section already emits true clip-space w).
	for i := range cmds {
		cmd := &cmds[i]
		if cmd.Material == nil {
			continue
		}
		if cmd.BlendMode != render.BlendNormal {
			return nil, fmt.Errorf("material: non-Normal blend is not supported on the material leg yet (batch 3b)")
		}
		if cmd.Material.Closed() {
			return nil, fmt.Errorf("material: effect closed")
		}
	}

	// Build combined vertex data (6 verts per quad) with a single allocation.
	totalVertBytes := len(cmds) * 6 * imageVertexStride //nolint:mnd // 6 verts per quad
	if cap(s.imageVertexStaging) < totalVertBytes {
		s.imageVertexStaging = make([]byte, totalVertBytes)
	} else {
		s.imageVertexStaging = s.imageVertexStaging[:totalVertBytes]
	}
	// record this frame's peak need for the shrink hysteresis.
	s.imgLastStagingNeed = uint64(totalVertBytes) //nolint:gosec // bounded
	s.imgLastVertNeed = uint64(totalVertBytes)    //nolint:gosec // bounded
	allVertData := s.imageVertexStaging

	// Perspective quads: decide pipeline availability BEFORE
	// packing/upload (the degraded affine bytes used to be written
	// after the fingerprint+upload, leaving stale vertices in the GPU buffer
	// — first frame zeros, later frames last-frame residue). When the variant
	// cannot be created the quads re-emit as affine planar quads (shape stays
	// right, UV interpolation degrades) instead of dropping the draw — same
	// policy as the blend variant fallback.
	perspIdx := make([]int32, len(cmds))
	for i := range perspIdx {
		perspIdx[i] = -1
	}
	if err := s.degradePerspectiveCmds(cmds, perspIdx); err != nil {
		return nil, err
	}

	for i := range cmds {
		if cmds[i].Perspective {
			// Perspective quads are packed into their own 36-byte buffer below;
			// this index space stays reserved so affine draw offsets keep the
			// historic firstVertex = i*6 invariant.
			continue
		}
		if cmds[i].Material != nil {
			// Material quads pack into their own 36-byte
			// buffer below; this index space stays reserved like perspective.
			continue
		}
		off := i * 6 * imageVertexStride
		buildImageVerticesInto(allVertData[off:off+6*imageVertexStride], &cmds[i])
	}

	// Ensure persistent vertex buffer is large enough.
	needed := uint64(totalVertBytes) //nolint:gosec // bounded by command count
	if s.imageVertBuf == nil || s.imageVertBufCap < needed {
		if s.imageVertBuf != nil {
			s.RetireBuffer(s.imageVertBuf) // grow fix
		}
		buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
			Label: "image_vert_buf",
			Size:  needed,
			Usage: types.BufferUsageVertex | types.BufferUsageCopyDst,
		})
		if err != nil {
			return nil, fmt.Errorf("create image vertex buffer: %w", err)
		}
		s.imageVertBuf = buf
		s.imageVertBufCap = needed
		s.imageVertLastValid = false
	}
	// atlas/marker quads often stable across mid-frame flushes; skip
	// WriteBuffer when packed vertex bytes match the live GPU buffer contents.
	vertHash := indexBytesFingerprint(allVertData)
	if !s.imageVertLastValid || s.imageVertLastLen != len(allVertData) || s.imageVertLastHash != vertHash {
		if err := s.queueWriteBuffer(s.imageVertBuf, 0, allVertData); err != nil {
			return nil, fmt.Errorf("upload image vertices: %w", err)
		}
		s.imageVertLastHash = vertHash
		s.imageVertLastLen = len(allVertData)
		s.imageVertLastValid = true
	}

	// Surviving perspective quads pack into the dedicated 36-byte buffer on
	// the persp pipeline. Rare path: no sticky-hash skip, never merged.
	perspBuf, err := s.packPerspectiveQuads(cmds, perspIdx)
	if err != nil {
		return nil, err
	}

	// Material quads pack into their own 36-byte buffer on
	// the composed-module pipeline. Pipeline families ensure per effect ×
	// leg; the user uniform slot uploads once per effect per frame.
	matCount := 0
	matIdxs := make([]int, len(cmds))
	for i := range matIdxs {
		matIdxs[i] = -1
	}
	for i := range cmds {
		if cmds[i].Material != nil {
			matIdxs[i] = matCount
			matCount++
		}
	}
	var materialBuf hal.Buffer
	// refused[i]=第 i 笔的材质模块被后端拒收⇒ 这一笔整笔不画，槽位仍占位
	// 以保持 firstVertex 与预排索引对齐。只在真有材质笔时才铺：计时门实测——
	// 无条件 make([]bool, len(cmds)) 每帧多一次堆分配，连不含材质的路一起拖慢。
	var refused []bool
	materialEntries := make(map[materialKey]*materialEffectEntry, 4)
	if matCount > 0 {
		if cap(s.materialRefusedScratch) < len(cmds) {
			s.materialRefusedScratch = make([]bool, len(cmds))
		} else {
			s.materialRefusedScratch = s.materialRefusedScratch[:len(cmds)]
		}
		refused = s.materialRefusedScratch
		clear(refused)
		needMat := uint64(matCount) * 6 * imagePerspVertexStride //nolint:gosec // bounded by command count
		if s.materialVertBuf == nil || s.materialVertBufCap < needMat {
			if s.materialVertBuf != nil {
				s.RetireBuffer(s.materialVertBuf)
			}
			buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
				Label: "material_vert_buf",
				Size:  needMat,
				Usage: types.BufferUsageVertex | types.BufferUsageCopyDst,
			})
			if err != nil {
				return nil, fmt.Errorf("create material vertex buffer: %w", err)
			}
			s.materialVertBuf = buf
			s.materialVertBufCap = needMat
		}
		matStaging := make([]byte, needMat)
		matIdx := 0
		for i := range cmds {
			if cmds[i].Material == nil {
				continue
			}
			entry, err := s.ensureMaterialPipeline(cmds[i].Material, cmds[i].Bicubic, false)
			if err != nil {
				if !errors.Is(err, render.ErrShaderBackendCompile) {
					return nil, err
				}
				// 后端拒收这枚模块 ⇒ 这一笔整笔不画（下面按 i=j 跳过整段材质
				// run，与 image cache 上传失败同款形态），其余画面照常，帧不再被掀。
				refused[i] = true
				s.noteMaterialRefusal()
				matIdx++
				continue
			}
			mkey := materialKey{effect: cmds[i].Material, bicubic: cmds[i].Bicubic}
			if _, ok := materialEntries[mkey]; !ok {
				materialEntries[mkey] = entry
				if err := uploadMaterialUniforms(s.queue, cmds[i].Material, entry.uniform); err != nil {
					return nil, fmt.Errorf("upload material uniform: %w", err)
				}
			}
			if _, err := s.ensureMaterialPipeline(cmds[i].Material, cmds[i].Bicubic, true); err != nil {
				if !errors.Is(err, render.ErrShaderBackendCompile) {
					return nil, err
				}
				refused[i] = true
				s.noteMaterialRefusal()
				matIdx++
				continue
			}
			// 材质×透视专项（2026-11-07）：发射透传命令真权重—— 此处把
			// Weights 强拍成 1（affine-only 口径），权重透传缺的本体就在这一行。
			// 仿射材质在发射单点归一恒等权重：Weights 是零值结构体字段，直构
			// 命令（测试/内部）与队列口两条来路都在这里归 1（hom_w=1 即恒等，
			// 缺了它 buildPerspVerticesInto 会把 0 打进缓冲、整 quad 塌缩）。
			cmd := cmds[i]
			if !cmd.Perspective {
				cmd.Weights = [4]float32{1, 1, 1, 1}
			}
			off := matIdx * 6 * imagePerspVertexStride
			buildPerspVerticesInto(matStaging[off:off+6*imagePerspVertexStride], &cmd)
			matIdx++
		}
		if err := s.queueWriteBuffer(s.materialVertBuf, 0, matStaging); err != nil {
			return nil, fmt.Errorf("upload material vertices: %w", err)
		}
		materialBuf = s.materialVertBuf
	}

	if cap(s.imageDrawCallScratch) < len(cmds) {
		s.imageDrawCallScratch = make([]imageDrawCall, 0, len(cmds))
	} else {
		s.imageDrawCallScratch = s.imageDrawCallScratch[:0]
	}
	drawCalls := s.imageDrawCallScratch
	// first collect coalesced slots, pack uniforms into one slab, one WriteBuffer.
	type imageSlot struct {
		opacity              float32
		texView              hal.TextureView
		nearest              bool
		sampler              ImageSamplerKey // effective per-picture sampling
		bicubic              bool
		blendMode            render.BlendMode
		perspective          bool
		vertBuf              hal.Buffer // nil = affine res.vertBuf; persp slots pin the 36B buffer
		firstVertex, vertCnt uint32
		cmdStart, cmdCount   uint32               // span in the image command list (group slicing)
		material             *render.ShaderEffect // non-nil = quad-material leg
	}
	// Material engine slab ensured BEFORE the slot loop: engine bind groups
	// created per material slot reference it. Sized to the command upper
	// bound (matCount >= material runs); contents packed after the loop.
	if matCount > 0 {
		needSlab := uint64(matCount) * imageUniformSlotStride
		if s.materialEngineSlab == nil || s.materialEngineSlabCap < needSlab {
			if s.materialEngineSlab != nil {
				s.RetireBuffer(s.materialEngineSlab)
				s.materialEngineSlab = nil
			}
			alloc := needSlab * 2
			if alloc < imageUniformSlotStride*4 {
				alloc = imageUniformSlotStride * 4
			}
			buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
				Label: "material_engine_slab",
				Size:  alloc,
				Usage: types.BufferUsageUniform | types.BufferUsageCopyDst,
			})
			if err != nil {
				return nil, fmt.Errorf("create material engine slab: %w", err)
			}
			s.materialEngineSlab = buf
			s.materialEngineSlabCap = alloc
			// Bind groups hold offsets into the old slab — drop them.
			for i := range s.materialEngineBGs {
				if s.materialEngineBGs[i] != nil {
					s.pendingBindGroupRelease = append(s.pendingBindGroupRelease, s.materialEngineBGs[i])
					s.materialEngineBGs[i] = nil
				}
			}
		}
	}
	// Reuse imageUniformScratch as slot meta is small; pack into grow-only staging.
	slots := make([]imageSlot, 0, len(cmds))
	for i := 0; i < len(cmds); {
		j := i + 1
		for j < len(cmds) {
			if len(batchSeal) > j && batchSeal[j] {
				break
			}
			if !canMergeImageDraw(&cmds[i], &cmds[j]) {
				break
			}
			j++
		}
		cmd := &cmds[i]
		texView, err := s.imageCache.GetOrUpload(cmd)
		if err != nil {
			slogger().Warn("image cache upload failed, skipping batch", "err", err, "start", i, "end", j)
			i = j
			continue
		}
		if cmd.BlendMode != render.BlendNormal {
			if err := s.imagePipeline.EnsureBlendPipeline(cmd.BlendMode); err != nil {
				// Fixed-function variant unavailable (advanced mode or device
				// failure): keep the historic SourceOver quad rather than
				// dropping the draw.
				slogger().Warn("image blend pipeline unavailable", "mode", cmd.BlendMode, "err", err)
				cmd.BlendMode = render.BlendNormal
			}
		}
		// 材质分支必须在 Perspective 分支之前（材质×透视专项 2026-11-07）：
		// 材质+透视命令骑组合模块管线与 36B 材质缓冲，若先落 Perspective 分支
		// 会被标准透视腿接管、材质静默丢失（perspIdx 也不含材质命令）。
		if cmd.Material != nil {
			if refused[i] {
				// 这枚材质被后端拒收 ⇒ 这一段（同一 effect 才会成段，见
				// canMergeImageDraw）一画不交。
				i = j
				continue
			}
			// Material run: one composed pipeline per effect
			// sprite texture rides the user's declared binding(1)/(2), engine
			// transform/opacity per slot, clip group at @group(2) from the
			// caller. firstVertex counts material quads only (36B buffer).
			// 材质×透视专项：canMergeImageDraw 按 Perspective 分槽（同材质
			// persp/affine 各自成段），两态喂同一条组合管线（affine 顶点
			// hom_w=1 恒等）。
			slots = append(slots, imageSlot{
				opacity:     cmd.Opacity,
				texView:     texView,
				nearest:     cmd.Nearest,
				sampler:     cmd.FilterKey(),
				material:    cmd.Material,
				vertBuf:     materialBuf,
				firstVertex: uint32(matIdxs[i] * 6), //nolint:gosec
				vertCnt:     uint32((j - i) * 6),    //nolint:gosec
				cmdStart:    uint32(i),              //nolint:gosec
				cmdCount:    uint32(j - i),          //nolint:gosec
			})
			i = j
			continue
		}
		if cmd.Perspective {
			pIdx := perspIdx[i]
			if pIdx < 0 {
				i = j // perspective quad without a packed slot (post-fallback): nothing to draw
				continue
			}
			// merged projective neighbours share one Draw, so the
			// span must be contiguous in the packed 36-byte buffer.
			j = perspRunEnd(cmds, perspIdx, i, j)
			slots = append(slots, imageSlot{
				opacity:     cmd.Opacity,
				texView:     texView,
				nearest:     cmd.Nearest,
				sampler:     cmd.FilterKey(),
				blendMode:   cmd.BlendMode,
				perspective: true,
				vertBuf:     perspBuf,
				firstVertex: uint32(pIdx * 6),    //nolint:gosec
				vertCnt:     uint32((j - i) * 6), //nolint:gosec
				cmdStart:    uint32(i),           //nolint:gosec
				cmdCount:    uint32(j - i),       //nolint:gosec
			})
			i = j
			continue
		}
		slots = append(slots, imageSlot{
			opacity:     cmd.Opacity,
			texView:     texView,
			nearest:     cmd.Nearest || cmd.Bicubic, // bicubic taps use the nearest sampler
			sampler:     cmd.FilterKey(),
			bicubic:     cmd.Bicubic,
			blendMode:   cmd.BlendMode,
			firstVertex: uint32(i * 6),       //nolint:gosec
			vertCnt:     uint32((j - i) * 6), //nolint:gosec
			cmdStart:    uint32(i),           //nolint:gosec
			cmdCount:    uint32(j - i),       //nolint:gosec
		})
		i = j
	}

	nSlot := len(slots)
	needSlab := uint64(nSlot) * imageUniformSlotStride
	// record this frame's peak need for the shrink hysteresis.
	s.imgLastSlabNeed = needSlab
	slabRecreated := false
	if nSlot > 0 && (s.imageUniformSlab == nil || s.imageUniformSlabCap < needSlab) {
		if s.imageUniformSlab != nil {
			s.RetireBuffer(s.imageUniformSlab) // grow fix (old BG cache dropped below)
			s.imageUniformSlab = nil
		}
		// Grow with headroom so opacity-unique atlas runs do not realloc every frame.
		alloc := needSlab * 2
		if alloc < imageUniformSlotStride*16 {
			alloc = imageUniformSlotStride * 16
		}
		buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
			Label: "image_uniform_slab",
			Size:  alloc,
			Usage: types.BufferUsageUniform | types.BufferUsageCopyDst,
		})
		if err != nil {
			return nil, fmt.Errorf("create image uniform slab: %w", err)
		}
		s.imageUniformSlab = buf
		s.imageUniformSlabCap = alloc
		slabRecreated = true
		// Bind groups hold offsets into the old slab — drop them.
		for i, bg := range s.imageBindGroups {
			if bg != nil {
				s.pendingBindGroupRelease = append(s.pendingBindGroupRelease, bg)
				s.imageBindGroups[i] = nil
			}
		}
		for i := range s.imageBGViews {
			s.imageBGViews[i] = nil
		}
		for i := range s.imageUniformLast {
			s.imageUniformLast[i].valid = false
		}
	}

	// Pack + optionally upload uniforms for all slots in one WriteBuffer.
	if nSlot > 0 {
		for len(s.imageUniformLast) < nSlot {
			s.imageUniformLast = append(s.imageUniformLast, imageUniformLastKey{})
		}
		needUpload := slabRecreated || s.imageUniformSlots != nSlot
		if !needUpload {
			for i := range slots {
				lastU := &s.imageUniformLast[i]
				if !lastU.valid || lastU.w != w || lastU.h != h || lastU.opacity != slots[i].opacity {
					needUpload = true
					break
				}
			}
		}
		// Invalidate trailing last-keys beyond current slot count.
		for i := nSlot; i < len(s.imageUniformLast); i++ {
			s.imageUniformLast[i].valid = false
		}
		s.imageUniformSlots = nSlot
		if needUpload {
			packBytes := nSlot * imageUniformSlotStride
			if cap(s.imageUniformScratch) < packBytes {
				s.imageUniformScratch = make([]byte, packBytes)
			} else {
				s.imageUniformScratch = s.imageUniformScratch[:packBytes]
			}
			for i := range slots {
				off := i * imageUniformSlotStride
				putImageUniform(s.imageUniformScratch[off:off+imageUniformSlotStride], w, h, slots[i].opacity)
				s.imageUniformLast[i].w, s.imageUniformLast[i].h = w, h
				s.imageUniformLast[i].opacity = slots[i].opacity
				s.imageUniformLast[i].valid = true
			}
			if err := s.queueWriteBuffer(s.imageUniformSlab, 0, s.imageUniformScratch[:packBytes]); err != nil {
				return nil, fmt.Errorf("upload image uniform slab: %w", err)
			}
		}
	} else {
		s.imageUniformSlots = 0
	}

	matSlotIdx := 0
	for poolIdx := range slots {
		slot := &slots[poolIdx]
		if slot.material != nil {
			// Material slot: the user @group(0) binds the
			// effect's uniform slot + the sprite texture pair; the engine
			// @group(1) binds this slot's engine block in the material slab.
			// Both caches key on the material-slot index (contents re-packed
			// per frame; the slab offset is baked per index like the image
			// slab).
			// 材质×bicubic 纹素契约（2026-11-07）：变体键带 bicubic 位——
			// bicubic 档骑内嵌 16-tap 核模块，其余档共享 plain 模块。
			entry := materialEntries[materialKey{effect: slot.material, bicubic: slot.sampler.Bicubic}]
			// SetImageAt 槽位纹理（slots 1+，gen 键控）先就绪——
			// 绑定组键含槽位代次，重绑图后必重建。
			if err := s.ensureMaterialSlotTextures(entry, slot.material); err != nil {
				return nil, err
			}
			slotGenHash := uint64(0)
			for _, g := range entry.slotTexGen {
				slotGenHash = slotGenHash*131 + g
			}
			for len(s.materialBindGroups) <= matSlotIdx {
				s.materialBindGroups = append(s.materialBindGroups, nil)
				s.materialBGViews = append(s.materialBGViews, nil)
				s.materialBGSampler = append(s.materialBGSampler, ImageSamplerKey{})
				s.materialBGSlotGens = append(s.materialBGSlotGens, uint64(0))
				s.materialEngineBGs = append(s.materialEngineBGs, nil)
			}
			bg := s.materialBindGroups[matSlotIdx]
			if bg == nil || s.materialBGViews[matSlotIdx] != slot.texView || s.materialBGSampler[matSlotIdx] != slot.sampler || s.materialBGSlotGens[matSlotIdx] != slotGenHash {
				if bg != nil {
					s.pendingBindGroupRelease = append(s.pendingBindGroupRelease, bg)
				}
				entries := []hal.BindGroupEntry{
					{Binding: 0, Buffer: entry.uniform, Offset: 0, Size: uint64(entry.uniSize)},
				}
				for k := 0; k < entry.texturePairs; k++ {
					var view hal.TextureView
					var samp hal.Sampler
					if k == 0 {
						view = slot.texView
						samp = s.imagePipeline.SamplerForFilter(slot.sampler)
					} else {
						st := entry.slotTex[k-1]
						if st != nil {
							if err := s.userMaterial.ensureLinearLocked(s.device); err != nil {
								return nil, err
							}
							view = st.view
							samp = s.userMaterial.linearSamp
						} else {
							if err := s.userMaterial.ensureBlackLocked(s.device, s.queue); err != nil {
								return nil, err
							}
							view = s.userMaterial.blackView
							samp = s.userMaterial.blackSamp
						}
					}
					entries = append(entries,
						hal.BindGroupEntry{Binding: uint32(2*k + 1), TextureView: view},
						hal.BindGroupEntry{Binding: uint32(2*k + 2), Sampler: samp},
					)
				}
				var err error
				bg, err = s.device.CreateBindGroup(&hal.BindGroupDescriptor{
					Label:   fmt.Sprintf("material_bind_%d", matSlotIdx),
					Layout:  entry.bgl0,
					Entries: entries,
				})
				if err != nil {
					return nil, fmt.Errorf("create material bind group %d: %w", matSlotIdx, err)
				}
				s.materialBindGroups[matSlotIdx] = bg
				s.materialBGViews[matSlotIdx] = slot.texView
				s.materialBGSampler[matSlotIdx] = slot.sampler
				s.materialBGSlotGens[matSlotIdx] = slotGenHash
			}
			engineBG := s.materialEngineBGs[matSlotIdx]
			if engineBG == nil {
				var err error
				engineBG, err = s.device.CreateBindGroup(&hal.BindGroupDescriptor{
					Label:  fmt.Sprintf("material_engine_%d", matSlotIdx),
					Layout: s.userMaterial.bgl1,
					Entries: []hal.BindGroupEntry{
						{Binding: 0, Buffer: s.materialEngineSlab, Offset: uint64(matSlotIdx) * imageUniformSlotStride, Size: materialEngineUniformSize},
					},
				})
				if err != nil {
					return nil, fmt.Errorf("create material engine bind group %d: %w", matSlotIdx, err)
				}
				s.materialEngineBGs[matSlotIdx] = engineBG
			}
			drawCalls = append(drawCalls, imageDrawCall{
				bindGroup:     bg,
				firstVertex:   slot.firstVertex,
				vertexCount:   slot.vertCnt,
				blendMode:     render.BlendNormal,
				vertBuf:       slot.vertBuf,
				cmdStart:      slot.cmdStart,
				cmdCount:      slot.cmdCount,
				material:      true,
				materialEntry: entry,
				engineBG:      engineBG,
			})
			matSlotIdx++
			continue
		}
		for len(s.imageBindGroups) <= poolIdx {
			s.imageBindGroups = append(s.imageBindGroups, nil)
			s.imageBGViews = append(s.imageBGViews, nil)
			s.imageBGSampler = append(s.imageBGSampler, ImageSamplerKey{})
		}
		bg := s.imageBindGroups[poolIdx]
		// A bind group is (texture view, sampler); the key now carries the mip mode
		// too, so a mip-mapped picture never reuses a group bound to the historic
		// nearest-level sampler (or vice versa).
		if bg == nil || s.imageBGViews[poolIdx] != slot.texView || s.imageBGSampler[poolIdx] != slot.sampler {
			if bg != nil {
				s.pendingBindGroupRelease = append(s.pendingBindGroupRelease, bg)
			}
			off := uint64(poolIdx) * imageUniformSlotStride
			var err error
			bg, err = s.device.CreateBindGroup(&hal.BindGroupDescriptor{
				Label:  fmt.Sprintf("image_bind_%d", poolIdx),
				Layout: s.imagePipeline.uniformLayout,
				Entries: []hal.BindGroupEntry{
					{Binding: 0, Buffer: s.imageUniformSlab, Offset: off, Size: imageUniformSize},
					{Binding: 1, TextureView: slot.texView},
					{Binding: 2, Sampler: s.imagePipeline.SamplerForFilter(slot.sampler)},
				},
			})
			if err != nil {
				return nil, fmt.Errorf("create image bind group %d: %w", poolIdx, err)
			}
			s.imageBindGroups[poolIdx] = bg
			s.imageBGViews[poolIdx] = slot.texView
			s.imageBGSampler[poolIdx] = slot.sampler
		}
		drawCalls = append(drawCalls, imageDrawCall{
			bindGroup:   bg,
			firstVertex: slot.firstVertex,
			vertexCount: slot.vertCnt,
			bicubic:     slot.bicubic,
			blendMode:   slot.blendMode,
			perspective: slot.perspective,
			vertBuf:     slot.vertBuf,
			cmdStart:    slot.cmdStart,
			cmdCount:    slot.cmdCount,
		})
	}

	// Material engine uniform contents: one block per material slot
	// (transform + opacity, ImageUniforms bytes) — one WriteBuffer.
	if matSlotIdx > 0 {
		packBytes := matSlotIdx * imageUniformSlotStride
		if cap(s.imageUniformScratch) < packBytes {
			s.imageUniformScratch = make([]byte, packBytes)
		} else {
			s.imageUniformScratch = s.imageUniformScratch[:packBytes]
		}
		matSlot := 0
		for i := range slots {
			if slots[i].material == nil {
				continue
			}
			off := matSlot * imageUniformSlotStride
			putImageUniform(s.imageUniformScratch[off:off+imageUniformSlotStride], w, h, slots[i].opacity)
			matSlot++
		}
		if err := s.queueWriteBuffer(s.materialEngineSlab, 0, s.imageUniformScratch[:packBytes]); err != nil {
			return nil, fmt.Errorf("upload material engine slab: %w", err)
		}
	}

	quads := len(cmds)
	s.imageDrawCallScratch = drawCalls
	s.lastImageDrawCalls = len(drawCalls)
	s.lastImageQuads = quads
	s.noteImageBatchCensus(drawCalls, quads)
	return &imageFrameResources{
		vertBuf:         s.imageVertBuf,
		drawCalls:       drawCalls,
		materialVertBuf: s.materialVertBuf,
	}, nil
}

// perspRunEnd trims a coalescing run [i,j) of projective commands to the
// longest prefix whose packed slots are contiguous in the 36-byte perspective
// buffer. packPerspectiveQuads assigns pIdx in command order
// but a command that lost its perspective pipeline is re-emitted as affine and
// keeps pIdx -1: drawing across that gap would read a neighbour's vertices.
func perspRunEnd(cmds []ImageDrawCommand, perspIdx []int32, i, j int) int {
	for k := i + 1; k < j; k++ {
		if k >= len(perspIdx) || perspIdx[k] < 0 || !cmds[k].Perspective ||
			int(perspIdx[k]) != int(perspIdx[k-1])+1 {
			return k
		}
	}
	return j
}

// packPerspectiveQuads fills the dedicated 36-byte perspective vertex buffer
// and records each perspective command's index into it via
// perspIdx. Commands whose perspective pipeline cannot be created re-emit as
// affine planar quads (Perspective cleared, bytes written into allVertData at
// the historic i*6 offset) rather than dropping the draw. Returns the
// perspective vertex buffer, or nil when no perspective quad survives.
// degradePerspectiveCmds resolves the perspective leg BEFORE any vertex
// upload: when the persp pipeline variant cannot be created, each persp
// command is downgraded in place (Perspective cleared) so the regular affine
// packing writes its bytes into the normal buffer. perspIdx entries for
// downgraded commands stay -1 and the draw slot is filled by the affine pass.
func (s *GPURenderSession) degradePerspectiveCmds(cmds []ImageDrawCommand, perspIdx []int32) error {
	count := 0
	for i := range cmds {
		// 材质×透视专项（2026-11-07）：材质命令不走标准透视腿——它们骑组合模块
		// 管线与 36B 材质缓冲，透视管线不可用时的仿射降级语义（丢 w 保形状）不
		// 适用于材质（材质无 CPU 求值器，降级即丢材质=裸画）。
		if cmds[i].Perspective && cmds[i].Material == nil {
			count++
		}
	}
	if count == 0 {
		return nil
	}
	if err := s.imagePipeline.ensurePerspectivePipelines(); err != nil {
		slogger().Warn("perspective image pipeline unavailable, drawing affine", "err", err, "quads", count)
		for i := range cmds {
			if cmds[i].Perspective && cmds[i].Material == nil {
				cmds[i].Perspective = false
			}
		}
	}
	return nil
}

func (s *GPURenderSession) packPerspectiveQuads(cmds []ImageDrawCommand, perspIdx []int32) (hal.Buffer, error) {
	count := 0
	for i := range cmds {
		// 材质命令排除：材质+透视打包进下方 36B 材质缓冲（同 buildPerspVerticesInto
		// 打包器、不同管线与缓冲），不进标准透视缓冲。
		if cmds[i].Perspective && cmds[i].Material == nil {
			count++
		}
	}
	if count == 0 {
		return nil, nil
	}
	perspBytes := count * 6 * imagePerspVertexStride
	if cap(s.imagePerspStaging) < perspBytes {
		s.imagePerspStaging = make([]byte, perspBytes)
	} else {
		s.imagePerspStaging = s.imagePerspStaging[:perspBytes]
	}
	p := 0
	for i := range cmds {
		if !cmds[i].Perspective || cmds[i].Material != nil {
			continue
		}
		off := p * 6 * imagePerspVertexStride
		buildPerspVerticesInto(s.imagePerspStaging[off:off+6*imagePerspVertexStride], &cmds[i])
		perspIdx[i] = int32(p)
		p++
	}
	needed := uint64(perspBytes) //nolint:gosec // bounded by command count
	if s.imagePerspVertBuf == nil || s.imagePerspVertBufCap < needed {
		if s.imagePerspVertBuf != nil {
			s.RetireBuffer(s.imagePerspVertBuf)
		}
		buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
			Label: "image_persp_vert_buf",
			Size:  needed,
			Usage: types.BufferUsageVertex | types.BufferUsageCopyDst,
		})
		if err != nil {
			return nil, fmt.Errorf("create image perspective vertex buffer: %w", err)
		}
		s.imagePerspVertBuf = buf
		s.imagePerspVertBufCap = needed
	}
	if err := s.queueWriteBuffer(s.imagePerspVertBuf, 0, s.imagePerspStaging); err != nil {
		return nil, fmt.Errorf("upload perspective image vertices: %w", err)
	}
	return s.imagePerspVertBuf, nil
}

// allocConvexVertSlot picks a ring slot that is not still referenced by a
// deferred (leading) command buffer. If the ring is exhausted, drains lead
// submits first so WriteBuffer cannot race an unsubmitted draw.
func (s *GPURenderSession) allocConvexVertSlot() int {
	n := len(s.convexVertBufs)
	if n == 0 {
		return 0
	}
	// when nothing deferred holds convex verts, stay on slot 0 so sticky
	// vertex fingerprints can hit across consecutive builds (static mesh/UI).
	if s.deferredConvexUses == 0 && len(s.leadSubmitCBs) == 0 {
		s.convexVertSlot = 0
		return 0
	}
	if s.deferredConvexUses >= n && len(s.leadSubmitCBs) > 0 {
		_ = s.FlushLeadingSubmitsOnly()
	}
	s.convexVertSlot = (s.convexVertSlot + 1) % n
	return s.convexVertSlot
}

// coalesceTextBatches merges consecutive TextBatch entries that CanMerge
// (same transform/color/atlas/MSDF params). Scissor/group isolation is the
// caller's responsibility — never pass batches from different scissors here.
// Test helper; present path uses (*GPURenderSession).coalesceTextBatches.
func coalesceTextBatches(in []TextBatch) []TextBatch {
	var s GPURenderSession
	return s.coalesceTextBatches(in)
}

// resetCoalesceScratch clears frame-local coalesce pools. Call once per encode.
func (s *GPURenderSession) resetCoalesceScratch() {
	s.coalesceTextOut = s.coalesceTextOut[:0]
	s.coalesceTextQuads = s.coalesceTextQuads[:0]
	s.coalesceGlyphOut = s.coalesceGlyphOut[:0]
	s.coalesceGlyphQuads = s.coalesceGlyphQuads[:0]
}

// coalesceGlyphMaskBatches merges consecutive GlyphMaskBatch entries that CanMerge
// (same transform/color/LCD/atlas page). Caller must not cross scissor groups.
// Test helper; present path uses (*GPURenderSession).coalesceGlyphMaskBatches.
func coalesceGlyphMaskBatches(in []GlyphMaskBatch) []GlyphMaskBatch {
	var s GPURenderSession
	return s.coalesceGlyphMaskBatches(in)
}

// buildGPUTextureResources builds render resources for GPU-to-GPU texture compositing.
// Same pipeline as CPU images, but texture view comes directly — no ImageCache upload.
// Uses session-level persistent buffers (grow-only) to avoid per-frame GPU allocation.
//
// isBaseLayer selects a separate vertex buffer for the base layer to prevent
// base layer vertices (full-screen quad) from overwriting overlay vertices
func (s *GPURenderSession) buildGPUTextureResources(cmds []GPUTextureDrawCommand, w, h uint32, isBaseLayer bool, batchSeal []bool) (*imageFrameResources, error) {
	if len(cmds) == 0 {
		return nil, nil //nolint:nilnil // no GPU texture commands
	}
	// release the strong refs registered at queue time once the commands
	// have been consumed (all return paths). The webgpu view release is
	// idempotent, so shared registration across commands is safe.
	defer func() {
		if s == nil || s.resReg == nil {
			return
		}
		for i := range cmds {
			if r := cmds[i].View.Ref; !r.IsNil() {
				s.resReg.Release(r)
			}
		}
	}()
	defer func() {
		if s == nil || s.resReg == nil {
			return
		}
		for i := range cmds {
			if r := cmds[i].View.Ref; !r.IsNil() {
				s.resReg.Release(r)
			}
		}
	}()
	if err := s.ensureImagePipeline(); err != nil {
		return nil, fmt.Errorf("ensure image pipeline: %w", err)
	}

	totalVertBytes := len(cmds) * 6 * imageVertexStride //nolint:mnd // 6 verts per quad
	if cap(s.gpuTexVertexStaging) < totalVertBytes {
		s.gpuTexVertexStaging = make([]byte, totalVertBytes)
	} else {
		s.gpuTexVertexStaging = s.gpuTexVertexStaging[:totalVertBytes]
	}
	// record this frame's peak need for the shrink hysteresis.
	s.texLastStagingNeed = uint64(totalVertBytes) //nolint:gosec // bounded
	if isBaseLayer {
		s.texLastBaseNeed = uint64(totalVertBytes) //nolint:gosec // bounded
	} else {
		s.texLastVertNeed = uint64(totalVertBytes) //nolint:gosec // bounded
	}
	allVertData := s.gpuTexVertexStaging
	for i := range cmds {
		cmd := &cmds[i]
		u0, v0, u1, v1 := cmd.U0, cmd.V0, cmd.U1, cmd.V1
		if u1 <= u0 || v1 <= v0 {
			u0, v0, u1, v1 = 0, 0, 1, 1
		}
		imgCmd := ImageDrawCommand{
			DstX: cmd.DstX, DstY: cmd.DstY, DstW: cmd.DstW, DstH: cmd.DstH,
			TLX: cmd.TLX, TLY: cmd.TLY, TRX: cmd.TRX, TRY: cmd.TRY,
			BRX: cmd.BRX, BRY: cmd.BRY, BLX: cmd.BLX, BLY: cmd.BLY,
			Opacity: cmd.Opacity, ViewportWidth: cmd.ViewportWidth, ViewportHeight: cmd.ViewportHeight,
			U0: u0, V0: v0, U1: u1, V1: v1,
		}
		off := i * 6 * imageVertexStride
		buildImageVerticesInto(allVertData[off:off+6*imageVertexStride], &imgCmd)
	}

	// Select vertex buffer: base layer and overlays use SEPARATE buffers
	// to prevent overwrite.
	vertBufPtr := &s.gpuTexVertBuf
	vertCapPtr := &s.gpuTexVertBufCap
	label := "gpu_tex_vert_buf"
	if isBaseLayer {
		vertBufPtr = &s.gpuTexBaseVertBuf
		vertCapPtr = &s.gpuTexBaseVertBufCap
		label = "gpu_tex_base_vert_buf"
	}

	needed := uint64(totalVertBytes) //nolint:gosec // bounded
	hashPtr := &s.gpuTexVertLastHash
	lenPtr := &s.gpuTexVertLastLen
	validPtr := &s.gpuTexVertLastValid
	if isBaseLayer {
		hashPtr = &s.gpuTexBaseVertLastHash
		lenPtr = &s.gpuTexBaseVertLastLen
		validPtr = &s.gpuTexBaseVertLastValid
	}
	if *vertBufPtr == nil || *vertCapPtr < needed {
		if *vertBufPtr != nil {
			s.RetireBuffer(*vertBufPtr) // grow fix
		}
		buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
			Label: label,
			Size:  needed,
			Usage: types.BufferUsageVertex | types.BufferUsageCopyDst,
		})
		if err != nil {
			return nil, fmt.Errorf("create gpu texture vertex buffer: %w", err)
		}
		*vertBufPtr = buf
		*vertCapPtr = needed
		*validPtr = false
	}
	// glow/filter publish often reuses the same present rect; skip
	// vertex WriteBuffer when packed quads are unchanged.
	vertHash := indexBytesFingerprint(allVertData)
	if !*validPtr || *lenPtr != len(allVertData) || *hashPtr != vertHash {
		if err := s.queueWriteBuffer(*vertBufPtr, 0, allVertData); err != nil {
			return nil, fmt.Errorf("upload gpu texture vertices: %w", err)
		}
		*hashPtr = vertHash
		*lenPtr = len(allVertData)
		*validPtr = true
	}

	// collect coalesced slots first, pack uniforms into one slab WriteBuffer.
	type gpuTexSlot struct {
		opacity              float32
		texView              hal.TextureView
		uvView               hal.TextureView
		isYUV                bool
		srcLinear            bool
		firstVertex, vertCnt uint32
		cmdStart, cmdCount   uint32 // span in the GPU-texture command list (group slicing)
		blendMode            render.BlendMode
	}
	slots := make([]gpuTexSlot, 0, len(cmds))
	for i := 0; i < len(cmds); {
		if cmds[i].View.IsNil() {
			i++
			continue
		}
		j := i + 1
		for j < len(cmds) {
			if len(batchSeal) > j && batchSeal[j] {
				break
			}
			if cmds[j].View.IsNil() || !canMergeGPUTextureDraw(&cmds[i], &cmds[j]) {
				break
			}
			j++
		}
		cmd := &cmds[i]
		texView, ok := s.ResolveCommandView(&cmd.View)
		if !ok {
			// view unresolvable (rebuild mid-frame / stale key) — skip the
			// batch instead of feeding a released handle to wgpu.
			i = j
			continue
		}
		slot := gpuTexSlot{
			opacity:     cmd.Opacity,
			texView:     texView,
			srcLinear:   cmd.SourceSRGB,
			firstVertex: uint32(i * 6),       //nolint:gosec
			vertCnt:     uint32((j - i) * 6), //nolint:gosec
			cmdStart:    uint32(i),           //nolint:gosec
			cmdCount:    uint32(j - i),       //nolint:gosec
			blendMode:   cmd.BlendMode,
		}
		if cmd.IsYUV {
			uvView, ok := s.ResolveCommandView(&cmd.UVView)
			if !ok {
				i = j
				continue
			}
			slot.uvView = uvView
			slot.isYUV = true
		}
		slots = append(slots, slot)
		i = j
	}

	nSlot := len(slots)
	needSlab := uint64(nSlot) * imageUniformSlotStride
	// record this frame's peak need for the shrink hysteresis.
	s.texLastSlabNeed = needSlab
	slabRecreated := false
	if nSlot > 0 && (s.gpuTexUniformSlab == nil || s.gpuTexUniformSlabCap < needSlab) {
		if s.gpuTexUniformSlab != nil {
			s.RetireBuffer(s.gpuTexUniformSlab) // grow fix (old BG cache dropped below)
			s.gpuTexUniformSlab = nil
		}
		alloc := needSlab * 2
		if alloc < imageUniformSlotStride*8 {
			alloc = imageUniformSlotStride * 8
		}
		buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
			Label: "gpu_tex_uniform_slab",
			Size:  alloc,
			Usage: types.BufferUsageUniform | types.BufferUsageCopyDst,
		})
		if err != nil {
			return nil, fmt.Errorf("create gpu-tex uniform slab: %w", err)
		}
		s.gpuTexUniformSlab = buf
		s.gpuTexUniformSlabCap = alloc
		slabRecreated = true
		// BGs hold offsets into old slab — drop all rings.
		for i := range s.gpuTexBGCaches {
			for j := range s.gpuTexBGCaches[i].entries {
				if bg := s.gpuTexBGCaches[i].entries[j].bg; bg != nil {
					s.pendingBindGroupRelease = append(s.pendingBindGroupRelease, bg)
				}
				s.gpuTexBGCaches[i].entries[j].view = nil
				s.gpuTexBGCaches[i].entries[j].bg = nil
			}
			s.gpuTexBGCaches[i].next = 0
		}
		for i := range s.gpuTexUniformLast {
			s.gpuTexUniformLast[i].valid = false
		}
	}

	if nSlot > 0 {
		for len(s.gpuTexUniformLast) < nSlot {
			s.gpuTexUniformLast = append(s.gpuTexUniformLast, imageUniformLastKey{})
		}
		needUpload := slabRecreated || s.gpuTexUniformSlots != nSlot
		if !needUpload {
			for i := range slots {
				lastU := &s.gpuTexUniformLast[i]
				if !lastU.valid || lastU.w != w || lastU.h != h || lastU.opacity != slots[i].opacity || lastU.srcLinear != slots[i].srcLinear {
					needUpload = true
					break
				}
			}
		}
		for i := nSlot; i < len(s.gpuTexUniformLast); i++ {
			s.gpuTexUniformLast[i].valid = false
		}
		s.gpuTexUniformSlots = nSlot
		if needUpload {
			packBytes := nSlot * imageUniformSlotStride
			if cap(s.gpuTexUniformScratch) < packBytes {
				s.gpuTexUniformScratch = make([]byte, packBytes)
			} else {
				s.gpuTexUniformScratch = s.gpuTexUniformScratch[:packBytes]
			}
			for i := range slots {
				off := i * imageUniformSlotStride
				putImageUniformSrc(s.gpuTexUniformScratch[off:off+imageUniformSlotStride], w, h, slots[i].opacity, slots[i].srcLinear)
				s.gpuTexUniformLast[i].w, s.gpuTexUniformLast[i].h = w, h
				s.gpuTexUniformLast[i].opacity = slots[i].opacity
				s.gpuTexUniformLast[i].srcLinear = slots[i].srcLinear
				s.gpuTexUniformLast[i].valid = true
			}
			if err := s.queueWriteBuffer(s.gpuTexUniformSlab, 0, s.gpuTexUniformScratch[:packBytes]); err != nil {
				return nil, fmt.Errorf("upload gpu-tex uniform slab: %w", err)
			}
		}
	} else {
		s.gpuTexUniformSlots = 0
	}

	if cap(s.gpuTexDrawCallScratch) < nSlot {
		s.gpuTexDrawCallScratch = make([]imageDrawCall, 0, nSlot)
	} else {
		s.gpuTexDrawCallScratch = s.gpuTexDrawCallScratch[:0]
	}
	drawCalls := s.gpuTexDrawCallScratch
	quadsTotal := 0
	for poolIdx := range slots {
		slot := &slots[poolIdx]
		for len(s.gpuTexBGCaches) <= poolIdx {
			s.gpuTexBGCaches = append(s.gpuTexBGCaches, gpuTexBGSlotCache{})
		}
		off := uint64(poolIdx) * imageUniformSlotStride //nolint:gosec
		var bg hal.BindGroup
		var err error
		isYUV := slot.isYUV
		if isYUV {
			if err := s.ensureYUVSessionPipelines(); err != nil {
				continue
			}
			bg, err = s.gpuTexBGCaches[poolIdx].getOrCreateYUV(
				s.device, s.imagePipeline.yuvLayout, s.gpuTexUniformSlab, off,
				slot.texView, slot.uvView, s.imagePipeline.SamplerFor(false), &s.pendingBindGroupRelease,
			)
		} else {
			bg, err = s.gpuTexBGCaches[poolIdx].getOrCreate(
				s.device, s.imagePipeline.uniformLayout, s.gpuTexUniformSlab, off,
				slot.texView, s.imagePipeline.SamplerFor(false), &s.pendingBindGroupRelease,
			)
		}
		if err != nil || bg == nil {
			continue
		}
		quadsTotal += int(slot.vertCnt / 6)
		drawCalls = append(drawCalls, imageDrawCall{
			bindGroup:   bg,
			firstVertex: slot.firstVertex,
			vertexCount: slot.vertCnt,
			yuv:         isYUV,
			blendMode:   slot.blendMode,
			cmdStart:    slot.cmdStart,
			cmdCount:    slot.cmdCount,
		})
	}
	s.gpuTexDrawCallScratch = drawCalls

	if !isBaseLayer {
		s.lastBatchStats.GPUTexDraws = len(drawCalls)
		s.lastBatchStats.GPUTexQuads = quadsTotal
	}

	return &imageFrameResources{
		vertBuf:   *vertBufPtr,
		drawCalls: drawCalls,
	}, nil
}

// sliceImageResources creates an imageFrameResources covering the draw calls
// whose vertices lie entirely within the command sub-range [cmdStart, cmdStart+cmdCount).
func (s *GPURenderSession) sliceImageResources(
	combined *imageFrameResources,
	cmdStart, cmdCount int,
) *imageFrameResources {
	if cmdCount == 0 || combined == nil || len(combined.drawCalls) == 0 {
		return nil
	}
	end := uint32(cmdStart + cmdCount) //nolint:gosec // bounded
	start := len(s.imageSliceDrawScratch)
	for _, dc := range combined.drawCalls {
		if dc.cmdStart >= uint32(cmdStart) && dc.cmdStart+dc.cmdCount <= end { //nolint:gosec
			s.imageSliceDrawScratch = append(s.imageSliceDrawScratch, dc)
		}
	}
	dcs := s.imageSliceDrawScratch[start:]
	if len(dcs) == 0 {
		return nil
	}
	return &imageFrameResources{
		vertBuf: combined.vertBuf,
		// 3b：材质命令的 36B 顶点缓冲随切片携带——丢它会让我们在
		// RecordDraws 退回 32B 仿射缓冲，firstVertex（材质索引）读错区间，
		// 整格消失（本批 Identity 像素钉首跑抓到）。
		materialVertBuf: combined.materialVertBuf,
		drawCalls:       dcs,
	}
}

// resetImageSliceScratch clears the per-frame image draw-call slice pool.
// Called at the start of multi-group encode so group slices remain stable for
// the rest of the frame without per-group make().
func (s *GPURenderSession) resetImageSliceScratch() {
	s.imageSliceDrawScratch = s.imageSliceDrawScratch[:0]
}

// buildGlyphMaskResources updates persistent vertex, index, and per-batch
// uniform buffers for glyph mask text rendering. Each batch gets its own
// uniform buffer and bind group. Vertex and index buffers are shared across
// all batches. Buffers are grow-only.
func (s *GPURenderSession) buildGlyphMaskResources(batches []GlyphMaskBatch) (*glyphMaskFrameResources, error) {
	if len(batches) == 0 {
		return nil, nil //nolint:nilnil // empty batch list is a valid no-op
	}

	// Aggregate all quads into shared vertex/index buffers.
	totalQuads := 0
	for i := range batches {
		totalQuads += len(batches[i].Quads)
	}
	if totalQuads == 0 {
		return nil, nil //nolint:nilnil // no quads to render
	}

	if cap(s.glyphMaskQuadScratch) < totalQuads {
		s.glyphMaskQuadScratch = make([]GlyphMaskQuad, 0, totalQuads)
	} else {
		s.glyphMaskQuadScratch = s.glyphMaskQuadScratch[:0]
	}
	for i := range batches {
		s.glyphMaskQuadScratch = append(s.glyphMaskQuadScratch, batches[i].Quads...)
	}
	allQuads := s.glyphMaskQuadScratch

	// Build and upload shared vertex data (4 vertices per quad, 32 bytes per vertex).
	vertexData := buildGlyphMaskVertexDataInto(s.glyphMaskVertStaging, allQuads)
	s.glyphMaskVertStaging = vertexData
	vertSize := uint64(len(vertexData))

	if s.glyphMaskVertBuf == nil || s.glyphMaskVertBufCap < vertSize {
		// Note: no bind group invalidation needed here — glyph mask bind groups
		// reference (uniform, atlas texture, sampler), not vertex/index buffers.
		if s.glyphMaskVertBuf != nil {
			s.RetireBuffer(s.glyphMaskVertBuf) // grow fix
		}
		allocSize := vertSize * 2
		buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
			Label: "session_glyph_mask_verts",
			Size:  allocSize,
			Usage: types.BufferUsageVertex | types.BufferUsageCopyDst,
		})
		if err != nil {
			s.glyphMaskVertBuf = nil
			s.glyphMaskVertBufCap = 0
			return nil, fmt.Errorf("create glyph mask vertex buffer: %w", err)
		}
		s.glyphMaskVertBuf = buf
		s.glyphMaskVertBufCap = allocSize
	}
	if err := s.queueWriteBuffer(s.glyphMaskVertBuf, 0, vertexData); err != nil {
		return nil, fmt.Errorf("write glyph mask vertex buffer: %w", err)
	}

	// Index pattern is pure function of quad count — grow-only upload.
	idxSize := uint64(totalQuads * 6 * 2) //nolint:gosec // bounded
	if s.glyphMaskIdxBuf == nil || s.glyphMaskIdxBufCap < idxSize {
		if s.glyphMaskIdxBuf != nil {
			s.RetireBuffer(s.glyphMaskIdxBuf) // grow fix
		}
		allocSize := idxSize * 2
		if allocSize < 256 {
			allocSize = 256
		}
		buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
			Label: "session_glyph_mask_indices",
			Size:  allocSize,
			Usage: types.BufferUsageIndex | types.BufferUsageCopyDst,
		})
		if err != nil {
			s.glyphMaskIdxBuf = nil
			s.glyphMaskIdxBufCap = 0
			s.glyphMaskIdxUploadedQuads = 0
			return nil, fmt.Errorf("create glyph mask index buffer: %w", err)
		}
		s.glyphMaskIdxBuf = buf
		s.glyphMaskIdxBufCap = allocSize
		s.glyphMaskIdxUploadedQuads = 0
	}
	if totalQuads > s.glyphMaskIdxUploadedQuads {
		indexData := buildGlyphMaskIndexDataInto(s.glyphMaskIdxStaging, totalQuads)
		s.glyphMaskIdxStaging = indexData
		if err := s.queueWriteBuffer(s.glyphMaskIdxBuf, 0, indexData); err != nil {
			return nil, fmt.Errorf("write glyph mask index buffer: %w", err)
		}
		s.glyphMaskIdxUploadedQuads = totalQuads
	}

	// Determine if this frame uses LCD mode (all batches share the same mode
	// because the GlyphMaskEngine uses a single LCD layout per frame).
	frameIsLCD := hasLCDBatches(batches)

	// Use the max uniform size (96 bytes) for the pool so we never need to
	// recreate buffers when switching between grayscale and LCD modes.
	s.ensureGlyphMaskBatchPools(len(batches))

	// Build per-batch draw calls.
	drawCalls, err := s.buildGlyphMaskDrawCalls(batches, s.frameW, s.frameH)
	if err != nil {
		return nil, err
	}

	return &glyphMaskFrameResources{
		vertBuf:   s.glyphMaskVertBuf,
		idxBuf:    s.glyphMaskIdxBuf,
		drawCalls: drawCalls,
		isLCD:     frameIsLCD,
	}, nil
}

// hasLCDBatches returns true if any batch uses LCD subpixel rendering.
func hasLCDBatches(batches []GlyphMaskBatch) bool {
	for i := range batches {
		if batches[i].IsLCD {
			return true
		}
	}
	return false
}

// buildGlyphMaskDrawCalls creates per-batch draw calls with uniform data upload.
func (s *GPURenderSession) buildGlyphMaskDrawCalls(batches []GlyphMaskBatch, viewportW, viewportH int) ([]glyphMaskDrawCall, error) {
	drawCalls := make([]glyphMaskDrawCall, 0, len(batches))
	quadOffset := 0

	// Ortho projection from actual render target dimensions.
	// Applied at flush time, not draw time, so offscreen textures get correct projection.
	vw := float64(viewportW)
	vh := float64(viewportH)
	ortho := render.Matrix{
		A: 2.0 / vw, B: 0, C: -1.0,
		D: 0, E: -2.0 / vh, F: 1.0,
	}

	// Every batch needs its own bytes until the queue drains: GLES stages
	// WriteBuffer payloads by reference and reads them at Submit, so one
	// shared scratch would hand every batch the last batch's transform and
	// colour. One slab per call keeps the uploads distinct without a
	// per-batch allocation.
	uniformSlab := make([]byte, len(batches)*glyphMaskLCDUniformSize)

	for i, batch := range batches {
		nQuads := len(batch.Quads)
		if nQuads == 0 {
			continue
		}

		// Compose ortho with device-space CTM at flush time.
		finalTransform := ortho.Multiply(batch.Transform)

		if slogger().Enabled(context.Background(), slog.LevelDebug) {
			bi := i
			b := batch // capture
			glyphMaskDebugLog(viewportW, viewportH, bi, b)
		}

		// Write uniform data for this batch.
		slot := uniformSlab[i*glyphMaskLCDUniformSize : (i+1)*glyphMaskLCDUniformSize] //nolint:mnd // per-batch slot
		var uniformData []byte
		if batch.IsLCD {
			uniformData = makeGlyphMaskLCDUniformInto(slot, finalTransform, batch.Color, batch.AtlasWidth, batch.AtlasHeight)
		} else {
			uniformData = makeGlyphMaskUniformInto(slot, finalTransform, batch.Color)
		}
		if err := s.queueWriteBuffer(s.glyphMaskUniformBufs[i], 0, uniformData); err != nil {
			return nil, fmt.Errorf("write glyph mask uniform[%d]: %w", i, err)
		}

		// Ensure bind group exists for this batch.
		if s.glyphMaskBindGroups[i] == nil {
			slogger().Warn("glyph mask bind group nil, skipping batch",
				"index", i, "nQuads", nQuads, "totalBatches", len(batches),
				"poolLen", len(s.glyphMaskBindGroups))
			quadOffset += nQuads
			continue
		}

		indexOffset := uint32(quadOffset * 6) //nolint:gosec // bounded by quad capacity
		indexCount := uint32(nQuads * 6)      //nolint:gosec // bounded by quad capacity

		drawCalls = append(drawCalls, glyphMaskDrawCall{
			indexOffset: indexOffset,
			indexCount:  indexCount,
			bindGroup:   s.glyphMaskBindGroups[i],
			isLCD:       batch.IsLCD,
			isColor:     batch.IsColor,
		})

		quadOffset += nQuads
	}
	return drawCalls, nil
}

// sliceConvexResources creates a convexFrameResources referencing a sub-range
// of the combined vertex buffer. Convex commands have variable vertex counts,
// so firstVertex is computed by summing vertices of all commands before cmdStart.
func (s *GPURenderSession) sliceConvexResources(
	combined *convexFrameResources,
	allCommands []ConvexDrawCommand,
	cmdStart, cmdCount int,
) *convexFrameResources {
	firstVertex := convexVertexCount(allCommands[:cmdStart])
	vertCount := convexVertexCount(allCommands[cmdStart : cmdStart+cmdCount])
	if vertCount == 0 {
		return nil
	}
	firstIndex := uint32(0)
	for i := 0; i < cmdStart; i++ {
		firstIndex += uint32(convexCmdIndexCount(&allCommands[i])) //nolint:gosec
	}
	sliceIdx := 0
	for i := cmdStart; i < cmdStart+cmdCount; i++ {
		sliceIdx += convexCmdIndexCount(&allCommands[i])
	}
	return &convexFrameResources{
		vertBuf:     combined.vertBuf,
		indexBuf:    combined.indexBuf,
		uniformBuf:  combined.uniformBuf,
		bindGroup:   combined.bindGroup,
		firstVertex: firstVertex,
		vertCount:   vertCount,
		indexCount:  uint32(sliceIdx), //nolint:gosec
		ranges:      buildConvexBlendRangesIndexed(allCommands[cmdStart:cmdStart+cmdCount], firstVertex, firstIndex),
		meshCompact: combined.meshCompact,
	}
}

// sliceTextResources creates a textFrameResources referencing a sub-range of
// the combined drawCalls. Empty batches produce no drawCall, so the slice
// boundaries are computed by counting non-empty batches.
func (s *GPURenderSession) sliceTextResources(
	combined *textFrameResources,
	allBatches []TextBatch,
	batchStart, batchCount int,
) *textFrameResources {
	dcStart := 0
	for _, b := range allBatches[:batchStart] {
		if len(b.Quads) > 0 {
			dcStart++
		}
	}
	dcCount := 0
	for _, b := range allBatches[batchStart : batchStart+batchCount] {
		if len(b.Quads) > 0 {
			dcCount++
		}
	}
	if dcCount == 0 {
		return nil
	}
	return &textFrameResources{
		vertBuf:   combined.vertBuf,
		idxBuf:    combined.idxBuf,
		drawCalls: combined.drawCalls[dcStart : dcStart+dcCount],
	}
}

// sliceGlyphMaskResources creates a glyphMaskFrameResources referencing a
// sub-range of the combined drawCalls. Same counting logic as text slicing.
func (s *GPURenderSession) sliceGlyphMaskResources(
	combined *glyphMaskFrameResources,
	allBatches []GlyphMaskBatch,
	batchStart, batchCount int,
) *glyphMaskFrameResources {
	dcStart := 0
	for _, b := range allBatches[:batchStart] {
		if len(b.Quads) > 0 {
			dcStart++
		}
	}
	dcCount := 0
	for _, b := range allBatches[batchStart : batchStart+batchCount] {
		if len(b.Quads) > 0 {
			dcCount++
		}
	}
	if dcCount == 0 {
		return nil
	}
	return &glyphMaskFrameResources{
		vertBuf:   combined.vertBuf,
		idxBuf:    combined.idxBuf,
		drawCalls: combined.drawCalls[dcStart : dcStart+dcCount],
		isLCD:     combined.isLCD,
	}
}
