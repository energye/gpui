//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package render

import (
	"image"

	gpucontext "github.com/energye/gpui/gpu/context"
)

// newLayerStack creates a new layer stack with a pool for memory reuse.
func newLayerStack() *layerStack {
	return &layerStack{
		layers: make([]*Layer, 0, 4),
		pool:   newPixmapPool(8),
	}
}

func (c *Context) LayerPoolStats() (gets, puts, hits, misses int) {
	if c == nil || c.layerStack == nil || c.layerStack.pool == nil {
		return 0, 0, 0, 0
	}
	return c.layerStack.pool.Stats()
}

// ResetLayerPoolStats clears layer pool counters (tests).
func (c *Context) ResetLayerPoolStats() {
	if c == nil || c.layerStack == nil || c.layerStack.pool == nil {
		return
	}
	c.layerStack.pool.ResetStats()
}

// PushLayer creates a new layer and makes it the active drawing target.
// All subsequent drawing operations will render to this layer until PopLayer is called.
//
// The layer will be composited onto the parent layer/canvas when PopLayer is called,
// using the specified blend mode and opacity.
//
// Parameters:
//   - blendMode: How to composite this layer onto the parent (e.g., BlendMultiply, BlendScreen)
//   - opacity: Layer opacity in range [0.0, 1.0] where 0 is fully transparent and 1 is fully opaque
//
// Example:
//
//	dc.PushLayer(render.BlendMultiply, 0.5)
//	dc.SetRGB(1, 0, 0)
//	dc.DrawCircle(100, 100, 50)
//	dc.Fill()
//	dc.PopLayer() // Composite circle onto canvas with multiply blend at 50% opacity
//
// PushLayer creates a new layer and makes it the active drawing target.
// All subsequent drawing operations will render to this layer until PopLayer is called.
//
// The layer will be composited onto the parent layer/canvas when PopLayer is called,
// using the specified blend mode and opacity.
//
// Parameters:
//   - blendMode: How to composite this layer onto the parent (e.g., BlendMultiply, BlendScreen)
//   - opacity: Layer opacity in range [0.0, 1.0] where 0 is fully transparent and 1 is fully opaque
//
// Example:
//
//	dc.PushLayer(render.BlendMultiply, 0.5)
//	dc.SetRGB(1, 0, 0)
//	dc.DrawCircle(100, 100, 50)
//	dc.Fill()
//	dc.PopLayer() // Composite circle onto canvas with multiply blend at 50% opacity
func (c *Context) PushLayer(blendMode BlendMode, opacity float64) {

	c.pushLayerSurface(blendMode, c.BlendSpace(), opacity, true, false)
}

// PushLayerIsolated is like PushLayer(BlendNormal, opacity) but always allocates
// an offscreen isolation surface (Flutter Canvas.saveLayer semantics).
// Use for overlapping draws within a group; prefer PushLayer(Normal) for cheap
// non-overlapping opacity cards.
func (c *Context) PushLayerIsolated(opacity float64) {
	c.pushLayerSurface(BlendNormal, c.BlendSpace(), opacity, true, true)
}

