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
	"github.com/energye/gpui/gpu/hal"
	"github.com/energye/gpui/gpu/types"
	"github.com/energye/gpui/render"
	"github.com/energye/gpui/render/internal/stroke"
)

// FillPath queues a filled path for GPU rendering.
//
// path arrives in DEVICE space (Context bakes the user transform); matrix is
// the total user→device transform that produced it (render.Identity when
// unknown). Similarity matrices unbake geometry to user space and cache it
// transform-independently, with matrix applied in the vertex shader.
// Otherwise the path is used baked with identity.
// noteLinearFixedFunctionFallback records a paint that requested linear
// blending on a mode with only a fixed-function GPU path: the draw
// proceeds in the sRGB domain by design until the sRGB-target switch.
// The mode tables are re-checked here so the counter stays honest regardless
// of call site — advanced modes own the dual-tex linear path and never count.
//
// The per-draw target view is authoritative when known. Public Context draws
// queue before FlushGPUWithView binds the target, so a nil View defers the
// decision to Flush, where the actual attachment format is known; counting at
// queue time would charge the previous frame's format.
func (rc *GPURenderContext) noteLinearFixedFunctionFallback(target render.GPURenderTarget, paint *render.Paint) {
	if !paintNeedsLinearFixedFunctionAccount(paint) {
		return
	}
	if target.View.IsNil() {
		rc.pendingLinearFixedReqs++
		return
	}
	rc.noteLinearFixedFunctionFallbackForTarget(paint, rc.isLinearTarget(target))
}

// paintNeedsLinearFixedFunctionAccount reports whether paint asks for linear
// blending on a fixed-function-only mode (advanced modes own the linear path).
func paintNeedsLinearFixedFunctionAccount(paint *render.Paint) bool {
	if paint == nil || paint.BlendSpace != render.BlendSpaceLinear {
		return false
	}
	return paintSupportsGPUFixedBlend(paint) && !paintSupportsGPUAdvancedBlend(paint)
}

func (rc *GPURenderContext) noteLinearFixedFunctionFallbackForTarget(paint *render.Paint, linearTarget bool) {
	// Opt-in linear target: hardware sRGB blending already runs in
	// linear light, so fixed-function modes no longer degrade.
	if linearTarget || !paintNeedsLinearFixedFunctionAccount(paint) {
		return
	}
	rc.shared.linearFixedFunctionFallbacks.Add(1)
}

// LinearFixedFunctionFallbacks reports how many fixed-function linear draws
// have been degraded to the encoded domain since the process started. Opt-in
// sRGB targets blend in linear light and never count. Read as a delta around
// a frame to attribute the count to that frame.
func (rc *GPURenderContext) LinearFixedFunctionFallbacks() int64 {
	if rc == nil || rc.shared == nil {
		return 0
	}
	return rc.shared.linearFixedFunctionFallbacks.Load()
}

// isLinearTarget reports whether the draw target is an opt-in sRGB/linear
// target. FillPath/StrokePath run before Flush sets rc.colorFormat, so the
// per-draw target view is the authoritative signal here.
func (rc *GPURenderContext) isLinearTarget(target render.GPURenderTarget) bool {
	if !target.View.IsNil() {
		if tv := unpackView(target.View); tv != nil {
			if tex := tv.Texture(); tex != nil {
				return isSRGBFormat(tex.Format())
			}
		}
	}
	return isSRGBFormat(colorFormatOr(rc.colorFormat))
}

