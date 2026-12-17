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
	"fmt"
	"os"
	"sync"

	"github.com/energye/gpui/gpu/hal"
	"github.com/energye/gpui/gpu/types"
	"github.com/energye/gpui/render"
	"github.com/energye/gpui/render/internal/gpu/res"
)

// ScissorGroup holds a subset of draw commands that share the same scissor
// rect. During rendering, the scissor rect is applied before recording the
// group's draws, allowing multiple scissor states within a single render pass.
// This eliminates the need for multiple render pass submissions when clipping
// is used (e.g., scroll views, panels), reducing GPU utilization from ~45%
// to ~3% on Intel iGPUs.
type ScissorGroup struct {
	// Rect is the scissor rect in device pixels. nil means full framebuffer.
	Rect *[4]uint32

	// ClipRRect is the analytic RRect clip parameters for this group.
	// nil means no RRect clip (full rendering within scissor rect).
	ClipRRect *ClipParams

	// ClipPath is an arbitrary path for depth-based clipping (GPU-CLIP-003a).
	// When set, the path is fan-tessellated and rendered to the depth buffer
	// before any content draws. Content pipelines then test against the clip
	// depth so fragments only pass within the clip region.
	// nil means no depth clip (default). Independent of ClipRRect.
	ClipPath *render.Path

	// ClipFillRule is the fill rule of ClipPath (winding/even-odd). The
	// stencil phase always accumulates winding (a superset of even-odd), and
	// at sampleCount==1 the R8 coverage mask carries this rule so even-odd
	// holes are carved out of the winding region.
	ClipFillRule render.FillRule

	// ClipDepthLevel is the 1-based nesting level for depth clipping.
	// Level 0 means no depth clip. Level 1..255 maps to depth values
	// via clipDepthValue(). Nested clips use increasing levels.
	ClipDepthLevel uint32

	// Per-tier draw command subsets for this scissor state.
	SDFShapes          []SDFRenderShape
	ConvexCommands     []ConvexDrawCommand
	StencilPaths       []StencilPathCommand
	ImageCommands      []ImageDrawCommand
	GPUTextureCommands []GPUTextureDrawCommand
	TextBatches        []TextBatch
	GlyphMaskBatches   []GlyphMaskBatch
}

var (
	sessionSurfaceEncoderDesc = &hal.CommandEncoderDescriptor{Label: "session_surface_encoder"}
	sessionEncoderDesc        = &hal.CommandEncoderDescriptor{Label: "session_encoder"}
	sessionBlitEncoderDesc    = &hal.CommandEncoderDescriptor{Label: "session_blit_encoder"}
)

// SubmitPathStats records per-frame encode/submit CPU-path counters.
type SubmitPathStats struct {
	Groups          int
	EncodersCreated int
	Submits         int
	WriteBuffers    int
	WriteBytes      int64
	SingleGroupFast bool
	// CoalescedCBs is the number of command buffers in the last Submit call
	CoalescedCBs int
	// ErrorScopeErrors counts wgpu validation/device errors captured by the
	// per-submit error scope. Zero on healthy frames; >0 means a GPU-side
	// error was caught instead of crashing the process.
	ErrorScopeErrors int
}

// BatchDrawStats records per-tier draw/quad counts after coalescing.
// Draw counts are post-merge GPU draw calls; quad/shape counts are geometry units.
// imageUniformLastKey tracks last uploaded image/gpu-tex uniform.
type imageUniformLastKey struct {
	w, h      uint32
	opacity   float32
	srcLinear bool
	valid     bool
}

// gpuTexBGSlotCache holds up to 4 view→bind-group pairs for one uniform slot
// . Size matches filter publish free-list cadence. The key is the
// resolved native view identity — a texture rebuilt mid-frame resolves to a
// different view, invalidating the entry naturally.
type gpuTexBGSlotCache struct {
	entries [4]struct {
		view hal.TextureView
		bg   hal.BindGroup
	}
	next int // round-robin insert
}

type BatchDrawStats struct {
	ImageDraws  int
	ImageQuads  int
	GPUTexDraws int
	GPUTexQuads int
	TextDraws   int
	TextQuads   int
	GlyphDraws  int
	GlyphQuads  int
	SDFDraws    int
	SDFShapes   int
	ConvexDraws int
	ConvexCmds  int
}

// groupOffset tracks per-scissor-group ranges inside concatenated tier arrays.
type groupOffset struct {
	sdfStart, sdfCount         int
	convexStart, convexCount   int
	stencilStart, stencilCount int
	imageStart, imageCount     int
	gpuTexStart, gpuTexCount   int
	textStart, textCount       int
	glyphStart, glyphCount     int
}

// StencilPathCommand holds a path and paint for stencil-then-cover rendering
// within a unified render session. The vertices are pre-tessellated fan
// triangles from FanTessellator.
type StencilPathCommand struct {
	// Vertices holds fan-tessellated triangle vertices as x,y float32 pairs.
	// Every 6 consecutive floats form one triangle (3 vertices x 2 coords).
	// user-space coordinates; Matrix maps them to device pixels.
	Vertices []float32

	// Matrix maps Vertices (and BandAA/InnerBandAA) from user space to
	// device pixels. Identity = previous baked device-space behavior.
	Matrix render.Matrix

	// CoverQuad holds 6 vertices (12 floats) forming the path's bounding
	// rectangle for the cover pass. Always device-space (pre-placed).
	CoverQuad [12]float32

	// BandAA / InnerBandAA hold the analytic-AA fringe bands (sampleCount==1):
	// (x, y, signedEdgeDist) triples — exterior half (d ∈ [-aa, 0], SrcOver
	// before the cover) and interior half (d ∈ [0, +aa], Replace after the
	// cover). Empty → plain binary cover (4x MSAA, pattern/textured, AA off).
	BandAA      []float32
	InnerBandAA []float32

	// Color is the premultiplied RGBA fill color.
	Color [4]float32

	// FillRule determines inside/outside testing (NonZero or EvenOdd).
	FillRule render.FillRule

	// BlendMode selects cover-pass WebGPU blend state. Zero = SourceOver.
	BlendMode render.BlendMode

	// Textured cover (session-inline gradient/pattern).
	// Gradient: RampN > 0 → 1D ramp sample (modes 0–3).
	// Pattern: PatW > 0 → 2D image sample with inverse affine.
	// Neither set → solid Color cover (legacy).
	Ramp           []byte
	RampN          int
	TexP0X, TexP0Y float32
	TexP1X, TexP1Y float32
	TexInvLen2     float32
	TexTMin        float32
	TexInvSpan     float32
	TexMode        float32 // 0 linear, 1 radial, 2 sweep, 3 focal
	TexExtend      float32 // sweep tile: 0 pad, 1 repeat, 2 reflect (ExtendMode); ignored by other modes

	// ImagePattern session-inline (N2). Premul RGBA tile PatW×PatH.
	PatTile                   []byte
	PatW, PatH                int
	PatInvA, PatInvB, PatInvC float32
	PatInvD, PatInvE, PatInvF float32
	PatOpacity                float32
	PatClamp                  float32 // >0.5 clamp OOB transparent
}

const (
	// RenderModeOffscreen renders to offscreen textures and reads back to CPU.
	// Use this for standalone gg without a window. The session creates its own
	// resolve texture and copies pixels to a staging buffer for CPU readback.
	RenderModeOffscreen RenderMode = iota

	// RenderModeSurface renders directly to a provided surface texture view.
	// Use this when gg runs inside gogpu via ggcanvas. No readback occurs --
	// the MSAA color attachment resolves directly to the surface view.
	// This eliminates the GPU->CPU->GPU round-trip for windowed rendering.
	RenderModeSurface
)

