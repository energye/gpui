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
	"math"
	"unsafe"

	gpucontext "github.com/energye/gpui/gpu/context"
	"github.com/energye/gpui/gpu/hal"
	"github.com/energye/gpui/render"
	"github.com/energye/gpui/render/internal/gpu/res"
	intImage "github.com/energye/gpui/render/internal/image"
	"github.com/energye/gpui/render/text"
)

func (rc *GPURenderContext) QueueShape(target render.GPURenderTarget, shape render.DetectedShape, paint *render.Paint, stroked bool) error {
	if err := rc.prepareTarget(target); err != nil {
		return err
	}
	rc.ensureDrawOrder(drawTierSDF)

	rs, ok := DetectedShapeToRenderShape(shape, paint, stroked)
	if !ok {
		return render.ErrFallbackToCPU
	}

	// subsequent stroke invisible). Enterprise pattern: Skia nothingToDraw()
	// , Cairo nothing_to_do() (cairo-surface.c:2148).
	if rs.ColorA == 0 {
		return nil
	}

	rc.pendingShapes = append(rc.pendingShapes, rs)
	return nil
}

// QueueConvex accumulates a convex polygon for batch dispatch.
func (rc *GPURenderContext) QueueConvex(target render.GPURenderTarget, cmd ConvexDrawCommand) {
	if err := rc.prepareTarget(target); err != nil {
		slogger().Warn("auto-flush failed", "err", err)
	}
	rc.ensureDrawOrder(drawTierConvex)
	rc.pendingConvexCommands = append(rc.pendingConvexCommands, cmd)
}

// QueueColoredMesh queues a triangle mesh with optional per-vertex colors
// via the convex fast-path.
// positions are pixel-space points; colors are straight RGBA (premultiplied here).
// triangleList=true groups positions as independent triangles; false = fan.
// blendMode rides ConvexDrawCommand.BlendMode so the flush picks the matching
// fixed-function pipeline; advanced modes are isolated upstream.
//
// Hot path (DrawMesh / 3D): ONE TriangleList command for the whole mesh
// (not N tri-commands), backed by reusable scratch. SkipAA solid verts.
//
// pack GPU vertex bytes once here (PackedVerts). Flush only WriteBuffers
// the pre-packed blob — no second Points/VertexColors → stride walk.
func (rc *GPURenderContext) QueueColoredMesh(target render.GPURenderTarget, positions []render.Point, colors []render.RGBA, triangleList bool, blendMode render.BlendMode) {
	if len(positions) < 3 {
		return
	}
	nOut := 0
	if triangleList {
		nOut = (len(positions) / 3) * 3
	} else {
		// Expand fan to triangle list once: (0,i,i+1)
		nTri := len(positions) - 2
		if nTri <= 0 {
			return
		}
		nOut = nTri * 3
	}
	if nOut < 3 {
		return
	}
	if err := rc.prepareTarget(target); err != nil {
		slogger().Warn("auto-flush failed", "err", err)
	}
	rc.ensureDrawOrder(drawTierConvex)

	useVC := len(colors) == len(positions)
	need := nOut
	nBytes := need * convexMeshVertexStride

	// Grow-only packed vertex scratch.
	pkBase := len(rc.convexMeshPacked)
	if cap(rc.convexMeshPacked) < pkBase+nBytes {
		capN := (pkBase + nBytes) * 2
		if capN < 512*convexMeshVertexStride {
			capN = 512 * convexMeshVertexStride
		}
		np := make([]byte, pkBase, capN)
		copy(np, rc.convexMeshPacked)
		rc.convexMeshPacked = np
	}
	rc.convexMeshPacked = rc.convexMeshPacked[:pkBase+nBytes]
	pk := rc.convexMeshPacked

	toPremul := func(c render.RGBA) [4]float32 {
		return [4]float32{
			float32(c.R * c.A),
			float32(c.G * c.A),
			float32(c.B * c.A),
			float32(c.A),
		}
	}
	solidColor := [4]float32{0, 0, 0, 1}
	if !useVC && len(colors) > 0 {
		solidColor = toPremul(colors[0])
	} else if !useVC {
		solidColor = [4]float32{0, 0, 0, 1}
	}

	writeAt := func(vi int, p render.Point, col [4]float32) {
		off := pkBase + vi*convexMeshVertexStride
		writeConvexMeshVertex(pk[off:], float32(p.X), float32(p.Y), col)
	}

	if triangleList {
		if useVC {
			for i := 0; i < need; i++ {
				writeAt(i, positions[i], toPremul(colors[i]))
			}
			// Solid fallback = mean of first triangle.
			c0 := toPremul(colors[0])
			c1 := toPremul(colors[1])
			c2 := toPremul(colors[2])
			solidColor = [4]float32{
				(c0[0] + c1[0] + c2[0]) / 3,
				(c0[1] + c1[1] + c2[1]) / 3,
				(c0[2] + c1[2] + c2[2]) / 3,
				(c0[3] + c1[3] + c2[3]) / 3,
			}
		} else {
			for i := 0; i < need; i++ {
				writeAt(i, positions[i], solidColor)
			}
		}
	} else {
		// Fan → triangle list, pack directly.
		o := 0
		for i := 1; i+1 < len(positions); i++ {
			var c0, c1, c2 [4]float32
			if useVC {
				c0, c1, c2 = toPremul(colors[0]), toPremul(colors[i]), toPremul(colors[i+1])
			} else {
				c0, c1, c2 = solidColor, solidColor, solidColor
			}
			writeAt(o+0, positions[0], c0)
			writeAt(o+1, positions[i], c1)
			writeAt(o+2, positions[i+1], c2)
			o += 3
		}
		if useVC {
			c0 := toPremul(colors[0])
			c1 := toPremul(colors[1])
			c2 := toPremul(colors[2])
			solidColor = [4]float32{
				(c0[0] + c1[0] + c2[0]) / 3,
				(c0[1] + c1[1] + c2[1]) / 3,
				(c0[2] + c1[2] + c2[2]) / 3,
				(c0[3] + c1[3] + c2[3]) / 3,
			}
		}
	}

	cmd := ConvexDrawCommand{
		Color:        solidColor,
		BlendMode:    blendMode,
		SkipAA:       true,
		TriangleList: true,
		PackedVerts:  pk[pkBase : pkBase+nBytes : pkBase+nBytes],
	}
	rc.pendingConvexCommands = append(rc.pendingConvexCommands, cmd)
	rc.pendingTarget = target
	rc.hasPendingTarget = true
	rc.sceneStats.ShapeCount++
}