// pushLayerSurface is the shared PushLayer implementation.
// clear=true for normal layers; false when the caller will fully overwrite (backdrop).
// forceIsolated skips the opacity-group fast path (true saveLayer).
// pushLayerSurface is the shared PushLayer implementation.
// clear=true for normal layers; false when the caller will fully overwrite (backdrop).
// forceIsolated skips the opacity-group fast path (true saveLayer).
// space is the composite color space for this layer.
func (c *Context) pushLayerSurface(blendMode BlendMode, space BlendSpace, opacity float64, clear, forceIsolated bool) {
	// Clamp opacity to valid range
	if opacity < 0 {
		opacity = 0
	}
	if opacity > 1 {
		opacity = 1
	}

	// Initialize layer stack if needed
	if c.layerStack == nil {
		c.layerStack = newLayerStack()
	}

	// Save base pixmap on first push
	if len(c.layerStack.layers) == 0 && c.basePixmap == nil {
		c.basePixmap = c.pixmap
	}

	// Create layer shell.
	layer := &Layer{
		blendMode:  blendMode,
		blendSpace: space,
		opacity:    opacity,
	}

	// Normal/Copy opacity-group: skip isolation RT and multiply paint alpha
	// (layerOpacityMul). Matches CSS-style group opacity for non-overlapping
	// SourceOver UI cards (PKS MULTI_LAYER). Overlapping multi-draw groups that
	// need Skia SaveLayer isolation use PushLayerIsolated (forceIsolated).
	//
	// Backdrop layers (clear=false) always need an isolation surface so the
	// parent snapshot can be copied; opacity-group would skip the pool and break
	// PushBackdropLayer.
	if clear && !forceIsolated && (blendMode == BlendNormal || blendMode == BlendCopy) {
		layer.opacityGroup = true
		c.layerStack.layers = append(c.layerStack.layers, layer)
		return
	}

	// Advanced blend / mask path: isolation RT (GPU preferred). Layer surfaces
	// live in device pixels, matching the base pixmap: using logical c.width/
	// c.height here clipped every layer (and every DrawShadow) to the top-left
	// logical quadrant on HiDPI.
	pw, ph := c.pixmap.Width(), c.pixmap.Height()
	if pw > 0 && ph > 0 {
		view, release := c.CreateOffscreenTexture(pw, ph)
		if !view.IsNil() && release != nil {
			layer.gpuView = view
			layer.gpuRelease = release
			layer.gpuW = pw
			layer.gpuH = ph
		}
	}

	// Acquire layer surface from pool.
	var layerPixmap *Pixmap
	if layer.gpuView.IsNil() {
		if clear {
			layerPixmap = c.layerStack.pool.Get(pw, ph)
		} else {
			layerPixmap = c.layerStack.pool.GetForOverwrite(pw, ph)
		}
	} else {
		layerPixmap = c.layerStack.pool.GetForOverwrite(pw, ph)
	}
	layer.pixmap = layerPixmap

	// Save current pixmap and switch to layer pixmap
	c.layerStack.layers = append(c.layerStack.layers, layer)
	c.pixmap = layerPixmap

	// Layer RTs are 1x textures. Route their draws through the dedicated 1x
	// layer context instead of the base window context (configured MSAA, usually
	// 4x): a 4x pass resolving over a 1x layer texture clears CPU seeds (backdrop
	// / filter) on the first post-filter draw. Nested GPU layers keep the layer
	// context; only the outermost one flips back on Pop.
	if !layer.gpuView.IsNil() && c.gpuCtx == c.baseGpuCtx {
		c.ensureLayerGPUCtx()
		if c.layerGpuCtx != nil {
			c.gpuCtx = c.layerGpuCtx
			layer.enteredLayerGPU = true
		}
	}
}

// PopLayer composites the current layer onto the parent layer/canvas.
// Uses the blend mode and opacity specified in the corresponding PushLayer call.
//
// The layer is composited using the specified blend mode and opacity.
// After compositing, the layer's memory is returned to the pool for reuse.
//
// If there are no layers to pop, this function does nothing.
//
// Example:
//
//	dc.PushLayer(render.BlendScreen, 1.0)
//	// ... draw operations ...
//	dc.PopLayer() // Composite layer onto parent
//
// PopLayer composites the current layer onto the parent layer/canvas.
// Uses the blend mode and opacity specified in the corresponding PushLayer call.
//
// The layer is composited using the specified blend mode and opacity.
// After compositing, the layer's memory is returned to the pool for reuse.
//
// If there are no layers to pop, this function does nothing.
//
// Example:
//
//	dc.PushLayer(render.BlendScreen, 1.0)
//	// ... draw operations ...
//	dc.PopLayer() // Composite layer onto parent
func (c *Context) PopLayer() {
	if c.layerStack == nil || len(c.layerStack.layers) == 0 {
		return
	}

	layers := c.layerStack.layers
	layer := layers[len(layers)-1]
	c.layerStack.layers = layers[:len(layers)-1]

	if layer.opacityGroup {
		if len(c.layerStack.layers) == 0 {
			c.basePixmap = nil
		}
		return
	}

	c.finishLayerGPU(layer)
	parentPixmap := c.parentPixmapForLayer(layer)
	maskedGPUDone := c.applyLayerMask(layer, parentPixmap)
	c.compositePoppedLayer(layer, parentPixmap, maskedGPUDone)

	if c.layerStack.pool != nil {
		c.layerStack.pool.Put(layer.pixmap)
	}
	layer.pixmap = nil
	layer.mask = nil
}