// GPURenderSession manages a single frame's GPU rendering across all tiers.
// It owns shared MSAA color, stencil, and resolve textures, and executes
// all draw commands in a single render pass with pipeline switching.
//
// This is the central abstraction that unifies SDF shape rendering (Tier 1),
// convex polygon fast-path rendering (Tier 2a), stencil-then-cover path
// rendering (Tier 2b), and MSDF text rendering (Tier 4) into one GPU
// submission. Enterprise 2D engines (Skia Ganesh/Graphite, Flutter Impeller,
// Gio) use the same pattern: one render pass, multiple pipeline switches.
//
// The session supports two render modes:
//   - Offscreen (default): renders to an internal resolve texture, then reads
//     back pixels to CPU via staging buffer. Used for standalone render.
//   - Surface: renders directly to a caller-provided surface texture view.
//     No readback occurs. Used when gg runs inside gogpu (ggcanvas).
//
// Architecture:
//
//	GPURenderSession
//	  +-- Manages shared MSAA + stencil + resolve textures (via textureSet)
//	  +-- Holds references to SDFRenderPipeline, ConvexRenderer, StencilRenderer, MSDFTextPipeline
//	  +-- Encodes single render pass with pipeline switching
//	  +-- Single submit + fence wait
//	  +-- Single readback (offscreen) or resolve to surface (direct)
type GPURenderSession struct {
	device      hal.Device
	queue       hal.Queue
	sampleCount uint32 // MSAA sample count (4 or 1), from GPUShared

	// colorFormat is the render-pass color attachment format these pipelines are
	// built for. Zero means the historical BGRA8 session target; a float
	// target sets it before the pipelines are created.
	colorFormat types.TextureFormat

	// onTextureOOM is invoked when a session texture allocation fails with
	// GPU OOM after the built-in retry chain. The render context wires this
	// to GPUShared.RequestMSAADowngrade so the failure recovers as 1x
	// rendering instead of a permanently black window.
	onTextureOOM func()

	// Shared textures (MSAA 4x color + depth/stencil + 1x resolve), acquired
	// from the device-level surface cache (one trio per size/mode, strong
	// ref per owner).
	textures textureSet

	// surfaceCache is the device-level trio cache this session acquires
	// from. Production sessions receive GPUShared's cache; standalone
	// sessions own one. ownsSurfaceCache marks the self-owned case so
	// Destroy releases the pool instead of only this window's ref.
	surfaceCache     *surfaceCache
	ownsSurfaceCache bool

	// resReg is the device-level resource registry shared by every window
	// session on this device (Skia GrContext: one cache, N surfaces). resOwner
	// scopes this session's entries so Destroy drops exactly them; other
	// windows' bookkeeping is untouched.
	resReg   *res.Registry
	resOwner res.Owner

	// pendingViewRetires holds the strong refs registered by viewToResView /
	// ResolveCommandView (transient command views). They are released and
	// retired at the next frame boundary (BeginFrame / readback sync point),
	// once the commands referencing them have completed — never immediately,
	// because a destroyed view must not be seen by in-flight command buffers.
	pendingViewRetires []res.Ref

	// Submission tracks in-flight resources until the GPU finishes the
	// submission. SubmitDone fires at the existing sync points
	// (BeginFrame vsync/drainQueue; readback Map), never blocking the frame.
	sub *res.Submission

	// direct is the device-level gate for the shared pools that submit their
	// own command buffers (filter graph, dual-tex blend). They share this
	// device but not this frame, so the session only serves as the pump: every
	// point where this session learns the GPU caught up also lets those pools
	// resolve their holds.
	direct *directSubmit
	// lastSubmissionIndex is the WGPUSubmissionIndex of the most recent
	// submit (diagnostics / future fence alignment).
	lastSubmissionIndex uint64

	// Shape pipelines may be injected from GPUShared (not owned) or created
	// lazily by ensurePipelines (owned). ownsShapePipelines tracks which.
	sdfPipeline        *SDFRenderPipeline
	convexRenderer     *ConvexRenderer
	stencilRenderer    *StencilRenderer
	ownsShapePipelines bool
	// skip ensurePipelines body when pipelines already match clip/mask layouts.
	pipelinesReady       bool
	pipelinesReadyClip   hal.BindGroupLayout
	pipelinesReadyMask   hal.BindGroupLayout
	lastEnsurePipelines  int // diagnostic: 0=skipped fast, 1=full ensure (last call)
	ensurePipelinesFastN uint64
	ensurePipelinesFullN uint64
	// reuse surface render-pass descriptor + attachments (no per-encode alloc).
	surfaceColorAtt [1]hal.RenderPassColorAttachment
	surfaceDSAtt    hal.RenderPassDepthStencilAttachment
	surfaceRPDesc   hal.RenderPassDescriptor
	surfaceRPInited bool
	imagePipeline   *TexturedQuadPipeline
	imageCache      *ImageCache
	textPipeline    *MSDFTextPipeline

	// Surface rendering mode fields. When surfaceView is non-nil, the session
	// renders directly to the surface instead of reading back to CPU.
	surfaceView   hal.TextureView
	surfaceWidth  uint32
	surfaceHeight uint32

	// Effective render target dimensions for the current frame (ADR-025).
	// Set at flush time from effectiveDimensions(). Used by text pipelines
	// (Tier 4/6) to compute ortho projection at flush time, not draw time.
	frameW, frameH int

	// Persistent per-frame GPU buffers (survive across frames).
	// Grow-only: reallocated only when data exceeds current capacity.
	sdfVertBuf    hal.Buffer
	sdfVertBufCap uint64
	sdfUniformBuf hal.Buffer
	sdfBindGroup  hal.BindGroup
	// skip vertex/uniform WriteBuffer when packed bytes match last upload
	// (image/stencil parity: content fingerprint, not rebuild).
	sdfVertLastHash  uint64
	sdfVertLastLen   int
	sdfVertLastValid bool
	sdfUniLastHash   uint64
	sdfUniLastLen    int
	sdfUniLastValid  bool
	// Convex vertex buffer ring:
	// WriteBuffer must not overwrite a buffer still referenced by an
	// unsubmitted leading CB (mid-frame layer RT fills). Ring size covers
	// several deferred layer flushes + present before a coalesced Submit.
	convexVertBufs    [4]hal.Buffer
	convexVertBufCaps [4]uint64
	convexVertSlot    int
	// Mid-frame layer/base flushes often re-upload identical
	// packed mesh/convex bytes into the next ring slot — skip WriteBuffer on hit.
	convexVertSlotHash [4]uint64
	convexVertSlotLen  [4]int
	deferredConvexUses int  // builds encoded into leadSubmitCBs since last Submit
	deferSurfaceSubmit bool // encode+enqueue instead of Queue.Submit
	// offscreenBlitTarget marks the flush target as an offscreen isolation RT
	// (layer / effect publish view) instead of the window surface. The
	// blit-only compositor clears offscreen targets transparent (Skia saveLayer
	// base semantics); surface targets keep the opaque black frame base.
	// Set by the renderer per flush (SetOffscreenBlitTarget), read by
	// encodeBlitOnlyPass / encodeBlitToEncoder.
	offscreenBlitTarget bool
	// index buffer ring for DrawIndexed mesh path.
	convexIndexBufs    [4]hal.Buffer
	convexIndexBufCaps [4]uint64
	convexIndexSlot    int
	convexIndexStaging []byte
	// per-ring-slot index content fingerprint. Topology often recurs
	// across layer/base/glow flushes; reuse a ring buffer whose payload hash
	// matches instead of thrashing WriteBuffer (and avoid full snap memcpy).
	convexIndexSlotHash [4]uint64
	convexIndexSlotLen  [4]int
	convexUniformBuf    hal.Buffer
	convexBindGroup     hal.BindGroup

	// Tier 3: Image textured quad persistent buffers.
	imageVertBuf    hal.Buffer
	imageVertBufCap uint64
	// single slab for all image uniforms (stride imageUniformSlotStride).
	// One WriteBuffer uploads every slot instead of N×80B native calls (atlas opacity).
	imageUniformSlab    hal.Buffer
	imageUniformSlabCap uint64 // bytes
	imageUniformSlots   int    // slots currently addressed in slab
	// Per-draw bind groups (pool, grows as needed); uniforms live in the slab.
	imageBindGroups []hal.BindGroup
	// Stable-key reuse: recreate bind groups only when texture/sampler changes.
	imageBGViews          []hal.TextureView
	imageBGSampler        []ImageSamplerKey
	imageVertexStaging    []byte
	imageUniformScratch   []byte
	imageDrawCallScratch  []imageDrawCall
	imageSliceDrawScratch []imageDrawCall
	// Perspective quads pack into their own 36-byte-stride
	// buffer so the historic affine buffer layout stays bit-identical.
	imagePerspStaging []byte

	// material-leg frame storage. Material quads pack into
	// their own 36-byte buffer (same vertex layout as perspective); the
	// engine per-draw block (transform + opacity, ImageUniforms bytes) rides
	// its own 256B-stride slab; per-slot bind groups mirror the image caches.
	materialVertBuf    hal.Buffer
	materialVertBufCap uint64
	// 后端拒收的模块 ⇒ 那一笔整笔不画（帧照活），两个计数由 Context 在
	// RenderPathStats 处取走折算成 MaterialSkips / ShaderBackendFails。
	matRefusalSkips int
	matRefusalFails int
	// matRejectAttempts = 真正打到设备的材质模块创建次数（含成功）。负面缓存失效时
	// 它会随帧数一起涨，是「不再每帧重试编译」唯一的可观察面。
	matRejectAttempts int
	// materialRefusedScratch 是 refused 的复用底（grow-only，与 scratchImageSeal 同款）。
	materialRefusedScratch []bool
	materialEngineSlab     hal.Buffer
	materialEngineSlabCap  uint64
	materialBindGroups     []hal.BindGroup // user @group(0) per material slot
	materialBGViews        []hal.TextureView
	materialBGSampler      []ImageSamplerKey
	materialBGSlotGens     []uint64        // SetImageAt slot generations cache key
	materialEngineBGs      []hal.BindGroup // @group(1) per material slot
	// Session-owned material pipeline cache: per-effect state
	// from the composed modules; standalone sessions never touch a GPUShared.
	userMaterial         materialCache
	imagePerspVertBuf    hal.Buffer
	imagePerspVertBufCap uint64
	// skip image uniform WriteBuffer when viewport/opacity unchanged.
	imageUniformLast []imageUniformLastKey
	// skip image vertex WriteBuffer when packed quads match last upload.
	imageVertLastHash  uint64
	imageVertLastLen   int
	imageVertLastValid bool
	// shrink hysteresis (same contract as the Tier 3b fields below)
	// last*Need is the previous frame's peak, calm* counts sustained tiny use.
	imgLastStagingNeed uint64
	imgLastVertNeed    uint64
	imgLastSlabNeed    uint64
	imgCalmStaging     int
	imgCalmVert        int
	imgCalmSlab        int
	coalesceTextOut    []TextBatch
	coalesceTextQuads  []TextQuad
	coalesceGlyphOut   []GlyphMaskBatch
	coalesceGlyphQuads []GlyphMaskQuad
	lastImageDrawCalls int
	lastImageQuads     int

	lastBatchStats BatchDrawStats
	// imageBatchCensus 是跨帧累计的合批账（①：窗要断言「N 张一段 → 1 次
	// draw」，单帧总数答不了这句）。同线程读写，与其它 session 计数一口径。
	imageBatchCensus imageBatchCensus

	lastSubmitStats SubmitPathStats
	// submitHalScratch converts the submit list for Queue.Submit without a
	// per-submit allocation (same elements, same order). Same-thread only
	// (raster/encode path), matching the other scratch* reuses above.
	submitHalScratch []hal.CommandBuffer
	// passLedger dedups identical binds within one pass (all tiers share
	// it; each tier's Draw invalidates). Bumped per pass via
	// BeginPassLedger; attached to the SDF tier at encode time.
	passLedger PassBindLedger
	// command buffers to prepend on next surface Submit (dual-tex multi).
	leadSubmitCBs   []hal.CommandBuffer
	leadSubmitClean []func()
	// submitLock serializes Queue.Submit + error-scope Push/Pop on the one
	// shared device (Flutter draws every view on one raster thread; our
	// windows run own pumps). Wired per flush from GPUShared.submitMu;
	// nil means single-window path, lock skipped. Leaf lock: never hold
	// session/mu state while acquiring it.
	submitLock *sync.Mutex

	clipBytesScratch    []byte
	uniformBytesScratch []byte
	scratchSDF          []SDFRenderShape
	scratchConvex       []ConvexDrawCommand
	scratchStencil      []StencilPathCommand
	scratchImage        []ImageDrawCommand
	scratchGPUTex       []GPUTextureDrawCommand
	scratchText         []TextBatch
	scratchGlyph        []GlyphMaskBatch
	scratchImageSeal    []bool
	scratchGroupOff     []groupOffset
	scratchGrpRes       []groupResources

	// Tier 4: MSDF text persistent buffers.
	textVertBuf    hal.Buffer
	textVertBufCap uint64
	textIdxBuf     hal.Buffer
	textIdxBufCap  uint64
	// skip vertex WriteBuffer when packed quads match last upload
	// (image/stencil parity: content fingerprint, not rebuild).
	textVertLastHash  uint64
	textVertLastLen   int
	textVertLastValid bool
	// Per-batch uniform buffers and bind groups (pool, grows as needed).
	// Uniforms ride one slab (imageUniformSlab parity): a single WriteBuffer
	// uploads every batch slot instead of N per-batch native calls; each
	// bind group addresses its slot by offset. textUniformBufs is retained
	// only for teardown of pre-slab buffers (no new ones are created).
	textUniformBufs []hal.Buffer
	textBindGroups  []hal.BindGroup
	// Single slab for all text batch uniforms (stride textUniformSlotStride).
	textUniformSlab      hal.Buffer
	textUniformSlabCap   uint64 // bytes
	textUniformSlots     int    // batch slots addressed in slab
	textUniformStaging   []byte
	textUniformLastHash  uint64
	textUniformLastLen   int
	textUniformLastValid bool
	// Stable view keys for text BG reuse — the same view-identity rule as
	// image (imageBGViews), glyph (glyphMaskBGViews), and gpuTex
	// (gpuTexBGSlotCache): a rebuilt texture resolves to a different view,
	// so view-pointer mismatch means rebuild the bind group. Atlas pages
	// are persistent (identity stable across uploads), so hits are the norm.
	textBGViews []hal.TextureView
	// MSDF atlas page views keyed by atlas index. Non-owning references —
	// textures are owned by GPUShared and shared across sessions; each batch
	// binds the page matching its AtlasIndex.
	textAtlasViews map[int]hal.TextureView
	// CPU staging reuse (dynamic HUD rewrites verts every frame).
	textQuadScratch      []TextQuad
	textVertStaging      []byte
	textIdxStaging       []byte
	textIdxUploadedQuads int

	// Tier 6: Glyph mask text persistent buffers.
	glyphMaskPipeline     *GlyphMaskPipeline
	glyphMaskVertBuf      hal.Buffer
	glyphMaskVertBufCap   uint64
	glyphMaskIdxBuf       hal.Buffer
	glyphMaskIdxBufCap    uint64
	glyphMaskUniformBufs  []hal.Buffer
	glyphMaskBindGroups   []hal.BindGroup
	glyphMaskBGViews      []hal.TextureView // stable atlas view keys for BG reuse
	glyphMaskBGIsLCD      []bool
	glyphMaskPendingViews []glyphMaskPendingView // deferred bind group creation
	// CPU staging reuse (avoid per-frame make for HUD/text quads).
	glyphMaskQuadScratch      []GlyphMaskQuad
	glyphMaskVertStaging      []byte
	glyphMaskIdxStaging       []byte
	glyphMaskIdxUploadedQuads int // skip index WriteBuffer when capacity already covers N

	// Tier 3b: GPU texture compositing persistent buffers.
	// Overlay and base layer use SEPARATE vertex buffers to prevent
	// base layer (full-screen quad) from overwriting overlay vertices.
	// Both use the same uniform/bind-group pools (indexed independently).
	gpuTexVertBuf        hal.Buffer // overlay GPU textures
	gpuTexVertBufCap     uint64
	gpuTexBaseVertBuf    hal.Buffer // base layer only (1 quad, never shares with overlays)
	gpuTexBaseVertBufCap uint64
	// single slab for all gpu-tex uniforms (stride imageUniformSlotStride).
	gpuTexUniformSlab    hal.Buffer
	gpuTexUniformSlabCap uint64
	gpuTexUniformSlots   int
	gpuTexUniformBufs    []hal.Buffer
	// per-poolIdx small view→BG ring. Filter promote ping-pongs publish
	// TextureViews; single last-view cache was a guaranteed miss every frame.
	gpuTexBGCaches        []gpuTexBGSlotCache
	gpuTexVertexStaging   []byte
	gpuTexUniformScratch  []byte
	gpuTexDrawCallScratch []imageDrawCall
	// skip gpu-tex uniform WriteBuffer when viewport/opacity unchanged.
	gpuTexUniformLast []imageUniformLastKey
	// skip gpu-tex vertex WriteBuffer when packed quads match last upload
	// (base and overlay tracked separately).
	gpuTexVertLastHash      uint64
	gpuTexVertLastLen       int
	gpuTexVertLastValid     bool
	gpuTexBaseVertLastHash  uint64
	gpuTexBaseVertLastLen   int
	gpuTexBaseVertLastValid bool

	// shrink hysteresis: the texture buffers above only ever grow
	// (a closed heavy window's peak pins megabytes for the process
	// lifetime). last*Need records the previous frame's peak need — reset
	// every BeginFrame after the shrink check, refilled by flushes below;
	// calm* counts consecutive frames with need < cap/4. At
	// texShrinkCalmFrames the buffer is retired and lazily recreated at
	// exact need by the grow path.
	texLastStagingNeed uint64
	texLastVertNeed    uint64
	texLastBaseNeed    uint64
	texLastSlabNeed    uint64
	texCalmStaging     int
	texCalmVert        int
	texCalmBase        int
	texCalmSlab        int

	// Bind groups pending release — deferred until after command buffer submit.
	// WebGPU requires bind groups to be alive at submit time.
	// Skia Graphite pattern: batch-release after GPU completion.
	pendingBindGroupRelease []hal.BindGroup

	// Depth clip pipeline (GPU-CLIP-003a): fan-tessellated clip path rendered
	// to depth buffer before content draws. Lazily created on first use.
	depthClipPipeline *DepthClipPipeline

	// Stencil buffers are per-path, so we keep a pool of reusable buffer sets.
	stencilBufPool []*stencilCoverBuffers

	// Pre-allocated CPU staging slices for vertex data generation.
	sdfVertexStaging    []byte
	convexVertexStaging []byte

	// Last written convex/sdf viewport uniforms (skip Queue.WriteBuffer when unchanged).
	convexUniformW, convexUniformH uint32
	convexUniformAA                bool
	convexUniformValid             bool
	sdfUniformW, sdfUniformH       uint32
	sdfUniformAA                   bool
	sdfUniformValid                bool
	// +sticky marks (per pool index): fan vertex fingerprints skip
	// WriteBuffer for identical packed bytes; the stencil uniform compares
	// per-entry inside StencilRenderer (lastStencilUni).
	stencilFanLastHash []uint64
	stencilFanLastLen  []int
	// Stencil fill uniform slab: one WriteBuffer uploads every path's
	// viewport+matrix+color instead of N per-entry uploads (same pattern as
	// imageUniformSlab). Applies to all paths (stencil fill is identical
	// for plain/textured/pattern covers); only the cover side keeps
	// per-entry buffers.
	stencilUniSlab       hal.Buffer
	stencilUniSlabCap    uint64 // bytes
	stencilUniSlots      int    // slots currently addressed in slab
	stencilUniBindGroups []hal.BindGroup
	stencilUniScratch    []byte
	stencilUniLast       [][]byte // last packed bytes per slot (any-changed check)
	stencilUniBGEpoch    uint64   // sr.pipelineEpoch when slab BGs were built
	// Stencil vertex slab: fan (vec2) + bands (vec3) packed contiguously,
	// one upload per frame; draws bind with byte offsets. 4B alignment
	// suffices for vertex input (no 256B padding unlike uniforms).
	stencilVertSlab    hal.Buffer
	stencilVertSlabCap uint64 // bytes
	// stencilVertOld keeps replaced vertex slabs alive until session Destroy:
	// stencil entries cache slab views across frames, so retiring the old slab
	// at SubmitDone can leave a later frame's entry drawing a destroyed buffer
	// (gwgpu rate audit second snapshot: stencil_vert_slab id=0 →
	// SIGSEGV in glDrawArrays). Session lifetime bounds the growth history.
	stencilVertOld     []hal.Buffer
	stencilVertScratch []byte
	// stencilSpanScratch stages the pack spans (path idx + kind + view) so
	// the per-flush span list isn't regrown every frame. Same-thread only
	// (raster/encode path), matching the other scratch* reuses above.
	stencilSpanScratch []spanEntry

	// In-flight command buffers from the previous frame. Freed at the
	// start of the next frame, when VSync guarantees the GPU is done.
	// A slice is used instead of a single pointer because multiple
	// FlushGPUWithView calls per frame (e.g., render to offscreen then
	// composite to swapchain) each produce a separate command buffer.
	// Freeing a command buffer while the GPU is still executing it causes
	// vkResetCommandPool on an in-flight pool — undefined behavior that
	// manifests as trail artifacts (stale MSAA resolve content).
	prevCmdBufs []hal.CommandBuffer
	// lastSubmitUsedSurface is true when the last retained CB targeted a
	// surface/swapchain view (present/vsync is the completion barrier).
	// When false (offscreen readback), BeginFrame must drainQueue before free.
	lastSubmitUsedSurface bool

	// frameRendered tracks whether at least one render pass has been
	// submitted to the surface in the current frame. When true, subsequent
	// render passes use LoadOpLoad instead of LoadOpClear to preserve
	// previously drawn content. This handles mid-frame flushes caused by
	// CPU fallback operations (e.g., DrawImage between GPU draws).
	//
	// Reset by BeginFrame() at the start of each frame, or when the
	// active view changes (different Context targets different view).
	// Only relevant in surface mode — offscreen mode composites via
	// Porter-Duff "over" during readback, so LoadOpClear is always safe.
	frameRendered bool

	// lastCompositeFullReason explains the last surface composite decision:
	// "" = damage-scissored, "fresh_target" = target not known to hold a full
	// previous composite, "msaa" = damage dropped for sampleCount>1,
	// "no_damage" = no damage rects, "readback" = no surface view. It is a
	// observation only; it never changes encoding.
	lastCompositeFullReason string

	// antiAlias determines SDF coverage computation mode.
	// When true (default), smoothstep produces smooth edges.
	// When false, binary step produces aliased edges.
	antiAlias bool

	// lastView tracks the most recent per-pass view used for rendering.
	// When the view changes between Flush calls (e.g., two render.Context
	// instances rendering to different targets), frameRendered is reset
	// so the new view gets a LoadOpClear on its first render pass.
	lastView hal.TextureView

	// colorContentViews holds views whose color content was uploaded
	// out-of-band (backdrop snapshot seed / filter reseed) before their first
	// pass this frame. Those passes must load instead of clear, otherwise the
	// seed is wiped and backdrop layers composite empty content (present-only
	// black while the CPU pixmap snapshot stays correct).
	colorContentViews []hal.TextureView

	// renderedViews tracks every view that already had a pass this frame.
	// lastView only remembers the most recent one; a nested backdrop leaves the
	// enclosing layer RT, renders the inner RT, then returns — treating the
	// return as a fresh view cleared the outer layer's content (green band
	// vanished under the nested backdrop).
	renderedViews []hal.TextureView

	// surfaceCarryViews tracks views registered by MarkSurfaceContent: their
	// COLOR holds the previous frame's complete composite, but their STENCIL is
	// transient per pass. The first pass of the frame must load color and clear
	// stencil — loading a cross-frame stencil feeds stale winding bits into
	// stencil-then-cover and fills vector shapes to their bounding box.
	surfaceCarryViews []hal.TextureView

	// persistentContentViews tracks OFFSCREEN **present targets** whose content
	// survives frame boundaries (offscreen textures are not swapchain-rotated;
	// their pixels stay valid until explicitly destroyed). BeginFrame keeps
	// these in renderedViews/colorContentViews so damage-scissor LoadOpLoad
	// loads the real previous content instead of undefined fresh-view garbage
	// (offscreen 损伤呈现被 fresh-view 保护误判为全量).
	//
	// ONLY the present target belongs here. Layer/effect RTs also live in
	// offscreen views, but their passes are re-recorded every frame and MUST
	// start from LoadOpClear — pre-marking them makes the pass LOAD the previous
	// frame's layer pixels and blend the new draw on top (backdrop band
	// darkening, the same class as"surface carry leaked into layer
	// views"). presentTargetView below pins the one view a frame may persist.
	persistentContentViews []hal.TextureView

	// presentTargetView is this flush's presentation target (set around the
	// main RenderFrameGrouped call). markViewRendered persists a view only when
	// it IS that target, so nested layer-RT passes inside the same flush can
	// never leak into persistentContentViews.
	presentTargetView hal.TextureView

	// dbgFrame is a diagnostic frame counter used by debug-level traces.
	dbgFrame uint64

	// scissorRect holds the current scissor rect in device pixels.
	// When non-nil, all draw commands are clipped to this rectangle.
	// nil means full framebuffer (default, no clipping).
	scissorRect *[4]uint32

	// RRect clip bind group infrastructure.
	// clip bind group layout at @group(1) @binding(0). A no-clip bind group
	// (clip_enabled=0.0) is created once and reused for groups without RRect clip.
	// Layouts are borrowed from GPUShared for window sessions (owned=false:
	// never destroy) and created per-session for session-owned pipelines
	// (effect offscreens, rasterAtlas fallback; owned=true).
	clipBindLayout   hal.BindGroupLayout
	clipLayoutOwned  bool
	noClipUniformBuf hal.Buffer
	noClipBindGroup  hal.BindGroup

	maskBindLayout  hal.BindGroupLayout // borrowed-shared or session-owned (see above)
	maskLayoutOwned bool
	noMaskTex       hal.Texture
	noMaskView      hal.TextureView
	maskSampler     hal.Sampler
	noMaskUniform   hal.Buffer
	noMaskBindGroup hal.BindGroup
	maskUniform     hal.Buffer    // enabled=1
	maskBindGroup   hal.BindGroup // frame-active (noMask or real)
	maskBGOwned     bool          // true when maskBindGroup is not noMask
	// Pool of per-group clip uniform buffers and bind groups.
	clipUniformPool []hal.Buffer
	clipBindPool    []hal.BindGroup
	clipPoolUsed    int // number of pool entries used in current frame
}