// QueueColoredMeshIndexed queues a mesh with unique vertices + uint16 indices
// . Avoids CPU expand of indexed DrawMesh (disc fans etc.) so WriteBuffer
// uploads only unique verts. Indices are copied into convexMeshIdx scratch.
// blendMode rides ConvexDrawCommand.BlendMode; advanced modes
// are isolated upstream.
//
// hot path drops O(n) pre-validation (DrawMesh supplies in-range indices),
// uses a tight pack loop (coverage=1 fixed), and keeps grow-only scratch.
func (rc *GPURenderContext) QueueColoredMeshIndexed(target render.GPURenderTarget, positions []render.Point, colors []render.RGBA, indices []uint16, blendMode render.BlendMode) {
	if len(positions) < 3 || len(indices) < 3 {
		return
	}
	nIdx := len(indices) / 3 * 3
	if nIdx < 3 {
		return
	}
	if err := rc.prepareTarget(target); err != nil {
		slogger().Warn("auto-flush failed", "err", err)
	}
	rc.ensureDrawOrder(drawTierConvex)

	nVerts := len(positions)
	nBytes := nVerts * convexMeshVertexStride
	pkBase := len(rc.convexMeshPacked)
	if cap(rc.convexMeshPacked) < pkBase+nBytes {
		capN := (pkBase + nBytes) * 2
		if capN < 512*convexMeshVertexStride {
			capN = 512 * convexMeshVertexStride
		}
		np := make([]byte, pkBase, capN)
		copy(np, rc.convexMeshPacked)
		rc.convexMeshPacked = np
	}
	rc.convexMeshPacked = rc.convexMeshPacked[:pkBase+nBytes]
	pk := rc.convexMeshPacked[pkBase : pkBase+nBytes]

	useVC := len(colors) == len(positions)
	solidColor := packMeshVertsCoverage1(pk, positions, colors, useVC)

	// Copy indices into grow-only scratch (owned until Flush / stash relocate).
	idxBase := len(rc.convexMeshIdx)
	if cap(rc.convexMeshIdx) < idxBase+nIdx {
		capN := (idxBase + nIdx) * 2
		if capN < 512 {
			capN = 512
		}
		ni := make([]uint16, idxBase, capN)
		copy(ni, rc.convexMeshIdx)
		rc.convexMeshIdx = ni
	}
	rc.convexMeshIdx = rc.convexMeshIdx[:idxBase+nIdx]
	copy(rc.convexMeshIdx[idxBase:], indices[:nIdx])

	cmd := ConvexDrawCommand{
		Color:        solidColor,
		BlendMode:    blendMode,
		SkipAA:       true,
		TriangleList: true,
		PackedVerts:  rc.convexMeshPacked[pkBase : pkBase+nBytes : pkBase+nBytes],
		Indices:      rc.convexMeshIdx[idxBase : idxBase+nIdx : idxBase+nIdx],
	}
	rc.pendingConvexCommands = append(rc.pendingConvexCommands, cmd)
	rc.pendingTarget = target
	rc.hasPendingTarget = true
	rc.sceneStats.ShapeCount++
}

// packMeshVertsCoverage1 writes SkipAA mesh verts into dst.
// dst must be len(positions)*convexMeshVertexStride. Coverage is implicit 1.0
// in vs_mesh. Returns a solid fallback color (mean of first triangle when useVC).
func packMeshVertsCoverage1(dst []byte, positions []render.Point, colors []render.RGBA, useVC bool) [4]float32 {
	n := len(positions)
	solid := [4]float32{0, 0, 0, 1}
	if !useVC {
		if len(colors) > 0 {
			c := colors[0]
			a := float32(c.A)
			solid = [4]float32{float32(c.R) * a, float32(c.G) * a, float32(c.B) * a, a}
		}
		colBits := packColorUnorm8x4RGBA(solid[0], solid[1], solid[2], solid[3])
		for i := 0; i < n; i++ {
			off := i * convexMeshVertexStride
			*(*uint32)(unsafe.Pointer(&dst[off+0])) = math.Float32bits(float32(positions[i].X)) //nolint:gosec
			*(*uint32)(unsafe.Pointer(&dst[off+4])) = math.Float32bits(float32(positions[i].Y)) //nolint:gosec
			*(*uint32)(unsafe.Pointer(&dst[off+8])) = colBits                                   //nolint:gosec
		}
		return solid
	}
	var s0, s1, s2, s3 float32
	for i := 0; i < n; i++ {
		c := colors[i]
		a := float32(c.A)
		r := float32(c.R) * a
		g := float32(c.G) * a
		b := float32(c.B) * a
		if i < 3 {
			s0 += r
			s1 += g
			s2 += b
			s3 += a
		}
		off := i * convexMeshVertexStride
		*(*uint32)(unsafe.Pointer(&dst[off+0])) = math.Float32bits(float32(positions[i].X)) //nolint:gosec
		*(*uint32)(unsafe.Pointer(&dst[off+4])) = math.Float32bits(float32(positions[i].Y)) //nolint:gosec
		*(*uint32)(unsafe.Pointer(&dst[off+8])) = packColorUnorm8x4RGBA(r, g, b, a)         //nolint:gosec
	}
	if n >= 3 {
		return [4]float32{s0 / 3, s1 / 3, s2 / 3, s3 / 3}
	}
	return solid
}

// QueueStencil accumulates a stencil path for batch dispatch.
func (rc *GPURenderContext) QueueStencil(target render.GPURenderTarget, cmd StencilPathCommand) {
	if err := rc.prepareTarget(target); err != nil {
		slogger().Warn("auto-flush failed", "err", err)
	}
	rc.ensureDrawOrder(drawTierStencil)
	rc.pendingStencilPaths = append(rc.pendingStencilPaths, cmd)
}