// finishLayerGPU flushes pending draws that targeted the layer's GPU RT and
// restores the parent GPU context before compositing.
func (c *Context) finishLayerGPU(layer *Layer) {
	if !layer.gpuView.IsNil() {
		if rc := c.gpuOps(); rc != nil {
			needFlush := rc.PendingCount() > 0
			if !needFlush {
				// A nested advanced child may be the only pending work left
				// in this layer RT. Resolve it before the parent view is
				// released, otherwise its dstView goes stale and the child
				// never composites.
				if pc, ok := rc.(PendingAdvancedViewReporter); ok {
					needFlush = pc.HasPendingAdvancedFor(layer.gpuView)
				}
			}
			if needFlush {
				c.flushLayerRT(layer)
			}
		}
	}
	// The layer's pending draws were flushed through layerGpuCtx above. Switch
	// back to the parent context before restoring the parent target/compositing:
	// the composite quad must be encoded into the parent target's sample domain
	// (base 4x or the enclosing 1x layer), and the base session must not inherit
	// the layer's 1x frame/load state.
	if !layer.gpuView.IsNil() && c.layerGpuCtx != nil {
		if u, ok := c.layerGpuCtx.(ViewSeedUnmarker); ok {
			u.UnmarkViewSeeded(layer.gpuView)
		}
	}
	if layer.enteredLayerGPU {
		c.gpuCtx = c.baseGpuCtx
	}
	// CPU Normal layers already wrote into layer.pixmap via forceCPULayer.
	// Do NOT FlushGPU here — parent/stage pending ops would be resolved into the
	// layer pixmap and force full-surface submits every Pop (MULTI_LAYER ~10fps).
}

// flushLayerRT flushes the layer's GPU RT, damage-tight when the dirty rect is
// a real subset of the layer and falls back to full flush near-full.
func (c *Context) flushLayerRT(layer *Layer) {
	if !layer.fullComposite && !layer.damage.Empty() && layer.gpuW > 0 && layer.gpuH > 0 {
		const pad = 2
		full := image.Rect(0, 0, layer.gpuW, layer.gpuH)
		d := layer.damage.Inset(-pad).Intersect(full)
		useDamage := !d.Empty()
		if useDamage {
			// area ratio; int math avoids float on hot path
			fullA := layer.gpuW * layer.gpuH
			if fullA > 0 && d.Dx()*d.Dy()*10 >= fullA*7 { // ≥70%
				useDamage = false
			}
		}
		if useDamage {
			_ = c.flushLayerViewGPU(layer.gpuView, uint32(layer.gpuW), uint32(layer.gpuH), []image.Rectangle{d}) //nolint:gosec
		} else {
			_ = c.flushLayerViewGPU(layer.gpuView, uint32(layer.gpuW), uint32(layer.gpuH), nil) //nolint:gosec
		}
	} else {
		_ = c.flushLayerViewGPU(layer.gpuView, uint32(layer.gpuW), uint32(layer.gpuH), nil) //nolint:gosec // bounded
	}
}