// BeginFrame resets per-frame state. Call this at the start of each frame
// before any drawing operations. In surface mode, this ensures the first
// render pass clears the surface while subsequent mid-frame flushes
// preserve previously drawn content (LoadOpLoad instead of LoadOpClear).
//
// For offscreen mode this is a no-op — offscreen readback composites via
// Porter-Duff "over", so LoadOpClear is always safe there.
func (s *GPURenderSession) BeginFrame() {
	// Free all command buffers from the previous frame.
	// This MUST happen at frame boundaries — not mid-frame — because
	// multiple FlushGPUWithView calls within a single frame produce
	// separate command buffers that may still be in-flight when the next
	// flush begins. Freeing them mid-frame would vkResetCommandPool on an
	// in-flight pool, causing undefined behavior (trail artifacts from
	// incomplete MSAA resolve).
	//
	// Surface mode: swapchain present usually provides a barrier; still drain
	// when buffers remain to avoid holding MSAA memory across many sizes.
	// Offscreen mode: there is no vsync/present barrier — always WaitIdle
	// before FreeCommandBuffer so session textures can be recreated safely.
	// never leave deferred leading CBs stranded across frames.
	if len(s.leadSubmitCBs) > 0 {
		_ = s.FlushLeadingSubmitsOnly()
	}
	// Free previous-frame CBs. Drain only when the last submit was offscreen
	// (no present/vsync barrier). Window path uses per-pass target.View without
	// SetSurfaceTarget; present already completed before the next BeginFrame.
	// GPUI_MEM_DRAIN=1 forces WaitIdle every frame (reclaim dig; costs FPS).
	forceDrain := false
	if v := os.Getenv("GPUI_MEM_DRAIN"); v == "1" || v == "true" {
		forceDrain = true
	}
	if len(s.prevCmdBufs) > 0 && (forceDrain || !s.lastSubmitUsedSurface) {
		s.drainQueue()
	}
	s.freePrevCmdBufs()
	s.lastSubmitUsedSurface = false
	// the previous frame's GPU work has completed at this point (vsync
	// barrier or the drainQueue above) — resolve the submission's in-flight
	// bookkeeping, which releases every resource retired by that frame's
	// rebuilds (textures, grow-only buffers, image-cache entries).
	if s.sub != nil {
		s.endSubmission()
	}
	// Transient command views registered last frame are now safe to retire:
	// the frame's submissions have completed (vsync barrier / drainQueue above).
	s.retirePendingViews()

	s.frameRendered = false
	s.lastView = nil
	s.lastCompositeFullReason = ""
	s.dbgFrame++
	s.colorContentViews = s.colorContentViews[:0]
	s.renderedViews = s.renderedViews[:0]
	s.surfaceCarryViews = s.surfaceCarryViews[:0]
	// Offscreen views keep cross-frame content: re-register them as
	// rendered+color-content so the fresh-view protection does not force a
	// full composite over a live damage scissor (发现第一/三件).
	for _, v := range s.persistentContentViews {
		s.renderedViews = append(s.renderedViews, v)
		s.colorContentViews = append(s.colorContentViews, v)
	}

	// converge grow-only staging/vertex/uniform buffers back down
	// after sustained low use (safe point: previous frame completed above).
	// Peak-need trackers reset for the new frame; flushes below refill them.
	s.maybeShrinkFrameBuffers()
	s.texLastStagingNeed, s.texLastVertNeed = 0, 0
	s.texLastBaseNeed, s.texLastSlabNeed = 0, 0
	s.imgLastStagingNeed, s.imgLastVertNeed, s.imgLastSlabNeed = 0, 0, 0
}