func (rc *GPURenderContext) FillPath(target render.GPURenderTarget, path *render.Path, paint *render.Paint, matrix render.Matrix) error {
	// a user shader replaces the brush as the color source; clip, mask
	// and AA still apply through the coverage chain.
	if paint != nil && paint.Shader != nil {
		return rc.fillShaderAsImage(target, path, paint)
	}
	// paint-level filters take the filtered-paint path (content
	// raster → MaskFilter blur → ImageFilter graph → mask composite).
	if paint != nil && (len(paint.ImageFilter) > 0 || paint.MaskFilterRadius > 0) {
		return rc.fillPaintFilteredAsImage(target, path, paint)
	}
	// prefer cover-inline R8 (convex / stencil-then-cover) when MaskAware
	// texture is live. Advanced paints fall back to fillMaskedAsImage.
	if paint != nil && paint.MaskCoverage != nil {
		if rc.tryFillMaskedConvexInline(target, path, paint) {
			return nil
		}
		// Solid SourceOver + GPU mask: stencil-then-cover with cover-pass R8.
		// If the mask plane is not live yet (SetMask without MaskAware bind),
		// bootstrap via fillMaskedAsImage so SetMask+PushMaskLayer stays correct.
		if !(isGPUSolidPaint(paint) && paintUsesSourceOver(paint) && paintSupportsGPUFixedBlend(paint) && rc.shared.HasGPUMask()) {
			return rc.fillMaskedAsImage(target, path, paint)
		}
		// HasGPUMask but cover-inline failed: still force masked bootstrap.
		// Falling through to unmasked solid fill ignores SetMask (WithSetMask).
		return rc.fillMaskedAsImage(target, path, paint)
	}
	if !isGPUSolidPaint(paint) {
		// GPU-FIRST order (do not reorder / demote):
		//  1) advanced dual-tex GPU
		//  2) fillBrushNative: span/field/convex/pattern-rect GPU, then field×coverage / coverage+ColorAt GPU*
		//  3) fillBrushAsImage full software stage + GPU blit (GPU*)
		//  4) only if both fail → ErrFallbackToCPU (caller may pure-CPU)
		if paintSupportsGPUAdvancedBlend(paint) {
			return rc.fillAdvancedBlendAsImage(target, path, paint)
		}
		// native GPU gradient / image-pattern fill (no large-area ColorAt).
		// Reaching here without the advanced gate means a fixed-function
		// (SourceOver) domain: linear requests degrade until.
		rc.noteLinearFixedFunctionFallback(target, paint)
		if err := rc.fillBrushNative(target, path, paint); err == nil {
			return nil
		}
		return rc.fillBrushAsImage(target, path, paint)
	}
	if !paintSupportsGPUFixedBlend(paint) {
		if paintSupportsGPUAdvancedBlend(paint) {
			return rc.fillAdvancedBlendAsImage(target, path, paint)
		}
		return render.ErrFallbackToCPU
	}
	// solid fixed-function fills also participate in the linear-space
	// telemetry (the non-solid branch below already records its own). On an
	// opt-in sRGB target the helper returns without counting: hardware blend
	// is already linear.
	if isGPUSolidPaint(paint) {
		rc.noteLinearFixedFunctionFallback(target, paint)
	}
	if !rc.shared.gpuReady {
		rc.shared.mu.Lock()
		err := rc.shared.ensureGPU()
		rc.shared.mu.Unlock()
		if err != nil || !rc.shared.gpuReady {
			return render.ErrFallbackToCPU
		}
	}

	// when AA is off, snap path verts to device pixels.
	if !rc.antiAlias && path != nil {
		path = snapPathToPixelGrid(path)
	}

	rc.sceneStats.PathCount++
	rc.sceneStats.ShapeCount++

	// If in Compute mode, delegate to VelloAccelerator.
	if rc.pipelineMode == render.PipelineModeCompute {
		rc.shared.mu.Lock()
		va := rc.shared.velloAccel
		rc.shared.mu.Unlock()
		if va != nil && va.CanCompute() {
			va.SetAntiAlias(rc.antiAlias)
			return va.FillPath(target, path, paint)
		}
	}

	if err := rc.prepareTarget(target); err != nil {
		return err
	}

	color := getColorFromPaint(paint)
	premulR := float32(color.R * color.A)
	premulG := float32(color.G * color.A)
	premulB := float32(color.B * color.A)
	premulA := float32(color.A)

	// Try convex fast-path (NonZero fill rule only).
	// The convex renderer uses centroid fan tessellation without stencil buffer,
	// which is structurally equivalent to NonZero fill. For EvenOdd paths
	// (e.g., stroke-expanded ring outlines), the stencil-then-cover path below
	// must be used — it correctly implements EvenOdd via stencil bit inversion.
	// Skia Ganesh gates its convex fast-path on isSimpleFill() for the same reason.
	if paint.FillRule != render.FillRuleEvenOdd {
		var points []render.Point
		var ok bool
		if cache := rc.shared.ConvexPathCache(); cache != nil {
			points, ok = cache.GetOrClassify(path)
		} else {
			points, ok = extractConvexPolygon(path)
		}
		if ok {
			slogger().Debug("FillPath: convex fast-path", "points", len(points), "fillRule", paint.FillRule)
			cmd := ConvexDrawCommand{
				Points:    points,
				Color:     [4]float32{premulR, premulG, premulB, premulA},
				BlendMode: paintBlendMode(paint),
			}
			rc.QueueConvex(target, cmd)
			return nil
		}
	}

	// Skia-style analytic-AA fringe for stencil covers: coverage comes from
	// per-edge signed distance (continuous), independent of MSAA. MSAA
	// surfaces get both — hardware resolve smooths the fringe, the fringe
	// prevents 4-level MSAA stair-stepping on diagonals (transform text/path
	// edges). Depth-clipped and non-AA paths keep the binary cover.
	aaOff := !rc.antiAlias
	fr := paint.FillRule
	useAA := rc.antiAlias
	fanVerts, coverQuad, bandVerts, innerBandVerts, outMatrix, ok := rc.stencilTess(path, matrix, fr, aaOff, useAA)
	if !ok || len(fanVerts) == 0 {
		return nil
	}

	cmd := StencilPathCommand{
		Vertices:    fanVerts, // already owned copy from cache/miss path
		Matrix:      outMatrix,
		CoverQuad:   coverQuad,
		BandAA:      bandVerts,
		InnerBandAA: innerBandVerts,
		Color:       [4]float32{premulR, premulG, premulB, premulA},
		FillRule:    paint.FillRule,
		BlendMode:   paintBlendMode(paint),
	}
	rc.QueueStencil(target, cmd)
	return nil
}

