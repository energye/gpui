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
	"sync/atomic"

	gpucontext "github.com/energye/gpui/gpu/context"
	"github.com/energye/gpui/render/internal/clip"
	"github.com/energye/gpui/render/text"
)

// Context is the main drawing context.
// It maintains a pixmap, current path, paint state, and transformation stack.
// Context implements io.Closer for proper resource cleanup.
//
// When deviceScale > 1.0 (HiDPI/Retina), the Context maintains a larger physical
// pixmap while exposing logical dimensions to user code. Drawing operations use
// logical coordinates; the Context applies a base scale transform transparently.
type Context struct {
	// Field groups by responsibility. Embedded (anonymous) structs keep every
	// field promoted, so all c.<field> accesses stay unchanged; the grouping
	// makes the 96-field state readable and keeps new fields in the right
	// home. Composite literals must name the group: &Context{contextCanvas: ...}.
	contextCanvas
	contextState
	contextLayerState
	contextMaskState
	contextDamageState
	contextTextState
	contextGPUState
	contextMiscState
}

// contextCanvas groups the Canvas fields of Context.
type contextCanvas struct {
	width    int // logical width (user-facing)
	height   int // logical height (user-facing)
	pixmap   *Pixmap
	renderer Renderer

	// HiDPI support.
	// atomic — the raster thread rewrites the scale at the present
	// boundary (SetDeviceScale) while UI-side readers (snapshot path,
	// diagnostics) load it concurrently. Plain float64 was a data race.
	deviceScale atomic.Uint64 // math.Float64bits: physical px per logical px (default 1.0)
}

// contextState groups the State fields of Context.
type contextState struct {
	// Current state
	path            *Path
	paint           *Paint
	face            text.Face       // Current font face for text drawing
	clipStack       *clip.ClipStack // Clipping stack
	gpuClipPath     *Path           // device-space clip path for GPU depth clipping (GPU-CLIP-003a)
	gpuClipFillRule FillRule        // fill rule of gpuClipPath (clip paths honor the paint fill rule)

	// Transform and state stack
	matrix         Matrix // user transform (starts as Identity, user-space only)
	deviceMatrix   Matrix // device scale transform (Identity when scale=1.0, NEVER modified by user)
	stack          []Matrix
	clipStackDepth []int // Tracks clip stack depth for each Push/Pop

	// Projection layer (coexistence form): a 4×4 map applied to
	// user coordinates BEFORE the 2×3 CTM. A pure affine lift folds into
	// totalMatrix (提升=与 CTM 合一 ⇒ 全链同语义); a projective matrix
	// can't be expressed as 2×3, so the image/quad/atlas chains map it per point
	// while paths/text/clip/misc take explicit stances with named counters.
	// Zero value = identity ⇒ every consumer runs its historic path
	// bit-identically. Push/Pop snapshot it together with the matrix
	// (Skia SkM44-style save/restore participation).
	// shadowCacheOwnerID ties cached shadow tiles to this Context so Close can
	// release them (process-wide cache; lazily assigned on first publish).
	shadowCacheOwnerID  uint64
	projection          Matrix4
	projectionActive    bool // true = projection differs from identity (zero value = inactive = identity)
	projectionStack     []Matrix4
	projClipDegrades    int // named census: clip degraded to path clip under projective projection
	projPathExpands     int // named census: path flattened+projected to device space
	projTextSkips       int // named census: text draws skipped under projective projection
	projGPUTexDegrades  int // named census: GPU-texture/video rect degraded to AABB under projective projection
	projBrushDegrades   int // named census: device-space brush bake skipped under projective projection
	projShadowDegrades  int // named census: shadow lift/blur scale computed on the 2×3 layer only
	projPatternDegrades int // named census: image pattern route used because the projection can't express the blend
	projInterpDegrades  int // named census: bicubic downgraded to bilinear (no perspective variant)
}