// QueueText accumulates an MSDF text batch for dispatch.
// Adjacent batches with identical visual properties (transform, color, atlas,
// MSDF parameters) are coalesced into a single batch to minimize GPU draw calls (ADR-031).
func (rc *GPURenderContext) QueueText(target render.GPURenderTarget, batch TextBatch) {
	if err := rc.prepareTarget(target); err != nil {
		slogger().Warn("auto-flush failed", "err", err)
	}
	rc.ensureDrawOrder(drawTierText)
	// Coalesce with last pending batch if same visual properties (ADR-031).
	// Skip merging if a scissor boundary was crossed since the last batch was
	// queued (textBatchSealed=true); this keeps text batches within the
	// correct scissor group so text is not clipped by a sibling element's rect.
	if n := len(rc.pendingTextBatches); n > 0 && !rc.textBatchSealed {
		last := &rc.pendingTextBatches[n-1]
		if last.CanMerge(batch) {
			last.Quads = append(last.Quads, batch.Quads...)
			rc.pendingTarget = target
			rc.hasPendingTarget = true
			return
		}
	}
	rc.textBatchSealed = false // new batch started; allow future merges within same scissor region
	rc.pendingTextBatches = append(rc.pendingTextBatches, batch)
	rc.pendingTarget = target
	rc.hasPendingTarget = true
}

// QueueImageDraw accumulates an image draw command for Tier 3 dispatch.
// Destination is a CTM-transformed quad given as TL, TR, BR, BL corners in
// device pixels. Parameters are kept primitive to avoid import cycles.
// tintRGBA is the straight tint (R,G,B,A); zero struct = identity white
// (premultiplied on the CPU side into TintR/G/B/A so blending stays premul).
// srcGenOf reports the content generation the queued pixels came from.
func srcGenOf(src intImage.GenWatched, fallback uint64) uint64 {
	if src == nil {
		return fallback
	}
	return src.GenerationID()
}

func (rc *GPURenderContext) QueueImageDraw(target render.GPURenderTarget, pixelData []byte, genID uint64, src intImage.GenWatched, mip render.MipmapMode, imgWidth, imgHeight, imgStride int,
	tlX, tlY, trX, trY, brX, brY, blX, blY, opacity float32, viewportW, viewportH uint32,
	u0, v0, u1, v1 float32,
	nearest bool,
	bicubic ...bool,
) {
	rc.QueueImageDrawBlend(target, pixelData, genID, src, mip, imgWidth, imgHeight, imgStride,
		tlX, tlY, trX, trY, brX, brY, blX, blY, opacity, viewportW, viewportH,
		u0, v0, u1, v1, 0, 0, 0, 0, render.BlendNormal, nearest, bicubic...)
}

// QueueImageDrawTint is QueueImageDraw plus per-quad tint.
func (rc *GPURenderContext) QueueImageDrawTint(target render.GPURenderTarget, pixelData []byte, genID uint64, src intImage.GenWatched, mip render.MipmapMode, imgWidth, imgHeight, imgStride int,
	tlX, tlY, trX, trY, brX, brY, blX, blY, opacity float32, viewportW, viewportH uint32,
	u0, v0, u1, v1 float32,
	tintR, tintG, tintB, tintA float32,
	nearest bool,
	bicubic ...bool,
) {
	rc.QueueImageDrawBlend(target, pixelData, genID, src, mip, imgWidth, imgHeight, imgStride,
		tlX, tlY, trX, trY, brX, brY, blX, blY, opacity, viewportW, viewportH,
		u0, v0, u1, v1, tintR, tintG, tintB, tintA, render.BlendNormal, nearest, bicubic...)
}

// QueueImageDrawBlend is QueueImageDrawTint plus a fixed-function Porter-Duff
// blend mode: the quad composites with the mode's blend factors instead
// of premultiplied SourceOver. Used by destination-dependent draws such as the
// ApplyMask DestinationIn mask quad. Advanced (destination-sampling) modes are
// not fixed-function and must stay on the CPU path; callers gate with
// render.IsAdvancedBlendMode. Blend + yuv/bicubic has no pipeline variant and
// renders as a plain linear quad.
func (rc *GPURenderContext) QueueImageDrawBlend(target render.GPURenderTarget, pixelData []byte, genID uint64, src intImage.GenWatched, mip render.MipmapMode, imgWidth, imgHeight, imgStride int,
	tlX, tlY, trX, trY, brX, brY, blX, blY, opacity float32, viewportW, viewportH uint32,
	u0, v0, u1, v1 float32,
	tintR, tintG, tintB, tintA float32,
	blendMode render.BlendMode,
	nearest bool,
	bicubic ...bool,
) {
	cmd := rc.newImageDrawCmd(target, pixelData, genID, src, mip, imgWidth, imgHeight, imgStride,
		tlX, tlY, trX, trY, brX, brY, blX, blY, opacity, viewportW, viewportH,
		u0, v0, u1, v1, tintR, tintG, tintB, tintA, blendMode, nearest,
		len(bicubic) > 0 && bicubic[0])
	rc.queueImageCmd(target, cmd)
}