// stencilTess resolves stencil-tier geometry for a device-space path with its
// total user→device matrix. fast path: similarity matrix → tessellate the
// unbaked user-space path (cache hits across pure-transform animation) and
// return matrix for the vertex shader; cover quad stays device-space.
// Fallback: baked path + identity (previous, bit-identical).
func (rc *GPURenderContext) stencilTess(path *render.Path, matrix render.Matrix, fr render.FillRule, aaOff, useAA bool) (fan []float32, quad [12]float32, ba, iba []float32, outMatrix render.Matrix, ok bool) {
	if path == nil || path.NumVerbs() == 0 {
		return nil, quad, nil, nil, render.Identity(), false
	}
	if s, similar := uniformSimilarityOK(matrix); similar {
		if inv, invertible := invertAffine(matrix); invertible {
			h := unbakedHash(path, inv)
			if cache := rc.shared.PathGeomCache(); cache != nil {
				v, _, ba, iba, cok := cache.GetOrTessellateAAKeyed(h, fr, aaOff, useAA, s, func() *render.Path {
					return unbakePath(path, inv)
				})
				if cok {
					return v, deviceCoverQuadFromBounds(path), ba, iba, matrix, true
				}
			}
			return rc.tessUser(unbakePath(path, inv), s, useAA, deviceCoverQuadFromBounds(path), matrix)
		}
	}
	// Fallback: baked device-space.
	if cache := rc.shared.PathGeomCache(); cache != nil {
		v, cq, ba, iba, cok := cache.GetOrTessellateAA(path, fr, aaOff, useAA)
		if cok {
			return v, cq, ba, iba, render.Identity(), true
		}
	}
	tess := acquireFanTessellator()
	defer releaseFanTessellator(tess)
	tess.TessellatePath(path)
	fv := tess.Vertices()
	if len(fv) == 0 {
		return nil, quad, nil, nil, render.Identity(), false
	}
	fanVerts := append([]float32(nil), fv...)
	cq := tess.CoverQuad()
	if useAA {
		tess.TessellateAA(path)
		ba = append([]float32(nil), tess.bandVerts...)
		iba = append([]float32(nil), tess.innerBandVerts...)
	}
	return fanVerts, cq, ba, iba, render.Identity(), true
}