// contextLayerState groups the LayerState fields of Context.
type contextLayerState struct {
	// Layer support
	layerStack *layerStack // Layer stack for compositing
	basePixmap *Pixmap     // Base pixmap when layers are active

	// layerGPUReleases holds deferred GPU layer texture releases until after
	// Flush completes the DrawGPUTexture composite that samples them.
	layerGPUReleases []func()
}

// contextMaskState groups the MaskState fields of Context.
type contextMaskState struct {
	// Mask support
	mask      *Mask   // Current alpha mask
	maskStack []*Mask // Mask stack for Push/Pop

	// ApplyMask composite image cache: one premultiplied white RGBA buffer whose
	// alpha channel is the mask, reused across calls so the GPU image cache
	// keeps a stable texture key (content is re-uploaded in place only when the
	// mask bytes change). maskCompositeCopy shadows the bytes the buffer was
	// built from — catches mutations made directly through Mask.Data().
	maskComposite     *ImageBuf
	maskCompositeW    int
	maskCompositeH    int
	maskCompositeCopy []uint8

	// cached R8 plane for mask/difference clips (GPU MaskAware path).
	// Rebuilt when the clip stack content signature or user mask pointer
	// changes. A mutation counter is not enough: picture replay pushes and
	// pops the same viewport clip around every picture, and rebuilding the
	// full-surface mask each time was dominant cost.
	clipMaskGPU     *Mask
	clipMaskGPUGen  int // bumped on every clip stack mutation (debug/legacy)
	clipMaskGPUSig  uint64
	clipMaskGPUUser *Mask
}

// contextDamageState groups the DamageState fields of Context.
type contextDamageState struct {
	// Per-frame damage tracking (ADR-021 Level 1).
	// List of per-operation bounding boxes — NOT a single union rect.
	// Each Fill/Stroke adds its own rect. Passed as-is to PresentWithDamage
	// for per-rect OS blit. Merged to bounding box if count exceeds threshold.
	frameDamageRects      []image.Rectangle
	damageTrackingEnabled bool

	// offscreenPassDepth counts active offscreen recording sub-passes
	// (BeginOffscreenPass). While > 0, the surface clip must not leak into
	// the sub-pass stream (see resetGPUClipForPass).
	offscreenPassDepth int

	// passScratch / passMain / passRect implement the retained-record CPU
	// scratch swap (see context_pass_scratch.go). passMain != nil means a
	// swap is active and c.pixmap currently aliases passScratch.
	// passScratchDirty: set when a CPU-fallback draw lands in scratch
	// during a pass; Begin clears only then, Commit skips the
	// zero-scan/upload when unset. Stays set after an upload (content
	// present, needs clear before reuse).
	passScratch      *Pixmap
	passMain         *Pixmap
	passRect         image.Rectangle
	passScratchDirty bool

	// surfacePersistent is true when the present surface preserves its back
	// buffer across frames (hal.SurfacePersistentBackBuffer: GL FBO yes,
	// wgpu swapchain no). surfaceContentValid is true when the last present
	// left a complete frame in that back buffer; forced/resized/recovered
	// frames clear it so the next frame composites full before damage
	// scissoring (only the registration changes, not the present
	// contract).
	surfacePersistent   bool
	surfaceContentValid bool

	// compositeFullFrame records that THIS frame's scene composite ran
	// uncapped (gate inactive — every layer drew). The tracked damage
	// can still have holes (blit damage emission depends on per-entry state),
	// so the present must copy the full window; a partial scissored copy
	// would leave mid-scroll content in the window buffer (scroll ghost).
	// Set by the scene composite, consumed by PlanPresent, reset in
	// BeginFrame — raster-thread confined like surfaceContentValid.
	compositeFullFrame bool

	// composite surface (non-persistent surfaces, e.g. wgpu): the
	// render layer composites into a screen-sized offscreen it owns, with the
	// same carry semantics, then blits it onto the acquired swapchain
	// view. compositeSurfaceValid tracks that the composite surface holds a
	// complete frame; create/resize/recovery clear it so the next composite
	// re-seeds full. raster-thread confined like surfaceContentValid.
	compositeSurfaceValid bool

	// compositeSurfW/H is the PHYSICAL size the composite surface was last
	// created at (ensureCompositeSurface). A mismatch against the current
	// frame's physical size means the surface is about to be recreated —
	// undefined content under this frame's recording — so the composite must
	// run uncapped (compositeSurfaceStale).
	compositeSurfW int
	compositeSurfH int

	// After FlushGPUWithView* the latest pixels live on lastFlushedView; pixmap
	// may lag until Image/SavePNG/readback. viewContentAheadOfPixmap tracks that.
	viewContentAheadOfPixmap bool
	lastFlushedView          gpucontext.TextureView
	lastFlushedViewW         int
	lastFlushedViewH         int

	// midFrameNilFlush is set when FlushGPU (nil view) absorbed pending draws
	// into the pixmap. ApplyImageFilterGraph must seed from pixmap afterward
	// not treat remaining pending as the full surface.
	midFrameNilFlush bool

	// pixmapBaseContent is true when the CPU pixmap holds surface pixels that
	// pending GPU commands do not encode: a non-transparent Clear/ClearWithColor,
	// a CPU-rasterized draw, or a GPU readback into the pixmap. Zero-readback
	// GPU consumers (filter seed RT, effect publish RT) must upload this base
	// before replaying pending draws; otherwise their first pass clears it away.
	// Skia semantics: an image filter / effect layer sees the whole surface,
	// CPU- and GPU-rasterized content alike.
	pixmapBaseContent bool
}