// newImageDrawCmd is the shared ImageDrawCommand constructor behind the
// QueueImageDraw* family (bounds, corner/uv/tint/viewport packing). Queue
// variants mutate the returned command (material leg) before queueImageCmd.
func (rc *GPURenderContext) newImageDrawCmd(target render.GPURenderTarget, pixelData []byte, genID uint64, src intImage.GenWatched, mip render.MipmapMode, imgWidth, imgHeight, imgStride int,
	tlX, tlY, trX, trY, brX, brY, blX, blY, opacity float32, viewportW, viewportH uint32,
	u0, v0, u1, v1 float32, tintR, tintG, tintB, tintA float32, blendMode render.BlendMode, nearest, bicubic bool) ImageDrawCommand {
	rc.ensureDrawOrder(drawTierImage)
	minX := min4f(tlX, trX, brX, blX)
	minY := min4f(tlY, trY, brY, blY)
	maxX := max4f(tlX, trX, brX, blX)
	maxY := max4f(tlY, trY, brY, blY)
	return ImageDrawCommand{
		PixelData:      pixelData,
		GenerationID:   genID,
		Src:            src,
		Mip:            mip,
		SrcGen:         srcGenOf(src, genID),
		ImgWidth:       imgWidth,
		ImgHeight:      imgHeight,
		ImgStride:      imgStride,
		DstX:           minX,
		DstY:           minY,
		DstW:           maxX - minX,
		DstH:           maxY - minY,
		TLX:            tlX,
		TLY:            tlY,
		TRX:            trX,
		TRY:            trY,
		BRX:            brX,
		BRY:            brY,
		BLX:            blX,
		BLY:            blY,
		Opacity:        opacity,
		ViewportWidth:  viewportW,
		ViewportHeight: viewportH,
		TintR:          tintR,
		TintG:          tintG,
		TintB:          tintB,
		TintA:          tintA,
		U0:             u0,
		V0:             v0,
		U1:             u1,
		V1:             v1,
		Nearest:        nearest,
		Bicubic:        bicubic,
		BlendMode:      blendMode,
	}
}

// QueueImageDrawMaterial is QueueImageDrawTint plus the quad-material leg
// the command rides the composed-module pipeline (per effect
// × leg) with the sprite texture in the user's declared binding slots and the
// engine transform/opacity block per draw. Tint always rides the 36-byte
// vertex channel (zero struct = white); material must be non-nil and
// Normal-blended (the queue guards reject other combinations by name).
// QueueImageDrawMaterial queues a quad-material draw on the
// composed-module pipeline. 材质×透视专项（2026-11-07）：perspLeg+weights 把
// 自持透视/画布投影层的逐角齐次权重透传到 36B 材质缓冲（组合模块引擎顶点段
// hom_w→真 clip-space w，透视正确插值）；affine 材质 perspLeg=false、权重全 1
// 逐位不变。材质+bicubic 仍由公开入口具名拒（纹素契约腿另批）。
func (rc *GPURenderContext) QueueImageDrawMaterial(target render.GPURenderTarget, pixelData []byte, genID uint64, src intImage.GenWatched, mip render.MipmapMode, imgWidth, imgHeight, imgStride int,
	tlX, tlY, trX, trY, brX, brY, blX, blY, opacity float32, viewportW, viewportH uint32,
	u0, v0, u1, v1 float32, tintR, tintG, tintB, tintA float32,
	perspLeg bool, weights [4]float32, material *render.ShaderEffect, nearest, bicubic bool) {
	cmd := rc.newImageDrawCmd(target, pixelData, genID, src, mip, imgWidth, imgHeight, imgStride,
		tlX, tlY, trX, trY, brX, brY, blX, blY, opacity, viewportW, viewportH,
		u0, v0, u1, v1, tintR, tintG, tintB, tintA, render.BlendNormal, nearest, bicubic)
	if perspLeg {
		cmd.Perspective = true
		cmd.Weights = weights
	}
	// 仿射材质的权重归一在发射单点做（render_session 材质发射段）：命令的
	// Weights 是零值结构体字段，直构命令与队列口两条来路都在发射处归 1。
	cmd.Material = material
	rc.queueImageCmd(target, cmd)
}

// QueueImageDrawQuadW is QueueImageDraw plus per-corner homogeneous weights
// (perspective quads): Perspective selects the 36-byte projective
// vertex path so clip-space w rides the vertex and hardware interpolates UV
// perspective-correctly. Weights are validated (finite, > 0) by the render
// layer before queueing; this entry never carries tint, blend, or bicubic.
func (rc *GPURenderContext) QueueImageDrawQuadW(target render.GPURenderTarget, pixelData []byte, genID uint64, src intImage.GenWatched, mip render.MipmapMode, imgWidth, imgHeight, imgStride int,
	tlX, tlY, trX, trY, brX, brY, blX, blY, tlW, trW, brW, blW, opacity float32, viewportW, viewportH uint32,
	u0, v0, u1, v1 float32,
	tintR, tintG, tintB, tintA float32,
	nearest bool,
) {
	rc.ensureDrawOrder(drawTierImage)
	minX := min4f(tlX, trX, brX, blX)
	minY := min4f(tlY, trY, brY, blY)
	maxX := max4f(tlX, trX, brX, blX)
	maxY := max4f(tlY, trY, brY, blY)
	cmd := ImageDrawCommand{
		PixelData:      pixelData,
		GenerationID:   genID,
		Src:            src,
		Mip:            mip,
		SrcGen:         srcGenOf(src, genID),
		ImgWidth:       imgWidth,
		ImgHeight:      imgHeight,
		ImgStride:      imgStride,
		DstX:           minX,
		DstY:           minY,
		DstW:           maxX - minX,
		DstH:           maxY - minY,
		TLX:            tlX,
		TLY:            tlY,
		TRX:            trX,
		TRY:            trY,
		BRX:            brX,
		BRY:            brY,
		BLX:            blX,
		BLY:            blY,
		Opacity:        opacity,
		ViewportWidth:  viewportW,
		ViewportHeight: viewportH,
		U0:             u0,
		V0:             v0,
		U1:             u1,
		V1:             v1,
		Nearest:        nearest,
		Perspective:    true,
		Weights:        [4]float32{tlW, trW, brW, blW},
		TintR:          tintR,
		TintG:          tintG,
		TintB:          tintB,
		TintA:          tintA,
	}
	rc.queueImageCmd(target, cmd)
}

func min4f(a, b, c, d float32) float32 {
	m := a
	if b < m {
		m = b
	}
	if c < m {
		m = c
	}
	if d < m {
		m = d
	}
	return m
}

func max4f(a, b, c, d float32) float32 {
	m := a
	if b > m {
		m = b
	}
	if c > m {
		m = c
	}
	if d > m {
		m = d
	}
	return m
}

// queueImageCmd accumulates an image draw command for Tier 3 dispatch.
func (rc *GPURenderContext) queueImageCmd(target render.GPURenderTarget, cmd ImageDrawCommand) {
	if err := rc.prepareTarget(target); err != nil {
		slogger().Warn("auto-flush failed", "err", err)
	}
	rc.pendingImageCommands = append(rc.pendingImageCommands, cmd)
}