// buffer is retired. Long enough that scroll/zoom transients never
// trigger shrink churn; short enough that a closed heavy window's peak does
// not pin megabytes for the process lifetime.
const texShrinkCalmFrames = 120

// Shrink floors keep hysteresis from churning on trivial sizes.
const (
	texVertFloor = 6 * imageVertexStride      // one quad
	texSlabFloor = 8 * imageUniformSlotStride // grow-path minimum
)

// shrinkDue is the pure hysteresis core (testable without GPU): usage below
// a quarter of capacity sustains calm, anything else resets it.
func shrinkDue(capNow, need, floor uint64, calm int) (newCalm int, due bool) {
	if capNow <= floor {
		return 0, false
	}
	if need < capNow/4 {
		if calm+1 >= texShrinkCalmFrames {
			return 0, true
		}
		return calm + 1, false
	}
	return 0, false
}

// maybeShrinkFrameBuffers retires grow-only staging/vertex/uniform buffers
// idle for texShrinkCalmFrames on both the image and gpu-texture paths;
// the grow paths recreate them lazily at exact need.
// Runs at the BeginFrame safe point (previous frame completed, retire queue
// drained above). Correctness never depends on the buffers: retire defers
// the native release exactly like a mid-frame grow does.
func (s *GPURenderSession) maybeShrinkFrameBuffers() {
	if s == nil {
		return
	}
	calm, due := shrinkDue(uint64(cap(s.gpuTexVertexStaging)), s.texLastStagingNeed, 0, s.texCalmStaging) //nolint:gosec // cap() non-negative
	s.texCalmStaging = calm
	if due {
		s.gpuTexVertexStaging = nil
	}
	calm, due = shrinkDue(s.gpuTexVertBufCap, s.texLastVertNeed, texVertFloor, s.texCalmVert)
	s.texCalmVert = calm
	if due && s.gpuTexVertBuf != nil {
		s.RetireBuffer(s.gpuTexVertBuf)
		s.gpuTexVertBuf, s.gpuTexVertBufCap = nil, 0
		s.gpuTexVertLastValid = false
	}
	calm, due = shrinkDue(s.gpuTexBaseVertBufCap, s.texLastBaseNeed, texVertFloor, s.texCalmBase)
	s.texCalmBase = calm
	if due && s.gpuTexBaseVertBuf != nil {
		s.RetireBuffer(s.gpuTexBaseVertBuf)
		s.gpuTexBaseVertBuf, s.gpuTexBaseVertBufCap = nil, 0
		s.gpuTexBaseVertLastValid = false
	}
	calm, due = shrinkDue(s.gpuTexUniformSlabCap, s.texLastSlabNeed, texSlabFloor, s.texCalmSlab)
	s.texCalmSlab = calm
	if due && s.gpuTexUniformSlab != nil {
		s.RetireBuffer(s.gpuTexUniformSlab)
		s.gpuTexUniformSlab, s.gpuTexUniformSlabCap, s.gpuTexUniformSlots = nil, 0, 0
		// Offsets into the old slab die with it — same ring-drop as the
		// grow path above (BGs hold slab offsets).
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
	calm, due = shrinkDue(uint64(cap(s.imageVertexStaging)), s.imgLastStagingNeed, 0, s.imgCalmStaging) //nolint:gosec // cap() non-negative
	s.imgCalmStaging = calm
	if due {
		s.imageVertexStaging = nil
		// Perspective staging/buffer rides the same calm window
		// rare path, re-created on demand.
		s.imagePerspStaging = nil
		if s.imagePerspVertBuf != nil {
			s.RetireBuffer(s.imagePerspVertBuf)
			s.imagePerspVertBuf, s.imagePerspVertBufCap = nil, 0
		}
	}
	calm, due = shrinkDue(s.imageVertBufCap, s.imgLastVertNeed, texVertFloor, s.imgCalmVert)
	s.imgCalmVert = calm
	if due && s.imageVertBuf != nil {
		s.RetireBuffer(s.imageVertBuf)
		s.imageVertBuf, s.imageVertBufCap = nil, 0
		s.imageVertLastValid = false
	}
	calm, due = shrinkDue(s.imageUniformSlabCap, s.imgLastSlabNeed, texSlabFloor, s.imgCalmSlab)
	s.imgCalmSlab = calm
	if due && s.imageUniformSlab != nil {
		s.RetireBuffer(s.imageUniformSlab)
		s.imageUniformSlab, s.imageUniformSlabCap, s.imageUniformSlots = nil, 0, 0
		// Same ring-drop as the grow path above (bind groups hold slab offsets).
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
}

// RenderMode returns the current render mode based on whether a surface
// target has been set.
func (s *GPURenderSession) RenderMode() RenderMode {
	if s.surfaceView != nil {
		return RenderModeSurface
	}
	return RenderModeOffscreen
}

// EnsureTextures creates or recreates the shared MSAA color, depth/stencil,
// and resolve textures if the requested dimensions differ from the current
// size. If dimensions match and textures exist, this is a no-op.
//
// In surface mode, only MSAA and stencil textures are created -- the resolve
// texture is skipped because the surface view serves as the resolve target.
func (s *GPURenderSession) EnsureTextures(w, h uint32) error {
	if s.surfaceView != nil {
		return s.textures.ensureSurfaceTextures(s.device, w, h, "session", s.sampleCount)
	}
	return s.textures.ensureTextures(s.device, w, h, "session", s.sampleCount)
}

// RenderFrame renders all draw commands (SDF shapes + convex polygons +
// stencil paths + MSDF text + glyph mask text) in a single render pass.
// This is the main entry point for unified rendering.
//
// The render pass uses the shared textures with:
//   - MSAA color cleared to transparent black
//   - Stencil cleared to 0
//   - MSAA resolve to single-sample target
//   - Copy resolve to staging buffer for CPU readback (offscreen mode)
//
// Returns nil if all command slices are empty. Pipelines are lazily
// created on first use.
func (s *GPURenderSession) RenderFrame(
	target render.GPURenderTarget,
	sdfShapes []SDFRenderShape,
	convexCommands []ConvexDrawCommand,
	stencilPaths []StencilPathCommand,
	textBatches []TextBatch,
	glyphMaskBatches ...GlyphMaskBatch,
) error {
	if len(sdfShapes) == 0 && len(convexCommands) == 0 && len(stencilPaths) == 0 && len(textBatches) == 0 && len(glyphMaskBatches) == 0 {
		return nil
	}

	// Determine render target view: per-pass target.View takes priority
	// over session-level surfaceView (backward compat).
	activeView := s.resolveActiveView(target)

	slogger().Debug("RenderFrame",
		"sdf", len(sdfShapes), "convex", len(convexCommands),
		"stencil", len(stencilPaths), "text", len(textBatches),
		"glyphMask", len(glyphMaskBatches),
		"surface", activeView != nil)

	w, h := s.effectiveDimensions(target, activeView)
	slogger().Debug("RenderFrame dimensions",
		"target_w", target.Width, "target_h", target.Height,
		"effective_w", w, "effective_h", h,
		"surface", activeView != nil,
	)
	// Record the frame dimensions so flush-time ortho projection (Tier 4/6
	// text) divides by the real viewport size. Without this the glyph-mask /
	// MSDF ortho computed 2.0/0 and produced NaN/Inf clip positions, so text
	// vanished on the non-grouped path. RenderFrameGrouped already does this.
	s.frameW, s.frameH = int(w), int(h)
	if err := s.ensureTexturesForView(activeView, w, h); err != nil {
		if s.onTextureOOM != nil && render.IsGPUOutOfMemory(err) {
			s.onTextureOOM()
		}
		return fmt.Errorf("ensure textures: %w", err)
	}

	if err := s.ensureClipBindLayout(); err != nil {
		return fmt.Errorf("ensure clip bind layout: %w", err)
	}
	if err := s.ensurePipelines(); err != nil {
		return fmt.Errorf("ensure pipelines: %w", err)
	}
	if err := s.ensureStagePipelines(len(stencilPaths) > 0, false, false); err != nil {
		return err
	}

	// Build per-frame GPU resources using persistent buffers.
	var sdfResources *sdfFrameResources
	if len(sdfShapes) > 0 {
		var err error
		sdfResources, err = s.buildSDFResources(sdfShapes, w, h)
		if err != nil {
			return fmt.Errorf("build SDF resources: %w", err)
		}
	}

	var convexRes *convexFrameResources
	if len(convexCommands) > 0 {
		var err error
		convexRes, err = s.buildConvexResources(convexCommands, w, h)
		if err != nil {
			return fmt.Errorf("build convex resources: %w", err)
		}
	}

	stencilResources, err := s.buildStencilResourcesBatch(stencilPaths, w, h)
	if err != nil {
		return err
	}

	textRes, err := s.prepareTextResources(textBatches)
	if err != nil {
		return err
	}

	glyphMaskRes, err := s.prepareGlyphMaskResources(glyphMaskBatches)
	if err != nil {
		return err
	}

	if activeView != nil {
		return s.encodeSubmitSurface(activeView, w, h, sdfResources, sdfShapes, convexRes, stencilResources, stencilPaths, textRes, glyphMaskRes)
	}
	return s.encodeSubmitReadback(w, h, sdfResources, sdfShapes, convexRes, stencilResources, stencilPaths, textRes, glyphMaskRes, target)
}

// groupResources holds pre-built GPU resources for a single ScissorGroup.
type groupResources struct {
	scissorRect   *[4]uint32
	clipBindGroup hal.BindGroup
	depthClipRes  *DepthClipResources
	hasDepthClip  bool
	sdfRes        *sdfFrameResources
	sdfShapes     []SDFRenderShape
	convexRes     *convexFrameResources
	stencilRes    []*stencilCoverBuffers
	stencilPaths  []StencilPathCommand
	imageRes      *imageFrameResources
	gpuTexRes     *imageFrameResources // GPU-to-GPU texture compositing (same pipeline)
	textRes       *textFrameResources
	glyphMaskRes  *glyphMaskFrameResources
}

// RenderFrameGrouped renders multiple scissor groups in a single render pass.
// Each group's draw commands are rendered with the group's scissor rect applied,
// then the scissor is changed for the next group. This eliminates multiple
// render pass submissions when clipping is used.
//
// For frames with no scissor changes (single group with nil rect), this
// behaves identically to the original RenderFrame.
func (s *GPURenderSession) RenderFrameGrouped(target render.GPURenderTarget, groups []ScissorGroup, baseLayer *GPUTextureDrawCommand, sharedEncoder hal.CommandEncoder) error { //nolint:gocognit,gocyclo,cyclop,funlen,maintidx // sequential resource setup + group dispatch
	// deferred layer RT CBs share this session's MSAA/depth textures.
	// Drain them before encoding a new pass that reuses those attachments
	// (and before empty early-return) so advanced-blend Present never samples
	// an unsubmitted layer RT. Multiple layer fills still coalesce into one
	// Submit via leadSubmitCBs.
	//
	// fix: drain even while deferSurfaceSubmit is set. A deferred layer CB
	// bakes references to the SHARED staging buffers (sdf verts/uniforms, gpu-tex
	// slabs); queue.WriteBuffer from the NEXT layer's build overwrites them
	// before the deferred CB executes — its geometry then draws with the wrong
	// vertices inside its own damage scissor and resolves to an empty texture
	// (two SaveLayer groups per frame lost the first card; a single card never
	// triggered it). Draining here submits the previous layer pass while its
	// staging data is still intact.
	//
	// composite / ADR-017). Caller Finishes then submitWithLeading so layers +
	// dual-tex + blit stay one Queue.Submit. Draining here forced a mid-frame
	// Submit and left the composite CB alone (extra Finish/Submit tax on the layer path).
	if sharedEncoder == nil && len(s.leadSubmitCBs) > 0 {
		if err := s.FlushLeadingSubmitsOnly(); err != nil {
			return err
		}
	}
	if len(groups) == 0 && baseLayer == nil {
		return nil
	}

	// Check if all groups are empty.
	totalItems := 0
	for i := range groups {
		totalItems += len(groups[i].SDFShapes) + len(groups[i].ConvexCommands) + len(groups[i].StencilPaths) +
			len(groups[i].ImageCommands) + len(groups[i].GPUTextureCommands) + len(groups[i].TextBatches) + len(groups[i].GlyphMaskBatches)
	}
	if totalItems == 0 && baseLayer == nil {
		return nil
	}

	// Determine render target view: per-pass target.View takes priority
	// over session-level surfaceView (backward compat).
	activeView := s.resolveActiveView(target)

	w, h := s.effectiveDimensions(target, activeView)
	s.frameW, s.frameH = int(w), int(h)
	if err := s.ensureTexturesForView(activeView, w, h); err != nil {
		if s.onTextureOOM != nil && render.IsGPUOutOfMemory(err) {
			s.onTextureOOM()
		}
		return fmt.Errorf("ensure textures: %w", err)
	}
	if err := s.ensureClipBindLayout(); err != nil {
		return fmt.Errorf("ensure clip bind layout: %w", err)
	}
	if err := s.ensurePipelines(); err != nil {
		return fmt.Errorf("ensure pipelines: %w", err)
	}
	needStencil, needImage, needDepth := false, baseLayer != nil, false
	for i := range groups {
		if len(groups[i].StencilPaths) > 0 {
			needStencil = true
		}
		if len(groups[i].ImageCommands) > 0 || len(groups[i].GPUTextureCommands) > 0 {
			needImage = true
		}
		if groups[i].ClipPath != nil || groups[i].ClipDepthLevel > 0 {
			needDepth = true
		}
	}
	if err := s.ensureStagePipelines(needStencil, needImage, needDepth); err != nil {
		return err
	}
	// Reset clip pool usage for this frame.
	s.clipPoolUsed = 0
	s.lastSubmitStats = SubmitPathStats{Groups: len(groups)}
	s.lastBatchStats = BatchDrawStats{}

	// Concatenate all items across groups into combined arrays, tracking
	// per-group offsets. Resources are built ONCE from combined data to avoid
	// overwriting shared GPU buffers (vertex, index, uniform) — all build*
	// methods write to session-level shared buffers, so calling them per-group
	// would overwrite previous groups' data.
	//
	var allSDF []SDFRenderShape
	var allConvex []ConvexDrawCommand
	var allStencil []StencilPathCommand
	var allImage []ImageDrawCommand
	var allGPUTex []GPUTextureDrawCommand
	var allText []TextBatch
	var allGlyph []GlyphMaskBatch

	gOff := s.concatFrameGroups(groups, &allSDF, &allConvex, &allStencil, &allImage, &allGPUTex, &allText, &allGlyph)
	combinedSdfRes, combinedConvexRes, combinedStencilRes, combinedImageRes, combinedGPUTexRes, combinedTextRes, combinedGlyphRes, buildErr := s.buildFrameResources(groups, gOff, w, h, allSDF, allConvex, allStencil, allImage, allGPUTex, allText, allGlyph)
	if buildErr != nil {
		return buildErr
	}
	grpRes, grpErr := s.buildFrameGroupResources(groups, gOff, w, h, combinedSdfRes, combinedConvexRes, combinedStencilRes, combinedImageRes, combinedGPUTexRes, combinedTextRes, combinedGlyphRes, allSDF, allConvex, allStencil, allImage, allGPUTex, allText, allGlyph)
	if grpErr != nil {
		return grpErr
	}

	// GPU-CLIP-003a: ensure depth-clipped pipeline variants exist if any group
	// uses depth clipping. Created lazily on first use to avoid unnecessary
	// pipeline compilation when no depth clip is active.
	if s.hasAnyDepthClip(grpRes) {
		if err := s.ensureDepthClipPipelineVariants(); err != nil {
			slogger().Warn("depth clip pipeline variant creation failed", "err", err)
		}
	}

	var baseLayerRes *imageFrameResources
	if baseLayer != nil {
		res, err := s.buildGPUTextureResources([]GPUTextureDrawCommand{*baseLayer}, w, h, true, nil)
		if err != nil {
			slogger().Warn("base layer resource build failed", "err", err)
		} else {
			baseLayerRes = res
		}
	}

	// GPU-CLIP-003a: release per-group depth clip buffers after frame encoding.
	defer s.releaseDepthClipResources(grpRes)
	defer func() {
		s.releasePendingBindGroups()
	}()

	if activeView == nil {
		s.lastCompositeFullReason = "readback"
		return s.encodeSubmitReadbackGrouped(w, h, grpRes, target, baseLayerRes)
	}

	blitOnly := s.isBlitOnly(grpRes, baseLayerRes)
	hasDamage := len(target.DamageRects) > 0
	s.lastCompositeFullReason = compositeFullReason(int(s.sampleCount), hasDamage, s.viewRendered(activeView))

	// ADR-021 + flicker fix: damage scissoring is only correct when the
	// render pass PRESERVES the pixels outside the scissor. Two safe cases:
	//   - blit-only frames: LoadOpLoad whenever damage exists (see
	//     encodeBlitOnlyPass — swapchain images keep their previous frame);
	//   - sampleCount==1 grouped passes: they draw DIRECTLY to the view with
	//     StoreOp=Store and no resolve (colorAttachment), exactly like the
	//     blit path — so with damage rects present the color attachment must
	//     also LoadOpLoad. Previously these passes ran colorLoadOp=Clear every
	//     frame (frameRendered is reset per acquired swapchain view under
	//     FIFO) while groups were still damage-scissored/skipped → every
	//     steady retained frame cleared then repainted only the damaged
	//     bands, blanking static content for a frame ("稳态闪屏、拖拽
	//     resize 时正常": InFullRecovery forced full paints which hid it).
	// Unsafe case: real MSAA (sampleCount>1). The pass renders into msaaView
	// and resolves with StoreOp=DontCare, so previous swapchain content
	// cannot be loaded after the resolve — drop the damage plan entirely.
	//
	// round 2: LoadOpLoad alone is STILL wrong on a fresh swapchain view.
	// The swapchain hands out a NEW TextureView every present (FIFO
	// rotation), so `frameRendered` is false at frame start and the loaded
	// buffer content is whatever an OLD frame left there — stale or
	// undefined → flicker persists (user-verified). The blit path already
	// handles this correctly: fullSurface := !s.frameRendered forces a FULL
	// composite when the view is fresh ("swapchain image rotation with
	// per-frame views"). Mirror exactly that semantics here for grouped
	// may Load + damage-scissor. Dropping the rects also re-enables full
	// group scissors via applyGroupScissorWithDamageRects' empty-damage
	// branch.
	if !blitOnly && hasDamage && !(s.sampleCount == 1 && s.viewRendered(activeView)) {
		target.DamageRects = nil
	}
	slogger().Debug("PASS",
		"f", s.dbgFrame, "view", activeView, "w", w, "h", h,
		"vr", s.viewRendered(activeView), "carry", s.isSurfaceCarry(activeView),
		"color", s.hasColorContent(activeView), "hasDmg", hasDamage,
		"afterDmg", len(target.DamageRects), "blit", blitOnly, "sc", s.sampleCount)

	// ADR-017: shared encoder → record render pass without submit.
	if sharedEncoder != nil {
		if blitOnly {
			return s.encodeBlitToEncoder(sharedEncoder, activeView, w, h, grpRes, baseLayerRes, target.DamageRects)
		}
		return s.encodeToEncoder(sharedEncoder, activeView, w, h, grpRes, baseLayerRes, target.DamageRects)
	}

	if blitOnly {
		return s.encodeBlitOnlyPass(activeView, w, h, grpRes, baseLayerRes, target.DamageRects)
	}
	return s.encodeSubmitSurfaceGrouped(activeView, w, h, grpRes, baseLayerRes, target.DamageRects)
}

// Size returns the current shared texture dimensions.
func (s *GPURenderSession) Size() (uint32, uint32) {
	return s.textures.width, s.textures.height
}

// PurgeSurfaceTextures releases MSAA/depth/resolve and in-flight command
// buffers while keeping pipelines and the device binding (Skia freeGpuResources
// for surface-sized attachments). Safe while the window is unpresentable.
func (s *GPURenderSession) PurgeSurfaceTextures() {
	if s == nil {
		return
	}
	if s.device != nil && !s.device.IsLost() {
		s.drainQueue()
	}
	for _, cb := range s.leadSubmitCBs {
		if cb != nil {
			s.device.FreeCommandBuffer(cb)
		}
	}
	s.leadSubmitCBs = s.leadSubmitCBs[:0]
	for _, c := range s.leadSubmitClean {
		if c != nil {
			c()
		}
	}
	s.leadSubmitClean = s.leadSubmitClean[:0]
	s.deferredConvexUses = 0
	s.freePrevCmdBufs()
	s.textures.destroyTextures()
	// GPU drained above: resolve tracked submissions so anything retired by
	// this purge releases through the registry now, then drop every idle
	// surface trio (the old size-keyed stencil pool is part of this cache).
	// Without the purge an OOM retry leaves stale full-window trios pinned.
	if s.sub != nil {
		s.endSubmission()
	}
	s.surfaceCache.purgeIdle()
	s.surfaceView = nil
	s.surfaceWidth = 0
	s.surfaceHeight = 0
	s.lastView = nil
	s.frameRendered = false
	s.colorContentViews = s.colorContentViews[:0]
	s.renderedViews = s.renderedViews[:0]
}

func (s *GPURenderSession) Destroy() {
	// Always WaitIdle before releasing session-owned GPU memory.
	// prevCmdBufs may already be empty after BeginFrame freed them without a
	// present/vsync barrier (common on offscreen PresentFrame test paths); if we
	// skip the drain, MSAA/depth textures can still be referenced by in-flight
	// work and native VRAM is not reclaimed → "Not enough memory left" under
	// suite pressure.
	// After AutoRecover the session device may already be sticky-lost/released —
	// skip drain (would only return ErrReleased/ErrDeviceLost).
	if s.device != nil && !s.device.IsLost() {
		s.drainQueue()
	}
	// Always drop command buffer refs (holds device refcount / VRAM on this .so).
	// Leading (deferred) CBs first — not tracked in prevCmdBufs.
	for _, cb := range s.leadSubmitCBs {
		if cb != nil {
			s.device.FreeCommandBuffer(cb)
		}
	}
	s.leadSubmitCBs = s.leadSubmitCBs[:0]
	for _, c := range s.leadSubmitClean {
		if c != nil {
			c()
		}
	}
	s.leadSubmitClean = s.leadSubmitClean[:0]
	s.deferredConvexUses = 0
	s.freePrevCmdBufs()
	s.destroyPersistentBuffers()
	// Only destroy shape pipelines created by this session. Shared pipelines
	// injected via SetSDFPipeline/SetConvexRenderer/SetStencilRenderer are owned
	// by GPUShared and must survive Context.Close.
	if s.ownsShapePipelines {
		if s.sdfPipeline != nil {
			s.sdfPipeline.Destroy()
		}
		if s.convexRenderer != nil {
			s.convexRenderer.Destroy()
		}
		if s.stencilRenderer != nil {
			s.stencilRenderer.Destroy()
		}
	} else {
		// GPUShared-owned stencil/convex/SDF: shared pipelines embed the
		// shared clip/mask layouts, which outlive every window — nothing to
		// detach. A window close only drops this session's references (below)
		// and its own frame resources; the shared pipelines stay built
		// for the remaining windows (single shared context, N surfaces).
	}
	s.sdfPipeline = nil
	s.convexRenderer = nil
	s.stencilRenderer = nil
	s.ownsShapePipelines = false
	s.pipelinesReady = false
	s.pipelinesReadyClip = nil
	s.pipelinesReadyMask = nil
	// Text pipeline is always session-owned (ensureTextPipeline).
	if s.textPipeline != nil {
		s.textPipeline.Destroy()
		s.textPipeline = nil
	}
	s.textures.destroyTextures()
	// GPU drained above: resolve tracked submissions so anything retired during
	// teardown releases through the registry before it is dropped.
	if s.sub != nil {
		s.endSubmission()
	}
	// A session-owned cache holds no other window's trios: force-release its
	// pooled entries too. A shared cache keeps them for the remaining windows.
	if s.ownsSurfaceCache {
		s.surfaceCache.releaseAll()
	}
	// Drop this window's registry entries only: the registry is device-level and
	// other windows keep theirs (device-loss teardown goes through abandon →
	// InvalidateAll, not here).
	if s.resReg != nil {
		s.resOwner.ReleaseOwned()
		s.resReg = nil
		s.resOwner = res.Owner{}
	}
	s.surfaceView = nil
	s.surfaceWidth = 0
	s.surfaceHeight = 0
	s.lastView = nil
	s.colorContentViews = s.colorContentViews[:0]
	s.renderedViews = s.renderedViews[:0]
	// Keep device/queue so Destroy+EnsureTextures can re-create session resources
	// (TestRenderSessionDestroyAndRecreate; Context may rebuild targets on same device).
	// Callers that fully release the Device must still Release the Device separately.
}

// drainQueue waits for all prior GPU submissions to complete.
// Since the GPU queue is FIFO, WaitIdle guarantees all prior submissions are done.
func (s *GPURenderSession) drainQueue() {
	if err := s.device.WaitIdle(); err != nil {
		slogger().Warn("WaitIdle failed during queue drain", "err", err)
	}
}

func (s *GPURenderSession) destroyPersistentBuffers() { //nolint:gocyclo,cyclop,funlen,gocognit // sequential resource cleanup across 6 tiers
	if s.sdfBindGroup != nil {
		s.sdfBindGroup.Destroy()
		s.sdfBindGroup = nil
	}
	if s.sdfUniformBuf != nil {
		s.sdfUniformBuf.Destroy()
		s.sdfUniformBuf = nil
	}
	if s.sdfVertBuf != nil {
		s.sdfVertBuf.Destroy()
		s.sdfVertBuf = nil
		s.sdfVertBufCap = 0
	}
	s.sdfVertLastValid = false
	s.sdfUniLastValid = false
	if s.convexBindGroup != nil {
		s.convexBindGroup.Destroy()
		s.convexBindGroup = nil
	}
	if s.convexUniformBuf != nil {
		s.convexUniformBuf.Destroy()
		s.convexUniformBuf = nil
	}
	for i := range s.convexVertBufs {
		if s.convexVertBufs[i] != nil {
			s.convexVertBufs[i].Destroy()
			s.convexVertBufs[i] = nil
			s.convexVertBufCaps[i] = 0
		}
		s.convexVertSlotHash[i] = 0
		s.convexVertSlotLen[i] = 0
	}
	s.convexVertSlot = 0
	for i := range s.convexIndexBufs {
		if s.convexIndexBufs[i] != nil {
			s.convexIndexBufs[i].Destroy()
			s.convexIndexBufs[i] = nil
			s.convexIndexBufCaps[i] = 0
		}
	}
	s.convexIndexSlot = 0
	s.convexIndexSlotHash = [4]uint64{}
	s.convexIndexSlotLen = [4]int{}
	s.deferredConvexUses = 0
	s.deferSurfaceSubmit = false
	// Tier 3: Image per-draw pools.
	for i, bg := range s.imageBindGroups {
		if bg != nil {
			bg.Destroy()
			s.imageBindGroups[i] = nil
		}
	}
	s.imageBindGroups = nil
	s.imageBGViews = nil
	s.imageBGSampler = nil
	s.imageVertexStaging = nil
	s.imageUniformScratch = nil
	s.imagePerspStaging = nil
	if s.imagePerspVertBuf != nil {
		s.imagePerspVertBuf.Destroy()
		s.imagePerspVertBuf = nil
		s.imagePerspVertBufCap = 0
	}
	if s.imageUniformSlab != nil {
		s.imageUniformSlab.Destroy()
		s.imageUniformSlab = nil
		s.imageUniformSlabCap = 0
	}
	s.imageUniformSlots = 0
	s.imageUniformLast = nil
	s.imageVertLastHash = 0
	s.imageVertLastLen = 0
	s.imageVertLastValid = false
	// drop shrink hysteresis with the buffers.
	s.imgLastStagingNeed, s.imgLastVertNeed, s.imgLastSlabNeed = 0, 0, 0
	s.imgCalmStaging, s.imgCalmVert, s.imgCalmSlab = 0, 0, 0
	if s.imageVertBuf != nil {
		s.imageVertBuf.Destroy()
		s.imageVertBuf = nil
		s.imageVertBufCap = 0
	}
	// material-leg frame storage + per-effect pipeline cache.
	render.UnregisterShaderEffectEvictor(fmt.Sprintf("material-session-%p", s))
	for i := range s.materialBindGroups {
		if s.materialBindGroups[i] != nil {
			s.pendingBindGroupRelease = append(s.pendingBindGroupRelease, s.materialBindGroups[i])
			s.materialBindGroups[i] = nil
		}
	}
	for i := range s.materialEngineBGs {
		if s.materialEngineBGs[i] != nil {
			s.pendingBindGroupRelease = append(s.pendingBindGroupRelease, s.materialEngineBGs[i])
			s.materialEngineBGs[i] = nil
		}
	}
	s.materialBGViews = nil
	s.materialBGSampler = nil
	s.materialBGSlotGens = nil
	if s.materialVertBuf != nil {
		s.materialVertBuf.Destroy()
		s.materialVertBuf = nil
		s.materialVertBufCap = 0
	}
	if s.materialEngineSlab != nil {
		s.materialEngineSlab.Destroy()
		s.materialEngineSlab = nil
		s.materialEngineSlabCap = 0
	}
	s.userMaterial.destroyLocked()
	if s.imageCache != nil {
		s.imageCache.Destroy()
		s.imageCache = nil
	}
	if s.imagePipeline != nil {
		s.imagePipeline.Destroy()
		s.imagePipeline = nil
	}
	// Tier 3b: GPU texture compositing per-draw pools.
	for i := range s.gpuTexBGCaches {
		s.gpuTexBGCaches[i].releaseAll()
	}
	s.gpuTexBGCaches = nil
	s.gpuTexVertexStaging = nil
	s.gpuTexUniformScratch = nil
	s.releasePendingBindGroups()
	s.pendingBindGroupRelease = nil
	if s.gpuTexUniformSlab != nil {
		s.gpuTexUniformSlab.Destroy()
		s.gpuTexUniformSlab = nil
		s.gpuTexUniformSlabCap = 0
		s.gpuTexUniformSlots = 0
	}
	for _, buf := range s.gpuTexUniformBufs {
		if buf != nil {
			buf.Destroy()
		}
	}
	s.gpuTexUniformBufs = nil
	s.gpuTexUniformLast = nil
	s.gpuTexDrawCallScratch = nil
	s.gpuTexUniformScratch = nil
	s.gpuTexVertLastHash = 0
	s.gpuTexVertLastLen = 0
	s.gpuTexVertLastValid = false
	s.gpuTexBaseVertLastHash = 0
	s.gpuTexBaseVertLastLen = 0
	s.gpuTexBaseVertLastValid = false
	// drop shrink hysteresis with the buffers.
	s.texLastStagingNeed, s.texLastVertNeed = 0, 0
	s.texLastBaseNeed, s.texLastSlabNeed = 0, 0
	s.texCalmStaging, s.texCalmVert, s.texCalmBase, s.texCalmSlab = 0, 0, 0, 0
	if s.gpuTexVertBuf != nil {
		s.gpuTexVertBuf.Destroy()
		s.gpuTexVertBuf = nil
		s.gpuTexVertBufCap = 0
	}
	if s.gpuTexBaseVertBuf != nil {
		s.gpuTexBaseVertBuf.Destroy()
		s.gpuTexBaseVertBuf = nil
		s.gpuTexBaseVertBufCap = 0
	}
	// Tier 4: Text per-batch pools.
	for i, bg := range s.textBindGroups {
		if bg != nil {
			bg.Destroy()
			s.textBindGroups[i] = nil
		}
	}
	s.textBindGroups = nil
	s.textBGViews = nil
	for _, buf := range s.textUniformBufs {
		if buf != nil {
			buf.Destroy()
		}
	}
	s.textUniformBufs = nil
	if s.textUniformSlab != nil {
		s.textUniformSlab.Destroy()
		s.textUniformSlab = nil
		s.textUniformSlabCap = 0
	}
	s.textUniformSlots = 0
	s.textUniformLastValid = false
	if s.textIdxBuf != nil {
		s.textIdxBuf.Destroy()
		s.textIdxBuf = nil
		s.textIdxBufCap = 0
	}
	if s.textVertBuf != nil {
		s.textVertBuf.Destroy()
		s.textVertBuf = nil
		s.textVertBufCap = 0
	}
	s.textVertLastValid = false
	// Atlas textures are owned by GPUShared (shared across sessions).
	// Just clear refs, don't Release.
	s.textAtlasViews = nil
	// Tier 6: Glyph mask text per-batch pools.
	for i, bg := range s.glyphMaskBindGroups {
		if bg != nil {
			bg.Destroy()
			s.glyphMaskBindGroups[i] = nil
		}
	}
	s.glyphMaskBindGroups = nil
	// Views are owned by GlyphMaskEngine; only drop session cache keys.
	s.glyphMaskBGViews = nil
	s.glyphMaskBGIsLCD = nil
	s.glyphMaskPendingViews = nil
	for _, buf := range s.glyphMaskUniformBufs {
		if buf != nil {
			buf.Destroy()
		}
	}
	s.glyphMaskUniformBufs = nil
	if s.glyphMaskIdxBuf != nil {
		s.glyphMaskIdxBuf.Destroy()
		s.glyphMaskIdxBuf = nil
		s.glyphMaskIdxBufCap = 0
	}
	if s.glyphMaskVertBuf != nil {
		s.glyphMaskVertBuf.Destroy()
		s.glyphMaskVertBuf = nil
		s.glyphMaskVertBufCap = 0
	}
	if s.glyphMaskPipeline != nil {
		s.glyphMaskPipeline.Destroy()
		s.glyphMaskPipeline = nil
	}
	if s.depthClipPipeline != nil {
		s.depthClipPipeline.Destroy()
		s.depthClipPipeline = nil
	}
	for _, b := range s.stencilBufPool {
		b.destroy()
	}
	s.stencilBufPool = s.stencilBufPool[:0]
	// Stencil fill uniform slab (session-owned; entries never hold it).
	for i, bg := range s.stencilUniBindGroups {
		if bg != nil {
			bg.Destroy()
			s.stencilUniBindGroups[i] = nil
		}
	}
	s.stencilUniBindGroups = nil
	if s.stencilUniSlab != nil {
		s.stencilUniSlab.Destroy()
		s.stencilUniSlab = nil
		s.stencilUniSlabCap = 0
	}
	s.stencilUniSlots = 0
	s.stencilUniScratch = nil
	s.stencilUniLast = nil
	// Stencil vertex slab (session-owned; entries hold views only).
	if s.stencilVertSlab != nil {
		s.stencilVertSlab.Destroy()
		s.stencilVertSlab = nil
		s.stencilVertSlabCap = 0
	}
	for _, b := range s.stencilVertOld {
		if b != nil {
			b.Destroy()
		}
	}
	s.stencilVertOld = nil
	s.stencilVertScratch = nil

	// Clip bind group pool.
	for i, bg := range s.clipBindPool {
		if bg != nil {
			bg.Destroy()
			s.clipBindPool[i] = nil
		}
	}
	s.clipBindPool = nil
	for _, buf := range s.clipUniformPool {
		if buf != nil {
			buf.Destroy()
		}
	}
	s.clipUniformPool = nil
	s.clipPoolUsed = 0
	if s.noClipBindGroup != nil {
		s.noClipBindGroup.Destroy()
		s.noClipBindGroup = nil
	}
	if s.noClipUniformBuf != nil {
		s.noClipUniformBuf.Destroy()
		s.noClipUniformBuf = nil
	}
	s.releaseMaskResources()
	if s.clipLayoutOwned && s.clipBindLayout != nil {
		s.clipBindLayout.Destroy()
		s.clipBindLayout = nil
	} else {
		// Borrowed from GPUShared: just drop the reference, the shared
		// pipelines still embed the handle for the remaining windows.
		s.clipBindLayout = nil
	}
	s.clipLayoutOwned = false
}

// coalesceTextBatches merges consecutive TextBatch entries that CanMerge.
// Uses session grow-only scratch. Pools accumulate for the whole frame so
// multi-group coalesce does not clobber earlier group results.
func (s *GPURenderSession) coalesceTextBatches(in []TextBatch) []TextBatch {
	if len(in) <= 1 {
		return in
	}
	outStart := len(s.coalesceTextOut)
	// out entries for this call start at outStart; only merge within this run.
	runStart := outStart
	for i := range in {
		if len(in[i].Quads) == 0 {
			continue
		}
		if n := len(s.coalesceTextOut); n > runStart && s.coalesceTextOut[n-1].CanMerge(in[i]) {
			last := &s.coalesceTextOut[n-1]
			prevLen := len(last.Quads)
			s.coalesceTextQuads = append(s.coalesceTextQuads, in[i].Quads...)
			lastStart := len(s.coalesceTextQuads) - prevLen - len(in[i].Quads)
			last.Quads = s.coalesceTextQuads[lastStart:]
			continue
		}
		b := in[i]
		start := len(s.coalesceTextQuads)
		s.coalesceTextQuads = append(s.coalesceTextQuads, b.Quads...)
		b.Quads = s.coalesceTextQuads[start:]
		s.coalesceTextOut = append(s.coalesceTextOut, b)
	}
	return s.coalesceTextOut[outStart:]
}

// coalesceGlyphMaskBatches merges consecutive GlyphMaskBatch entries that CanMerge.
// Uses session grow-only scratch. Pools accumulate for the whole frame so
// multi-group coalesce does not clobber earlier group results.
func (s *GPURenderSession) coalesceGlyphMaskBatches(in []GlyphMaskBatch) []GlyphMaskBatch {
	if len(in) <= 1 {
		return in
	}
	outStart := len(s.coalesceGlyphOut)
	runStart := outStart
	for i := range in {
		if len(in[i].Quads) == 0 {
			continue
		}
		if n := len(s.coalesceGlyphOut); n > runStart && s.coalesceGlyphOut[n-1].CanMerge(in[i]) {
			last := &s.coalesceGlyphOut[n-1]
			prevLen := len(last.Quads)
			s.coalesceGlyphQuads = append(s.coalesceGlyphQuads, in[i].Quads...)
			lastStart := len(s.coalesceGlyphQuads) - prevLen - len(in[i].Quads)
			last.Quads = s.coalesceGlyphQuads[lastStart:]
			continue
		}
		b := in[i]
		start := len(s.coalesceGlyphQuads)
		s.coalesceGlyphQuads = append(s.coalesceGlyphQuads, b.Quads...)
		b.Quads = s.coalesceGlyphQuads[start:]
		s.coalesceGlyphOut = append(s.coalesceGlyphOut, b)
	}
	return s.coalesceGlyphOut[outStart:]
}

// concatFrameGroups coalesces per-group batches and concatenates all tier
// items into session scratch slices, returning the per-group offsets.
func (s *GPURenderSession) concatFrameGroups(groups []ScissorGroup, allSDF *[]SDFRenderShape, allConvex *[]ConvexDrawCommand, allStencil *[]StencilPathCommand, allImage *[]ImageDrawCommand, allGPUTex *[]GPUTextureDrawCommand, allText *[]TextBatch, allGlyph *[]GlyphMaskBatch) []groupOffset {
	if cap(s.scratchGroupOff) < len(groups) {
		s.scratchGroupOff = make([]groupOffset, len(groups))
	} else {
		s.scratchGroupOff = s.scratchGroupOff[:len(groups)]
		clear(s.scratchGroupOff)
	}
	gOff := s.scratchGroupOff

	s.resetCoalesceScratch()
	if len(groups) == 1 {
		s.lastSubmitStats.SingleGroupFast = true
		g := &groups[0]
		g.TextBatches = s.coalesceTextBatches(g.TextBatches)
		g.GlyphMaskBatches = s.coalesceGlyphMaskBatches(g.GlyphMaskBatches)
		*allSDF = g.SDFShapes
		*allConvex = g.ConvexCommands
		*allStencil = g.StencilPaths
		*allImage = g.ImageCommands
		*allGPUTex = g.GPUTextureCommands
		*allText = g.TextBatches
		*allGlyph = g.GlyphMaskBatches
		gOff[0] = groupOffset{
			sdfCount: len(*allSDF), convexCount: len(*allConvex), stencilCount: len(*allStencil),
			imageCount: len(*allImage), gpuTexCount: len(*allGPUTex), textCount: len(*allText), glyphCount: len(*allGlyph),
		}
	} else {
		s.scratchSDF = s.scratchSDF[:0]
		s.scratchConvex = s.scratchConvex[:0]
		s.scratchStencil = s.scratchStencil[:0]
		s.scratchImage = s.scratchImage[:0]
		s.scratchGPUTex = s.scratchGPUTex[:0]
		s.scratchText = s.scratchText[:0]
		s.scratchGlyph = s.scratchGlyph[:0]
		for i := range groups {
			g := &groups[i]
			g.TextBatches = s.coalesceTextBatches(g.TextBatches)
			g.GlyphMaskBatches = s.coalesceGlyphMaskBatches(g.GlyphMaskBatches)
			gOff[i] = groupOffset{
				sdfStart: len(s.scratchSDF), sdfCount: len(g.SDFShapes),
				convexStart: len(s.scratchConvex), convexCount: len(g.ConvexCommands),
				stencilStart: len(s.scratchStencil), stencilCount: len(g.StencilPaths),
				imageStart: len(s.scratchImage), imageCount: len(g.ImageCommands),
				gpuTexStart: len(s.scratchGPUTex), gpuTexCount: len(g.GPUTextureCommands),
				textStart: len(s.scratchText), textCount: len(g.TextBatches),
				glyphStart: len(s.scratchGlyph), glyphCount: len(g.GlyphMaskBatches),
			}
			s.scratchSDF = append(s.scratchSDF, g.SDFShapes...)
			s.scratchConvex = append(s.scratchConvex, g.ConvexCommands...)
			s.scratchStencil = append(s.scratchStencil, g.StencilPaths...)
			s.scratchImage = append(s.scratchImage, g.ImageCommands...)
			s.scratchGPUTex = append(s.scratchGPUTex, g.GPUTextureCommands...)
			s.scratchText = append(s.scratchText, g.TextBatches...)
			s.scratchGlyph = append(s.scratchGlyph, g.GlyphMaskBatches...)
		}
		*allSDF = s.scratchSDF
		*allConvex = s.scratchConvex
		*allStencil = s.scratchStencil
		*allImage = s.scratchImage
		*allGPUTex = s.scratchGPUTex
		*allText = s.scratchText
		*allGlyph = s.scratchGlyph
	}

	return gOff
}

// buildFrameResources builds the combined per-tier GPU buffers once per frame
// and records the per-tier draw stats.
func (s *GPURenderSession) buildFrameResources(groups []ScissorGroup, gOff []groupOffset, w, h uint32, allSDF []SDFRenderShape, allConvex []ConvexDrawCommand, allStencil []StencilPathCommand, allImage []ImageDrawCommand, allGPUTex []GPUTextureDrawCommand, allText []TextBatch, allGlyph []GlyphMaskBatch) (*sdfFrameResources, *convexFrameResources, []*stencilCoverBuffers, *imageFrameResources, *imageFrameResources, *textFrameResources, *glyphMaskFrameResources, error) {
	// Build combined resources (single buffer write per tier).
	var combinedSdfRes *sdfFrameResources
	if len(allSDF) > 0 {
		res, err := s.buildSDFResources(allSDF, w, h)
		if err != nil {
			return nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("build SDF resources: %w", err)
		}
		combinedSdfRes = res
	}

	var combinedConvexRes *convexFrameResources
	if len(allConvex) > 0 {
		res, err := s.buildConvexResources(allConvex, w, h)
		if err != nil {
			return nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("build convex resources: %w", err)
		}
		combinedConvexRes = res
	}

	var combinedStencilRes []*stencilCoverBuffers
	if len(allStencil) > 0 {
		res, err := s.buildStencilResourcesBatch(allStencil, w, h)
		if err != nil {
			return nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("build stencil resources: %w", err)
		}
		combinedStencilRes = res
	}

	var combinedImageRes *imageFrameResources
	if len(allImage) > 0 {
		if cap(s.scratchImageSeal) < len(allImage) {
			s.scratchImageSeal = make([]bool, len(allImage))
		} else {
			s.scratchImageSeal = s.scratchImageSeal[:len(allImage)]
			clear(s.scratchImageSeal)
		}
		imageSeal := s.scratchImageSeal
		for i := range groups {
			start := gOff[i].imageStart
			if gOff[i].imageCount > 0 && start > 0 && start < len(imageSeal) {
				imageSeal[start] = true
			}
		}
		res, err := s.buildImageResources(allImage, w, h, imageSeal)
		if err != nil {
			return nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("build image resources: %w", err)
		}
		combinedImageRes = res
	}

	var combinedGPUTexRes *imageFrameResources
	if len(allGPUTex) > 0 {
		if cap(s.scratchImageSeal) < len(allGPUTex) {
			// Reuse image seal scratch only when image path did not need larger; grow as needed.
			s.scratchImageSeal = make([]bool, len(allGPUTex))
		} else {
			s.scratchImageSeal = s.scratchImageSeal[:len(allGPUTex)]
			clear(s.scratchImageSeal)
		}
		gpuSeal := s.scratchImageSeal
		for i := range groups {
			start := gOff[i].gpuTexStart
			if gOff[i].gpuTexCount > 0 && start > 0 && start < len(gpuSeal) {
				gpuSeal[start] = true
			}
		}
		res, err := s.buildGPUTextureResources(allGPUTex, w, h, false, gpuSeal)
		if err != nil {
			return nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("build gpu texture resources: %w", err)
		}
		combinedGPUTexRes = res
	}

	var combinedTextRes *textFrameResources
	if len(allText) > 0 {
		res, err := s.prepareTextResources(allText)
		if err != nil {
			return nil, nil, nil, nil, nil, nil, nil, err
		}
		combinedTextRes = res
	}

	var combinedGlyphRes *glyphMaskFrameResources
	if len(allGlyph) > 0 {
		res, err := s.prepareGlyphMaskResources(allGlyph)
		if err != nil {
			return nil, nil, nil, nil, nil, nil, nil, err
		}
		combinedGlyphRes = res
	}

	if len(allSDF) > 0 {
		s.lastBatchStats.SDFShapes = len(allSDF)
		s.lastBatchStats.SDFDraws = 1 // one multi-shape draw per combined SDF buffer
	}
	if len(allConvex) > 0 {
		s.lastBatchStats.ConvexCmds = len(allConvex)
		if combinedConvexRes != nil {
			s.lastBatchStats.ConvexDraws = len(combinedConvexRes.ranges)
			if s.lastBatchStats.ConvexDraws == 0 {
				s.lastBatchStats.ConvexDraws = 1
			}
		}
	}
	if combinedTextRes != nil {
		s.lastBatchStats.TextDraws = len(combinedTextRes.drawCalls)
		for i := range allText {
			s.lastBatchStats.TextQuads += len(allText[i].Quads)
		}
	}
	if combinedGlyphRes != nil {
		s.lastBatchStats.GlyphDraws = len(combinedGlyphRes.drawCalls)
		for i := range allGlyph {
			s.lastBatchStats.GlyphQuads += len(allGlyph[i].Quads)
		}
	}
	s.lastBatchStats.ImageDraws = s.lastImageDrawCalls
	s.lastBatchStats.ImageQuads = s.lastImageQuads

	return combinedSdfRes, combinedConvexRes, combinedStencilRes, combinedImageRes, combinedGPUTexRes, combinedTextRes, combinedGlyphRes, nil
}

// buildFrameGroupResources slices the combined tier resources into per-group
// sub-ranges and resolves each group's clip bind group and depth clip.
func (s *GPURenderSession) buildFrameGroupResources(groups []ScissorGroup, gOff []groupOffset, w, h uint32, combinedSdfRes *sdfFrameResources, combinedConvexRes *convexFrameResources, combinedStencilRes []*stencilCoverBuffers, combinedImageRes *imageFrameResources, combinedGPUTexRes *imageFrameResources, combinedTextRes *textFrameResources, combinedGlyphRes *glyphMaskFrameResources, allSDF []SDFRenderShape, allConvex []ConvexDrawCommand, allStencil []StencilPathCommand, allImage []ImageDrawCommand, allGPUTex []GPUTextureDrawCommand, allText []TextBatch, allGlyph []GlyphMaskBatch) ([]groupResources, error) {
	// Create per-group resources as sub-ranges of the combined data.
	if cap(s.scratchGrpRes) < len(groups) {
		s.scratchGrpRes = make([]groupResources, len(groups))
	} else {
		s.scratchGrpRes = s.scratchGrpRes[:len(groups)]
		clear(s.scratchGrpRes)
	}
	grpRes := s.scratchGrpRes
	s.resetImageSliceScratch()

	for i := range groups {
		o := &gOff[i]
		grpRes[i].scissorRect = groups[i].Rect
		grpRes[i].stencilPaths = allStencil[o.stencilStart : o.stencilStart+o.stencilCount]

		// Clip bind group: active RRect clip or no-clip.
		clipBG, err := s.getClipBindGroup(groups[i].ClipRRect)
		if err != nil {
			return nil, fmt.Errorf("get clip bind group for group %d: %w", i, err)
		}
		grpRes[i].clipBindGroup = clipBG

		// GPU-CLIP-003a: depth clip resources for arbitrary path clipping.
		// Each call creates per-group owned buffers to avoid cross-group overwrites.
		if groups[i].ClipPath != nil && s.depthClipPipeline != nil {
			res, dcErr := s.depthClipPipeline.BuildClipResources(groups[i].ClipPath, groups[i].ClipFillRule, w, h)
			if dcErr == nil && res != nil {
				grpRes[i].depthClipRes = res
				grpRes[i].hasDepthClip = true
				// GPU-CLIP-003a-AA: at sampleCount==1 the
				// stencil+depth phases are binary — a pixel either passes the
				// depth test or not — so the clip boundary aliases. Build a
				if s.sampleCount <= 1 {
					if err := s.ensureMaskDefaults(); err != nil {
						slogger().Warn("depth clip mask defaults", "err", err)
					} else if err := s.depthClipPipeline.BuildClipMask(
						res, groups[i].ClipPath, groups[i].ClipFillRule, w, h,
						s.maskBindLayout, s.maskSampler, s.maskUniform,
					); err != nil {
						slogger().Warn("build depth clip mask", "err", err)
					}
				}
			}
		}

		// SDF: shared buffer, per-group firstVertex + vertCount.
		if o.sdfCount > 0 && combinedSdfRes != nil {
			grpRes[i].sdfRes = &sdfFrameResources{
				vertBuf:     combinedSdfRes.vertBuf,
				uniformBuf:  combinedSdfRes.uniformBuf,
				bindGroup:   combinedSdfRes.bindGroup,
				firstVertex: uint32(o.sdfStart * 6), //nolint:gosec // bounded by shape count
				vertCount:   uint32(o.sdfCount * 6), //nolint:gosec // bounded by shape count
			}
			grpRes[i].sdfShapes = allSDF[o.sdfStart : o.sdfStart+o.sdfCount]
		}

		// Convex: shared buffer, per-group firstVertex + vertCount.
		if o.convexCount > 0 && combinedConvexRes != nil {
			grpRes[i].convexRes = s.sliceConvexResources(
				combinedConvexRes, allConvex, o.convexStart, o.convexCount)
		}

		// Stencil: per-path independent buffers, slice the combined array.
		if o.stencilCount > 0 && len(combinedStencilRes) > 0 {
			grpRes[i].stencilRes = combinedStencilRes[o.stencilStart : o.stencilStart+o.stencilCount]
		}

		// Image (Tier 3): per-draw independent bind groups, slice drawCalls.
		if o.imageCount > 0 && combinedImageRes != nil {
			grpRes[i].imageRes = s.sliceImageResources(
				combinedImageRes, o.imageStart, o.imageCount)
		}

		// GPU Texture (Tier 3b): per-draw independent bind groups.
		if o.gpuTexCount > 0 && combinedGPUTexRes != nil {
			grpRes[i].gpuTexRes = s.sliceImageResources(
				combinedGPUTexRes, o.gpuTexStart, o.gpuTexCount)
		}

		// Text (MSDF): shared vertex/index buffers, slice drawCalls.
		if o.textCount > 0 && combinedTextRes != nil {
			grpRes[i].textRes = s.sliceTextResources(
				combinedTextRes, allText, o.textStart, o.textCount)
		}

		// Glyph mask: shared vertex/index buffers, slice drawCalls.
		if o.glyphCount > 0 && combinedGlyphRes != nil {
			grpRes[i].glyphMaskRes = s.sliceGlyphMaskResources(
				combinedGlyphRes, allGlyph, o.glyphStart, o.glyphCount)
		}
	}

	return grpRes, nil
}