// parentPixmapForLayer resolves the parent surface pixmap (walking past
// opacity-group ancestors) and restores it as the active drawing target.
func (c *Context) parentPixmapForLayer(layer *Layer) *Pixmap {
	var parentPixmap *Pixmap
	if len(c.layerStack.layers) > 0 {
		for i := len(c.layerStack.layers) - 1; i >= 0; i-- {
			L := c.layerStack.layers[i]
			if L == nil || L.opacityGroup {
				continue
			}
			if L.pixmap != nil {
				parentPixmap = L.pixmap
				break
			}
		}
		if parentPixmap == nil {
			parentPixmap = c.basePixmap
			if parentPixmap == nil {
				parentPixmap = c.pixmap
			}
		}
	} else {
		// Restore base pixmap
		parentPixmap = c.basePixmap
		c.basePixmap = nil
	}
	if parentPixmap != nil {
		c.pixmap = parentPixmap
	}
	return parentPixmap
}

// applyLayerMask applies the layer's alpha mask before compositing (PushMaskLayer).
// Returns true when the GPU masked composite was queued (nothing else to do).
func (c *Context) applyLayerMask(layer *Layer, parentPixmap *Pixmap) bool {
	if layer.mask == nil {
		return false
	}
	layer.fullComposite = true
	if !layer.gpuView.IsNil() && !layer.cpuDrew && parentPixmap != nil && c.queueMaskedLayerGPU(layer) {
		// The queued composite still samples the layer RT; hand its release
		// to the deferred-release list (freed once the queue has flushed).
		if layer.gpuRelease != nil {
			c.layerGPUReleases = append(c.layerGPUReleases, layer.gpuRelease)
			layer.gpuRelease = nil
		}
		layer.gpuView = gpucontext.TextureView{}
		return true
	}
	// CPU fallback (no GPU session / CPU-drawn layer content).
	// Parent draws may still be present-stashed (queued before PushMaskLayer).
	// CompositeMaskedLayer / applyMask write into parent.Data — materialize
	// the stashed base first so the final Image/Flush does not paint base over
	// the mask.
	if parentPixmap != nil {
		_ = c.FlushGPU()
	}
	if !layer.gpuView.IsNil() && !layer.cpuDrew && parentPixmap != nil {
		if c.compositeLayerMaskedGPU(layer, parentPixmap) {
			// CompositeMaskedLayer writes parent.Data (CPU pixmap), not a
			// parent GPU RT. Nested PushMaskLayer parents still hold an empty
			// gpuView — mark them cpuDrew so the next Pop uses the pixmap + mask path.
			if c.layerStack != nil {
				for i := len(c.layerStack.layers) - 1; i >= 0; i-- {
					L := c.layerStack.layers[i]
					if L == nil || L.opacityGroup {
						continue
					}
					if L.pixmap == parentPixmap {
						L.cpuDrew = true
						break
					}
				}
			}
			if layer.gpuRelease != nil {
				layer.gpuRelease()
				layer.gpuRelease = nil
			}
			layer.gpuView = gpucontext.TextureView{}
			return true
		}
	}
	// Materialize GPU content into pixmap, then CPU DestinationIn mask.
	if !layer.gpuView.IsNil() && !layer.cpuDrew {
		_ = c.materializeLayerGPUToPixmap(layer)
	}
	c.applyMaskToPixmap(layer.pixmap, layer.mask)
	return false
}