// QueueBaseLayer sets the compositor base layer — a textured quad drawn BEFORE
// all tiers in the render pass. Last call wins. Used for CPU pixmap compositing
// in zero-readback rendering (ADR-015, Flutter OffsetLayer pattern).
// viewToResView registers a concrete texture view with the session's resource
// registry and returns a strong res.View. The registered Ref is released
// by the consumer (buildGPUTextureResources) once the command is drawn, so
// the view stays alive from queue time to flush — never a bare pointer.
//
// When the session does not exist yet (first frame, or right after a device
// rebuild where the session is re-created inside Flush), registration is
// deferred: the raw view pointer is carried in the View and registered by
// the consumer at resolution time (BUG fix: never drop the draw).
func (rc *GPURenderContext) viewToResView(view gpucontext.TextureView) res.View {
	if rc == nil || view.IsNil() {
		return res.View{}
	}
	if rc.session == nil || rc.session.Reg() == nil {
		return res.ViewFromRaw(view.Pointer())
	}
	if v := extractTextureView(view); v != nil {
		// Borrowed: the view is owned by its cache (PictureTextureCache slot),
		// so the registry tracks it but never destroys it on retire.
		ref := rc.session.Res().RegisterBorrowed(&texViewNative{v})
		rc.session.notePendingViewRetire(ref)
		return res.ViewFromRef(ref)
	}
	return res.View{}
}

// MarkViewSeeded tells the session the view already holds color content
// uploaded out-of-band (backdrop snapshot seed). The first pass on that view
// must load instead of clear so the seeded content survives. The mark is kept
// on the context until the session exists (the 1x layer context is created
// lazily, so the seed can arrive before its first flush) and is replayed when
// the session is created.
func (rc *GPURenderContext) MarkViewSeeded(view gpucontext.TextureView) {
	if rc == nil || view.IsNil() {
		return
	}
	v := extractTextureView(view)
	if v == nil {
		return
	}
	known := false
	for i := range rc.seededViews {
		if rc.seededViews[i] == v {
			known = true
			break
		}
	}
	if !known {
		rc.seededViews = append(rc.seededViews, v)
	}
	if rc.session != nil {
		rc.session.MarkColorContent(v)
	}
}

// ForgetViewContent drops this frame's content tracking for a view that is
// about to be reused as a filter-source scratch. The next pass then clears
// instead of loading the previous filter's silhouette (LoadOpClear). A
// persistent filter source must start clean for every application: the CPU leg
// copies the clean layer pixmap, and Skia isolates the filter source too.
func (rc *GPURenderContext) ForgetViewContent(view gpucontext.TextureView) {
	if rc == nil || view.IsNil() {
		return
	}
	v := extractTextureView(view)
	if v == nil {
		return
	}
	if rc.session != nil {
		rc.session.forgetViewContent(v)
	}
	for i := range rc.seededViews {
		if rc.seededViews[i] == v {
			rc.seededViews = append(rc.seededViews[:i], rc.seededViews[i+1:]...)
			break
		}
	}
}

// UnmarkViewSeeded drops the seed mark once a layer RT has been composited and
// returned to the pool. Prevents a recycled view from loading stale content on
// its next first pass.
func (rc *GPURenderContext) UnmarkViewSeeded(view gpucontext.TextureView) {
	if rc == nil || view.IsNil() {
		return
	}
	v := extractTextureView(view)
	if v == nil {
		return
	}
	for i := range rc.seededViews {
		if rc.seededViews[i] == v {
			rc.seededViews = append(rc.seededViews[:i], rc.seededViews[i+1:]...)
			break
		}
	}
}

// QueueBaseLayer queues the full-surface base layer (background blit / LCD
// base) as a GPU texture draw.
func (rc *GPURenderContext) QueueBaseLayer(target render.GPURenderTarget, view gpucontext.TextureView,
	dstX, dstY, dstW, dstH, opacity float32, vpW, vpH uint32,
) {
	if err := rc.prepareTarget(target); err != nil {
		slogger().Warn("auto-flush failed", "err", err)
	}
	rc.baseLayer = &GPUTextureDrawCommand{
		View: rc.viewToResView(view), DstX: dstX, DstY: dstY, DstW: dstW, DstH: dstH,
		Opacity: opacity, ViewportWidth: vpW, ViewportHeight: vpH,
	}
}

// brushCoverResult owns a per-draw stencil-cover texture until Flush finishes.
type brushCoverResult struct {
	tex  hal.Texture
	view hal.TextureView
	// recycle, if set, returns tex/view to a pool instead of Release.
	recycle func(tex hal.Texture, view hal.TextureView)
}

func (rc *GPURenderContext) retainBrushCoverResult(tex hal.Texture, view hal.TextureView) {
	rc.retainBrushCoverResultRecycle(tex, view, nil)
}

func (rc *GPURenderContext) retainBrushCoverResultRecycle(tex hal.Texture, view hal.TextureView, recycle func(hal.Texture, hal.TextureView)) {
	if rc == nil || tex == nil || view == nil {
		return
	}
	rc.pendingBrushCoverResults = append(rc.pendingBrushCoverResults, brushCoverResult{tex: tex, view: view, recycle: recycle})
}

func (rc *GPURenderContext) releaseBrushCoverResults() {
	if rc == nil {
		return
	}
	for i := range rc.pendingBrushCoverResults {
		r := &rc.pendingBrushCoverResults[i]
		if r.recycle != nil {
			r.recycle(r.tex, r.view)
			r.tex, r.view, r.recycle = nil, nil, nil
			continue
		}
		if r.view != nil {
			r.view.Destroy()
			r.view = nil
		}
		if r.tex != nil {
			r.tex.Destroy()
			r.tex = nil
		}
	}
	rc.pendingBrushCoverResults = rc.pendingBrushCoverResults[:0]
}