// contextTextState groups the TextState fields of Context.
type contextTextState struct {
	// Text rendering
	textMode         TextMode               // text strategy selection (default: Auto)
	lcdLayout        LCDLayout              // LCD/ClearType layout (default None)
	textDecoration   TextDecoration         // underline/line-through/overline
	outlineExtractor *text.OutlineExtractor // lazy: for transform-aware text (Strategy B)
	glyphCache       *text.GlyphCache       // lazy: cached glyph outlines for drawStringAsOutlines
	colorRasterCache *text.ColorRasterCache // lazy: reused color RGBA cache for the CPU color fallback
}

// contextGPUState groups the GPUState fields of Context.
type contextGPUState struct {
	// Pipeline mode
	pipelineMode PipelineMode // GPU pipeline selection mode

	// cpuOnly pins this context to the software rasterizer even when a
	// global GPU accelerator exists (render.WithCPUOnly): offscreen rasters
	// that must be bit-identical across runs and backends.
	cpuOnly bool

	// Per-context GPU render context (isolated pending commands, clips, frame tracking).
	// Lazily created when GPURenderContextProvider is available.
	// Typed as gpuContextOps (defined in this package) to avoid circular import
	// with internal/gpu while maintaining type safety.
	//
	// gpuCtx is the active target context. baseGpuCtx owns the window/base
	// surface (configured MSAA, usually 4x); layerGpuCtx owns offscreen layer
	// surfaces (always 1x). Keeping two contexts means entering/leaving a layer
	// never mutates the base context's sample count or destroys its session.
	// This is the first step of the per-target sample policy: layers default to
	// 1x, the base keeps the configured MSAA.
	gpuCtx            gpuContextOps
	baseGpuCtx        gpuContextOps
	layerGpuCtx       gpuContextOps
	gpuFallbackWarned bool // true after first global fallback warning (avoid log spam)
	pathStats         RenderPathStats

	// GPU filter publish (zero-readback effect RT).
	// After ApplyBlur/ApplyImageFilterGraph on the GPU texture path, result
	// lives here for DrawGPUTexture compositing; pixmap is lazily materialised.
	filterGPUView        gpucontext.TextureView
	filterGPUW           int
	filterGPUH           int
	filterGPURelease     func()
	filterGPUReleasePrev func() // one-frame delayed free (present sampling)
	pixmapFilterStale    bool
	filterSrcScratch     []byte

	// Retained offscreen used as ApplyBlur GPU seed (no per-call CreateOffscreen).
	filterSrcView    gpucontext.TextureView
	filterSrcW       int
	filterSrcH       int
	filterSrcRelease func()

	// effectSurface: continuous effect offscreen (SetEffectSurface).
	// FlushGPU publishes into a pooled TextureBinding RT and attaches
	// filterGPUView for zero-readback DrawGPUTexture present; pixmap stays stale
	// until Export/Image materialize.
	effectSurface bool
}