// strokeSolidFastPathEligible reports whether a stroke can use the solid-only
// fillPathUser fast tail. Non-solid paints must go through FillPath so the
// gradient/image-pattern/custom brush is sampled per pixel; fillPathUser emits
// a single solid stencil command from getColorFromPaint.
func strokeSolidFastPathEligible(antiAlias bool, path, pathToStroke *render.Path, paint *render.Paint) bool {
	if paint == nil || !isGPUSolidPaint(paint) {
		return false
	}
	return antiAlias && pathToStroke == path && !paint.IsDashed() && !paint.HasPathEffect() && paint.MaskCoverage == nil
}

// StrokePath renders a stroked path by expanding to filled outline.
//
// path arrives in DEVICE space with the total user→device matrix (see
// FillPath). Similarity transforms expand the unbaked user-space path
// with a scale-corrected width, so expansion + tessellation hit cache across
// pure-transform animation. All other cases keep the baked behavior.
func (rc *GPURenderContext) StrokePath(target render.GPURenderTarget, path *render.Path, paint *render.Paint, matrix render.Matrix) error {
	// non-solid strokes expand to filled outlines then route through FillPath
	// (native gradient/pattern or bootstrap). Solid keeps fixed/advanced blend gates.
	if isGPUSolidPaint(paint) {
		if !paintSupportsGPUFixedBlend(paint) && !paintSupportsGPUAdvancedBlend(paint) {
			return render.ErrFallbackToCPU
		}
		// Solid stroke with a fixed-function mode: linear requests degrade to
		// the sRGB domain until the sRGB-target switch (advanced strokes
		// already went through the dual-tex linear path via FillPath).
		rc.noteLinearFixedFunctionFallback(target, paint)
	} else {
		// Non-solid: SourceOver bootstrap/native or advanced dual-tex only.
		if !paintUsesSourceOver(paint) && !paintSupportsGPUAdvancedBlend(paint) {
			return render.ErrFallbackToCPU
		}
	}

	rc.sceneStats.PathCount++
	rc.sceneStats.ShapeCount++

	// In PipelineModeCompute, delegate strokes to Vello compute pipeline.
	// Default (Auto) uses stencil-then-cover which handles target.View correctly.
	// Vello compute currently lacks GPU-direct output (writes to CPU pixmap only),
	// so broad routing breaks FlushGPUWithView — see TASK-GG-STROKE-REGRESSION-374.
	if rc.pipelineMode == render.PipelineModeCompute {
		rc.shared.mu.Lock()
		va := rc.shared.velloAccel
		rc.shared.mu.Unlock()
		if va != nil && va.CanCompute() {
			va.SetAntiAlias(rc.antiAlias)
			return va.StrokePath(target, path, paint)
		}
	}

	if path.NumVerbs() == 0 {
		return nil
	}

	// snap stroke geometry when AA disabled.
	pathToStroke := path
	if !rc.antiAlias {
		pathToStroke = snapPathToPixelGrid(path)
	}
	// Hairline / 1px axis-aligned strokes: snap to pixel centers so ink lands
	// on the intended device row/column (caret, HiDPI hairline).
	if shouldSnapHairline(paint) {
		pathToStroke = snapHairlineStrokePath(pathToStroke)
	}
	// Fast path gate: AA on, no snap applied, no dash, no mask, solid paint,
	// similarity matrix. Everything else keeps the baked device-space
	// expansion below. Masked strokes must keep the FillPath mask routing
	// (fillMaskedAsImage / cover-inline); the fast tail is stencil-only.
	fastStroke := strokeSolidFastPathEligible(rc.antiAlias, path, pathToStroke, paint)
	var userScale float64
	var userInv render.Matrix
	if fastStroke {
		var s float64
		var ok bool
		if s, ok = uniformSimilarityOK(matrix); !ok {
			fastStroke = false
		} else if inv, invertible := invertAffine(matrix); !invertible {
			fastStroke = false
		} else {
			userScale, userInv = s, inv
		}
	}
	var dashHash uint64
	if eff := paint.EffectivePathEffect(); eff != nil {
		// a path effect takes precedence over the convenience
		// Dash field (Skia's single effect slot). The transformed geometry is
		// cached under path+effect+scale; dashHash carries the effect hash so
		// the stroke geometry key distinguishes effects.
		transformScale := paint.TransformScale
		if transformScale <= 0 {
			transformScale = 1.0
		}
		dashHash = render.PathEffectHash(eff)
		if dc := rc.shared.DashGeomCache(); dc != nil {
			pathToStroke = dc.GetOrApplyEffect(pathToStroke, eff, transformScale)
		} else {
			out, ok := render.ScalePathEffect(eff, transformScale).FilterPath(pathToStroke)
			if !ok {
				out = nil
			}
			pathToStroke = out
		}
		if pathToStroke == nil || pathToStroke.NumVerbs() == 0 {
			return nil
		}
		// Stamp prototypes of Path1D/Path2D effects can carry conics (the
		// effect output inherits them from the prototype); the stroke
		// expander only consumes quads — reduce exactly like the CPU legs do
		// (this leg used to panic). Conic-free paths pass through
		// without a copy.
		pathToStroke = pathToStroke.ExpandConicsToQuads(0.1)
	} else if paint.IsDashed() {
		dash := paint.EffectiveDash()
		if dash != nil && dash.IsDashed() {
			transformScale := paint.TransformScale
			if transformScale <= 0 {
				transformScale = 1.0
			}
			dashHash = hashDash(dash)
			if dc := rc.shared.DashGeomCache(); dc != nil {
				pathToStroke = dc.GetOrApply(pathToStroke, dash, transformScale)
			} else {
				d := dash
				if transformScale > 1.0 {
					d = dash.Scale(transformScale)
				}
				pathToStroke = render.ApplyDash(pathToStroke, d)
			}
			if pathToStroke == nil || pathToStroke.NumVerbs() == 0 {
				return nil
			}
		}
	}

	// Fast path: key on the unbaked user-space hash with a scale-corrected
	// width, so expansion hits across pure-transform animation.
	skey := makeStrokeCacheKey(pathToStroke, paint, !rc.antiAlias, dashHash)
	if fastStroke {
		// Width quantized: per-frame rotation preserves the scale only up
		// to float64 rounding — unquantized bits would miss every frame.
		qw := quantizeScale(effectiveStrokeWidth(paint) / userScale)
		skey = makeStrokeCacheKeyHashed(unbakedHash(pathToStroke, userInv), qw,
			int(paint.EffectiveLineCap()), int(paint.EffectiveLineJoin()),
			paint.EffectiveMiterLimit(), 0, !rc.antiAlias)
	}
	var fillPath *render.Path
	if sc := rc.shared.StrokeGeomCache(); sc != nil {
		if cached, ok := sc.Get(skey); ok {
			fillPath = cached
		}
	}
	if fillPath == nil {
		expandPath := pathToStroke
		expandWidth := effectiveStrokeWidth(paint)
		if fastStroke {
			// Materialize user-space once per miss; hits never allocate.
			// Width uses the same quantized value as the key above.
			expandPath = unbakePath(pathToStroke, userInv)
			expandWidth = quantizeScale(expandWidth / userScale)
		}
		strokeVerbs := convertPathVerbsToStroke(expandPath.Verbs())
		style := stroke.Stroke{
			Width:      expandWidth,
			Cap:        stroke.LineCap(paint.EffectiveLineCap()),
			Join:       stroke.LineJoin(paint.EffectiveLineJoin()),
			MiterLimit: paint.EffectiveMiterLimit(),
		}
		expander := stroke.NewStrokeExpander(style)
		outVerbs, outCoords := expander.Expand(strokeVerbs, expandPath.Coords())
		if len(outVerbs) == 0 {
			return nil
		}
		fillPath = strokeResultToPath(outVerbs, outCoords)
		if sc := rc.shared.StrokeGeomCache(); sc != nil && fillPath != nil {
			sc.Put(skey, fillPath)
		}
	}

	// NonZero matches Skia stroke outlines:
	//   - Closed rings (round-rects, rects): reverse inner contour → hollow center.
	//   - Sharp open joins (check marks, polylines): solid ink at elbows.
	// EvenOdd punched holes at inner-pivot V-joins of open strokes (icon checks).
	// Note: #374 AMD Invert bug is avoided by IncrementWrap stencil; fill rule is
	// independent — NonZero uses Increment/Decrement wrap for winding.
	strokePaint := *paint
	strokePaint.FillRule = render.FillRuleNonZero
	if fastStroke {
		return rc.fillPathUser(target, fillPath, &strokePaint, matrix, userScale)
	}
	return rc.FillPath(target, fillPath, &strokePaint, render.Identity())
}