// queueBrushCoverTexture composites a retained brush cover texture into the
// session via GPU-to-GPU draw (no CPU readback / re-upload).
func (rc *GPURenderContext) queueBrushCoverTexture(
	target render.GPURenderTarget,
	view hal.TextureView,
	x0, y0, x1, y1 float32,
	vpW, vpH uint32,
) {
	if rc == nil || view == nil {
		return
	}
	rc.QueueGPUTextureDraw(target, packView(view),
		x0, y0, x1-x0, y1-y0, 1.0, vpW, vpH)
}

// sourceSRGBForView reports whether a queued GPU texture view is an sRGB
// format. Sampling such a view yields linear light, which the composite shader
// must not decode again (boundary conversion).
func sourceSRGBForView(view gpucontext.TextureView) bool {
	if view.IsNil() {
		return false
	}
	tv := unpackView(view)
	if tv == nil {
		return false
	}
	tex := tv.Texture()
	if tex == nil {
		return false
	}
	return isSRGBFormat(tex.Format())
}

// QueueGPUTextureDraw queues a GPU-to-GPU texture compositing command.
// The texture view is sampled directly — zero CPU readback, zero upload.
func (rc *GPURenderContext) QueueGPUTextureDraw(target render.GPURenderTarget, view gpucontext.TextureView,
	dstX, dstY, dstW, dstH, opacity float32, vpW, vpH uint32,
) {
	if err := rc.prepareTarget(target); err != nil {
		slogger().Warn("auto-flush failed", "err", err)
	}
	rc.ensureDrawOrder(drawTierGPUTex)
	rc.pendingGPUTextureCommands = append(rc.pendingGPUTextureCommands, GPUTextureDrawCommand{
		View: rc.viewToResView(view), DstX: dstX, DstY: dstY, DstW: dstW, DstH: dstH,
		U0: 0, V0: 0, U1: 1, V1: 1,
		Opacity: opacity, ViewportWidth: vpW, ViewportHeight: vpH,
		SourceSRGB: sourceSRGBForView(view),
	})
	rc.pendingTarget = target
	rc.hasPendingTarget = true
}

// QueueGPUTextureDrawBlend is QueueGPUTextureDraw with a fixed-function
// compositing operator: Porter-Duff layer composites blit the
// layer RT onto the parent with the paint's blend mode instead of the
// implicit SourceOver. BlendNormal callers should use QueueGPUTextureDraw.
func (rc *GPURenderContext) QueueGPUTextureDrawBlend(target render.GPURenderTarget, view gpucontext.TextureView,
	dstX, dstY, dstW, dstH, opacity float32, vpW, vpH uint32, blendMode render.BlendMode,
) {
	if err := rc.prepareTarget(target); err != nil {
		slogger().Warn("auto-flush failed", "err", err)
	}
	rc.ensureDrawOrder(drawTierGPUTex)
	rc.pendingGPUTextureCommands = append(rc.pendingGPUTextureCommands, GPUTextureDrawCommand{
		View: rc.viewToResView(view), DstX: dstX, DstY: dstY, DstW: dstW, DstH: dstH,
		U0: 0, V0: 0, U1: 1, V1: 1,
		Opacity: opacity, ViewportWidth: vpW, ViewportHeight: vpH,
		BlendMode:  blendMode,
		SourceSRGB: sourceSRGBForView(view),
	})
	rc.pendingTarget = target
	rc.hasPendingTarget = true
}

// QueueGPUTextureDrawQuad queues a GPU texture quad with explicit corners.
// Zero corners fall back to the axis-aligned Dst rect (bit-identical).
func (rc *GPURenderContext) QueueGPUTextureDrawQuad(target render.GPURenderTarget, view gpucontext.TextureView,
	dstX, dstY, dstW, dstH, tlX, tlY, trX, trY, brX, brY, blX, blY, opacity float32, vpW, vpH uint32,
) {
	if err := rc.prepareTarget(target); err != nil {
		slogger().Warn("auto-flush failed", "err", err)
	}
	rc.ensureDrawOrder(drawTierGPUTex)
	rc.pendingGPUTextureCommands = append(rc.pendingGPUTextureCommands, GPUTextureDrawCommand{
		View: rc.viewToResView(view), DstX: dstX, DstY: dstY, DstW: dstW, DstH: dstH,
		TLX: tlX, TLY: tlY, TRX: trX, TRY: trY, BRX: brX, BRY: brY, BLX: blX, BLY: blY,
		U0: 0, V0: 0, U1: 1, V1: 1,
		Opacity: opacity, ViewportWidth: vpW, ViewportHeight: vpH,
		SourceSRGB: sourceSRGBForView(view),
	})
	rc.pendingTarget = target
	rc.hasPendingTarget = true
}

// QueueGPUTextureDrawQuadUV is the Quad variant with explicit source UVs.
func (rc *GPURenderContext) QueueGPUTextureDrawQuadUV(target render.GPURenderTarget, view gpucontext.TextureView,
	dstX, dstY, dstW, dstH, tlX, tlY, trX, trY, brX, brY, blX, blY, opacity float32, vpW, vpH uint32,
	u0, v0, u1, v1 float32,
) {
	if err := rc.prepareTarget(target); err != nil {
		slogger().Warn("auto-flush failed", "err", err)
	}
	rc.ensureDrawOrder(drawTierGPUTex)
	if u1 <= u0 || v1 <= v0 {
		u0, v0, u1, v1 = 0, 0, 1, 1
	}
	rc.pendingGPUTextureCommands = append(rc.pendingGPUTextureCommands, GPUTextureDrawCommand{
		View: rc.viewToResView(view), DstX: dstX, DstY: dstY, DstW: dstW, DstH: dstH,
		TLX: tlX, TLY: tlY, TRX: trX, TRY: trY, BRX: brX, BRY: brY, BLX: blX, BLY: blY,
		U0: u0, V0: v0, U1: u1, V1: v1,
		Opacity: opacity, ViewportWidth: vpW, ViewportHeight: vpH,
		SourceSRGB: sourceSRGBForView(view),
	})
	rc.pendingTarget = target
	rc.hasPendingTarget = true
}