// contextMiscState groups the MiscState fields of Context.
type contextMiscState struct {
	// pictureStack holds the in-flight nested-picture payloads of this
	// context (DrawPicture guard): cycle detection by payload
	// identity and a depth ceiling, both fail-closed on replay.
	pictureStack []Picture

	// pictureRefusals counts refused picture entries (cycles/over-depth).
	pictureRefusals int

	// Rasterizer mode
	rasterizerMode RasterizerMode // CPU rasterizer selection mode

	// Anti-aliasing
	antiAlias      bool   // anti-aliasing enabled (default: true)
	antiAliasStack []bool // Push/Pop stack for antiAlias state
	dither         bool   // ordered dither after resolve

	// Scratch for DrawVertices / DrawMesh (avoid per-call make on hot paths).
	vertDevScratch    []Point
	meshExpPosScratch []Point
	meshExpColScratch []RGBA
	meshSolidScratch  []RGBA

	// meshAlphaScratch holds vertex colors scaled by the paint alpha
	// Skia "paint alpha applied after the primitive color blend").
	meshAlphaScratch []RGBA

	// Lifecycle
	closed bool // Indicates whether Close has been called
}

// MarkCompositeFull records the frame's scene composite ran uncapped (every
// layer drew); PlanPresent promotes the present to the full window.
func (c *Context) MarkCompositeFull() {
	if c == nil {
		return
	}
	c.compositeFullFrame = true
}

// RenderPathStats counts how draw operations were routed for this Context.
type RenderPathStats struct {
	GPUOps                int    // ops successfully queued/executed on GPU path
	CPUFallbackOps        int    // ops that had a GPU path available but fell back to CPU
	LastCPUFallbackReason string // diagnostic: most recent fallback reason
	// FrameFlushes counts FlushGPU / FlushGPUWithView* invocations since the
	// last ResetRenderPathStats or BeginFrame.
	FrameFlushes int
	// BrushBootstrapOps counts ColorAt-stage → GPU blit fills (residual).
	// Not a hard cpu_fb — GPU still owns the composite; reason is explicit.
	BrushBootstrapOps        int
	LastBrushBootstrapReason string
	// StagedWriteOverlaps samples the backend upload guard at snapshot time
	// (cumulative per process): the number of uploads a drain collapsed onto
	// bytes an earlier staged write of the same window already covered. A
	// healthy run keeps it 0; non-zero means an upload window reused a buffer
	// region, so earlier command buffers read later bytes (merged-present
	// regression shape; see docs/RENDER_CPU_1PCT_REPLAY_PLAN.md §4).
	StagedWriteOverlaps int64
	// MaterialSkips counts draws refused by the quad-material leg
	// : CPU mode (no WGSL evaluator exists), sprite-level
	// perspective/projection combinations, behind-eye refusals routed here.
	// Deliberately NOT CPUFallbackOps — a refused material draw must never
	// repaint unmaterial'd pixels as a "fallback" (GPU-only contract).
	MaterialSkips int
	// ShaderBackendFails counts backend shader/pipeline compilation failures
	// (errors.Is ErrShaderBackendCompile) — gles first-draw
	// 等; the draw still falls to the CPU skip per the contract, this
	// counter just makes the failure observable.
	ShaderBackendFails int
	// LinearFixedFunctionFallbacks counts, process-wide, paints that requested
	// BlendSpaceLinear on a fixed-function mode whose target can only blend in
	// the encoded domain. Opt-in sRGB targets blend in linear light on the
	// hardware and do not count. Read it as a delta around a frame to
	// attribute the count to that frame.
	LinearFixedFunctionFallbacks int64
}