// fillPathUser fills an already user-space path with its total matrix.
// It is the solid-only fast-path tail used by StrokePath; non-solid paints
// must use FillPath so their brush is sampled per pixel.
func (rc *GPURenderContext) fillPathUser(target render.GPURenderTarget, rawPath *render.Path, paint *render.Paint, matrix render.Matrix, userScale float64) error {
	// This tail is solid-only by contract; non-solid strokes must use FillPath.
	if !isGPUSolidPaint(paint) {
		return render.ErrFallbackToCPU
	}
	if !rc.shared.gpuReady {
		rc.shared.mu.Lock()
		err := rc.shared.ensureGPU()
		rc.shared.mu.Unlock()
		if err != nil || !rc.shared.gpuReady {
			return render.ErrFallbackToCPU
		}
	}
	if err := rc.prepareTarget(target); err != nil {
		return err
	}
	color := getColorFromPaint(paint)
	fr := paint.FillRule
	useAA := rc.antiAlias
	var fanVerts []float32
	var bandVerts, innerBandVerts []float32
	if cache := rc.shared.PathGeomCache(); cache != nil {
		v, _, ba, iba, cok := cache.GetOrTessellateAAKeyed(hashPathContent(rawPath), fr, !useAA, useAA, userScale, func() *render.Path {
			return rawPath
		})
		if cok {
			fanVerts, bandVerts, innerBandVerts = v, ba, iba
		}
	}
	if fanVerts == nil {
		var ok bool
		fanVerts, bandVerts, innerBandVerts, ok = tessellateUser(rawPath, userScale, useAA)
		if !ok {
			return nil
		}
	}
	if len(fanVerts) == 0 {
		return nil
	}
	cmd := StencilPathCommand{
		Vertices:    fanVerts,
		Matrix:      matrix,
		CoverQuad:   deviceCoverQuadTransformed(rawPath, matrix),
		BandAA:      bandVerts,
		InnerBandAA: innerBandVerts,
		Color:       [4]float32{float32(color.R * color.A), float32(color.G * color.A), float32(color.B * color.A), float32(color.A)},
		FillRule:    fr,
		BlendMode:   paintBlendMode(paint),
	}
	rc.QueueStencil(target, cmd)
	return nil
}