// compositePoppedLayer composites the popped layer onto the parent: GPU
// texture path for normal/copy/advanced/Porter-Duff blends, CPU fallback otherwise.
func (c *Context) compositePoppedLayer(layer *Layer, parentPixmap *Pixmap, maskedGPUDone bool) {
	// GPU composite path: no mask, no CPU writes into the layer pixmap.
	// Content lives on layer.gpuView.
	canGPUTexture := !layer.gpuView.IsNil() && !layer.cpuDrew && layer.mask == nil && !maskedGPUDone
	canGPUComposite := canGPUTexture &&
		(layer.blendMode == BlendNormal || layer.blendMode == BlendCopy)
	canGPUAdvanced := canGPUTexture && IsAdvancedBlendMode(layer.blendMode)
	// (engine hole #3): Porter-Duff non-normal layers (Plus/Xor
	// Clear/…) had neither GPU composite nor a CPU readback — content drawn on
	// the layer RT was silently dropped. Materialize the RT into the pixmap and
	// composite with the shared premul Porter-Duff operators; a GPU texture
	// blit with blend (QueueGPUTextureDraw has no blend variant) stays a
	// follow-up optimization.
	canGPUPorterDuff := canGPUTexture &&
		layer.blendMode != BlendNormal && layer.blendMode != BlendCopy &&
		!IsAdvancedBlendMode(layer.blendMode) && layer.blendMode != BlendModulate

	switch {
	case canGPUAdvanced:
		c.compositeLayerAdvanced(layer, parentPixmap)
	case canGPUComposite:
		c.compositeLayerGPUTexture(layer)
	case canGPUPorterDuff:
		c.compositeLayerPorterDuff(layer)
	default:
		if maskedGPUDone {
			// Masked GPU composite already queued (content lives in the queued
			// draw); just drop any residual RT.
			if layer.gpuRelease != nil {
				layer.gpuRelease()
				layer.gpuRelease = nil
			}
			layer.gpuView = gpucontext.TextureView{}
		} else {
			c.compositeLayerCPU(layer, parentPixmap)
		}
	}
}

// compositeLayerAdvanced defers the dual-texture composite to Present Flush
// (keeping the layer RT until resolve), falling back to the CPU composite.
func (c *Context) compositeLayerAdvanced(layer *Layer, parentPixmap *Pixmap) {
	if c.queueLayerAdvancedGPU(layer, parentPixmap) {
		layer.gpuRelease = nil
		layer.gpuView = gpucontext.TextureView{}
		return
	}
	if layer.gpuRelease != nil {
		layer.gpuRelease()
		layer.gpuRelease = nil
	}
	layer.gpuView = gpucontext.TextureView{}
	c.compositeLayer(layer, parentPixmap)
}

// compositeLayerGPUTexture blits the layer RT onto the parent (normal/copy blend),
// damage-tight when the dirty rect is a real subset of the layer.
func (c *Context) compositeLayerGPUTexture(layer *Layer) {
	// Layer RT is already in device/pixel space. Temporarily clear CTM so
	// the full-surface blit is not re-transformed by the user matrix.
	savedMat := c.matrix
	savedDev := c.deviceMatrix
	c.matrix = Identity()
	c.deviceMatrix = Identity()
	op := layerOpacity(layer.opacity)
	// damage-tight GPU composite — only blit the dirty UV rect instead
	// of the full layer RT (800x600 full-surface was the MULTI_LAYER tax).
	compositeRect := image.Rect(0, 0, layer.gpuW, layer.gpuH)
	if !layer.fullComposite && !layer.damage.Empty() && layer.gpuW > 0 && layer.gpuH > 0 {
		const pad = 2
		d := layer.damage.Inset(-pad)
		d = d.Intersect(image.Rect(0, 0, layer.gpuW, layer.gpuH))
		if !d.Empty() {
			compositeRect = d
			c.DrawGPUTextureWithOpacityUV(layer.gpuView,
				float64(d.Min.X), float64(d.Min.Y), d.Dx(), d.Dy(), op,
				float32(d.Min.X)/float32(layer.gpuW),
				float32(d.Min.Y)/float32(layer.gpuH),
				float32(d.Max.X)/float32(layer.gpuW),
				float32(d.Max.Y)/float32(layer.gpuH),
			)
		}
	} else if layer.backdrop {
		// Full-layer blit on purpose (see PopLayer notes): the layer is
		// seeded with the parent's materialized content and a windowed
		// present replays only the tail once a mid-frame materialize
		// happened, so the whole-layer blit is what restores the
		// surface. For a bounded backdrop layer the outside-bounds
		// pixels are kept equal to the parent's (Skia crops the
		// saveLayer filter output to the layer bounds —
		// cropFilterOutputToLayerBounds), so blitting the whole layer
		// stays pixel-correct without blanking the parent.
		c.drawGPUTextureWithOpacityFullSurface(layer.gpuView, 0, 0, layer.gpuW, layer.gpuH, op)
	} else {
		c.DrawGPUTextureWithOpacity(layer.gpuView, 0, 0, layer.gpuW, layer.gpuH, op)
	}
	c.noteParentCompositeDamage(compositeRect)
	c.matrix = savedMat
	c.deviceMatrix = savedDev
	// Keep the texture alive until the composite command is flushed.
	if layer.gpuRelease != nil {
		c.layerGPUReleases = append(c.layerGPUReleases, layer.gpuRelease)
		layer.gpuRelease = nil
	}
	layer.gpuView = gpucontext.TextureView{}
}