// QueueGPUTextureDrawUV is QueueGPUTextureDraw with an explicit source UV rect
// (normalized 0..1). Empty/invalid UV falls back to the full texture.
func (rc *GPURenderContext) QueueGPUTextureDrawUV(target render.GPURenderTarget, view gpucontext.TextureView,
	dstX, dstY, dstW, dstH, opacity float32, vpW, vpH uint32,
	u0, v0, u1, v1 float32,
) {
	if err := rc.prepareTarget(target); err != nil {
		slogger().Warn("auto-flush failed", "err", err)
	}
	rc.ensureDrawOrder(drawTierGPUTex)
	if u1 <= u0 || v1 <= v0 {
		u0, v0, u1, v1 = 0, 0, 1, 1
	}
	rc.pendingGPUTextureCommands = append(rc.pendingGPUTextureCommands, GPUTextureDrawCommand{
		View: rc.viewToResView(view), DstX: dstX, DstY: dstY, DstW: dstW, DstH: dstH,
		U0: u0, V0: v0, U1: u1, V1: v1,
		Opacity: opacity, ViewportWidth: vpW, ViewportHeight: vpH,
		SourceSRGB: sourceSRGBForView(view),
	})
	rc.pendingTarget = target
	rc.hasPendingTarget = true
}

// QueueGPUVideoPlanesDraw queues one NV12 frame (Y + interleaved UV views)
// for GPU-side YUV→RGB compositing (layer 4). Same tier, damage, and
// fail-closed contract as QueueGPUTextureDraw: false draws nothing, the
// caller keeps the CPU fallback. Nil views report false without queueing.
func (rc *GPURenderContext) QueueGPUVideoPlanesDraw(target render.GPURenderTarget,
	yView, uvView gpucontext.TextureView, videoW, videoH int,
	dstX, dstY, dstW, dstH, opacity float32, vpW, vpH uint32,
) bool {
	if rc == nil || yView.IsNil() || uvView.IsNil() || videoW <= 0 || videoH <= 0 {
		return false
	}
	if err := rc.prepareTarget(target); err != nil {
		slogger().Warn("auto-flush failed", "err", err)
	}
	y := rc.viewToResView(yView)
	uv := rc.viewToResView(uvView)
	if y.IsNil() || uv.IsNil() {
		return false
	}
	rc.ensureDrawOrder(drawTierGPUTex)
	rc.pendingGPUTextureCommands = append(rc.pendingGPUTextureCommands, GPUTextureDrawCommand{
		View: y, UVView: uv, IsYUV: true,
		DstX: dstX, DstY: dstY, DstW: dstW, DstH: dstH,
		U0: 0, V0: 0, U1: 1, V1: 1,
		Opacity: opacity, ViewportWidth: vpW, ViewportHeight: vpH,
	})
	rc.pendingTarget = target
	rc.hasPendingTarget = true
	return true
}

// QueueGlyphMask accumulates a glyph mask batch for dispatch.
// Adjacent batches with identical visual properties (transform, color, LCD mode,
// atlas page) are coalesced into a single batch to minimize GPU draw calls (ADR-031).
func (rc *GPURenderContext) QueueGlyphMask(target render.GPURenderTarget, batch GlyphMaskBatch) {
	if err := rc.prepareTarget(target); err != nil {
		slogger().Warn("auto-flush failed", "err", err)
	}
	rc.ensureDrawOrder(drawTierGlyph)
	// Own a copy of quads so GlyphMaskEngine layout scratch / cache aliases stay safe.
	if n := len(batch.Quads); n > 0 {
		start := len(rc.glyphMaskQuadStore)
		rc.glyphMaskQuadStore = append(rc.glyphMaskQuadStore, batch.Quads...)
		batch.Quads = rc.glyphMaskQuadStore[start:]
	}
	// Coalesce with last pending batch if same visual properties (ADR-031).
	// Skip merging if a scissor boundary was crossed since the last batch was
	// queued (glyphBatchSealed=true); this keeps glyph batches within the
	// correct scissor group so text is not clipped by a sibling element's rect.
	if n := len(rc.pendingGlyphMaskBatches); n > 0 && !rc.glyphBatchSealed {
		last := &rc.pendingGlyphMaskBatches[n-1]
		if last.CanMerge(batch) {
			// batch.Quads already in store; just extend last range if contiguous.
			last.Quads = append(last.Quads, batch.Quads...)
			rc.pendingTarget = target
			rc.hasPendingTarget = true
			return
		}
	}
	rc.glyphBatchSealed = false
	rc.pendingGlyphMaskBatches = append(rc.pendingGlyphMaskBatches, batch)
	rc.pendingTarget = target
	rc.hasPendingTarget = true
}

// queueGlyphMaskSplit expands multi-page glyph batches then queues each page.
// Required once the atlas grows past page 0: UVs are page-local and the GPU
// bind group samples one R8 page texture per batch.
func (rc *GPURenderContext) queueGlyphMaskSplit(target render.GPURenderTarget, batch GlyphMaskBatch) {
	for _, b := range SplitGlyphMaskBatchByPage(batch) {
		if len(b.Quads) == 0 {
			continue
		}
		rc.QueueGlyphMask(target, b)
	}
}

// DrawText shapes and queues text for MSDF rendering (Tier 4).
func (rc *GPURenderContext) DrawText(target render.GPURenderTarget, face any, s string, x, y float64, color render.RGBA, matrix render.Matrix, deviceScale float64) error {
	textFace, ok := face.(text.Face)
	if !ok || textFace == nil {
		return render.ErrFallbackToCPU
	}

	rc.sceneStats.TextCount++

	if !rc.shared.gpuReady {
		rc.shared.mu.Lock()
		err := rc.shared.ensureGPU()
		rc.shared.mu.Unlock()
		if err != nil || !rc.shared.gpuReady {
			return render.ErrFallbackToCPU
		}
	}

	rc.shared.mu.Lock()
	rc.shared.ensureTextEngine()
	engine := rc.shared.textEngine
	rc.shared.mu.Unlock()

	batch, err := engine.LayoutText(textFace, s, x, y, color, matrix, deviceScale)
	if err != nil {
		slogger().Debug("DrawText: LayoutText failed", "err", err, "text", s)
		return render.ErrFallbackToCPU
	}
	if len(batch.Quads) == 0 {
		return nil
	}

	rc.QueueText(target, batch)
	return nil
}