// tessUser tessellates a user-space path with the scale rule
// (no cache): the stencilTess no-cache leg.
func (rc *GPURenderContext) tessUser(raw *render.Path, userScale float64, useAA bool, quad [12]float32, matrix render.Matrix) (fan []float32, outQuad [12]float32, ba, iba []float32, outMatrix render.Matrix, ok bool) {
	fan, ba, iba, ok = tessellateUser(raw, userScale, useAA)
	if !ok {
		return nil, quad, nil, nil, render.Identity(), false
	}
	return fan, quad, ba, iba, matrix, true
}

// tessellateUser tessellates raw in user space (scale rule, no cache).
// Pooled tessellator: results are copied out before release because queued
// commands outlive the call (QueueStencil keeps the slices).
func tessellateUser(raw *render.Path, userScale float64, useAA bool) (fan, ba, iba []float32, ok bool) {
	tess := acquireFanTessellator()
	defer releaseFanTessellator(tess)
	tess.SetUserScale(userScale)
	tess.TessellatePath(raw)
	fv := tess.Vertices()
	if len(fv) == 0 {
		return nil, nil, nil, false
	}
	fan = append([]float32(nil), fv...)
	if useAA {
		tess.TessellateAA(raw)
		ba = append([]float32(nil), tess.bandVerts...)
		iba = append([]float32(nil), tess.innerBandVerts...)
	}
	return fan, ba, iba, true
}