// compositeLayerPorterDuff draws the layer image back into the parent with the
// paint's Porter-Duff blend mode as a queued GPU command.
func (c *Context) compositeLayerPorterDuff(layer *Layer) {
	// engine hole #3 (Skia saveLayer/restore contract): draw the layer
	// image back into the parent with the paint's blend mode as a queued GPU
	// command. The previous CPU readback wrote the parent pixmap mid-frame —
	// the windowed present only replays the queued tail, so the layer content
	// never reached the presented frame (mesh B card = bare backdrop).
	savedMat := c.matrix
	savedDev := c.deviceMatrix
	c.matrix = Identity()
	c.deviceMatrix = Identity()
	op := layerOpacity(layer.opacity)
	// The blend blit samples the whole layer texture (no UV variant), so the
	// layer bounds are enforced with a clip instead of a dst sub-rect: a
	// damage-tight dst rect would squeeze the full layer into that rect.
	// Bounding to the layer content also keeps the destructive Porter-Duff
	// modes (SrcIn/Clear/...) from erasing the parent outside the layer,
	// matching the CPU composite's content bounds.
	compositeRect := image.Rect(0, 0, layer.gpuW, layer.gpuH)
	bounded := false
	if !layer.fullComposite && !layer.damage.Empty() {
		const pad = 2
		if d := layer.damage.Inset(-pad).Intersect(compositeRect); !d.Empty() {
			compositeRect = d
			bounded = true
		}
	}
	if bounded {
		c.Push()
		c.ClipRect(float64(compositeRect.Min.X), float64(compositeRect.Min.Y),
			float64(compositeRect.Dx()), float64(compositeRect.Dy()))
	}
	c.drawGPUTextureWithOpacityBlend(layer.gpuView, 0, 0, layer.gpuW, layer.gpuH, op, layer.blendMode)
	if bounded {
		c.Pop()
	}
	c.noteParentCompositeDamage(compositeRect)
	c.matrix = savedMat
	c.deviceMatrix = savedDev
	if layer.gpuRelease != nil {
		c.layerGPUReleases = append(c.layerGPUReleases, layer.gpuRelease)
		layer.gpuRelease = nil
	}
	layer.gpuView = gpucontext.TextureView{}
}

// compositeLayerCPU is the CPU composite fallback (advanced blend, mask,
// CPU-drawn content, or no GPU) and drops any residual GPU RT.
func (c *Context) compositeLayerCPU(layer *Layer, parentPixmap *Pixmap) {
	if layer.gpuRelease != nil {
		layer.gpuRelease()
		layer.gpuRelease = nil
	}
	layer.gpuView = gpucontext.TextureView{}
	c.compositeLayer(layer, parentPixmap)
	r := image.Rect(0, 0, layer.pixmap.Width(), layer.pixmap.Height())
	if !layer.fullComposite && !layer.damage.Empty() {
		r = layer.damage.Inset(-2).Intersect(r)
	}
	c.noteParentCompositeDamage(r)
}