// DrawGlyphMaskText shapes and queues text for glyph mask rendering (Tier 6).
func (rc *GPURenderContext) DrawGlyphMaskText(target render.GPURenderTarget, face any, s string, x, y float64, color render.RGBA, matrix render.Matrix, deviceScale float64) error {
	textFace, ok := face.(text.Face)
	if !ok || textFace == nil {
		return render.ErrFallbackToCPU
	}

	rc.sceneStats.TextCount++

	if !rc.shared.gpuReady {
		rc.shared.mu.Lock()
		err := rc.shared.ensureGPU()
		rc.shared.mu.Unlock()
		if err != nil || !rc.shared.gpuReady {
			return render.ErrFallbackToCPU
		}
	}

	rc.shared.mu.Lock()
	rc.shared.ensureGlyphMaskEngine()
	engine := rc.shared.glyphMaskEngine
	rc.shared.mu.Unlock()

	batch, err := engine.LayoutText(textFace, s, x, y, color, matrix, deviceScale)
	if err != nil {
		slogger().Debug("DrawGlyphMaskText: LayoutText failed", "err", err, "text", s, "w", target.Width, "h", target.Height)
		return render.ErrFallbackToCPU
	}
	if len(batch.Quads) == 0 {
		return nil
	}

	rc.queueGlyphMaskSplit(target, batch)
	return nil
}

// DrawGlyphMaskTextAliased shapes and queues text for aliased (binary coverage)
// glyph mask rendering. Same pipeline as DrawGlyphMaskText but rasterizes with
// NoAAFiller (0/255 only) instead of AnalyticFiller (256-level AA).
func (rc *GPURenderContext) DrawGlyphMaskTextAliased(target render.GPURenderTarget, face any, s string, x, y float64, color render.RGBA, matrix render.Matrix, deviceScale float64) error {
	textFace, ok := face.(text.Face)
	if !ok || textFace == nil {
		return render.ErrFallbackToCPU
	}

	rc.sceneStats.TextCount++

	if !rc.shared.gpuReady {
		rc.shared.mu.Lock()
		err := rc.shared.ensureGPU()
		rc.shared.mu.Unlock()
		if err != nil || !rc.shared.gpuReady {
			return render.ErrFallbackToCPU
		}
	}

	rc.shared.mu.Lock()
	rc.shared.ensureGlyphMaskEngine()
	engine := rc.shared.glyphMaskEngine
	rc.shared.mu.Unlock()

	batch, err := engine.LayoutTextAliased(textFace, s, x, y, color, matrix, deviceScale)
	if err != nil {
		slogger().Debug("DrawGlyphMaskTextAliased: LayoutTextAliased failed", "err", err, "text", s, "w", target.Width, "h", target.Height)
		return render.ErrFallbackToCPU
	}
	if len(batch.Quads) == 0 {
		return nil
	}

	rc.queueGlyphMaskSplit(target, batch)
	return nil
}

// DrawShapedGlyphMaskText renders pre-shaped glyphs through the glyph mask pipeline.
// Same as DrawGlyphMaskText but skips shaping — uses stored glyph positions directly.
func (rc *GPURenderContext) DrawShapedGlyphMaskText(target render.GPURenderTarget, face any, glyphs []text.ShapedGlyph, x, y float64, color render.RGBA, matrix render.Matrix, deviceScale float64) error {
	textFace, ok := face.(text.Face)
	if !ok || textFace == nil {
		return render.ErrFallbackToCPU
	}

	rc.sceneStats.TextCount++

	if !rc.shared.gpuReady {
		rc.shared.mu.Lock()
		err := rc.shared.ensureGPU()
		rc.shared.mu.Unlock()
		if err != nil || !rc.shared.gpuReady {
			return render.ErrFallbackToCPU
		}
	}

	rc.shared.mu.Lock()
	rc.shared.ensureGlyphMaskEngine()
	engine := rc.shared.glyphMaskEngine
	rc.shared.mu.Unlock()

	isCJK := len(glyphs) > 0 && glyphs[0].IsCJK
	batch, err := engine.LayoutShapedGlyphs(textFace, glyphs, x, y, color, matrix, deviceScale, isCJK)
	if err != nil {
		return render.ErrFallbackToCPU
	}
	if len(batch.Quads) == 0 {
		return nil
	}

	rc.queueGlyphMaskSplit(target, batch)
	return nil
}

// DrawShapedColorGlyphs renders pre-shaped color glyphs through the RGBA
// color atlas path. Same queueing as mask batches; IsColor batches sample
// color pages with the color pipeline at flush time.
// MaskPlaneStats reports the mask plane/readback allocation ledger
// (calls, plane allocations, plane bytes, readback bytes) for measurement.
func (rc *GPURenderContext) MaskPlaneStats() (uint64, uint64, uint64, uint64, uint64) {
	if rc == nil {
		return 0, 0, 0, 0, 0
	}
	return rc.shared.maskR8.MaskPlaneStats()
}

func (rc *GPURenderContext) DrawShapedColorGlyphs(target render.GPURenderTarget, face any, glyphs []text.ShapedGlyph, x, y float64, color render.RGBA, matrix render.Matrix, deviceScale float64) error {
	textFace, ok := face.(text.Face)
	if !ok || textFace == nil {
		return render.ErrFallbackToCPU
	}

	rc.sceneStats.TextCount++

	if !rc.shared.gpuReady {
		rc.shared.mu.Lock()
		err := rc.shared.ensureGPU()
		rc.shared.mu.Unlock()
		if err != nil || !rc.shared.gpuReady {
			return render.ErrFallbackToCPU
		}
	}

	rc.shared.mu.Lock()
	rc.shared.ensureColorGlyphEngine()
	engine := rc.shared.colorGlyphEngine
	rc.shared.mu.Unlock()

	batch, err := engine.LayoutColorGlyphs(textFace, glyphs, x, y, color, matrix, deviceScale)
	if err != nil {
		return render.ErrFallbackToCPU
	}
	if len(batch.Quads) == 0 {
		return nil
	}

	rc.queueGlyphMaskSplit(target, batch)
	return nil
}