// FillShape accumulates a filled shape for batch dispatch.
func (rc *GPURenderContext) FillShape(target render.GPURenderTarget, shape render.DetectedShape, paint *render.Paint) error {
	// paint-level filters have no SDF shape path — the filtered-paint
	// branch in FillPath owns them (content raster → MaskFilter blur →
	// ImageFilter graph → composite). Letting the shape shortcut take a
	// filtered paint silently drops the filter and paints a hard edge.
	if paint != nil && (len(paint.ImageFilter) > 0 || paint.MaskFilterRadius > 0) {
		p := detectedShapeToPath(shape)
		if p == nil {
			return render.ErrFallbackToCPU
		}
		return rc.FillPath(target, p, paint, render.Identity())
	}
	// prefer SDF cover-inline R8 when MaskAware texture is live.
	if paint != nil && paint.MaskCoverage != nil {
		if rc.tryFillMaskedSDFInline(target, shape, paint) {
			return nil
		}
		pth := detectedShapeToPath(shape)
		if pth == nil {
			return render.ErrFallbackToCPU
		}
		return rc.fillMaskedAsImage(target, pth, paint)
	}

	rc.sceneStats.ShapeCount++

	if !isGPUSolidPaint(paint) {
		p := detectedShapeToPath(shape)
		if p == nil {
			return render.ErrFallbackToCPU
		}
		if err := rc.fillBrushNative(target, p, paint); err == nil {
			return nil
		}
		return rc.fillBrushAsImage(target, p, paint)
	}
	// SDF pipelines are SourceOver-only; PD / advanced modes route via FillPath.
	if !paintUsesSourceOver(paint) {
		p := detectedShapeToPath(shape)
		if p == nil {
			return render.ErrFallbackToCPU
		}
		// detectedShapeToPath rebuilds baked device-space geometry: identity.
		return rc.FillPath(target, p, paint, render.Identity())
	}
	if !rc.shared.gpuReady {
		// Match FillPath/text paths: lazy-init shared GPU before silent CPU fallback.
		rc.shared.mu.Lock()
		err := rc.shared.ensureGPU()
		rc.shared.mu.Unlock()
		if err != nil || !rc.shared.gpuReady {
			return rc.shared.cpuFallback.FillShape(target, shape, paint)
		}
	}

	// If in Compute mode, delegate to VelloAccelerator.
	if rc.pipelineMode == render.PipelineModeCompute {
		rc.shared.mu.Lock()
		va := rc.shared.velloAccel
		rc.shared.mu.Unlock()
		if va != nil && va.CanCompute() {
			va.SetAntiAlias(rc.antiAlias)
			return va.FillShape(target, shape, paint)
		}
	}

	// Fixed-function SourceOver on an encoded-domain target also degrades a
	// linear request (semi-transparent SourceOver is not gamma-invariant), and
	// this SDF shape path carries it instead of FillPath. Account it here so the
	// 13 fixed-function modes are all visible to the counter.
	rc.noteLinearFixedFunctionFallback(target, paint)
	return rc.QueueShape(target, shape, paint, false)
}

// StrokeShape accumulates a stroked shape for batch dispatch.
func (rc *GPURenderContext) StrokeShape(target render.GPURenderTarget, shape render.DetectedShape, paint *render.Paint) error {
	rc.sceneStats.ShapeCount++

	if !rc.shared.gpuReady {
		rc.shared.mu.Lock()
		err := rc.shared.ensureGPU()
		rc.shared.mu.Unlock()
		if err != nil || !rc.shared.gpuReady {
			return rc.shared.cpuFallback.StrokeShape(target, shape, paint)
		}
	}

	// dashed / non-SO / non-solid → geometric StrokePath (GPU expand+fill).
	// Thin solid SourceOver strokes (Ant 1px rings/borders) stay on SDF annular
	// coverage AA — expand+fill path produces hard edges that look non-Ant in
	// the window (CPU software AA in ui_ant_compare looked fine by comparison).
	// Floor matches CPU sdfMinStrokeWidth (1.0); sub-1px still expands.
	w := effectiveStrokeWidth(paint)
	if paint.HasPathEffect() || paint.IsDashed() || !paintUsesSourceOver(paint) || w < 1.0 || !isGPUSolidPaint(paint) {
		p := detectedShapeToPath(shape)
		if p == nil {
			return render.ErrFallbackToCPU
		}
		// Rebuilt baked geometry: identity.
		return rc.StrokePath(target, p, paint, render.Identity())
	}

	if rc.pipelineMode == render.PipelineModeCompute {
		rc.shared.mu.Lock()
		va := rc.shared.velloAccel
		rc.shared.mu.Unlock()
		if va != nil && va.CanCompute() {
			va.SetAntiAlias(rc.antiAlias)
			return va.StrokeShape(target, shape, paint)
		}
	}

	// Same accounting as FillShape: the SDF stroke path is fixed-function
	// SourceOver and degrades a linear request on a UNORM target.
	rc.noteLinearFixedFunctionFallback(target, paint)
	return rc.QueueShape(target, shape, paint, true)
}