func layerOpacity(o float64) float32 {
	op := float32(o)
	if op < 0 {
		op = 0
	}
	if op > 1 {
		op = 1
	}
	return op
}

// PushMaskLayer creates an isolated layer with an associated alpha mask.
// All subsequent drawing operations render to this layer normally (without masking).
// When PopLayer is called, the ENTIRE layer is masked by the mask and then
// composited onto the parent using source-over blending with full opacity.
//
// This produces different results from SetMask: PushMaskLayer masks the
// composited group, while SetMask masks each shape individually.
//
// Example:
//
//	mask := render.NewMaskFromAlpha(maskImage)
//	dc.PushMaskLayer(mask)
//	dc.DrawCircle(100, 100, 50)
//	dc.Fill()
//	dc.DrawRect(80, 80, 40, 40)
//	dc.Fill()
//	dc.PopLayer() // entire layer content masked, then composited
//
// PushMaskLayer creates an isolated layer with an associated alpha mask.
// All subsequent drawing operations render to this layer normally (without masking).
// When PopLayer is called, the ENTIRE layer is masked by the mask and then
// composited onto the parent using source-over blending with full opacity.
//
// This produces different results from SetMask: PushMaskLayer masks the
// composited group, while SetMask masks each shape individually.
//
// Example:
//
//	mask := render.NewMaskFromAlpha(maskImage)
//	dc.PushMaskLayer(mask)
//	dc.DrawCircle(100, 100, 50)
//	dc.Fill()
//	dc.DrawRect(80, 80, 40, 40)
//	dc.Fill()
//	dc.PopLayer() // entire layer content masked, then composited
func (c *Context) PushMaskLayer(mask *Mask) {
	// Clamp: nil mask means no masking (equivalent to PushLayer).
	if mask == nil {
		c.PushLayer(BlendNormal, 1.0)
		return
	}

	// Initialize layer stack if needed.
	if c.layerStack == nil {
		c.layerStack = newLayerStack()
	}

	// Save base pixmap on first push.
	if len(c.layerStack.layers) == 0 && c.basePixmap == nil {
		c.basePixmap = c.pixmap
	}

	// Acquire layer surface from pool.
	layerPixmap := c.layerStack.pool.Get(c.width, c.height)

	// Create layer with mask.
	layer := &Layer{
		pixmap:    layerPixmap,
		blendMode: BlendNormal,
		opacity:   1.0,
		mask:      mask,
	}

	// residual fix: mask layers also get a GPU RT so in-layer Fill/Stroke
	// stay on GPU. Pop uses CompositeMaskedLayer or CPU mask.
	pw, ph := layerPixmap.Width(), layerPixmap.Height()
	if pw > 0 && ph > 0 {
		view, release := c.CreateOffscreenTexture(pw, ph)
		if !view.IsNil() && release != nil {
			layer.gpuView = view
			layer.gpuRelease = release
			layer.gpuW = pw
			layer.gpuH = ph
		}
	}

	// Switch to layer pixmap.
	c.layerStack.layers = append(c.layerStack.layers, layer)
	c.pixmap = layerPixmap
}

// applyMaskToPixmap applies a DestinationIn mask to a pixmap's pixel data.
// For each pixel: all channels are scaled by mask.At(x,y) / 255.
func (c *Context) applyMaskToPixmap(pm *Pixmap, mask *Mask) {
	applyMaskToPixmapData(pm, mask)
}

// SetBlendMode sets the blend mode for subsequent fill and stroke operations.
//
// GPU fixed-function modes: BlendNormal (SourceOver), BlendCopy, BlendClear
// BlendPlus, DstOut/SrcAtop/Xor, DstOver/SrcIn/SrcOut/DstIn/DstAtop.
// Advanced modes (Multiply/Screen/…) use resolve+CPU composite+GPU blit or CPU.
//
// Example:
//
//	dc.SetBlendMode(render.BlendMultiply)
//	dc.Fill() // Future: will use multiply blend mode