// ensureLCDDestBase uploads the current CPU pixmap as a GPU base layer so
// two-pass LCD ClearType can blend against real destination colors.
// encodeSubmitReadbackGrouped always LoadOpClears the offscreen RT, so LCD
// must re-seed dest from the pixmap (ClearWithColor / prior readback) each
// flush when no other baseLayer is set.
// Returns a release func for the temporary texture/view (call after Flush render).
func (rc *GPURenderContext) ensureLCDDestBase(target render.GPURenderTarget, hasLCD bool) func() {
	if !hasLCD || rc.baseLayer != nil {
		return nil
	}
	tw, th := target.Width, target.Height
	if tw <= 0 || th <= 0 || len(target.Data) < tw*th*4 {
		return nil
	}
	device := rc.shared.Device()
	queue := rc.shared.Queue()
	if device == nil || queue == nil {
		return nil
	}
	tex, err := device.CreateTexture(&hal.TextureDescriptor{
		Label: "lcd_dest_base",
		Size: hal.Extent3D{
			Width: uint32(tw), Height: uint32(th), DepthOrArrayLayers: 1, //nolint:gosec
		},
		MipLevelCount: 1,
		SampleCount:   1,
		Dimension:     types.TextureDimension2D,
		Format:        types.TextureFormatRGBA8Unorm,
		Usage:         types.TextureUsageTextureBinding | types.TextureUsageCopyDst,
	})
	if err != nil {
		return nil
	}
	view, err := device.CreateTextureView(tex, &hal.TextureViewDescriptor{
		Label:         "lcd_dest_base_view",
		Format:        types.TextureFormatRGBA8Unorm,
		Dimension:     types.TextureViewDimension2D,
		Aspect:        types.TextureAspectAll,
		MipLevelCount: 1,
	})
	if err != nil {
		tex.Destroy()
		return nil
	}
	tight := uint32(tw * 4) //nolint:gosec
	aligned := alignTextureBytesPerRow(tight)
	upload := target.Data[:tw*th*4]
	if aligned != tight && th > 1 {
		padded := make([]byte, int(aligned)*th)
		for y := 0; y < th; y++ {
			copy(padded[y*int(aligned):y*int(aligned)+tw*4], upload[y*tw*4:(y+1)*tw*4])
		}
		upload = padded
	}
	if err := queue.WriteTexture(
		&hal.ImageCopyTexture{Texture: tex, MipLevel: 0},
		upload,
		&hal.ImageDataLayout{BytesPerRow: aligned, RowsPerImage: uint32(th)},        //nolint:gosec
		&hal.Extent3D{Width: uint32(tw), Height: uint32(th), DepthOrArrayLayers: 1}, //nolint:gosec
	); err != nil {
		view.Destroy()
		tex.Destroy()
		return nil
	}
	rc.baseLayer = &GPUTextureDrawCommand{
		View:           rc.viewToResView(packView(view)), //nolint:gosec
		DstX:           0,
		DstY:           0,
		DstW:           float32(tw),
		DstH:           float32(th),
		Opacity:        1,
		ViewportWidth:  uint32(tw), //nolint:gosec
		ViewportHeight: uint32(th), //nolint:gosec
	}
	return func() {
		view.Destroy()
		tex.Destroy()
	}
}
