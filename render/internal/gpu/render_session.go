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
	"errors"
	"fmt"
	"image"
	"os"
	"sync"
	"unsafe"

	gpucontext "github.com/energye/gpui/gpu/context"
	"github.com/energye/gpui/gpu/hal"
	"github.com/energye/gpui/gpu/types"
	"github.com/energye/gpui/render"
	"github.com/energye/gpui/render/internal/gpu/res"
)

// glyphMaskDebugCount caps the GOGPU_TEXT_DEBUG dump to the first handful of
// batches so it captures one frame's text layers without spamming. Used to
// diagnose text quality issues downstream of the (verified-correct) masks.
var glyphMaskDebugCount int

// render.Matrix convention (see makeGlyphMaskUniform): x' = A*x + B*y + C,
// y' = D*x + E*y + F. A,E carry scale; C,F carry translation.
func glyphMaskDebugLog(viewportW, viewportH, batchIdx int, b GlyphMaskBatch) {
	if glyphMaskDebugCount >= 20 {
		return
	}
	if glyphMaskDebugCount == 0 {
		fmt.Fprintf(os.Stderr, "[GOGPU_TEXT_DEBUG] viewport=%dx%d\n", viewportW, viewportH)
	}
	glyphMaskDebugCount++
	t := b.Transform
	q := b.Quads[0]
	devX := t.A*float64(q.X0) + t.B*float64(q.Y0) + t.C
	devY := t.D*float64(q.X0) + t.E*float64(q.Y0) + t.F
	fmt.Fprintf(os.Stderr,
		"  batch %d: T{A=%.4f B=%.4f C=%.2f D=%.4f E=%.4f F=%.2f} quads=%d  quad0 user=(%.2f,%.2f) w=%.2f h=%.2f -> device=(%.3f,%.3f)\n",
		batchIdx, t.A, t.B, t.C, t.D, t.E, t.F, len(b.Quads),
		q.X0, q.Y0, float64(q.X1-q.X0), float64(q.Y1-q.Y0), devX, devY)
}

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

// deferred release goes through the registry slot state machine
// (Register → Track → Release → Retire); the native reaches Destroy only at a
// submission-completion point (res.Submission.SubmitDone), never at retire
// time. See retireNative.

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
	// F2: user-space coordinates; Matrix maps them to device pixels.
	Vertices []float32

	// Matrix maps Vertices (and BandAA/InnerBandAA) from user space to
	// device pixels. Identity = pre-F2 baked device-space behavior.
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

	// BlendMode selects cover-pass WebGPU blend state (B.02). Zero = SourceOver.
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

// RenderMode controls how the GPURenderSession outputs rendering results.
type RenderMode int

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
	// built for. Zero means the historical BGRA8 session target (M5 P1); a float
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
	// submission (P6). SubmitDone fires at the existing sync points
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
	// Perspective quads (P3.5 batch 3) pack into their own 36-byte-stride
	// buffer so the historic affine buffer layout stays bit-identical.
	imagePerspStaging []byte

	// P3.7 batch 3a: material-leg frame storage. Material quads pack into
	// their own 36-byte buffer (same vertex layout as perspective); the
	// engine per-draw block (transform + opacity, ImageUniforms bytes) rides
	// its own 256B-stride slab; per-slot bind groups mirror the image caches.
	materialVertBuf    hal.Buffer
	materialVertBufCap uint64
	// H23：后端拒收的模块 ⇒ 那一笔整笔不画（帧照活），两个计数由 Context 在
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
	materialBGSlotGens     []uint64        // batch 3c: SetImageAt slot generations cache key
	materialEngineBGs      []hal.BindGroup // @group(1) per material slot
	// Session-owned material pipeline cache (P3.7 batch 3a): per-effect state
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
	// R6-2 shrink hysteresis (same contract as the Tier 3b fields below):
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
	// imageBatchCensus 是跨帧累计的合批账（批 6 ①：窗要断言「N 张一段 → 1 次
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

	// R6-2 shrink hysteresis: the texture buffers above only ever grow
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
	// F1+F2 sticky marks (per pool index): fan vertex fingerprints skip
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
	// (K24 gwgpu rate audit second snapshot: stencil_vert_slab id=0 →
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
	// "no_damage" = no damage rects, "readback" = no surface view. It is a P0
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
	// (O13 发现第一件：offscreen 损伤呈现被 fresh-view 保护误判为全量).
	//
	// ONLY the present target belongs here. Layer/effect RTs also live in
	// offscreen views, but their passes are re-recorded every frame and MUST
	// start from LoadOpClear — pre-marking them makes the pass LOAD the previous
	// frame's layer pixels and blend the new draw on top (backdrop band
	// darkening, the same class as P1's "surface carry leaked into layer
	// views"). presentTargetView below pins the one view a frame may persist.
	persistentContentViews []hal.TextureView

	// presentTargetView is this flush's presentation target (set around the
	// main RenderFrameGrouped call). markViewRendered persists a view only when
	// it IS that target, so nested layer-RT passes inside the same flush can
	// never leak into persistentContentViews.
	presentTargetView hal.TextureView

	// dbgFrame is a diagnostic frame counter used by WR_PASSDBG traces.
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

// NewGPURenderSession creates a new render session with its own isolated
// resource registry and its own surface trio cache. Used by tests and
// standalone sessions; production window sessions share the device-level
// registry and cache through NewGPURenderSessionWithRegistry.
func NewGPURenderSession(device hal.Device, queue hal.Queue, sampleCount uint32) *GPURenderSession {
	return newGPURenderSession(device, queue, sampleCount, res.NewRegistry(), nil)
}

// NewGPURenderSessionWithRegistry creates a render session that shares reg
// (the device-level registry owned by GPUShared) and surfaceCache (the
// device-level trio pool). A nil cache falls back to a session-owned one, so
// tests can share a registry without sharing textures. The session allocates
// its own owner id, so Destroy releases only this window's entries.
func NewGPURenderSessionWithRegistry(device hal.Device, queue hal.Queue, sampleCount uint32, reg *res.Registry, surfaceCache *surfaceCache) *GPURenderSession {
	return newGPURenderSession(device, queue, sampleCount, reg, surfaceCache)
}

func newGPURenderSession(device hal.Device, queue hal.Queue, sampleCount uint32, reg *res.Registry, sharedSurfaceCache *surfaceCache) *GPURenderSession {
	if reg == nil {
		// Contexts built from a bare GPUShared literal (tests) have no
		// device-level registry yet: give the session its own rather than
		// dropping deferred release on the floor.
		reg = res.NewRegistry()
	}
	s := &GPURenderSession{
		device:      device,
		queue:       queue,
		sampleCount: sampleCount,
		antiAlias:   true,
		resReg:      reg,
	}
	s.resOwner = reg.NewOwner()
	// GPU-CLIP-003a: depth-clip pipeline for arbitrary path clipping
	// . Constructed eagerly — no GPU work happens
	// until ensurePipeline() compiles on first depth-clipped frame.
	s.depthClipPipeline = NewDepthClipPipeline(device, queue, sampleCount)
	// P6: submission-tracked deferred release (in-flight resources survive
	// until the GPU finishes the submit).
	s.sub = res.NewSubmission(s.resReg)
	// Surface trios come from the device-level cache; rebuilds hand the old
	// ref to the submission (Track + Release) instead of destroying views
	// that queued commands may still reference.
	s.surfaceCache = sharedSurfaceCache
	if s.surfaceCache == nil {
		s.surfaceCache = newSurfaceCache(reg.DeviceOwner(), "session-surface")
		s.ownsSurfaceCache = true
	}
	s.textures.surfaceCache = s.surfaceCache
	s.textures.deferRelease = s.releaseSurfaceRef
	return s
}

// SetTextureOOMHook registers a callback invoked when a session texture
// allocation fails with GPU memory exhaustion after the built-in retry
// chain (flush callbacks, WaitIdle, per-texture MSAA downgrade). The render
// context wires this to the shared MSAA downgrade so the failure recovers
// as 1x rendering instead of a permanently black window.
func (s *GPURenderSession) SetTextureOOMHook(fn func()) {
	s.onTextureOOM = fn
}

// SetDirectSubmit binds the device-level gate whose holds this session pumps
// at its own GPU-completion points. Production window sessions receive
// GPUShared's gate; nil leaves the shared pools unpumped by this session.
func (s *GPURenderSession) SetDirectSubmit(d *directSubmit) {
	if s != nil {
		s.direct = d
	}
}

// endSubmission resolves the frame submission and pumps the device-level
// direct-submit gate: both only become safe once the GPU caught up with the
// work the session just waited on.
func (s *GPURenderSession) endSubmission() {
	if s.sub != nil {
		s.sub.SubmitDone()
	}
	s.direct.pump()
}

// trackRef marks a resource borrowed from a device-level pool as referenced by
// this session's current submission. Pool owners call it when they hand a
// resource back: the pool may recycle it only after SubmitDone proves the GPU
// finished the frame that sampled it. Nil session (no frame to attach to) is a
// no-op.
func (s *GPURenderSession) trackRef(ref res.Ref) {
	if s != nil && s.sub != nil {
		s.sub.Track(ref)
	}
}

// retireNative registers a native for deferred release in the shared registry
// state machine: it is marked in-flight for the current submission, its usage
// ref is dropped, and it is retired. The native reaches Destroy only when the
// submission completes (SubmitDone at BeginFrame / readback sync points), or
// earlier via wait-idle release points that also call SubmitDone. A session
// without a registry releases immediately (zero-value sessions in tests).
func (s *GPURenderSession) retireNative(n res.Native) {
	if n == nil {
		return
	}
	if s == nil || s.resReg == nil {
		n.Release()
		return
	}
	ref := s.resOwner.Register(n)
	if s.sub != nil {
		s.sub.Track(ref)
	}
	s.resReg.Release(ref)
	s.resReg.Retire(ref)
}

// RetireBuffer hands a buffer to the deferred-release state machine; it is
// released once the GPU has finished the frame that may still reference it.
func (s *GPURenderSession) RetireBuffer(b hal.Buffer) {
	if s == nil || b == nil {
		return
	}
	s.retireNative(&bufRetireNative{buf: b})
}

// InvalidateForDeviceLoss discards all resource bookkeeping WITHOUT touching
// native resources (device lost / AutoRecover: the abandon flow owns native
// teardown, and releaseNativeHandle skips on a sticky-lost device). Mirrors
// Registry/Cache/Submission.Invalidate (§3.5). Call before Destroy on the
// device-loss path so no stale bookkeeping outlives the abandoned device.
func (s *GPURenderSession) InvalidateForDeviceLoss() {
	if s == nil {
		return
	}
	// A fresh device gets a fresh OOM probe: drop the terminal-failure latch
	// so recovered heaps are not failed-fast forever (multiwindow 1.3).
	s.textures.clearFailed()
	// Surface trio bookkeeping is device-level (not session-owned): drop it
	// without releasing natives — the abandon flow owns native teardown.
	s.surfaceCache.invalidateAll()
	// Drop only this session's entries: the registry is device-level and the
	// abandon flow invalidates the device-wide pools separately.
	s.resOwner.InvalidateOwned()
	if s.sub != nil {
		s.sub.Invalidate()
	}
}

func (s *GPURenderSession) Reg() *res.Registry {
	if s == nil {
		return nil
	}
	return s.resReg
}

// Res returns this session's owner handle in the device-level registry.
// Registrations made through it are released by this session's Destroy.
func (s *GPURenderSession) Res() res.Owner {
	if s == nil {
		return res.Owner{}
	}
	return s.resOwner
}

func (s *GPURenderSession) ResolveStats() (hits, misses uint64) {
	if s == nil || s.resReg == nil {
		return 0, 0
	}
	return s.resReg.ResolveStats()
}

// ResolveCommandView resolves a command View to its concrete texture view at
// flush time:
//   - deferred SourceKey → current active instance for the role (retry after
//     rebuild); the transient ref is released before returning;
//   - direct Ref → the registered resource, still owned by the command.
//
// Returns (nil, false) when the view cannot be resolved (skip the draw).
func (s *GPURenderSession) ResolveCommandView(view *res.View) (hal.TextureView, bool) {
	if s == nil || view == nil || view.IsNil() || s.resReg == nil {
		return nil, false
	}
	if !view.Key.IsNil() {
		ref, ok := s.resOwner.Resolve(view.Key)
		if !ok {
			return nil, false
		}
		defer s.resReg.Release(ref)
		return s.commandViewOf(ref), true
	}
	if view.Raw != nil {
		// Queue-time fallback (session was nil at queue time): register now
		// that the session exists, resolve, and release the transient ref.
		// Borrowed: the raw view is owned by its producer (texture cache),
		// never destroyed by registry retire.
		tv := unpackRawView(view.Raw)
		if tv == nil {
			return nil, false
		}
		ref := s.resOwner.RegisterBorrowed(&texViewNative{tv})
		s.notePendingViewRetire(ref)
		defer s.resReg.Release(ref)
		return s.commandViewOf(ref), true
	}
	return s.commandViewOf(view.Ref), true
}

// notePendingViewRetire records a transient command-view ref for release at
// the next frame boundary (see pendingViewRetires).
func (s *GPURenderSession) notePendingViewRetire(ref res.Ref) {
	if s == nil || ref.IsNil() {
		return
	}
	s.pendingViewRetires = append(s.pendingViewRetires, ref)
}

// retirePendingViews releases and retires every transient command-view ref
// registered since the last frame boundary. Called only after the GPU has
// finished the submissions that referenced the views (BeginFrame
// vsync/drainQueue, readback Map), so retiring cannot destroy a view that an
// in-flight command buffer still uses.
func (s *GPURenderSession) retirePendingViews() {
	if s == nil || s.resReg == nil || len(s.pendingViewRetires) == 0 {
		return
	}
	for _, ref := range s.pendingViewRetires {
		s.resReg.Release(ref)
		s.resReg.Retire(ref)
	}
	s.pendingViewRetires = s.pendingViewRetires[:0]
}

// commandViewOf unwraps a registered resource to its hal.TextureView.
func (s *GPURenderSession) commandViewOf(ref res.Ref) hal.TextureView {
	if s == nil || s.resReg == nil || ref.IsNil() {
		return nil
	}
	n := s.resReg.NativeOf(ref)
	if n == nil {
		return nil
	}
	if tv, ok := n.(*texViewNative); ok {
		return tv.v
	}
	return nil
}

// RetireTexture hands a texture/view to the deferred-release state machine;
// it is released once the GPU has finished the frame that may still reference
// it (next BeginFrame / after a drainQueue). With a nil receiver the resources
// are released immediately (fallback).
func (s *GPURenderSession) RetireTexture(tex hal.Texture, view hal.TextureView) {
	if tex == nil && view == nil {
		return
	}
	if s == nil {
		if view != nil {
			view.Destroy()
		}
		if tex != nil {
			tex.Destroy()
		}
		return
	}
	s.retireNative(&texRetireNative{tex: tex, view: view})
}

// releaseSurfaceRef hands a surface trio ref back after tracking it for the
// current submission. Rebuilds can still be referenced by commands queued
// earlier in the frame, so the pool may only re-issue the natives after the
// next SubmitDone. retire=true destroys the trio instead of pooling it
// (degraded 1x1 fallback).
func (s *GPURenderSession) releaseSurfaceRef(ref res.Ref, retire bool) {
	if s == nil || ref.IsNil() {
		return
	}
	if s.sub != nil {
		s.sub.Track(ref)
	}
	if s.surfaceCache == nil {
		return
	}
	if retire {
		s.surfaceCache.releaseRetire(ref)
	} else {
		s.surfaceCache.release(ref)
	}
}

// PendingTexRetireCount reports this session's retired resources still waiting
// for a submission-completion point (diagnostics).
func (s *GPURenderSession) PendingTexRetireCount() int {
	if s == nil || s.resReg == nil {
		return 0
	}
	return s.resOwner.PendingReleaseCount()
}

// SetSurfaceTarget configures the session to render directly to the given
// texture view instead of creating an offscreen resolve texture. This
// eliminates the GPU->CPU readback for windowed rendering.
//
// When a surface target is set, RenderFrame ignores GPURenderTarget.Data
// and writes directly to the surface. The MSAA color attachment resolves
// to the surface view. The MSAA color texture and stencil texture are still
// created and managed by the session.
//
// Call with nil view to return to offscreen mode. The caller retains
// ownership of the surface view -- the session will not destroy it.
func (s *GPURenderSession) SetSurfaceTarget(view hal.TextureView, width, height uint32) {
	// If switching modes or resizing, invalidate cached textures so they
	// are recreated on the next RenderFrame call.
	modeChanged := (view == nil) != (s.surfaceView == nil)
	sizeChanged := width != s.surfaceWidth || height != s.surfaceHeight
	if modeChanged || sizeChanged {
		// Offscreen (view == nil) only: no present barrier exists, so drain
		// before destroying. Surface resizes skip the drain: retired
		// textures stay in-flight in the registry and release at the next
		// BeginFrame after the present barrier (same parity as
		// ensureTexturesForView). The BeginFrame below frees previous-frame
		// CBs the same way.
		if view == nil {
			// Drain the GPU before destroying textures — an in-flight command
			// buffer may still reference framebuffers built from these views.
			if len(s.prevCmdBufs) > 0 {
				s.drainQueue()
				s.freePrevCmdBufs()
			}
		}
		s.textures.destroyTextures()
		if view == nil && s.sub != nil {
			// GPU was drained above (or nothing in flight): resolve the
			// submission so everything retired — before and during this
			// rebuild — is released now. Surface mode defers to the next
			// BeginFrame post-present drain instead.
			s.endSubmission()
		}
	}

	// Detect new frame: swapchain creates a new TextureView each frame
	// (gogpu renderer.BeginFrame → CreateTextureView), so a different view
	// pointer means a new frame has started. Reset per-frame state so the
	// first render pass clears the surface while subsequent mid-frame
	// flushes preserve content via LoadOpLoad.
	//
	// When the same view is passed again (e.g., ggcanvas.RenderDirect calls
	// SetSurfaceTarget a second time within the same frame), this is a no-op
	// for frame state — preserving frameRendered so mid-frame content survives.
	if view != s.surfaceView {
		s.BeginFrame()
	}

	s.surfaceView = view
	s.surfaceWidth = width
	s.surfaceHeight = height
	if modeChanged || sizeChanged {
		slogger().Debug("GPURenderSession.SetSurfaceTarget changed",
			"surface", view != nil,
			"width", width, "height", height,
			"modeChanged", modeChanged, "sizeChanged", sizeChanged,
		)
	}
}

// freePrevCmdBufs releases previous-frame command buffers. Call only where
// no present barrier exists (offscreen paths) or after an explicit drain:
// the buffers may still be in flight otherwise. Surface paths rely on the
// present barrier + BeginFrame instead and must not call this mid-frame.
func (s *GPURenderSession) freePrevCmdBufs() {
	for _, cb := range s.prevCmdBufs {
		if cb != nil {
			s.device.FreeCommandBuffer(cb)
		}
	}
	s.prevCmdBufs = s.prevCmdBufs[:0]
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
	// full composite over a live damage scissor (O13 发现第一/三件).
	for _, v := range s.persistentContentViews {
		s.renderedViews = append(s.renderedViews, v)
		s.colorContentViews = append(s.colorContentViews, v)
	}

	// R6-2: converge grow-only staging/vertex/uniform buffers back down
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
		// Perspective staging/buffer rides the same calm window (P3.5 batch 3):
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

// DigCmdBufStats returns retained command-buffer count for mem digs.
func (s *GPURenderSession) DigCmdBufStats() (prev int, usedSurface bool) {
	if s == nil {
		return 0, false
	}
	return len(s.prevCmdBufs), s.lastSubmitUsedSurface
}

// SetFrameState sets the per-context frame tracking state before a render pass.
// MarkColorContent records that the view already holds color content uploaded
// out-of-band (backdrop snapshot seed). The next pass on that view must load
// instead of clear. Cleared per frame (BeginFrame / device reset).
func (s *GPURenderSession) MarkColorContent(view hal.TextureView) {
	if s == nil || view == nil {
		return
	}
	for i := range s.colorContentViews {
		if s.colorContentViews[i] == view {
			return
		}
	}
	s.colorContentViews = append(s.colorContentViews, view)
}

// forgetViewContent drops a view from this frame's content tracking so the
// next render pass clears it instead of loading stale pixels. Reusable filter
// source scratches call this before every application: otherwise the previous
// filter's silhouette (still marked rendered/content this frame) rides into the
// next filter and PopLayer re-composites it at its own position (frame-local
// stacking; DrawShadow and every layered filter are affected).
func (s *GPURenderSession) forgetViewContent(view hal.TextureView) {
	if s == nil || view == nil {
		return
	}
	for i := range s.colorContentViews {
		if s.colorContentViews[i] == view {
			s.colorContentViews = append(s.colorContentViews[:i], s.colorContentViews[i+1:]...)
			break
		}
	}
	for i := range s.renderedViews {
		if s.renderedViews[i] == view {
			s.renderedViews = append(s.renderedViews[:i], s.renderedViews[i+1:]...)
			break
		}
	}
}

func (s *GPURenderSession) hasColorContent(view hal.TextureView) bool {
	if s == nil || view == nil {
		return false
	}
	for i := range s.colorContentViews {
		if s.colorContentViews[i] == view {
			return true
		}
	}
	return false
}

// MarkSurfaceContent registers this frame's surface view as already holding
// the previous complete composite (persistent back buffer). The view handle is
// new each frame, so this is per-frame only: it must NOT enter
// persistentContentViews (that list is for offscreen textures whose view
// identity survives frames; surface views rotate/recreate).
func (s *GPURenderSession) MarkSurfaceContent(view hal.TextureView) {
	if s == nil || view == nil {
		return
	}
	if !s.viewRendered(view) {
		s.renderedViews = append(s.renderedViews, view)
	}
	if !s.hasColorContent(view) {
		s.colorContentViews = append(s.colorContentViews, view)
	}
	for i := range s.surfaceCarryViews {
		if s.surfaceCarryViews[i] == view {
			return
		}
	}
	s.surfaceCarryViews = append(s.surfaceCarryViews, view)
}

// isSurfaceCarry reports whether view's content was carried across frames by
// MarkSurfaceContent (complete color, stale stencil).
func (s *GPURenderSession) isSurfaceCarry(view hal.TextureView) bool {
	if s == nil {
		return false
	}
	for i := range s.surfaceCarryViews {
		if s.surfaceCarryViews[i] == view {
			return true
		}
	}
	return false
}

func (s *GPURenderSession) markViewRendered(view hal.TextureView) {
	if s == nil || view == nil || s.viewRendered(view) {
		return
	}
	s.renderedViews = append(s.renderedViews, view)
	// Only the offscreen PRESENT target persists across frames (O13 发现第一
	// 件). Layer/effect RTs are re-recorded every frame and must stay
	// LoadOpClear; persisting them double-blends last frame's layer pixels
	// (backdrop band darkening). Surface sessions must never persist:
	// swapchain FIFO rotation makes "previous content" undefined (O13 发现
	// 第三件 stays structural).
	if s.surfaceView == nil && s.presentTargetView != nil && view == s.presentTargetView {
		s.MarkPersistentContent(view)
	}
}

// IsOffscreenSession reports whether this session presents to an offscreen
// texture instead of a swapchain surface.
func (s *GPURenderSession) IsOffscreenSession() bool {
	return s != nil && s.surfaceView == nil
}

// SetPresentTargetView pins this flush's presentation target. Only that view
// may enter persistentContentViews when markViewRendered runs — intermediate
// layer/effect RT views use the same offscreen session and would otherwise be
// marked too (O13 第一件's fix was too broad; see persistentContentViews).
func (s *GPURenderSession) SetPresentTargetView(view hal.TextureView) {
	if s == nil {
		return
	}
	s.presentTargetView = view
}

// markPersistentContent registers an OFFSCREEN view whose content survives
// frame boundaries (offscreen textures are not swapchain-rotated). Persistent
// views re-enter renderedViews/colorContentViews at every BeginFrame, so
// damage-scissor LoadOpLoad loads real previous content instead of treating
// them as fresh (O13 发现第一件). Swapchain surface views must NOT be
// registered here — their FIFO-rotated buffers make "previous content"
// undefined (O13 发现第三件 stays structural).
func (s *GPURenderSession) MarkPersistentContent(view hal.TextureView) {
	if s == nil || view == nil {
		return
	}
	for i := range s.persistentContentViews {
		if s.persistentContentViews[i] == view {
			return
		}
	}
	s.persistentContentViews = append(s.persistentContentViews, view)
	s.markViewRendered(view)
	if !s.hasColorContent(view) {
		s.colorContentViews = append(s.colorContentViews, view)
	}
}

// ForgetPersistentContent drops an OFFSCREEN view from every cross-frame
// tracking list (persistent/rendered/color-content). Called when a pooled
// offscreen RT is released back to the pool: the next Acquire may hand the
// same view to an unrelated consumer, which must not inherit the previous
// owner's "content survives frames" marks (O13 深挖批：gpuframe C 腿复用
// viewC 池纹理，弃排区读回上一消费者的 bar 内容).
func (s *GPURenderSession) ForgetPersistentContent(view hal.TextureView) {
	if s == nil || view == nil {
		return
	}
	drop := func(list []hal.TextureView) []hal.TextureView {
		out := list[:0]
		for _, v := range list {
			if v != view {
				out = append(out, v)
			}
		}
		return out
	}
	s.persistentContentViews = drop(s.persistentContentViews)
	s.renderedViews = drop(s.renderedViews)
	s.colorContentViews = drop(s.colorContentViews)
	if s.lastView == view {
		s.lastView = nil
	}
}

func (s *GPURenderSession) viewRendered(view hal.TextureView) bool {
	if s == nil || view == nil {
		return false
	}
	for i := range s.renderedViews {
		if s.renderedViews[i] == view {
			return true
		}
	}
	return false
}

// GPURenderContext transfers its frameRendered/lastView into the session so the
// session can compute the correct LoadOp (Clear vs Load) for this context.
func (s *GPURenderSession) SetFrameState(frameRendered bool, lastView hal.TextureView) {
	s.frameRendered = frameRendered
	s.lastView = lastView
}

// FrameState returns the current frame tracking state after a render pass.
// GPURenderContext reads this back to maintain per-context LoadOp tracking.
func (s *GPURenderSession) FrameState() (frameRendered bool, lastView hal.TextureView) {
	return s.frameRendered, s.lastView
}

// LastCompositeFullReason returns the last surface composite reason
// ("" = damage-scissored). Nil-safe; observation only.
func (s *GPURenderSession) LastCompositeFullReason() string {
	if s == nil {
		return ""
	}
	return s.lastCompositeFullReason
}

// resolveActiveView returns the per-pass texture view to use for surface
// rendering. The per-pass target.View takes priority over the session-level
// surfaceView (which is retained for backward compatibility with callers
// that still use SetSurfaceTarget).
//
// Returns nil when rendering should use the CPU readback path.
func (s *GPURenderSession) resolveActiveView(target render.GPURenderTarget) hal.TextureView {
	if !target.View.IsNil() {
		if v := extractTextureView(target.View); v != nil {
			return v
		}
	}
	// No View → readback path. The caller is an offscreen context or
	// a context that wants CPU pixel access. Per WebGPU spec, the render
	// target is determined by what the caller passes, not by session state.
	return nil
}

// extractTextureView recovers the hal.TextureView boxed by packView
// from a gpucontext.TextureView opaque handle (no concrete type named).
func extractTextureView(view gpucontext.TextureView) hal.TextureView {
	if view.IsNil() {
		return nil
	}
	return unpackView(view)
}

// colorAttachment returns the render pass color attachment descriptor.
// When sampleCount > 1 (MSAA), renders to msaaView and resolves to targetView.
// When sampleCount == 1, renders DIRECTLY to targetView (no MSAA indirection).
// Also avoids Mesa 23.2.1 lavapipe MSAA resolve regression for offscreen textures.
func (s *GPURenderSession) colorAttachment(targetView hal.TextureView, loadOp types.LoadOp) hal.RenderPassColorAttachment {
	if s.sampleCount > 1 && s.textures.msaaView != nil {
		// Guard against invalid resolve wiring (same view/texture as MSAA color).
		if targetView == nil || targetView == s.textures.msaaView {
			return hal.RenderPassColorAttachment{
				View:       s.textures.msaaView,
				LoadOp:     loadOp,
				StoreOp:    types.StoreOpStore,
				ClearValue: types.Color{R: 0, G: 0, B: 0, A: 0},
			}
		}
		return hal.RenderPassColorAttachment{
			View:          s.textures.msaaView,
			ResolveTarget: targetView,
			LoadOp:        loadOp,
			// Keep the multisample content: a later mid-frame pass may load
			// this attachment (backdrop / layer round-trip / damage). WebGPU
			// makes LoadOpLoad after StoreOpDiscard undefined, and the final
			// pass of a frame is not knowable at encode time. ADR-021's
			// Discard optimization is therefore only safe for a frame whose
			// MSAA attachment is guaranteed single-pass.
			StoreOp:    types.StoreOpStore,
			ClearValue: types.Color{R: 0, G: 0, B: 0, A: 0},
		}
	}
	return hal.RenderPassColorAttachment{
		View:       targetView,
		LoadOp:     loadOp,
		StoreOp:    types.StoreOpStore,
		ClearValue: types.Color{R: 0, G: 0, B: 0, A: 0},
	}
}

// surfaceRenderPassDesc fills s.surfaceRPDesc for a surface/offscreen pass with
// depth+stencil. Reuses backing storage so encodeSubmit* avoids heap allocs
// every frame.
func (s *GPURenderSession) surfaceRenderPassDesc(
	label string,
	view hal.TextureView,
	colorLoadOp, stencilLoadOp, depthLoadOp types.LoadOp,
) *hal.RenderPassDescriptor {
	if !s.surfaceRPInited {
		s.surfaceRPDesc.ColorAttachments = s.surfaceColorAtt[:]
		s.surfaceRPDesc.DepthStencilAttachment = &s.surfaceDSAtt
		s.surfaceRPInited = true
	}
	s.surfaceRPDesc.Label = label
	s.surfaceColorAtt[0] = s.colorAttachment(view, colorLoadOp)
	s.surfaceDSAtt = hal.RenderPassDepthStencilAttachment{
		View:              s.textures.stencilView,
		DepthLoadOp:       depthLoadOp,
		DepthStoreOp:      types.StoreOpDiscard,
		DepthClearValue:   1.0,
		StencilLoadOp:     stencilLoadOp,
		StencilStoreOp:    types.StoreOpStore,
		StencilClearValue: 0,
	}
	return &s.surfaceRPDesc
}

// effectiveDimensions returns the width and height to use for MSAA textures
// and viewport. When rendering to a view, uses the view dimensions; otherwise
// uses the CPU readback target dimensions.
func (s *GPURenderSession) effectiveDimensions(target render.GPURenderTarget, activeView hal.TextureView) (uint32, uint32) {
	if activeView != nil {
		// Per-pass view dimensions from target take priority.
		if !target.View.IsNil() && target.ViewWidth > 0 && target.ViewHeight > 0 {
			return target.ViewWidth, target.ViewHeight
		}
		// Fall back to session-level surface dimensions (backward compat).
		if s.surfaceWidth > 0 && s.surfaceHeight > 0 {
			return s.surfaceWidth, s.surfaceHeight
		}
	}
	return uint32(target.Width), uint32(target.Height) //nolint:gosec // dimensions always fit uint32
}

// ensureTexturesForView creates or ensures MSAA/stencil textures sized for
// the active render target. In surface/view mode only MSAA and stencil are
// created (the view itself is the resolve target). In offscreen mode a
// resolve texture is also created for CPU readback.
//
// When the dimensions change (e.g., switching from a 100x100 offscreen target
// to a 700x500 swapchain within the same frame), old textures must be
// destroyed. If there are in-flight command buffers from earlier flushes in
// the same frame, we must drain the GPU first — otherwise destroying MSAA
// textures referenced by in-flight render passes is undefined behavior.
func (s *GPURenderSession) ensureTexturesForView(activeView hal.TextureView, w, h uint32) error {
	// Drain before destroying session textures when size OR mode changes.
	// Surface mode drops resolve; offscreen mode recreates it. Destroying
	// textures still referenced by in-flight surface CBs is undefined and
	// surfaces as invalid session_resolve_view on the next Submit under VRAM pressure.
	hasSessionTex := s.textures.msaaTex != nil || s.textures.stencilTex != nil || s.textures.resolveTex != nil
	sizeChanged := hasSessionTex && (s.textures.width != w || s.textures.height != h)
	modeNeedsResolve := activeView == nil
	hasResolve := s.textures.resolveTex != nil
	modeChanged := hasSessionTex && (modeNeedsResolve != hasResolve)
	if (sizeChanged || modeChanged) && (len(s.prevCmdBufs) > 0 || hasSessionTex) && activeView == nil {
		// Offscreen only: no present barrier exists, so drain before
		// destroying. Surface mode (activeView != nil) skips the drain:
		// retired textures go through the res registry and release at the
		// next BeginFrame SubmitDone after the present barrier (Flutter
		// fl_framebuffer parity: glDelete with no glFinish). Draining here
		// stalled every resize-storm frame (glFinish each step, p99 ~376ms
		// on GL).
		s.drainQueue()
		s.freePrevCmdBufs()
	}

	if activeView != nil {
		return s.textures.ensureSurfaceTextures(s.device, w, h, "session", s.sampleCount)
	}
	return s.textures.ensureTextures(s.device, w, h, "session", s.sampleCount)
}

// SetScissorRect sets the scissor rect for subsequent GPU draw commands.
// Coordinates are in device pixels. The scissor rect clips all rendering
// to the rectangle (x, y, w, h).
func (s *GPURenderSession) SetScissorRect(x, y, w, h uint32) {
	s.scissorRect = &[4]uint32{x, y, w, h}
}

// ClearScissorRect removes the scissor rect, restoring full-framebuffer
// rendering for subsequent draw commands.
func (s *GPURenderSession) ClearScissorRect() {
	s.scissorRect = nil
}

// applyScissorRect applies the current scissor rect (if any) to the given
// render pass encoder. Call this after BeginRenderPass and before draw calls.
func (s *GPURenderSession) applyScissorRect(rp hal.RenderPassEncoder) {
	if s.scissorRect != nil {
		rp.SetScissorRect(s.scissorRect[0], s.scissorRect[1], s.scissorRect[2], s.scissorRect[3])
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
	// C5 fix: drain even while deferSurfaceSubmit is set. A deferred layer CB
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
	// Submit and left the composite CB alone (extra Finish/Submit tax on L3).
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
		allSDF = g.SDFShapes
		allConvex = g.ConvexCommands
		allStencil = g.StencilPaths
		allImage = g.ImageCommands
		allGPUTex = g.GPUTextureCommands
		allText = g.TextBatches
		allGlyph = g.GlyphMaskBatches
		gOff[0] = groupOffset{
			sdfCount: len(allSDF), convexCount: len(allConvex), stencilCount: len(allStencil),
			imageCount: len(allImage), gpuTexCount: len(allGPUTex), textCount: len(allText), glyphCount: len(allGlyph),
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
		allSDF = s.scratchSDF
		allConvex = s.scratchConvex
		allStencil = s.scratchStencil
		allImage = s.scratchImage
		allGPUTex = s.scratchGPUTex
		allText = s.scratchText
		allGlyph = s.scratchGlyph
	}

	// Build combined resources (single buffer write per tier).
	var combinedSdfRes *sdfFrameResources
	if len(allSDF) > 0 {
		res, err := s.buildSDFResources(allSDF, w, h)
		if err != nil {
			return fmt.Errorf("build SDF resources: %w", err)
		}
		combinedSdfRes = res
	}

	var combinedConvexRes *convexFrameResources
	if len(allConvex) > 0 {
		res, err := s.buildConvexResources(allConvex, w, h)
		if err != nil {
			return fmt.Errorf("build convex resources: %w", err)
		}
		combinedConvexRes = res
	}

	var combinedStencilRes []*stencilCoverBuffers
	if len(allStencil) > 0 {
		res, err := s.buildStencilResourcesBatch(allStencil, w, h)
		if err != nil {
			return fmt.Errorf("build stencil resources: %w", err)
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
			return fmt.Errorf("build image resources: %w", err)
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
			return fmt.Errorf("build gpu texture resources: %w", err)
		}
		combinedGPUTexRes = res
	}

	var combinedTextRes *textFrameResources
	if len(allText) > 0 {
		res, err := s.prepareTextResources(allText)
		if err != nil {
			return err
		}
		combinedTextRes = res
	}

	var combinedGlyphRes *glyphMaskFrameResources
	if len(allGlyph) > 0 {
		res, err := s.prepareGlyphMaskResources(allGlyph)
		if err != nil {
			return err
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
			return fmt.Errorf("get clip bind group for group %d: %w", i, err)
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

	// ADR-021 + R6 flicker fix: damage scissoring is only correct when the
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
	//     bands, blanking static content for a frame (R6 "稳态闪屏、拖拽
	//     resize 时正常": InFullRecovery forced full paints which hid it).
	// Unsafe case: real MSAA (sampleCount>1). The pass renders into msaaView
	// and resolves with StoreOp=DontCare, so previous swapchain content
	// cannot be loaded after the resolve — drop the damage plan entirely.
	//
	// R6 round 2: LoadOpLoad alone is STILL wrong on a fresh swapchain view.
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
	if os.Getenv("WR_PASSDBG") == "1" {
		fmt.Fprintf(os.Stderr, "PASS f=%d view=%p %dx%d vr=%v carry=%v color=%v hasDmg=%v afterDmg=%d blit=%v sc=%d\n",
			s.dbgFrame, activeView, w, h, s.viewRendered(activeView), s.isSurfaceCarry(activeView),
			s.hasColorContent(activeView), hasDamage, len(target.DamageRects), blitOnly, s.sampleCount)
	}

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

// Size returns the current shared texture dimensions.
func (s *GPURenderSession) Size() (uint32, uint32) {
	return s.textures.width, s.textures.height
}

// Destroy releases all GPU resources held by the session. Safe to call
// multiple times or on a session with no allocated resources.
// The surface view is not destroyed -- it is owned by the caller.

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
	// R6-2: drop shrink hysteresis with the buffers.
	s.imgLastStagingNeed, s.imgLastVertNeed, s.imgLastSlabNeed = 0, 0, 0
	s.imgCalmStaging, s.imgCalmVert, s.imgCalmSlab = 0, 0, 0
	if s.imageVertBuf != nil {
		s.imageVertBuf.Destroy()
		s.imageVertBuf = nil
		s.imageVertBufCap = 0
	}
	// P3.7 batch 3a: material-leg frame storage + per-effect pipeline cache.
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
	// R6-2: drop shrink hysteresis with the buffers.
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

// sdfFrameResources holds per-frame GPU resources for SDF rendering.
type sdfFrameResources struct {
	vertBuf     hal.Buffer
	uniformBuf  hal.Buffer
	bindGroup   hal.BindGroup
	vertCount   uint32
	firstVertex uint32 // offset into shared vertex buffer (for scissor group sub-ranges)
}

// ensurePipelines creates core shape pipelines (SDF + convex).
// F17 VRAM: stencil / image / depth-clip / text are ensured on demand so a
// clear/solid present does not compile the full pipeline set (first-frame
// +~128MiB on 940MX was mostly unused stage compile + driver heaps).
// applyColorFormat stamps the session's target format onto every pipeline
// owner that is already instantiated. M5 P4: an RGBA16Float session target
// rebuilds the pipelines with that format; the zero value keeps BGRA8.
func (s *GPURenderSession) applyColorFormat() {
	if s == nil {
		return
	}
	if s.depthClipPipeline != nil {
		s.depthClipPipeline.colorFormat = s.colorFormat
	}
	if s.sdfPipeline != nil {
		s.sdfPipeline.colorFormat = s.colorFormat
	}
	if s.convexRenderer != nil {
		s.convexRenderer.colorFormat = s.colorFormat
	}
	if s.stencilRenderer != nil {
		s.stencilRenderer.colorFormat = s.colorFormat
	}
	if s.imagePipeline != nil {
		s.imagePipeline.colorFormat = s.colorFormat
	}
	if s.textPipeline != nil {
		s.textPipeline.colorFormat = s.colorFormat
	}
	if s.glyphMaskPipeline != nil {
		s.glyphMaskPipeline.colorFormat = s.colorFormat
	}
}

func (s *GPURenderSession) ensurePipelines() error {
	s.applyColorFormat()
	// Warm path: clip/mask layouts stable and core pipelines present.
	if s.pipelinesReady &&
		s.pipelinesReadyClip == s.clipBindLayout &&
		s.pipelinesReadyMask == s.maskBindLayout &&
		s.sdfPipeline != nil && s.sdfPipeline.pipelineWithStencil != nil &&
		s.convexRenderer != nil && s.convexRenderer.pipelineWithStencil != nil {
		s.lastEnsurePipelines = 0
		s.ensurePipelinesFastN++
		return nil
	}
	s.lastEnsurePipelines = 1
	s.ensurePipelinesFullN++

	if err := s.ensureMaskBindLayout(); err != nil {
		return fmt.Errorf("mask bind layout: %w", err)
	}

	if s.sdfPipeline == nil {
		s.sdfPipeline = NewSDFRenderPipeline(s.device, s.queue, s.sampleCount)
		s.sdfPipeline.colorFormat = s.colorFormat
		s.ownsShapePipelines = true
	}
	if s.ownsShapePipelines {
		s.sdfPipeline.SetClipBindLayout(s.clipBindLayout)
		s.sdfPipeline.SetMaskBindLayout(s.maskBindLayout)
		if err := s.sdfPipeline.ensurePipelineWithStencil(); err != nil {
			return fmt.Errorf("SDF pipeline: %w", err)
		}
	} else if err := s.sdfPipeline.EnsureSharedBase(); err != nil {
		// Shared renderer: layouts were pinned once by GPUShared, never
		// per-session Set — present pipelines are left untouched.
		return fmt.Errorf("SDF pipeline: %w", err)
	}

	if s.convexRenderer == nil {
		s.convexRenderer = NewConvexRenderer(s.device, s.queue, s.sampleCount)
		s.convexRenderer.colorFormat = s.colorFormat
		s.ownsShapePipelines = true
	}
	if s.ownsShapePipelines {
		s.convexRenderer.SetClipBindLayout(s.clipBindLayout)
		s.convexRenderer.SetMaskBindLayout(s.maskBindLayout)
		if err := s.convexRenderer.ensurePipelineWithStencil(); err != nil {
			return fmt.Errorf("convex pipeline: %w", err)
		}
	} else if err := s.convexRenderer.EnsureSharedBase(); err != nil {
		return fmt.Errorf("convex pipeline: %w", err)
	}
	if err := s.ensureMaskDefaults(); err != nil {
		return fmt.Errorf("mask defaults: %w", err)
	}

	// Opt-in linear targets need the stencil/cover pipeline in the same
	// target format as the SDF/convex pipelines; otherwise a stencil-then-
	// cover fill still uses the shared default-format cover shader and writes
	// raw values into the sRGB attachment (P3.1b-2b window).
	if isSRGBFormat(colorFormatOr(s.colorFormat)) {
		if err := s.ensureStencilPipelines(); err != nil {
			return err
		}
	}

	s.pipelinesReady = true
	s.pipelinesReadyClip = s.clipBindLayout
	s.pipelinesReadyMask = s.maskBindLayout
	return nil
}

// ensureStencilPipelines creates stencil-then-cover pipelines when needed.
func (s *GPURenderSession) ensureStencilPipelines() error {
	if s.device == nil {
		return fmt.Errorf("ensure stencil: nil device")
	}
	if err := s.ensureMaskBindLayout(); err != nil {
		return err
	}
	// A session that owns its shape pipelines must not keep a shared stencil
	// renderer whose shaders/pipelines were baked for another target format:
	// mutating colorFormat after the fact would leave the cover shader and its
	// pipeline in the old format. Drop the borrowed reference and build one
	// owned by this session.
	if s.ownsShapePipelines && s.stencilRenderer != nil &&
		colorFormatOr(s.stencilRenderer.colorFormat) != colorFormatOr(s.colorFormat) {
		s.stencilRenderer = nil
	}
	if s.stencilRenderer == nil {
		s.stencilRenderer = NewStencilRenderer(s.device, s.queue, s.sampleCount)
		s.stencilRenderer.colorFormat = s.colorFormat
		s.ownsShapePipelines = true
	}
	s.stencilRenderer.setSurfaceCache(s.surfaceCache)
	if s.ownsShapePipelines {
		stencilMaskMismatch := s.maskBindLayout != nil &&
			s.stencilRenderer.coverPipeMaskLayout != s.maskBindLayout
		stencilClipMismatch := s.clipBindLayout != nil && !s.stencilRenderer.coverPipeLayoutHasClip
		stencilMissing := s.stencilRenderer.nonZeroStencilPipeline == nil || s.stencilRenderer.uniformLayout == nil
		s.stencilRenderer.SetClipBindLayout(s.clipBindLayout)
		s.stencilRenderer.SetMaskBindLayout(s.maskBindLayout)
		if stencilMissing || stencilClipMismatch || stencilMaskMismatch {
			s.stencilRenderer.destroyPipelines()
			s.stencilRenderer.SetClipBindLayout(s.clipBindLayout)
			s.stencilRenderer.SetMaskBindLayout(s.maskBindLayout)
			if err := s.stencilRenderer.createPipelines(); err != nil {
				return fmt.Errorf("stencil pipelines: %w", err)
			}
		}
		return nil
	}
	// Shared renderer: layouts are pinned process-wide by GPUShared — no
	// per-session Set, no destroy-on-mismatch. Missing pipelines are built
	// once under the renderer's creation lock.
	return s.stencilRenderer.EnsureSharedBase()
}

// ensureImagePipeline creates textured-quad pipelines for DrawImage / GPU tex.
func (s *GPURenderSession) ensureImagePipeline() error {
	if s.device == nil {
		return fmt.Errorf("ensure image: nil device")
	}
	if s.imagePipeline == nil {
		s.imagePipeline = NewTexturedQuadPipeline(s.device, s.queue, s.sampleCount)
		s.imagePipeline.colorFormat = s.colorFormat
	}
	// The textured_quad shader declares clip params at group(1): the layout
	// must include the clip BGL or CreateRenderPipeline fails validation
	// (J5 campaign — standalone sessions reach here before
	// ensureClipBindLayout has lazily created it).
	if err := s.ensureClipBindLayout(); err != nil {
		return fmt.Errorf("ensure clip bind layout: %w", err)
	}
	s.imagePipeline.SetClipBindLayout(s.clipBindLayout)
	if err := s.imagePipeline.ensurePipelineWithStencil(); err != nil {
		return fmt.Errorf("image pipeline: %w", err)
	}
	// I.03: bicubic convolution variants (stencil + depth-clip) compile once,
	// so bicubic draws never silently fall through with a nil pipeline.
	if err := s.imagePipeline.ensureBicubicPipelines(); err != nil {
		return fmt.Errorf("image bicubic pipeline: %w", err)
	}
	if s.imageCache == nil {
		s.imageCache = NewImageCache(s.device, s.queue)
		s.imageCache.SetRetireHook(s.RetireTexture)
	}
	// ShaderEffect.Close evicts this session's material cache (P3.7 batch 3a).
	// Same id overwrites, so re-registration stays idempotent.
	render.RegisterShaderEffectEvictor(fmt.Sprintf("material-session-%p", s), s.userMaterial.evictEffect)
	return nil
}

// ensureYUVSessionPipelines builds the YUV convert variants for this
// frame's video draws plus the matching blit variant. Missing variants
// skip the draw (CPU fallback), never silently change pixels.
func (s *GPURenderSession) ensureYUVSessionPipelines() error {
	if s == nil || s.device == nil {
		return fmt.Errorf("ensure yuv: nil session or device")
	}
	if s.imagePipeline == nil {
		s.imagePipeline = NewTexturedQuadPipeline(s.device, s.queue, s.sampleCount)
		s.imagePipeline.colorFormat = s.colorFormat
	}
	if err := s.ensureClipBindLayout(); err != nil {
		return fmt.Errorf("ensure clip bind layout: %w", err)
	}
	s.imagePipeline.SetClipBindLayout(s.clipBindLayout)
	if err := s.imagePipeline.ensureYUVPipelines(); err != nil {
		return err
	}
	return s.imagePipeline.ensureYUVBlitPipeline()
}

// ensureImageBlitPipeline creates only the blit compositor pipeline.
func (s *GPURenderSession) ensureImageBlitPipeline() error {
	if s.device == nil {
		return fmt.Errorf("ensure blit: nil device")
	}
	if s.imagePipeline == nil {
		s.imagePipeline = NewTexturedQuadPipeline(s.device, s.queue, s.sampleCount)
		s.imagePipeline.colorFormat = s.colorFormat
	}
	// Wire the shared RRect clip layout: clipped subtrees are cacheable since
	// C8, so compositor blits can carry a rounded clip (ensureBlitPipeline
	// rebuilds its layout from this).
	if err := s.ensureClipBindLayout(); err != nil {
		return fmt.Errorf("ensure clip bind layout: %w", err)
	}
	s.imagePipeline.SetClipBindLayout(s.clipBindLayout)
	// Was recursive self-call → stack overflow on particle/image blit path.
	if err := s.imagePipeline.ensureBlitPipeline(); err != nil {
		return fmt.Errorf("blit pipeline: %w", err)
	}
	return nil
}

// ensureStagePipelines creates optional stages for this frame's command mix.
func (s *GPURenderSession) ensureStagePipelines(needStencil, needImage, needDepthClip bool) error {
	if needStencil {
		if err := s.ensureStencilPipelines(); err != nil {
			return err
		}
	}
	if needImage {
		if err := s.ensureImagePipeline(); err != nil {
			return err
		}
	}
	if needDepthClip {
		// Defensive: session constructors must create the depth-clip
		// pipeline (NewGPURenderSession), but re-create if it was absent
		// (e.g. future call sites) so GPU-CLIP-003a stays live.
		if s.depthClipPipeline == nil {
			s.depthClipPipeline = NewDepthClipPipeline(s.device, s.queue, s.sampleCount)
		}
		// GPU-CLIP-003a: compile the depth-clip pipeline (stencil fill +
		// cover-to-depth) before any group builds depth clip resources.
		// Without this, uniformBGL is nil, BuildClipResources fails with
		// "layout is nil", the group gets no depthClipRes, and arbitrary
		// path clips (Clip/ClipPreserve) draw straight through the region.
		if err := s.depthClipPipeline.ensurePipeline(); err != nil {
			return err
		}
		if err := s.ensureDepthClipPipelineVariants(); err != nil {
			return err
		}
	}
	return nil
}

// hasAnyDepthClip returns true if any group in the slice has depth clipping active.
func (s *GPURenderSession) hasAnyDepthClip(grpRes []groupResources) bool {
	for i := range grpRes {
		if grpRes[i].hasDepthClip {
			return true
		}
	}
	return false
}

// ensureDepthClipPipelineVariants creates the depth-clipped pipeline variant
// for each renderer that participates in the render pass. These are created
// lazily (only when at least one group uses depth clipping) to avoid
// unnecessary GPU pipeline compilation for the common no-clip case.
func (s *GPURenderSession) ensureDepthClipPipelineVariants() error {
	if s.sdfPipeline == nil || s.convexRenderer == nil {
		if err := s.ensurePipelines(); err != nil {
			return err
		}
	}
	if err := s.sdfPipeline.ensureDepthClipPipeline(); err != nil {
		return fmt.Errorf("SDF depth clip pipeline: %w", err)
	}
	if err := s.convexRenderer.ensureDepthClipPipeline(); err != nil {
		return fmt.Errorf("convex depth clip pipeline: %w", err)
	}
	if s.stencilRenderer != nil {
		if err := s.stencilRenderer.ensureDepthClipPipelines(); err != nil {
			return fmt.Errorf("stencil depth clip pipelines: %w", err)
		}
	}
	if s.imagePipeline != nil {
		if err := s.imagePipeline.ensureDepthClipPipeline(); err != nil {
			return fmt.Errorf("image depth clip pipeline: %w", err)
		}
	}
	if s.textPipeline != nil {
		if err := s.textPipeline.ensureDepthClipPipeline(); err != nil {
			return fmt.Errorf("MSDF text depth clip pipeline: %w", err)
		}
	}
	if s.glyphMaskPipeline != nil {
		if err := s.glyphMaskPipeline.ensureDepthClipPipeline(); err != nil {
			return fmt.Errorf("glyph mask depth clip pipeline: %w", err)
		}
	}
	return nil
}

func (s *GPURenderSession) ensureClipBindLayout() error {
	if s.clipBindLayout == nil {
		layout, err := createClipBindGroupLayout(s.device, "clip_bind_layout")
		if err != nil {
			return fmt.Errorf("create clip bind layout: %w", err)
		}
		s.clipBindLayout = layout
		s.clipLayoutOwned = true
	}
	if s.noClipBindGroup != nil {
		return nil
	}

	// Create the no-clip uniform buffer (clip_enabled=0.0).
	noClip := NoClipParams()
	buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
		Label: "clip_no_clip_uniform",
		Size:  clipParamsSize,
		Usage: types.BufferUsageUniform | types.BufferUsageCopyDst,
	})
	if err != nil {
		return fmt.Errorf("create no-clip uniform buffer: %w", err)
	}
	if err := s.queue.WriteBuffer(buf, 0, noClip.Bytes()); err != nil {
		buf.Destroy()
		return fmt.Errorf("write no-clip uniform buffer: %w", err)
	}
	s.noClipUniformBuf = buf

	bg, err := s.device.CreateBindGroup(&hal.BindGroupDescriptor{
		Label:  "clip_no_clip_bind",
		Layout: s.clipBindLayout,
		Entries: []hal.BindGroupEntry{
			{Binding: 0, Buffer: buf, Offset: 0, Size: clipParamsSize},
		},
	})
	if err != nil {
		return fmt.Errorf("create no-clip bind group: %w", err)
	}
	s.noClipBindGroup = bg
	return nil
}

// getClipBindGroup returns a bind group for the given ClipParams. If params
// is nil, returns the shared no-clip bind group. Otherwise, allocates from
// a pool of per-frame clip uniform buffers.
func (s *GPURenderSession) getClipBindGroup(params *ClipParams) (hal.BindGroup, error) {
	if params == nil {
		return s.noClipBindGroup, nil
	}

	// Reuse from pool if available.
	idx := s.clipPoolUsed
	s.clipBytesScratch = params.BytesInto(s.clipBytesScratch)
	// Each clip owns its bytes until the queue drains: GLES stages
	// WriteBuffer payloads by reference and reads them at Submit, so handing
	// the shared scratch to several pool buffers made every clip read the
	// last group's rect.
	clipData := append([]byte(nil), s.clipBytesScratch...)
	if idx < len(s.clipUniformPool) {
		// Reuse existing buffer, just update its contents.
		if err := s.queueWriteBuffer(s.clipUniformPool[idx], 0, clipData); err != nil {
			return nil, fmt.Errorf("write clip uniform: %w", err)
		}
		s.clipPoolUsed++
		return s.clipBindPool[idx], nil
	}

	// Grow pool: create new buffer and bind group.
	buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
		Label: fmt.Sprintf("clip_uniform_%d", idx),
		Size:  clipParamsSize,
		Usage: types.BufferUsageUniform | types.BufferUsageCopyDst,
	})
	if err != nil {
		return nil, fmt.Errorf("create clip uniform buffer: %w", err)
	}
	if err := s.queueWriteBuffer(buf, 0, clipData); err != nil {
		buf.Destroy()
		return nil, fmt.Errorf("write clip uniform: %w", err)
	}
	bg, err := s.device.CreateBindGroup(&hal.BindGroupDescriptor{
		Label:  fmt.Sprintf("clip_bind_%d", idx),
		Layout: s.clipBindLayout,
		Entries: []hal.BindGroupEntry{
			{Binding: 0, Buffer: buf, Offset: 0, Size: clipParamsSize},
		},
	})
	if err != nil {
		buf.Destroy()
		return nil, fmt.Errorf("create clip bind group: %w", err)
	}
	s.clipUniformPool = append(s.clipUniformPool, buf)
	s.clipBindPool = append(s.clipBindPool, bg)
	s.clipPoolUsed++
	return bg, nil
}

// Pipeline creation methods use this to include the clip layout in their
// pipeline layouts. Must call ensureClipBindLayout() first.

// Safe to call multiple times.
func (s *GPURenderSession) ensureMaskBindLayout() error {
	if s.maskBindLayout != nil {
		return nil
	}
	layout, err := createMaskBindGroupLayout(s.device, "session_mask_bind_layout")
	if err != nil {
		return fmt.Errorf("create mask bind layout: %w", err)
	}
	s.maskBindLayout = layout
	s.maskLayoutOwned = true
	return nil
}

func (s *GPURenderSession) ensureMaskDefaults() error {
	if s.noMaskBindGroup != nil {
		return nil
	}
	if s.device == nil {
		return fmt.Errorf("ensure mask defaults: nil device (session not bound)")
	}
	if err := s.ensureMaskBindLayout(); err != nil {
		return err
	}
	layout := s.maskBindLayout

	// 1x1 white R8 — samples as coverage 1.0 when mask_enabled=0 path still samples.
	tex, err := s.device.CreateTexture(&hal.TextureDescriptor{
		Label:         "convex_nomask_r8",
		Size:          hal.Extent3D{Width: 1, Height: 1, DepthOrArrayLayers: 1},
		MipLevelCount: 1, SampleCount: 1, Dimension: types.TextureDimension2D,
		Format: types.TextureFormatR8Unorm,
		Usage:  types.TextureUsageTextureBinding | types.TextureUsageCopyDst,
	})
	if err != nil {
		return fmt.Errorf("create no-mask texture: %w", err)
	}
	view, err := s.device.CreateTextureView(tex, &hal.TextureViewDescriptor{
		Label: "convex_nomask_view", Format: types.TextureFormatR8Unorm,
		Dimension: types.TextureViewDimension2D, Aspect: types.TextureAspectAll, MipLevelCount: 1,
	})
	if err != nil {
		tex.Destroy()
		return fmt.Errorf("create no-mask view: %w", err)
	}
	if err := s.queue.WriteTexture(
		&hal.ImageCopyTexture{Texture: tex, MipLevel: 0},
		[]byte{255},
		&hal.ImageDataLayout{BytesPerRow: 256, RowsPerImage: 1},
		&hal.Extent3D{Width: 1, Height: 1, DepthOrArrayLayers: 1},
	); err != nil {
		view.Destroy()
		tex.Destroy()
		return fmt.Errorf("upload no-mask texel: %w", err)
	}

	samp, err := s.device.CreateSampler(&hal.SamplerDescriptor{
		Label:        "convex_mask_samp",
		AddressModeU: types.AddressModeClampToEdge,
		AddressModeV: types.AddressModeClampToEdge,
		AddressModeW: types.AddressModeClampToEdge,
		MagFilter:    types.FilterModeNearest,
		MinFilter:    types.FilterModeNearest,
		MipmapFilter: types.MipmapFilterModeNearest,
	})
	if err != nil {
		view.Destroy()
		tex.Destroy()
		return fmt.Errorf("create mask sampler: %w", err)
	}

	uOff := NoMaskParams()
	ubuf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
		Label: "convex_nomask_uniform",
		Size:  maskParamsSize,
		Usage: types.BufferUsageUniform | types.BufferUsageCopyDst,
	})
	if err != nil {
		samp.Destroy()
		view.Destroy()
		tex.Destroy()
		return fmt.Errorf("create no-mask uniform: %w", err)
	}
	if err := s.queue.WriteBuffer(ubuf, 0, uOff.Bytes()); err != nil {
		ubuf.Destroy()
		samp.Destroy()
		view.Destroy()
		tex.Destroy()
		return fmt.Errorf("write no-mask uniform: %w", err)
	}

	bg, err := s.device.CreateBindGroup(&hal.BindGroupDescriptor{
		Label:  "convex_nomask_bg",
		Layout: layout,
		Entries: []hal.BindGroupEntry{
			{Binding: 0, TextureView: view},
			{Binding: 1, Sampler: samp},
			{Binding: 2, Buffer: ubuf, Offset: 0, Size: maskParamsSize},
		},
	})
	if err != nil {
		ubuf.Destroy()
		samp.Destroy()
		view.Destroy()
		tex.Destroy()
		return fmt.Errorf("create no-mask bind group: %w", err)
	}

	// Enabled mask uniform (reused; view changes per frame).
	uOn := &MaskParams{Enabled: 1}
	ubufOn, err := s.device.CreateBuffer(&hal.BufferDescriptor{
		Label: "convex_mask_on_uniform",
		Size:  maskParamsSize,
		Usage: types.BufferUsageUniform | types.BufferUsageCopyDst,
	})
	if err != nil {
		bg.Destroy()
		ubuf.Destroy()
		samp.Destroy()
		view.Destroy()
		tex.Destroy()
		return fmt.Errorf("create mask-on uniform: %w", err)
	}
	if err := s.queue.WriteBuffer(ubufOn, 0, uOn.Bytes()); err != nil {
		ubufOn.Destroy()
		bg.Destroy()
		ubuf.Destroy()
		samp.Destroy()
		view.Destroy()
		tex.Destroy()
		return fmt.Errorf("write mask-on uniform: %w", err)
	}

	s.noMaskTex = tex
	s.noMaskView = view
	s.maskSampler = samp
	s.noMaskUniform = ubuf
	s.noMaskBindGroup = bg
	s.maskUniform = ubufOn
	s.maskBindGroup = bg
	s.maskBGOwned = false
	return nil
}

// When shared has an active MaskAware R8 texture, cover shaders sample it inline.
func (s *GPURenderSession) PrepareFrameMask(shared *GPUShared) error {
	if err := s.ensureMaskDefaults(); err != nil {
		return err
	}
	// Drop previous owned active BG (not the shared noMask one).
	if s.maskBGOwned && s.maskBindGroup != nil && s.maskBindGroup != s.noMaskBindGroup {
		s.maskBindGroup.Destroy()
	}
	s.maskBindGroup = s.noMaskBindGroup
	s.maskBGOwned = false

	if shared == nil {
		return nil
	}
	view, ok := shared.MaskTextureView()
	if !ok || view == nil {
		return nil
	}
	layout := s.maskBindLayout
	if layout == nil {
		return nil
	}
	bg, err := s.device.CreateBindGroup(&hal.BindGroupDescriptor{
		Label:  "frame_mask_active_bg",
		Layout: layout,
		Entries: []hal.BindGroupEntry{
			{Binding: 0, TextureView: view},
			{Binding: 1, Sampler: s.maskSampler},
			{Binding: 2, Buffer: s.maskUniform, Offset: 0, Size: maskParamsSize},
		},
	})
	if err != nil {
		return fmt.Errorf("create active mask bind group: %w", err)
	}
	s.maskBindGroup = bg
	s.maskBGOwned = true
	return nil
}

func (s *GPURenderSession) frameMaskBindGroup() hal.BindGroup {
	if s.maskBindGroup != nil {
		return s.maskBindGroup
	}
	return s.noMaskBindGroup
}

func (s *GPURenderSession) releaseMaskResources() {
	if s.maskBGOwned && s.maskBindGroup != nil && s.maskBindGroup != s.noMaskBindGroup {
		s.maskBindGroup.Destroy()
	}
	s.maskBindGroup = nil
	s.maskBGOwned = false
	if s.maskLayoutOwned && s.maskBindLayout != nil {
		s.maskBindLayout.Destroy()
		s.maskBindLayout = nil
	} else {
		// Borrowed from GPUShared (see clip layout above).
		s.maskBindLayout = nil
	}
	s.maskLayoutOwned = false
	if s.noMaskBindGroup != nil {
		s.noMaskBindGroup.Destroy()
		s.noMaskBindGroup = nil
	}
	if s.noMaskUniform != nil {
		s.noMaskUniform.Destroy()
		s.noMaskUniform = nil
	}
	if s.maskUniform != nil {
		s.maskUniform.Destroy()
		s.maskUniform = nil
	}
	if s.maskSampler != nil {
		s.maskSampler.Destroy()
		s.maskSampler = nil
	}
	if s.noMaskView != nil {
		s.noMaskView.Destroy()
		s.noMaskView = nil
	}
	if s.noMaskTex != nil {
		s.noMaskTex.Destroy()
		s.noMaskTex = nil
	}
}

func (s *GPURenderSession) ClipBindLayout() hal.BindGroupLayout {
	return s.clipBindLayout
}

// ensureTextPipeline creates the MSDF text pipeline on demand. Called only
// when text batches are present. Returns error if shader compilation fails.
func (s *GPURenderSession) ensureTextPipeline() error {
	if s.textPipeline == nil {
		s.textPipeline = NewMSDFTextPipeline(s.device, s.queue, s.sampleCount)
		s.textPipeline.colorFormat = s.colorFormat
	}
	s.textPipeline.SetClipBindLayout(s.clipBindLayout)
	if err := s.textPipeline.ensurePipelineWithStencil(); err != nil {
		return fmt.Errorf("text pipeline: %w", err)
	}
	return nil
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
			s.RetireBuffer(s.sdfVertBuf) // P6 grow fix: previous frame's CBs may still reference it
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
	// be pure O(n) tax on L3 before the unavoidable WriteBuffer.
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
			// SubmitDone (K24).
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
			s.RetireBuffer(s.textVertBuf) // P6 grow fix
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
			s.RetireBuffer(s.textIdxBuf) // P6 grow fix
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

// ensureTextBatchPools grows the bind group/view pools to at
// least n entries. Uniforms ride the shared slab (no per-batch buffers);
// bind groups address slab slots by offset. Existing entries are preserved.
func (s *GPURenderSession) ensureTextBatchPools(n int) {
	for len(s.textBindGroups) < n {
		s.textBindGroups = append(s.textBindGroups, nil) // bind group created lazily
		s.textBGViews = append(s.textBGViews, nil)
	}
}

// ensureTextUniformSlab grows the shared batch-uniform slab (image slab
// parity: one buffer, 256B stride, one upload). Legacy per-batch uniform
// buffers are retired once; bind groups are invalidated on slab recreate
// (offsets point into the old slab).
func (s *GPURenderSession) ensureTextUniformSlab(n int) error {
	need := uint64(n) * textUniformSlotStride //nolint:gosec // bounded by batch count
	if n > 0 && (s.textUniformSlab == nil || s.textUniformSlabCap < need) {
		if s.textUniformSlab != nil {
			s.RetireBuffer(s.textUniformSlab) // P6 grow fix
			s.textUniformSlab = nil
		}
		alloc := need * 2
		if alloc < textUniformSlotStride*16 {
			alloc = textUniformSlotStride * 16
		}
		buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
			Label: "text_uniform_slab",
			Size:  alloc,
			Usage: types.BufferUsageUniform | types.BufferUsageCopyDst,
		})
		if err != nil {
			s.textUniformSlab = nil
			s.textUniformSlabCap = 0
			return fmt.Errorf("create text uniform slab: %w", err)
		}
		s.textUniformSlab = buf
		s.textUniformSlabCap = alloc
		s.textUniformLastValid = false
		// Bind groups hold offsets into the old slab — drop them.
		for i, bg := range s.textBindGroups {
			if bg != nil {
				s.pendingBindGroupRelease = append(s.pendingBindGroupRelease, bg)
				s.textBindGroups[i] = nil
			}
		}
		for i := range s.textBGViews {
			s.textBGViews[i] = nil
		}
	}
	// Retire legacy per-batch uniform buffers once: bind groups now
	// address the slab, so these would leak.
	if len(s.textUniformBufs) > 0 {
		for _, buf := range s.textUniformBufs {
			if buf != nil {
				s.RetireBuffer(buf)
			}
		}
		s.textUniformBufs = nil
	}
	return nil
}

// invalidateTextBindGroups destroys all cached text bind groups so they are
// recreated with updated buffer references.
func (s *GPURenderSession) invalidateTextBindGroups() {
	for i, bg := range s.textBindGroups {
		if bg != nil {
			bg.Destroy()
			s.textBindGroups[i] = nil
		}
	}
	for i := range s.textBGViews {
		s.textBGViews[i] = nil
	}
}

// SetTextAtlasPages updates the MSDF atlas page views for this session.
// Pages are non-owning references — textures are owned by GPUShared and
// shared across sessions. Bind groups are invalidated only when the page
// set actually changes: each page keeps a persistent texture, so the view
// identity is stable across data uploads.
//
// Call this after uploading atlas data to the GPU (e.g., from
// GPURenderContext.syncTextAtlases).
func (s *GPURenderSession) SetTextAtlasPages(views map[int]hal.TextureView) {
	if sameTextAtlasViews(s.textAtlasViews, views) {
		return
	}
	s.textAtlasViews = views
	s.invalidateTextBindGroups()
}

func sameTextAtlasViews(a, b map[int]hal.TextureView) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// TextPipelineRef returns the MSDF text pipeline. It is lazily created by
// ensurePipelines, so may be nil before RenderFrame is called.
func (s *GPURenderSession) TextPipelineRef() *MSDFTextPipeline {
	return s.textPipeline
}

// SetTextPipeline sets an external MSDF text pipeline for the session to use.
// The session does not own the pipeline and will not destroy it.
func (s *GPURenderSession) SetTextPipeline(p *MSDFTextPipeline) {
	s.textPipeline = p
}

// ---- Tier 6: Glyph mask text rendering ----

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
	// Ensure the image pipeline + cache before use (J5 campaign): standalone
	// sessions (tests) may reach the GetOrUpload/bind-group path without
	// ensureImagePipeline having run — production reaches it via the encode
	// path's ensure ordering.
	if err := s.ensureImagePipeline(); err != nil {
		return nil, err
	}
	if len(cmds) == 0 {
		return nil, nil //nolint:nilnil // no images
	}

	// Material-command guards (P3.7 batch 3a; 材质×透视专项 2026-11-07 放行透视):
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
	// R6-2: record this frame's peak need for the shrink hysteresis.
	s.imgLastStagingNeed = uint64(totalVertBytes) //nolint:gosec // bounded
	s.imgLastVertNeed = uint64(totalVertBytes)    //nolint:gosec // bounded
	allVertData := s.imageVertexStaging

	// Perspective quads (P3.5 batch 3): decide pipeline availability BEFORE
	// packing/upload (L3-A2: the degraded affine bytes used to be written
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
			// Material quads (P3.7 batch 3a) pack into their own 36-byte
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
			s.RetireBuffer(s.imageVertBuf) // P6 grow fix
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

	// Material quads (P3.7 batch 3a) pack into their own 36-byte buffer on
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
	// refused[i]=第 i 笔的材质模块被后端拒收（H23）⇒ 这一笔整笔不画，槽位仍占位
	// 以保持 firstVertex 与预排索引对齐。只在真有材质笔时才铺：S6.9 计时门实测——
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
				// H23：后端拒收这枚模块 ⇒ 这一笔整笔不画（下面按 i=j 跳过整段材质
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
			// 材质×透视专项（2026-11-07）：发射透传命令真权重——批 3a 此处把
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
		sampler              ImageSamplerKey // effective per-picture sampling (P3.6 batch 2)
		bicubic              bool
		blendMode            render.BlendMode
		perspective          bool
		vertBuf              hal.Buffer // nil = affine res.vertBuf; persp slots pin the 36B buffer
		firstVertex, vertCnt uint32
		cmdStart, cmdCount   uint32               // span in the image command list (group slicing)
		material             *render.ShaderEffect // non-nil = quad-material leg (batch 3a)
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
				// H23：这枚材质被后端拒收 ⇒ 这一段（同一 effect 才会成段，见
				// canMergeImageDraw）一画不交。
				i = j
				continue
			}
			// Material run (P3.7 batch 3a): one composed pipeline per effect,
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
			// P3.7 batch 1a: merged projective neighbours share one Draw, so the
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
	// R6-2: record this frame's peak need for the shrink hysteresis.
	s.imgLastSlabNeed = needSlab
	slabRecreated := false
	if nSlot > 0 && (s.imageUniformSlab == nil || s.imageUniformSlabCap < needSlab) {
		if s.imageUniformSlab != nil {
			s.RetireBuffer(s.imageUniformSlab) // P6 grow fix (old BG cache dropped below)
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
			// Material slot (P3.7 batch 3a): the user @group(0) binds the
			// effect's uniform slot + the sprite texture pair; the engine
			// @group(1) binds this slot's engine block in the material slab.
			// Both caches key on the material-slot index (contents re-packed
			// per frame; the slab offset is baked per index like the image
			// slab).
			// 材质×bicubic 纹素契约（2026-11-07）：变体键带 bicubic 位——
			// bicubic 档骑内嵌 16-tap 核模块，其余档共享 plain 模块。
			entry := materialEntries[materialKey{effect: slot.material, bicubic: slot.sampler.Bicubic}]
			// P3.7 批 3c：SetImageAt 槽位纹理（slots 1+，gen 键控）先就绪——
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
// buffer (P3.7 batch 1a). packPerspectiveQuads assigns pIdx in command order,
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
// (P3.5 batch 3) and records each perspective command's index into it via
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

// LastImageBatchStats returns the most recent image multi-quad batch stats.
func (s *GPURenderSession) LastImageBatchStats() (drawCalls, quads int) {
	return s.lastImageDrawCalls, s.lastImageQuads
}

func (s *GPURenderSession) LastSubmitPathStats() SubmitPathStats {
	return s.lastSubmitStats
}

// StagedWriteOverlaps samples the backend's upload guard (hal.Queue). The gles
// write batch counts same-drain overlapping staged writes: a non-zero value
// means an upload window reused a buffer region, so earlier command buffers
// read later bytes (see docs/RENDER_CPU_1PCT_REPLAY_PLAN.md §4).
func (s *GPURenderSession) StagedWriteOverlaps() int64 {
	if s == nil || s.queue == nil {
		return 0
	}
	return s.queue.StagedWriteOverlaps()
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

// SetDeferSurfaceSubmit toggles encode-only surface finishes.
// When true, encodeSubmitSurface* / encodeBlitOnlyPass enqueue the CB via
// EnqueueLeadingSubmit instead of Queue.Submit — caller must later
// submitWithLeading / FlushLeadingSubmitsOnly (usually Present).
func (s *GPURenderSession) SetDeferSurfaceSubmit(v bool) {
	if s == nil {
		return
	}
	if v && os.Getenv("GPUQNODEFER") == "1" { // TEMP decision-data probe
		v = false
	}
	s.deferSurfaceSubmit = v
}

// SetOffscreenBlitTarget marks the target of the current flush as an offscreen
// isolation RT (layer / effect publish view) rather than the window surface.
// encodeBlitOnlyPass then clears it transparent instead of painting the
// surface's opaque black base: an opaque clear turns a fresh layer RT into
// opaque black under its first composite blit (nested saveLayer isolation).
// Callers must reset it to false after the flush (renderer defers the reset).
func (s *GPURenderSession) SetOffscreenBlitTarget(v bool) {
	if s == nil {
		return
	}
	s.offscreenBlitTarget = v
}

// finishSurfaceSubmit either defers the finished surface CB (leading queue)
// or submits it with any pending leadings. Used by encodeSubmitSurface*.
func (s *GPURenderSession) finishSurfaceSubmit(cmd hal.CommandBuffer) error {
	if s == nil {
		return fmt.Errorf("finishSurfaceSubmit: nil session")
	}
	s.lastSubmitUsedSurface = true
	if s.deferSurfaceSubmit {
		s.EnqueueLeadingSubmit(cmd, nil)
		s.deferredConvexUses++
		return nil
	}
	return s.submitWithLeading(cmd)
}

// EnqueueLeadingSubmit holds a finished command buffer to be submitted together
// with the next surface/blit Submit.
// cleanup runs after a successful or failed submit attempt (bind-group free).
func (s *GPURenderSession) EnqueueLeadingSubmit(cmd hal.CommandBuffer, cleanup func()) {
	if s == nil || cmd == nil {
		if cleanup != nil {
			cleanup()
		}
		return
	}
	s.leadSubmitCBs = append(s.leadSubmitCBs, cmd)
	if cleanup != nil {
		s.leadSubmitClean = append(s.leadSubmitClean, cleanup)
	}
}

// withSubmitErrorScope wraps a queue submit in a validation error scope.
// WGPU validation/device errors become catchable Go errors reported through
// slogger + SubmitPathStats instead of an uncaptured abort. The scope is
// push/pop'd strictly around the closure; PushErrorScope/PopErrorScope are
// synchronous single calls (never PopErrorScopeAsync on the hot path).
func (s *GPURenderSession) withSubmitErrorScope(label string, fn func() error) error {
	if s == nil || s.device == nil || s.queue == nil {
		if fn != nil {
			return fn()
		}
		return nil
	}
	if s.submitLock != nil {
		s.submitLock.Lock()
		defer s.submitLock.Unlock()
	}
	s.device.PushErrorScope(hal.ErrorFilterValidation)
	err := fn()
	if gerr := s.device.PopErrorScope(); gerr != nil {
		s.lastSubmitStats.ErrorScopeErrors++
		slogger().Warn("wgpu submit error scope",
			"label", label, "type", gerr.Type.String(), "msg", gerr.Message, "opErr", err)
	}
	return err
}

// submitWithLeading submits optional leading CBs then cmd in one Queue.Submit.
// Leading CBs are Released after submit; cmd is retained in prevCmdBufs on success
// (same as encodeSubmitSurface). On failure cmd is FreeCommandBuffer'd.
func (s *GPURenderSession) submitWithLeading(cmd hal.CommandBuffer) error {
	if s == nil || s.queue == nil {
		return fmt.Errorf("submitWithLeading: nil session/queue")
	}
	leads := s.leadSubmitCBs
	s.leadSubmitCBs = nil
	cleans := s.leadSubmitClean
	s.leadSubmitClean = nil
	s.deferredConvexUses = 0
	// ImageCache retirements (evict/size-replace/gen==0) go through the
	// session retire hook into the registry, so they release at the next
	// SubmitDone instead of immediately after this submit returns.
	runClean := func() {
		for _, c := range cleans {
			if c != nil {
				c()
			}
		}
	}
	var all []hal.CommandBuffer
	if len(leads) == 0 {
		if cmd == nil {
			runClean()
			return nil
		}
		all = []hal.CommandBuffer{cmd}
	} else {
		all = make([]hal.CommandBuffer, 0, len(leads)+1)
		all = append(all, leads...)
		if cmd != nil {
			all = append(all, cmd)
		}
	}
	s.lastSubmitStats.Submits++
	s.lastSubmitStats.CoalescedCBs = len(all)
	var subIdx uint64
	err := s.withSubmitErrorScope("submitWithLeading", func() error {
		// Queue.Submit takes hal.CommandBuffer: convert element-wise (same
		// elements, same order, behavior unchanged). Reuse the scratch so
		// the per-submit slice header isn't regrown every flush.
		halAll := s.submitHalScratch[:0]
		for _, cb := range all {
			halAll = append(halAll, cb)
		}
		idx, serr := s.queue.Submit(halAll...)
		subIdx = idx
		return serr
	})
	if subIdx > 0 {
		// P6: retain the submission index for fence alignment / diagnostics.
		s.lastSubmissionIndex = subIdx
	}
	// Free leading CBs immediately (not tracked in prevCmdBufs).
	for _, c := range leads {
		if c != nil {
			s.device.FreeCommandBuffer(c)
		}
	}
	runClean()
	if err != nil {
		if cmd != nil {
			s.device.FreeCommandBuffer(cmd)
		}
		return err
	}
	if cmd != nil {
		s.prevCmdBufs = append(s.prevCmdBufs, cmd)
	}
	return nil
}

// FlushLeadingSubmitsOnly submits any deferred leading CBs without a trailer.
func (s *GPURenderSession) FlushLeadingSubmitsOnly() error {
	if s == nil || len(s.leadSubmitCBs) == 0 {
		return nil
	}
	return s.submitWithLeading(nil)
}

func (s *GPURenderSession) LastBatchDrawStats() BatchDrawStats {
	return s.lastBatchStats
}

// indexBytesFingerprint is a non-cryptographic 64-bit mix of index upload bytes
// . Cheaper than hash/fnv.New64a on the convex sticky path.
func indexBytesFingerprint(b []byte) uint64 {
	const (
		offset = 14695981039346656037
		prime  = 1099511628211
	)
	h := uint64(offset)
	i := 0
	n := len(b)
	for ; i+8 <= n; i += 8 {
		v := uint64(b[i]) | uint64(b[i+1])<<8 | uint64(b[i+2])<<16 | uint64(b[i+3])<<24 |
			uint64(b[i+4])<<32 | uint64(b[i+5])<<40 | uint64(b[i+6])<<48 | uint64(b[i+7])<<56
		h ^= v
		h *= prime
	}
	for ; i < n; i++ {
		h ^= uint64(b[i])
		h *= prime
	}
	// Mix length so equal prefixes with different lens differ.
	h ^= uint64(n)
	h *= prime
	return h
}

func (c *gpuTexBGSlotCache) getOrCreate(
	device hal.Device,
	layout hal.BindGroupLayout,
	uniform hal.Buffer,
	uniformOffset uint64,
	texView hal.TextureView,
	sampler hal.Sampler,
	pendingRelease *[]hal.BindGroup,
) (hal.BindGroup, error) {
	if c == nil || device == nil || layout == nil || uniform == nil || texView == nil || sampler == nil {
		return nil, fmt.Errorf("gpu tex bg: nil arg")
	}
	if os.Getenv("WR_NO_BGCACHE") != "1" {
		for i := range c.entries {
			if c.entries[i].view == texView && c.entries[i].bg != nil {
				return c.entries[i].bg, nil
			}
		}
	}
	bg, err := device.CreateBindGroup(&hal.BindGroupDescriptor{
		Label:  "gpu_tex_bind_cached",
		Layout: layout,
		Entries: []hal.BindGroupEntry{
			{Binding: 0, Buffer: uniform, Offset: uniformOffset, Size: imageUniformSize},
			{Binding: 1, TextureView: texView},
			{Binding: 2, Sampler: sampler},
		},
	})
	if err != nil {
		return nil, err
	}
	slot := c.next % len(c.entries)
	c.next++
	if old := c.entries[slot].bg; old != nil && pendingRelease != nil {
		// Defer release until after Submit (BG may still be referenced by in-flight CB).
		*pendingRelease = append(*pendingRelease, old)
	}
	c.entries[slot].view = texView
	c.entries[slot].bg = bg
	return bg, nil
}

// getOrCreateYUV builds the YUV bind group (uniform + Y + UV + sampler)
// for one video plane draw. Same 4-slot cache shape as getOrCreate; the
// key is the Y view identity (one draw per video quad, no cross-draw
// sharing). Nil-safe: any missing arg errors to the CPU fallback.
func (c *gpuTexBGSlotCache) getOrCreateYUV(
	device hal.Device,
	layout hal.BindGroupLayout,
	uniform hal.Buffer,
	uniformOffset uint64,
	yView, uvView hal.TextureView,
	sampler hal.Sampler,
	pendingRelease *[]hal.BindGroup,
) (hal.BindGroup, error) {
	if c == nil || device == nil || layout == nil || uniform == nil || yView == nil || uvView == nil || sampler == nil {
		return nil, fmt.Errorf("gpu yuv bg: nil arg")
	}
	for i := range c.entries {
		if c.entries[i].view == yView && c.entries[i].bg != nil {
			return c.entries[i].bg, nil
		}
	}
	bg, err := device.CreateBindGroup(&hal.BindGroupDescriptor{
		Label:  "video_yuv_bind_cached",
		Layout: layout,
		Entries: []hal.BindGroupEntry{
			{Binding: 0, Buffer: uniform, Offset: uniformOffset, Size: imageUniformSize},
			{Binding: 1, TextureView: yView},
			{Binding: 2, TextureView: uvView},
			{Binding: 3, Sampler: sampler},
		},
	})
	if err != nil {
		return nil, err
	}
	slot := c.next % len(c.entries)
	c.next++
	if old := c.entries[slot].bg; old != nil && pendingRelease != nil {
		*pendingRelease = append(*pendingRelease, old)
	}
	c.entries[slot].view = yView
	c.entries[slot].bg = bg
	return bg, nil
}

func (c *gpuTexBGSlotCache) releaseAll() {
	if c == nil {
		return
	}
	for i := range c.entries {
		if c.entries[i].bg != nil {
			c.entries[i].bg.Destroy()
			c.entries[i].bg = nil
		}
		c.entries[i].view = nil
	}
	c.next = 0
}

func (s *GPURenderSession) gpuTexBGCacheCount() int {
	if s == nil {
		return 0
	}
	n := 0
	for i := range s.gpuTexBGCaches {
		for j := range s.gpuTexBGCaches[i].entries {
			if s.gpuTexBGCaches[i].entries[j].bg != nil {
				n++
			}
		}
	}
	return n
}

// queueWriteBufferSkipped records a fingerprint-skipped upload in the
// submit-path stats so retained second-flush counters stay honest: the
// bytes were logically produced this frame, only the native call was
// elided (Skia upload-skip parity in accounting).
func (s *GPURenderSession) queueWriteBufferSkipped(n int) {
	s.lastSubmitStats.WriteBuffers++
	s.lastSubmitStats.WriteBytes += int64(n)
}

func (s *GPURenderSession) queueWriteBuffer(buf hal.Buffer, offset uint64, data []byte) error {
	s.lastSubmitStats.WriteBuffers++
	s.lastSubmitStats.WriteBytes += int64(len(data))
	return s.queue.WriteBuffer(buf, offset, data)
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

// coalesceGlyphMaskBatches merges consecutive GlyphMaskBatch entries that CanMerge
// (same transform/color/LCD/atlas page). Caller must not cross scissor groups.
// Test helper; present path uses (*GPURenderSession).coalesceGlyphMaskBatches.
func coalesceGlyphMaskBatches(in []GlyphMaskBatch) []GlyphMaskBatch {
	var s GPURenderSession
	return s.coalesceGlyphMaskBatches(in)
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
	// R6-2: record this frame's peak need for the shrink hysteresis.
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
			s.RetireBuffer(*vertBufPtr) // P6 grow fix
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
	// R6-2: record this frame's peak need for the shrink hysteresis.
	s.texLastSlabNeed = needSlab
	slabRecreated := false
	if nSlot > 0 && (s.gpuTexUniformSlab == nil || s.gpuTexUniformSlabCap < needSlab) {
		if s.gpuTexUniformSlab != nil {
			s.RetireBuffer(s.gpuTexUniformSlab) // P6 grow fix (old BG cache dropped below)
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
		// P3.7 批 3a/3b：材质命令的 36B 顶点缓冲随切片携带——丢它会让我们在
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

// ensureGlyphMaskPipeline creates the glyph mask pipeline on demand. Called
// only when glyph mask batches are present. If hasLCD is true, also creates
// the LCD pipeline variant for ClearType rendering.
func (s *GPURenderSession) ensureGlyphMaskPipeline(hasLCD bool) error {
	if s.glyphMaskPipeline == nil {
		s.glyphMaskPipeline = NewGlyphMaskPipeline(s.device, s.queue, s.sampleCount)
		s.glyphMaskPipeline.colorFormat = s.colorFormat
	}
	s.glyphMaskPipeline.SetClipBindLayout(s.clipBindLayout)
	if err := s.glyphMaskPipeline.ensurePipelineWithStencil(); err != nil {
		return fmt.Errorf("glyph mask pipeline: %w", err)
	}
	if hasLCD {
		if err := s.glyphMaskPipeline.ensureLCDPipelineWithStencil(); err != nil {
			slogger().Warn("glyph mask LCD pipeline init failed, falling back to grayscale", "err", err)
			// Non-fatal: LCD batches will render with the grayscale pipeline.
		}
	}
	return nil
}

// ensureColorGlyphPipeline creates the RGBA color glyph pipeline on demand.
// Called only when color glyph batches are present.
func (s *GPURenderSession) ensureColorGlyphPipeline() error {
	if s.glyphMaskPipeline == nil {
		s.glyphMaskPipeline = NewGlyphMaskPipeline(s.device, s.queue, s.sampleCount)
		s.glyphMaskPipeline.colorFormat = s.colorFormat
	}
	s.glyphMaskPipeline.SetClipBindLayout(s.clipBindLayout)
	if err := s.glyphMaskPipeline.ensureColorPipelineWithStencil(); err != nil {
		return fmt.Errorf("glyph color pipeline: %w", err)
	}
	return nil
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
			s.RetireBuffer(s.glyphMaskVertBuf) // P6 grow fix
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
			s.RetireBuffer(s.glyphMaskIdxBuf) // P6 grow fix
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

		if os.Getenv("GOGPU_TEXT_DEBUG") != "" {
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

// ensureGlyphMaskBatchPools grows the uniform buffer and bind group pools to
// at least n entries. Existing entries are preserved. Uses glyphMaskLCDUniformSize
// (96 bytes) for all buffers so they work for both grayscale and LCD modes.
func (s *GPURenderSession) ensureGlyphMaskBatchPools(n int) {
	for len(s.glyphMaskUniformBufs) < n {
		buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
			Label: fmt.Sprintf("session_glyph_mask_uniform_%d", len(s.glyphMaskUniformBufs)),
			Size:  glyphMaskLCDUniformSize,
			Usage: types.BufferUsageUniform | types.BufferUsageCopyDst,
		})
		if err != nil {
			slogger().Warn("failed to create glyph mask uniform buffer", "err", err)
			return
		}
		s.glyphMaskUniformBufs = append(s.glyphMaskUniformBufs, buf)
		s.glyphMaskBindGroups = append(s.glyphMaskBindGroups, nil) // bind group created lazily
	}
}

// glyphMaskPendingView stores an atlas view for deferred bind group creation.
// Bind groups must be created AFTER pipeline stabilization (ensureClipBindLayout
// may trigger destroyPipeline → uniformLayout released → stale bind groups).
// on llvmpipe (strict), stale bind groups cause text to be invisible.
type glyphMaskPendingView struct {
	batchIndex int
	atlasView  hal.TextureView
	isLCD      bool
	isColor    bool
}

// SetGlyphMaskAtlasView records an atlas view for deferred bind group creation.
// The actual bind group is created in materializeGlyphMaskBindGroups() which runs
// AFTER pipeline stabilization inside RenderFrameGrouped/RenderFrame. This prevents
// the stale bind group bug where destroyPipeline releases uniformLayout but bind
// groups still reference the old layout.
func (s *GPURenderSession) SetGlyphMaskAtlasView(batchIndex int, atlasView hal.TextureView, isLCD bool) {
	s.setGlyphAtlasView(batchIndex, atlasView, isLCD, false)
}

// SetColorGlyphAtlasView records an RGBA color atlas view for a color batch.
// Same deferred bind group contract as SetGlyphMaskAtlasView.
func (s *GPURenderSession) SetColorGlyphAtlasView(batchIndex int, atlasView hal.TextureView) {
	s.setGlyphAtlasView(batchIndex, atlasView, false, true)
}

func (s *GPURenderSession) setGlyphAtlasView(batchIndex int, atlasView hal.TextureView, isLCD, isColor bool) {
	if atlasView == nil {
		slogger().Warn("SetGlyphMaskAtlasView: nil atlas view", "batchIndex", batchIndex)
		return
	}
	for i := range s.glyphMaskPendingViews {
		if s.glyphMaskPendingViews[i].batchIndex == batchIndex {
			s.glyphMaskPendingViews[i] = glyphMaskPendingView{
				batchIndex: batchIndex,
				atlasView:  atlasView,
				isLCD:      isLCD,
				isColor:    isColor,
			}
			return
		}
	}
	s.glyphMaskPendingViews = append(s.glyphMaskPendingViews, glyphMaskPendingView{
		batchIndex: batchIndex,
		atlasView:  atlasView,
		isLCD:      isLCD,
		isColor:    isColor,
	})
}

// materializeGlyphMaskBindGroups creates bind groups from pending atlas views.
// Must be called AFTER pipeline stabilization (ensureGlyphMaskPipeline with
// final clip layout).
func (s *GPURenderSession) materializeGlyphMaskBindGroups() {
	if len(s.glyphMaskPendingViews) == 0 || s.glyphMaskPipeline == nil {
		return
	}

	for _, pv := range s.glyphMaskPendingViews {
		s.ensureGlyphMaskBatchPools(pv.batchIndex + 1)
		if pv.batchIndex >= len(s.glyphMaskBindGroups) {
			continue
		}

		layout := s.glyphMaskPipeline.uniformLayout
		uniformSize := uint64(glyphMaskUniformSize)
		sampler := s.glyphMaskPipeline.sampler
		if pv.isLCD && s.glyphMaskPipeline.lcdUniformLayout != nil {
			layout = s.glyphMaskPipeline.lcdUniformLayout
			uniformSize = glyphMaskLCDUniformSize
		}
		if pv.isColor {
			// Same 80B uniform layout; linear sampler for scaled bitmaps.
			if s.glyphMaskPipeline.colorSampler != nil {
				sampler = s.glyphMaskPipeline.colorSampler
			}
		}

		for len(s.glyphMaskBGViews) <= pv.batchIndex {
			s.glyphMaskBGViews = append(s.glyphMaskBGViews, nil)
			s.glyphMaskBGIsLCD = append(s.glyphMaskBGIsLCD, false)
		}
		prev := s.glyphMaskBindGroups[pv.batchIndex]
		if prev != nil && s.glyphMaskBGViews[pv.batchIndex] == pv.atlasView && s.glyphMaskBGIsLCD[pv.batchIndex] == pv.isLCD {
			// Uniform buffer contents change in place; atlas view stable → reuse BG.
			continue
		}
		bg, err := s.device.CreateBindGroup(&hal.BindGroupDescriptor{
			Label:  fmt.Sprintf("session_glyph_mask_bind_%d", pv.batchIndex),
			Layout: layout,
			Entries: []hal.BindGroupEntry{
				{Binding: 0, Buffer: s.glyphMaskUniformBufs[pv.batchIndex], Offset: 0, Size: uniformSize},
				{Binding: 1, TextureView: pv.atlasView},
				{Binding: 2, Sampler: sampler},
			},
		})
		if err != nil {
			slogger().Warn("failed to create glyph mask bind group", "index", pv.batchIndex, "err", err)
			continue
		}
		if prev != nil {
			s.pendingBindGroupRelease = append(s.pendingBindGroupRelease, prev)
		}
		s.glyphMaskBindGroups[pv.batchIndex] = bg
		s.glyphMaskBGViews[pv.batchIndex] = pv.atlasView
		s.glyphMaskBGIsLCD[pv.batchIndex] = pv.isLCD
	}
	s.glyphMaskPendingViews = nil
}

// encodeSubmitReadback encodes the unified render pass, copies the resolve
// texture to a staging buffer, submits, waits, and reads back pixels.
func (s *GPURenderSession) encodeSubmitReadback(
	w, h uint32,
	sdfRes *sdfFrameResources,
	sdfShapes []SDFRenderShape,
	convexRes *convexFrameResources,
	stencilRes []*stencilCoverBuffers,
	stencilPaths []StencilPathCommand,
	textRes *textFrameResources,
	glyphMaskRes *glyphMaskFrameResources,
	target render.GPURenderTarget,
) error {
	if s.textures.resolveTex == nil || s.textures.resolveView == nil ||
		s.textures.stencilView == nil ||
		(s.sampleCount > 1 && s.textures.msaaView == nil) {
		return fmt.Errorf("offscreen textures destroyed (concurrent resize?)")
	}

	encoder, err := s.device.CreateCommandEncoder(sessionEncoderDesc)
	s.lastSubmitStats.EncodersCreated++
	if err != nil {
		return fmt.Errorf("create command encoder: %w", err)
	}
	// defer-based safety net ensures the encoder
	// is always finalized even if a panic or unexpected error path is hit.
	// DiscardEncoding is idempotent (no-op if already released by Finish).
	encoderConsumed := false
	defer func() {
		if !encoderConsumed {
			encoder.DiscardEncoding()
		}
	}()

	// Unified render pass descriptor with MSAA color + stencil + resolve.
	rpDesc := &hal.RenderPassDescriptor{
		Label:            "session_unified_pass",
		ColorAttachments: []hal.RenderPassColorAttachment{s.colorAttachment(s.textures.resolveView, types.LoadOpClear)},
		DepthStencilAttachment: &hal.RenderPassDepthStencilAttachment{
			View:              s.textures.stencilView,
			DepthLoadOp:       types.LoadOpClear,
			DepthStoreOp:      types.StoreOpDiscard,
			DepthClearValue:   1.0,
			StencilLoadOp:     types.LoadOpClear,
			StencilStoreOp:    types.StoreOpStore,
			StencilClearValue: 0,
		},
	}

	rp, rpErr := encoder.BeginRenderPass(rpDesc)
	if rpErr != nil {
		return fmt.Errorf("begin render pass: %w", rpErr)
	}
	rp.SetViewport(0, 0, float32(w), float32(h), 0, 1)
	s.applyScissorRect(rp)

	// Clip bind group is passed to each RecordDraws (must be bound AFTER
	// SetPipeline due to Vulkan pipeline layout requirement).
	clipBG := s.noClipBindGroup

	// Tier 1: SDF shapes (no stencil interaction).
	if sdfRes != nil && len(sdfShapes) > 0 {
		s.sdfPipeline.RecordDraws(rp, sdfRes, clipBG, s.frameMaskBindGroup(), nil)
	}

	// Tier 2a: Convex polygon fast-path (no stencil interaction).
	if convexRes != nil {
		s.convexRenderer.RecordDraws(rp, convexRes, clipBG, s.frameMaskBindGroup())
	}

	// Tier 2b: Stencil-then-cover paths.
	for i, bufs := range stencilRes {
		s.stencilRenderer.RecordPath(rp, bufs, stencilPaths[i].FillRule, clipBG, s.frameMaskBindGroup(), stencilPaths[i].BlendMode)
	}

	// Tier 4: MSDF text (rendered after shapes).
	if textRes != nil && len(textRes.drawCalls) > 0 {
		s.textPipeline.RecordDraws(rp, textRes, clipBG)
	}

	// Tier 6: Glyph mask text (rendered last, on top of all other geometry).
	if glyphMaskRes != nil && len(glyphMaskRes.drawCalls) > 0 {
		s.glyphMaskPipeline.RecordDraws(rp, glyphMaskRes, clipBG)
	}

	if endErr := rp.End(); endErr != nil {
		slogger().Warn("render pass End failed", "err", endErr)
	}

	// VK-LAYOUT-001: After MSAA resolve the texture is in
	// COLOR_ATTACHMENT_OPTIMAL layout. CopyTextureToBuffer requires
	// TRANSFER_SRC_OPTIMAL. Insert an explicit barrier to transition.
	// This is a no-op on Metal, GLES, software, and native backends.
	encoder.TransitionTextures([]hal.TextureBarrier{{
		Texture: s.textures.resolveTex,
		Usage: hal.TextureUsageTransition{
			OldUsage: types.TextureUsageRenderAttachment,
			NewUsage: types.TextureUsageCopySrc,
		},
	}})

	// Mark encoder as consumed before handing to copySubmitAndReadback,
	// which calls Finish() internally.
	encoderConsumed = true

	// Encode copy and submit, then read back pixels to the target.
	return s.copySubmitAndReadback(encoder, w, h, target)
}

// copySubmitAndReadback creates a staging buffer, encodes the texture-to-buffer
// copy, submits the command buffer, waits for the GPU, and reads back pixels
// into the render target. This is the second half of encodeSubmitReadback,
// extracted for readability.
func (s *GPURenderSession) copySubmitAndReadback(
	encoder hal.CommandEncoder, w, h uint32, target render.GPURenderTarget,
) error {
	if s.textures.resolveTex == nil {
		return fmt.Errorf("resolve texture nil in copySubmitAndReadback (concurrent resize?)")
	}

	// this method takes ownership of encoder.
	// Defer ensures DiscardEncoding on any error or panic before Finish.
	// DiscardEncoding is idempotent (no-op if already released by Finish).
	encoderConsumed := false
	defer func() {
		if !encoderConsumed {
			encoder.DiscardEncoding()
		}
	}()

	// Copy resolve texture to staging buffer for CPU readback.
	// WebGPU (and DX12) requires BytesPerRow aligned to 256 bytes.
	bytesPerRow := w * 4
	const copyPitchAlignment = 256
	alignedBytesPerRow := (bytesPerRow + copyPitchAlignment - 1) &^ (copyPitchAlignment - 1)
	stagingBufSize := uint64(alignedBytesPerRow) * uint64(h)

	stagingBuf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
		Label: "session_staging",
		Size:  stagingBufSize,
		Usage: types.BufferUsageMapRead | types.BufferUsageCopyDst,
	})
	if err != nil {
		return fmt.Errorf("create staging buffer: %w", err)
	}
	defer stagingBuf.Destroy()

	encoder.CopyTextureToBuffer(s.textures.resolveTex, stagingBuf, []hal.BufferTextureCopy{{
		BufferLayout: hal.ImageDataLayout{Offset: 0, BytesPerRow: alignedBytesPerRow, RowsPerImage: h},
		TextureBase:  hal.ImageCopyTexture{Texture: s.textures.resolveTex, MipLevel: 0},
		Size:         hal.Extent3D{Width: w, Height: h, DepthOrArrayLayers: 1},
	}})

	// Transition resolve texture back to RenderAttachment so the next frame's
	// render pass End() can transition from RENDER_TARGET → RESOLVE_DEST.
	// Without this, the texture remains in COPY_SOURCE and the next resolve
	// barrier (which expects RENDER_TARGET) would be invalid on DX12.
	encoder.TransitionTextures([]hal.TextureBarrier{{
		Texture: s.textures.resolveTex,
		Usage: hal.TextureUsageTransition{
			OldUsage: types.TextureUsageCopySrc,
			NewUsage: types.TextureUsageRenderAttachment,
		},
	}})

	cmdBuf, err := encoder.Finish()
	if err != nil {
		return fmt.Errorf("end encoding: %w", err)
	}
	encoderConsumed = true
	// Offscreen readback: Submit does not drop the CB ref. Must Release or
	// CommandBuffers accumulate (~1/frame per effect RT) and pin device VRAM
	// across AutoRecover (CreateTexture OOM on 1GB cards).
	defer cmdBuf.Destroy()

	// Submit (auto-polls pending maps at tail).
	if err := s.withSubmitErrorScope("copySubmitAndReadback", func() error {
		_, serr := s.queue.Submit(cmdBuf)
		return serr
	}); err != nil {
		return fmt.Errorf("submit: %w", err)
	}
	// Map the staging buffer. MapBuffer blocks until the GPU finishes the copy
	// via Device.Poll-driven submission tracking (no manual WaitIdle needed).
	mapping, err := s.device.MapBuffer(stagingBuf, 0, stagingBufSize)
	if err != nil {
		return fmt.Errorf("map staging: %w", err)
	}
	// Resolve the submission: Map proves the GPU finished, so SubmitDone
	// releases retired textures/buffers and image-cache entries queued above.
	// Critical for offscreen readback paths that may never reach BeginFrame:
	// without this the deferred releases accumulate across resize/rebuild
	// cycles (VRAM leak).
	if s.sub != nil {
		s.endSubmission()
	}
	// Same sync point as BeginFrame: the readback Map proves the GPU finished,
	// so transient command views registered for this work are safe to retire.
	s.retirePendingViews()
	readback := make([]byte, stagingBufSize)
	copy(readback, unsafe.Slice((*byte)(mapping.Ptr), stagingBufSize)) //nolint:gosec // hal.BufferMapping opaque pointer
	if err := s.device.UnmapBuffer(stagingBuf); err != nil {
		slogger().Warn("unmap failed", "err", err)
	}

	// Strip row padding (if any) and composite BGRA over existing RGBA pixmap.
	// Compositing (Porter-Duff "over") preserves existing pixmap content where
	// the GPU rendered transparent pixels. This is essential when Flush() is
	// called multiple times per frame (e.g., before each CPU text draw).
	if alignedBytesPerRow == bytesPerRow {
		// No padding — fast path.
		compositeBGRAOverRGBA(readback, target.Data, target.Width*target.Height)
	} else {
		// Strip per-row padding from aligned readback data, then composite.
		tight := make([]byte, uint64(bytesPerRow)*uint64(h))
		for row := uint32(0); row < h; row++ {
			srcOff := int(row) * int(alignedBytesPerRow)
			dstOff := int(row) * int(bytesPerRow)
			copy(tight[dstOff:dstOff+int(bytesPerRow)], readback[srcOff:srcOff+int(bytesPerRow)])
		}
		compositeBGRAOverRGBA(tight, target.Data, target.Width*target.Height)
	}
	return nil
}

// encodeSubmitSurface encodes the unified render pass with the given view
// as the resolve target, then submits without readback. The MSAA color
// attachment resolves directly to the provided texture view.
//
// This is the zero-copy path for windowed rendering: no staging buffer, no
// CopyTextureToBuffer, no ReadBuffer, no fence wait (presentation handles
// synchronization).
func (s *GPURenderSession) encodeSubmitSurface(
	view hal.TextureView,
	w, h uint32,
	sdfRes *sdfFrameResources,
	sdfShapes []SDFRenderShape,
	convexRes *convexFrameResources,
	stencilRes []*stencilCoverBuffers,
	stencilPaths []StencilPathCommand,
	textRes *textFrameResources,
	glyphMaskRes *glyphMaskFrameResources,
) error {
	encoder, err := s.device.CreateCommandEncoder(sessionSurfaceEncoderDesc)
	if err != nil {
		return fmt.Errorf("create command encoder: %w", err)
	}
	s.lastSubmitStats.EncodersCreated++
	// defer-based safety net ensures the encoder
	// is always finalized even if a panic or unexpected error path is hit.
	// DiscardEncoding is idempotent (no-op if already released by Finish).
	encoderConsumed := false
	defer func() {
		if !encoderConsumed {
			encoder.DiscardEncoding()
		}
	}()

	// Per-view frame tracking: when the view changes between flushes
	// (e.g., two render.Context instances rendering to different targets),
	// reset frameRendered so the new view gets LoadOpClear on its first
	// pass. This prevents shapes from one Context leaking into another.
	if view != s.lastView {
		s.frameRendered = false
		s.lastView = view
	}

	// Surface render pass LoadOp: first pass clears, subsequent passes
	// preserve existing content. This handles mid-frame flushes caused by
	// CPU fallback operations (e.g., DrawImage between GPU draw calls).
	// Without this, each flush would wipe previously rendered shapes.
	colorLoadOp := types.LoadOpClear
	stencilLoadOp := types.LoadOpClear
	if s.viewRendered(view) && !s.isSurfaceCarry(view) {
		// Returning to a view rendered earlier this frame (nested backdrop /
		// layer RT round-trip) must preserve its content — color AND stencil
		// (both were written by this frame's earlier pass; the stencil winding
		// is still live). A surface-carry view must NOT load stencil: its
		// winding bits belong to a finished frame (see isSurfaceCarry).
		colorLoadOp = types.LoadOpLoad
		stencilLoadOp = types.LoadOpLoad
	} else if s.hasColorContent(view) {
		// Backdrop seed / filter reseed, or a persistent surface carrying the
		// previous frame's composite: keep the COLOR, but never load stencil.
		// Stencil is transient per frame; loading a cross-frame stencil makes
		// stencil-then-cover fill paths to their bounding box (solid icons).
		colorLoadOp = types.LoadOpLoad
	}
	// Depth is ALWAYS cleared — never loaded. DepthStoreOp=Discard means
	// depth content is undefined after each render pass, so LoadOpLoad would
	// read garbage on subsequent passes. The depth clip pipeline (GPU-CLIP-003a)
	// writes Z=0.0 inside clip regions fresh each pass, so clearing to 1.0 is
	// always the correct initial state.
	depthLoadOp := types.LoadOpClear

	if os.Getenv("WR_PASSDBG") == "1" {
		fmt.Fprintf(os.Stderr, "SURFPASS f=%d view=%p %dx%d colorOp=%v stencilOp=%v vr=%v carry=%v\n",
			s.dbgFrame, view, w, h, colorLoadOp, stencilLoadOp, s.viewRendered(view), s.isSurfaceCarry(view))
	}
	rpDesc := s.surfaceRenderPassDesc("session_surface_pass", view, colorLoadOp, stencilLoadOp, depthLoadOp)

	rp, rpErr := encoder.BeginRenderPass(rpDesc)
	if rpErr != nil {
		return fmt.Errorf("begin render pass: %w", rpErr)
	}
	rp.SetViewport(0, 0, float32(w), float32(h), 0, 1)
	s.applyScissorRect(rp)

	// Clip bind group is passed to each RecordDraws (must be bound AFTER
	// SetPipeline due to Vulkan pipeline layout requirement).
	clipBG := s.noClipBindGroup

	// Tier 1: SDF shapes (no stencil interaction).
	if sdfRes != nil && len(sdfShapes) > 0 {
		s.sdfPipeline.RecordDraws(rp, sdfRes, clipBG, s.frameMaskBindGroup(), nil)
	}

	// Tier 2a: Convex polygon fast-path (no stencil interaction).
	if convexRes != nil {
		s.convexRenderer.RecordDraws(rp, convexRes, clipBG, s.frameMaskBindGroup())
	}

	// Tier 2b: Stencil-then-cover paths.
	for i, bufs := range stencilRes {
		s.stencilRenderer.RecordPath(rp, bufs, stencilPaths[i].FillRule, clipBG, s.frameMaskBindGroup(), stencilPaths[i].BlendMode)
	}

	// Tier 4: MSDF text (rendered after shapes).
	if textRes != nil && len(textRes.drawCalls) > 0 {
		s.textPipeline.RecordDraws(rp, textRes, clipBG)
	}

	// Tier 6: Glyph mask text (rendered last, on top of all other geometry).
	if glyphMaskRes != nil && len(glyphMaskRes.drawCalls) > 0 {
		s.glyphMaskPipeline.RecordDraws(rp, glyphMaskRes, clipBG)
	}

	if endErr := rp.End(); endErr != nil {
		slogger().Warn("render pass End failed", "err", endErr)
	}

	// No CopyTextureToBuffer -- the surface is the resolve target.
	cmdBuf, err := encoder.Finish()
	if err != nil {
		return fmt.Errorf("end encoding: %w", err)
	}
	encoderConsumed = true

	// Submit the command buffer. Do NOT free any previous command buffers
	// here — multiple FlushGPUWithView calls per frame each produce a
	// command buffer. Freeing one mid-frame would vkResetCommandPool on a
	// pool whose command buffer is still in-flight (undefined behavior,
	// manifests as trail artifacts from incomplete MSAA resolve).
	// All command buffers are freed at the start of the NEXT frame
	// (BeginFrame) when VSync guarantees the GPU is done.
	// coalesce deferred dual-tex multi CB when present.
	if err := s.finishSurfaceSubmit(cmdBuf); err != nil {
		return fmt.Errorf("submit: %w", err)
	}

	// Mark that at least one render pass has been submitted this frame.
	// Subsequent mid-frame flushes will use LoadOpLoad to preserve content.
	s.frameRendered = true
	s.markViewRendered(view)

	return nil
}

// recordGroupDraws records all tier draw commands for a single group into
// the given render pass encoder. This is the inner loop of the grouped
// encode methods — called once per scissor group within a single render pass.
// recordGroupDraws encodes one scissor group's tiers into the open pass.
// ledger carries the SDF bind-dedup state: the surface pass threads its own
// ledger (shared across its groups within the pass), offscreen record passes
// pass nil and always take the full bind path.
func (s *GPURenderSession) recordGroupDraws(rp hal.RenderPassEncoder, gr *groupResources, ledger *PassBindLedger) {
	if os.Getenv("WR_GSC") == "1" {
		nGpu, nImg, nText, nSDF, nConv, nSt := 0, 0, 0, 0, 0, 0
		if gr.gpuTexRes != nil {
			nGpu = len(gr.gpuTexRes.drawCalls)
		}
		if gr.imageRes != nil {
			nImg = len(gr.imageRes.drawCalls)
		}
		if gr.textRes != nil {
			nText = len(gr.textRes.drawCalls)
		}
		nSDF = len(gr.sdfShapes)
		if gr.convexRes != nil {
			nConv = 1
		}
		nSt = len(gr.stencilRes)
		fmt.Fprintf(os.Stderr, "GRP f=%d gpu=%d img=%d text=%d sdf=%d conv=%d stencil=%d\n",
			s.dbgFrame, nGpu, nImg, nText, nSDF, nConv, nSt)
	}
	// AFTER SetPipeline and BEFORE Draw. Vulkan requires a valid pipeline
	// layout when calling vkCmdBindDescriptorSets.
	clipBG := gr.clipBindGroup

	// GPU-CLIP-003a: record depth clip draw BEFORE all content.
	// This populates the depth buffer with Z=0.0 where the clip geometry
	// exists. Content pipelines then use DepthCompare=GreaterEqual to
	// restrict rendering to the clipped region.
	if gr.hasDepthClip && gr.depthClipRes != nil {
		s.depthClipPipeline.RecordDraw(rp, gr.depthClipRes)
		s.passLedger.Invalidate()
	}

	// At sampleCount==1, the depth-clip boundary is binary (aliased).
	// Falls back to the frame mask (Context mask or disabled) when absent.
	maskBG := s.frameMaskBindGroup()
	if gr.hasDepthClip && gr.depthClipRes != nil && gr.depthClipRes.maskBG != nil {
		maskBG = gr.depthClipRes.maskBG
	}

	// Tier 1: SDF shapes (no stencil interaction). SDF carries the pass
	// ledger, so its Draws update it; every other tier invalidates below.
	if gr.sdfRes != nil && len(gr.sdfShapes) > 0 {
		s.sdfPipeline.RecordDraws(rp, gr.sdfRes, clipBG, maskBG, ledger, gr.hasDepthClip)
	}

	// Tier 2a: Convex polygon fast-path (no stencil interaction).
	if gr.convexRes != nil {
		s.convexRenderer.RecordDraws(rp, gr.convexRes, clipBG, maskBG, gr.hasDepthClip)
		s.passLedger.Invalidate()
	}

	// Tier 2b: Stencil-then-cover paths.
	if len(gr.stencilRes) > 0 {
		for i, bufs := range gr.stencilRes {
			s.stencilRenderer.RecordPath(rp, bufs, gr.stencilPaths[i].FillRule, clipBG, maskBG, gr.stencilPaths[i].BlendMode, gr.hasDepthClip)
		}
		s.passLedger.Invalidate()
	}

	// Tier 3: Textured quad images (CPU-uploaded).
	if gr.imageRes != nil && len(gr.imageRes.drawCalls) > 0 {
		s.imagePipeline.RecordDraws(rp, gr.imageRes, clipBG, gr.hasDepthClip)
		s.passLedger.Invalidate()
	}

	// Tier 3b: GPU texture compositing (pre-existing GPU texture, zero upload).
	if gr.gpuTexRes != nil && len(gr.gpuTexRes.drawCalls) > 0 {
		s.imagePipeline.RecordDraws(rp, gr.gpuTexRes, clipBG, gr.hasDepthClip)
		s.passLedger.Invalidate()
	}

	// Tier 4: MSDF text (rendered after shapes).
	if gr.textRes != nil && len(gr.textRes.drawCalls) > 0 {
		s.textPipeline.RecordDraws(rp, gr.textRes, clipBG, gr.hasDepthClip)
		s.passLedger.Invalidate()
	}

	// Tier 6: Glyph mask text (rendered last, on top of all other geometry).
	if gr.glyphMaskRes != nil && len(gr.glyphMaskRes.drawCalls) > 0 {
		s.glyphMaskPipeline.RecordDraws(rp, gr.glyphMaskRes, clipBG, gr.hasDepthClip)
		s.passLedger.Invalidate()
	}
}

// applyGroupScissor sets or clears the scissor rect on the render pass for
// a given group. When rect is nil, the scissor is reset to the full
// framebuffer (w x h). When non-nil, the scissor clips to the given rect.
func (s *GPURenderSession) applyGroupScissor(rp hal.RenderPassEncoder, rect *[4]uint32, w, h uint32) bool {
	if rect != nil {
		// Clamp to the render target: wgpu requires scissor ⊆ target bounds
		// and silently drops the whole encode when violated. Bounds-sized RTs
		// (PictureTextureCache recordLocal) legitimately receive clip rects
		// in surface coordinates that extend past the small offscreen view.
		x0 := rect[0]
		y0 := rect[1]
		x1 := minU32(rect[0]+rect[2], w)
		y1 := minU32(rect[1]+rect[3], h)
		if x1 <= x0 || y1 <= y0 {
			// Skia isClipEmpty: an empty clip covers no pixels — the caller
			// must skip the draw. Setting no scissor here would leave a
			// stale or full scissor active and paint outside the clip.
			return false
		}
		rp.SetScissorRect(x0, y0, x1-x0, y1-y0)
	} else {
		rp.SetScissorRect(0, 0, w, h)
	}
	return true
}

func minU32(a, b uint32) uint32 {
	if a < b {
		return a
	}
	return b
}

// applyGroupScissorWithDamage sets the scissor for a group, intersected with
// the frame damage rect. When damage is empty (full-frame render), behaves
// identically to applyGroupScissor. When damage is non-empty, the effective
// scissor is the intersection of group clip and damage — preventing draws
// outside the damage region that would corrupt LoadOpLoad preserved content.
// Returns false when intersection is empty (caller should skip the draw).
func (s *GPURenderSession) applyGroupScissorWithDamage(rp hal.RenderPassEncoder, rect *[4]uint32, w, h uint32, damage image.Rectangle) bool {
	if damage.Empty() {
		return s.applyGroupScissor(rp, rect, w, h)
	}

	x, y, dw, dh, valid := computeDamageScissor(rect, w, h, damage)
	if !valid {
		return false
	}
	rp.SetScissorRect(x, y, dw, dh)
	return true
}

// applyGroupScissorWithDamageRects is the multi-rect form of
// applyGroupScissorWithDamage. Instead of using a global damage union (which
// over-widens scissor when distant rects exist), it unions only those damage
// rects that overlap this group.
//
// Semantics:
//   - no damage rects → full group scissor (same as empty single damage)
//   - damage present but none overlaps group → skip draw (return false)
//   - otherwise → scissor = group ∩ relevant damage union
func (s *GPURenderSession) applyGroupScissorWithDamageRects(rp hal.RenderPassEncoder, rect *[4]uint32, w, h uint32, damageRects []image.Rectangle) bool {
	if len(damageRects) == 0 {
		return s.applyGroupScissor(rp, rect, w, h)
	}
	relevant := damageRectsRelevantToGroup(rect, w, h, damageRects)
	if os.Getenv("WR_GSC") == "1" {
		fmt.Fprintf(os.Stderr, "GSC f=%d clip=%v relevant=%v dmg=%v\n", s.dbgFrame, rect, relevant, damageRects)
	}
	if relevant.Empty() {
		if os.Getenv("WR_GROUPSKIP") == "1" {
			fmt.Fprintf(os.Stderr, "GROUPSKIP rect=%v w=%d h=%d dmg=%v\n", rect, w, h, damageRects)
		}
		return false
	}
	return s.applyGroupScissorWithDamage(rp, rect, w, h, relevant)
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

// encodeSubmitReadbackGrouped encodes a single render pass with per-group
// scissor state changes, then copies the resolve texture to a staging buffer
// for CPU readback. This is the grouped version of encodeSubmitReadback.
func (s *GPURenderSession) encodeSubmitReadbackGrouped(
	w, h uint32,
	grpRes []groupResources,
	target render.GPURenderTarget,
	baseLayerRes *imageFrameResources,
) error {
	if s.textures.resolveTex == nil || s.textures.resolveView == nil ||
		s.textures.stencilView == nil ||
		(s.sampleCount > 1 && s.textures.msaaView == nil) {
		return fmt.Errorf("offscreen textures destroyed (concurrent resize?)")
	}

	encoder, err := s.device.CreateCommandEncoder(sessionEncoderDesc)
	s.lastSubmitStats.EncodersCreated++
	if err != nil {
		return fmt.Errorf("create command encoder: %w", err)
	}
	// defer-based safety net ensures the encoder
	// is always finalized even if a panic or unexpected error path is hit.
	// DiscardEncoding is idempotent (no-op if already released by Finish).
	encoderConsumed := false
	defer func() {
		if !encoderConsumed {
			encoder.DiscardEncoding()
		}
	}()

	// Unified render pass descriptor with MSAA color + stencil + resolve.
	rpDesc := &hal.RenderPassDescriptor{
		Label:            "session_unified_pass",
		ColorAttachments: []hal.RenderPassColorAttachment{s.colorAttachment(s.textures.resolveView, types.LoadOpClear)},
		DepthStencilAttachment: &hal.RenderPassDepthStencilAttachment{
			View:              s.textures.stencilView,
			DepthLoadOp:       types.LoadOpClear,
			DepthStoreOp:      types.StoreOpDiscard,
			DepthClearValue:   1.0,
			StencilLoadOp:     types.LoadOpClear,
			StencilStoreOp:    types.StoreOpStore,
			StencilClearValue: 0,
		},
	}

	rp, rpErr := encoder.BeginRenderPass(rpDesc)
	if rpErr != nil {
		return fmt.Errorf("begin render pass: %w", rpErr)
	}
	rp.SetViewport(0, 0, float32(w), float32(h), 0, 1)

	// Base layer: pixmap textured quad drawn FIRST, before all tiers (ADR-015).
	if baseLayerRes != nil && len(baseLayerRes.drawCalls) > 0 {
		rp.SetScissorRect(0, 0, w, h)
		s.imagePipeline.RecordDraws(rp, baseLayerRes, s.noClipBindGroup)
	}

	// Render each group with its scissor rect applied.
	for i := range grpRes {
		if !s.applyGroupScissor(rp, grpRes[i].scissorRect, w, h) {
			continue
		}
		s.recordGroupDraws(rp, &grpRes[i], nil)
	}

	if endErr := rp.End(); endErr != nil {
		slogger().Warn("render pass End failed", "err", endErr)
	}

	// VK-LAYOUT-001: After MSAA resolve the texture is in
	// COLOR_ATTACHMENT_OPTIMAL layout. CopyTextureToBuffer requires
	// TRANSFER_SRC_OPTIMAL. Insert an explicit barrier to transition.
	encoder.TransitionTextures([]hal.TextureBarrier{{
		Texture: s.textures.resolveTex,
		Usage: hal.TextureUsageTransition{
			OldUsage: types.TextureUsageRenderAttachment,
			NewUsage: types.TextureUsageCopySrc,
		},
	}})

	// Mark encoder as consumed before handing to copySubmitAndReadback,
	// which calls Finish() internally.
	encoderConsumed = true

	// Encode copy and submit, then read back pixels to the target.
	return s.copySubmitAndReadback(encoder, w, h, target)
}

// isBlitOnly returns true when the frame contains only textured quads (base
// layer and/or overlay GPU textures) with zero vector shapes that need MSAA.
// Allows overlay-only frames (no base layer) for damage-aware compositing:
// LoadOpLoad preserves previous content, overlays blit only the changed region.
// compositeFullReason is the pure P0 reason classifier for the surface
// composite decision. It mirrors the encoding gates exactly: no damage →
// no_damage; MSAA cannot preserve the pre-resolve surface → msaa; a target
// that never held a full composite → fresh_target; otherwise the frame is
// damage-scissored ("").
func compositeFullReason(sampleCount int, hasDamage, viewRendered bool) string {
	if !hasDamage {
		return "no_damage"
	}
	if sampleCount > 1 {
		return "msaa"
	}
	if !viewRendered {
		return "fresh_target"
	}
	return ""
}

func (s *GPURenderSession) isBlitOnly(grpRes []groupResources, baseLayerRes *imageFrameResources) bool {
	hasBase := baseLayerRes != nil && len(baseLayerRes.drawCalls) > 0
	hasOverlay := false
	for i := range grpRes {
		gr := &grpRes[i]
		if (gr.sdfRes != nil && gr.sdfRes.vertCount > 0) ||
			(gr.convexRes != nil && gr.convexRes.vertCount > 0) ||
			len(gr.stencilRes) > 0 ||
			(gr.imageRes != nil && len(gr.imageRes.drawCalls) > 0) ||
			(gr.textRes != nil && len(gr.textRes.drawCalls) > 0) ||
			(gr.glyphMaskRes != nil && len(gr.glyphMaskRes.drawCalls) > 0) {
			return false
		}
		// gpuTexRes (GPU texture overlays from RepaintBoundary) are textured
		// quads — same shader as base layer, no MSAA needed. Allow them in
		// the blit-only fast path.
		if gr.gpuTexRes != nil && len(gr.gpuTexRes.drawCalls) > 0 {
			hasOverlay = true
		}
	}
	return hasBase || hasOverlay
}

func (s *GPURenderSession) blitClipBG(gr *groupResources) hal.BindGroup {
	if gr != nil && gr.clipBindGroup != nil {
		return gr.clipBindGroup
	}
	return s.noClipBindGroup
}

// encodeBlitOnlyPass renders textured quads directly to the swapchain surface
// in a non-MSAA (1x) render pass. No MSAA texture, no depth/stencil, no resolve.
// This is the compositor fast path (ADR-016) — 93% bandwidth reduction vs 4x MSAA.
func (s *GPURenderSession) encodeBlitOnlyPass(
	view hal.TextureView, w, h uint32,
	grpRes []groupResources,
	baseLayerRes *imageFrameResources,
	damageRects []image.Rectangle,
) error {
	if err := s.ensureImageBlitPipeline(); err != nil {
		return fmt.Errorf("ensure blit pipeline: %w", err)
	}

	encoder, err := s.device.CreateCommandEncoder(sessionBlitEncoderDesc)
	s.lastSubmitStats.EncodersCreated++
	if err != nil {
		return fmt.Errorf("create command encoder: %w", err)
	}
	encoderConsumed := false
	defer func() {
		if !encoderConsumed {
			encoder.DiscardEncoding()
		}
	}()

	// Preserve prior content when this view already has a resolved frame.
	// Damage rects force LoadOpLoad (partial update). F1 advanced-blend
	// resolve also needs LoadOpLoad: base+HUD were already painted into
	// frameScratch via MSAA resolve; overlay-only dual-tex blits must not
	// clear the whole scratch (was wiping FPS text to black).
	if view != s.lastView {
		s.frameRendered = false
		s.lastView = view
	}
	hasDamage := len(damageRects) > 0
	loadOp := types.LoadOpClear
	if s.viewRendered(view) || hasDamage || s.hasColorContent(view) {
		loadOp = types.LoadOpLoad
	}
	// Offscreen isolation RTs (layer / effect publish) start transparent —
	// Skia saveLayer semantics. The window surface keeps the opaque black
	// base so uncovered pixels present as the frame background.
	clearAlpha := 1.0
	if s.offscreenBlitTarget {
		clearAlpha = 0
	}

	rp, err := encoder.BeginRenderPass(&hal.RenderPassDescriptor{
		Label: "session_blit_pass",
		ColorAttachments: []hal.RenderPassColorAttachment{{
			View:       view,
			LoadOp:     loadOp,
			StoreOp:    types.StoreOpStore,
			ClearValue: types.Color{R: 0, G: 0, B: 0, A: clearAlpha},
		}},
	})
	if err != nil {
		return fmt.Errorf("begin blit render pass: %w", err)
	}
	rp.SetViewport(0, 0, float32(w), float32(h), 0, 1)

	// ADR-028: base layer drawn once per damage rect (per-draw dynamic scissor).
	// Multi-rect: N small scissors. Single rect: 1 scissor. No rects: full surface.
	//
	// Fresh/unknown target: when frameRendered is false the target image has
	// never been fully composited (first frame, swapchain image rotation with
	// per-frame views, resize). Scissoring to damage rects then leaves the
	// untouched areas with stale/absent content (black window, single-block
	// artifact). Composite the full frame so every image carries the complete
	// scene (skia/flutter composite-pass semantics); the damage scissor is
	// only safe once the same image already holds the full composite.
	fullSurface := !s.viewRendered(view)
	if hasDamage && !fullSurface {
		for _, dr := range damageRects {
			dx, dy, dw, dh, valid := computeDamageScissor(nil, w, h, dr)
			if valid {
				rp.SetScissorRect(dx, dy, dw, dh)
				s.imagePipeline.RecordBlitDraws(rp, baseLayerRes, s.noClipBindGroup)
			}
		}
	} else {
		s.imagePipeline.RecordBlitDraws(rp, baseLayerRes, s.noClipBindGroup)
	}

	// Draw GPU texture overlays (e.g., RepaintBoundary cached textures).
	// R7.4/ADR-028: per-overlay scissor from group-relevant damage only.
	// Distant multi-rect damage no longer inflates one global AABB.
	// Layer clip always applies (same as the grouped pass, which sets the
	// group scissor unconditionally): fullSurface only skips the damage
	// intersection, never the clip. Skipping both left viewport-clipped
	// blits (B/C text bands carry a 200px cull margin) unclipped on every
	// full-surface present.
	for i := range grpRes {
		gr := &grpRes[i]
		if gr.gpuTexRes == nil || len(gr.gpuTexRes.drawCalls) == 0 {
			continue
		}
		if fullSurface {
			if !s.applyGroupScissor(rp, gr.scissorRect, w, h) {
				continue
			}
			s.imagePipeline.RecordBlitDraws(rp, gr.gpuTexRes, s.blitClipBG(gr))
			continue
		}
		if len(damageRects) == 0 {
			if s.applyGroupScissor(rp, gr.scissorRect, w, h) {
				s.imagePipeline.RecordBlitDraws(rp, gr.gpuTexRes, s.blitClipBG(gr))
			}
			continue
		}
		// Per-rect scissor: the AABB of distant damage rects would repaint
		// the non-damaged gap with this group's content (erasing static
		// pixels between two damage rects).
		for _, dr := range damageRectsForGroup(gr.scissorRect, w, h, damageRects) {
			rr := [4]uint32{uint32(dr.Min.X), uint32(dr.Min.Y), uint32(dr.Dx()), uint32(dr.Dy())}
			if s.applyGroupScissor(rp, &rr, w, h) {
				s.imagePipeline.RecordBlitDraws(rp, gr.gpuTexRes, s.blitClipBG(gr))
			}
		}
	}

	if endErr := rp.End(); endErr != nil {
		slogger().Warn("blit render pass End failed", "err", endErr)
	}

	cmdBuf, err := encoder.Finish()
	if err != nil {
		return fmt.Errorf("end blit encoding: %w", err)
	}
	encoderConsumed = true

	// coalesce deferred dual-tex multi CB with blit CB.
	// Do NOT free previous command buffers mid-frame — see encodeSubmitSurface.
	if err := s.finishSurfaceSubmit(cmdBuf); err != nil {
		return fmt.Errorf("submit blit: %w", err)
	}
	s.frameRendered = true
	s.markViewRendered(view)
	s.lastView = view

	return nil
}

// surfaceTexturesReady rejects encoding against a retired depth view.
// Another window's purge/resize may retire it between ensure and encode
// (shared device, N sessions). Fail clean like the offscreen path
// instead of handing a nil view to BeginRenderPass (native abort /
// Go panic).
func (s *GPURenderSession) surfaceTexturesReady() error {
	if s.textures.stencilView == nil {
		return fmt.Errorf("surface textures destroyed (concurrent resize/purge?)")
	}
	return nil
}

// encodeSubmitSurfaceGrouped encodes a single render pass with per-group
// scissor state changes, resolving directly to the given view. No readback
// occurs. This is the grouped version of encodeSubmitSurface.
func (s *GPURenderSession) encodeSubmitSurfaceGrouped(
	view hal.TextureView,
	w, h uint32,
	grpRes []groupResources,
	baseLayerRes *imageFrameResources,
	damageRects []image.Rectangle,
) error {
	if err := s.surfaceTexturesReady(); err != nil {
		return err
	}
	encoder, err := s.device.CreateCommandEncoder(sessionSurfaceEncoderDesc)
	if err != nil {
		return fmt.Errorf("create command encoder: %w", err)
	}
	s.lastSubmitStats.EncodersCreated++
	// defer-based safety net ensures the encoder
	// is always finalized even if a panic or unexpected error path is hit.
	// DiscardEncoding is idempotent (no-op if already released by Finish).
	encoderConsumed := false
	defer func() {
		if !encoderConsumed {
			encoder.DiscardEncoding()
		}
	}()

	// Per-view frame tracking (same as encodeSubmitSurface).
	if view != s.lastView {
		s.frameRendered = false
		s.lastView = view
	}

	// Surface render pass LoadOp: first pass clears, subsequent passes
	// preserve existing content. This handles mid-frame flushes caused by
	// CPU fallback operations (e.g., DrawImage between GPU draw calls).
	colorLoadOp := types.LoadOpClear
	stencilLoadOp := types.LoadOpClear
	if s.viewRendered(view) && !s.isSurfaceCarry(view) {
		// Returning to a view rendered earlier this frame (nested backdrop /
		// layer RT round-trip) must preserve its content — color AND stencil
		// (both were written by this frame's earlier pass; the stencil winding
		// is still live). A surface-carry view must NOT load stencil: its
		// winding bits belong to a finished frame (see isSurfaceCarry).
		colorLoadOp = types.LoadOpLoad
		stencilLoadOp = types.LoadOpLoad
	} else if s.hasColorContent(view) {
		// Backdrop seed / filter reseed, or a persistent surface carrying the
		// previous frame's composite: keep the COLOR, but never load stencil.
		// Stencil is transient per frame; loading a cross-frame stencil makes
		// stencil-then-cover fill paths to their bounding box (solid icons).
		colorLoadOp = types.LoadOpLoad
	}
	// Depth is ALWAYS cleared — never loaded. DepthStoreOp=Discard means
	// depth content is undefined after each render pass, so LoadOpLoad would
	// read garbage on subsequent passes. The depth clip pipeline (GPU-CLIP-003a)
	// writes Z=0.0 inside clip regions fresh each pass, so clearing to 1.0 is
	// always the correct initial state.
	depthLoadOp := types.LoadOpClear

	// Encode content. Bind-group layouts differ across tiers (stencil fill
	// min_binding_size=None vs SDF Some(16) vs textured_quad Some(80)+tex).
	// wgpu validates the currently set bind groups against each new pipeline;
	// a single long pass that switches stencil→SDF/image can therefore
	// validation-panic on submit. We still use one
	// pass for throughput, but each Record* rebinds group 0 after SetPipeline.
	// If a group's draw list is empty after damage scissor, it is skipped.
	if os.Getenv("WR_PASSDBG") == "1" {
		fmt.Fprintf(os.Stderr, "SURFPASS f=%d view=%p %dx%d colorOp=%v stencilOp=%v vr=%v carry=%v\n",
			s.dbgFrame, view, w, h, colorLoadOp, stencilLoadOp, s.viewRendered(view), s.isSurfaceCarry(view))
	}
	rpDesc := s.surfaceRenderPassDesc("session_surface_pass", view, colorLoadOp, stencilLoadOp, depthLoadOp)

	rp, rpErr := encoder.BeginRenderPass(rpDesc)
	if rpErr != nil {
		return fmt.Errorf("begin render pass: %w", rpErr)
	}
	rp.SetViewport(0, 0, float32(w), float32(h), 0, 1)

	// New pass generation. The surface pass threads its own ledger through
	// the groups below (offscreen record passes pass nil and take the full
	// bind path). The ledger object stays session-local — never stored on
	// the shared SDF pipeline, so concurrent windows cannot observe or
	// mutate each other's dedup state.
	s.passLedger.BeginPassLedger()

	// Base layer: pixmap textured quad drawn FIRST, before all tiers (ADR-015).
	// Damage frames draw it once per damage rect: the base is opaque, so the
	// AABB of distant rects would repaint (and erase) the gap between them.
	if baseLayerRes != nil && len(baseLayerRes.drawCalls) > 0 {
		if len(damageRects) > 0 {
			for _, dr := range damageRects {
				if dx, dy, dw, dh, ok := computeDamageScissor(nil, w, h, dr); ok {
					rp.SetScissorRect(dx, dy, dw, dh)
					s.imagePipeline.RecordDraws(rp, baseLayerRes, s.noClipBindGroup)
					s.passLedger.Invalidate()
				}
			}
		} else {
			rp.SetScissorRect(0, 0, w, h)
			s.imagePipeline.RecordDraws(rp, baseLayerRes, s.noClipBindGroup)
			s.passLedger.Invalidate()
		}
	}

	// Render each group with its scissor rect applied. Per-rect when damaged:
	// a group scissored to the AABB of distant damage rects repaints the
	// non-damaged gap and erases static pixels there.
	for i := range grpRes {
		if len(damageRects) == 0 {
			if s.applyGroupScissor(rp, grpRes[i].scissorRect, w, h) {
				s.recordGroupDraws(rp, &grpRes[i], &s.passLedger)
			}
			continue
		}
		for _, dr := range damageRectsForGroup(grpRes[i].scissorRect, w, h, damageRects) {
			rr := [4]uint32{uint32(dr.Min.X), uint32(dr.Min.Y), uint32(dr.Dx()), uint32(dr.Dy())}
			if s.applyGroupScissor(rp, &rr, w, h) {
				s.recordGroupDraws(rp, &grpRes[i], &s.passLedger)
			}
		}
	}

	if endErr := rp.End(); endErr != nil {
		slogger().Warn("render pass End failed", "err", endErr)
	}

	// No CopyTextureToBuffer -- the surface is the resolve target.
	cmdBuf, err := encoder.Finish()
	if err != nil {
		return fmt.Errorf("end encoding: %w", err)
	}
	encoderConsumed = true

	// coalesce deferred dual-tex multi CB with this blit/surface CB.
	// Do NOT free previous command buffers mid-frame — see encodeSubmitSurface.
	if err := s.finishSurfaceSubmit(cmdBuf); err != nil {
		return fmt.Errorf("submit: %w", err)
	}

	// Mark that at least one render pass has been submitted this frame.
	s.frameRendered = true
	s.markViewRendered(view)

	return nil
}

// encodeToEncoder records a surface render pass into an external command encoder
// WITHOUT creating the encoder or submitting. The caller is responsible for
// encoder.Finish() + queue.Submit(). Used for single-command-buffer frames
// where multiple contexts share one encoder (ADR-017, Flutter Impeller pattern).
func (s *GPURenderSession) encodeToEncoder(
	encoder hal.CommandEncoder,
	view hal.TextureView,
	w, h uint32,
	grpRes []groupResources,
	baseLayerRes *imageFrameResources,
	damageRects []image.Rectangle,
) error {
	if err := s.surfaceTexturesReady(); err != nil {
		return err
	}
	if view != s.lastView {
		s.frameRendered = false
		s.lastView = view
	}

	colorLoadOp := types.LoadOpClear
	stencilLoadOp := types.LoadOpClear
	if s.viewRendered(view) && !s.isSurfaceCarry(view) {
		// Returning to a view rendered earlier this frame (nested backdrop /
		// layer RT round-trip) must preserve its content — color AND stencil
		// (both were written by this frame's earlier pass; the stencil winding
		// is still live). A surface-carry view must NOT load stencil: its
		// winding bits belong to a finished frame (see isSurfaceCarry).
		colorLoadOp = types.LoadOpLoad
		stencilLoadOp = types.LoadOpLoad
	} else if s.hasColorContent(view) {
		// Backdrop seed / filter reseed, or a persistent surface carrying the
		// previous frame's composite: keep the COLOR, but never load stencil.
		// Stencil is transient per frame; loading a cross-frame stencil makes
		// stencil-then-cover fill paths to their bounding box (solid icons).
		colorLoadOp = types.LoadOpLoad
	}
	// Depth always cleared (see encodeSubmitSurfaceGrouped comment).
	depthLoadOp := types.LoadOpClear

	rp, err := encoder.BeginRenderPass(&hal.RenderPassDescriptor{
		Label:            "session_shared_surface_pass",
		ColorAttachments: []hal.RenderPassColorAttachment{s.colorAttachment(view, colorLoadOp)},
		DepthStencilAttachment: &hal.RenderPassDepthStencilAttachment{
			View:              s.textures.stencilView,
			DepthLoadOp:       depthLoadOp,
			DepthStoreOp:      types.StoreOpDiscard,
			DepthClearValue:   1.0,
			StencilLoadOp:     stencilLoadOp,
			StencilStoreOp:    types.StoreOpStore,
			StencilClearValue: 0,
		},
	})
	if err != nil {
		return fmt.Errorf("begin shared render pass: %w", err)
	}
	rp.SetViewport(0, 0, float32(w), float32(h), 0, 1)

	if baseLayerRes != nil && len(baseLayerRes.drawCalls) > 0 {
		if len(damageRects) > 0 {
			for _, dr := range damageRects {
				if dx, dy, dw, dh, ok := computeDamageScissor(nil, w, h, dr); ok {
					rp.SetScissorRect(dx, dy, dw, dh)
					s.imagePipeline.RecordDraws(rp, baseLayerRes, s.noClipBindGroup)
				}
			}
		} else {
			rp.SetScissorRect(0, 0, w, h)
			s.imagePipeline.RecordDraws(rp, baseLayerRes, s.noClipBindGroup)
		}
	}

	// Per-rect damage scissor inside each group (gaps between distant rects
	// must stay untouched).
	for i := range grpRes {
		if len(damageRects) == 0 {
			if s.applyGroupScissor(rp, grpRes[i].scissorRect, w, h) {
				s.recordGroupDraws(rp, &grpRes[i], nil)
			}
			continue
		}
		for _, dr := range damageRectsForGroup(grpRes[i].scissorRect, w, h, damageRects) {
			rr := [4]uint32{uint32(dr.Min.X), uint32(dr.Min.Y), uint32(dr.Dx()), uint32(dr.Dy())}
			if s.applyGroupScissor(rp, &rr, w, h) {
				s.recordGroupDraws(rp, &grpRes[i], nil)
			}
		}
	}

	if endErr := rp.End(); endErr != nil {
		slogger().Warn("shared render pass End failed", "err", endErr)
	}

	s.frameRendered = true
	s.markViewRendered(view)
	return nil
}

// encodeBlitToEncoder records a non-MSAA blit pass into an external encoder.
// Same as encodeBlitOnlyPass but without encoder creation or submit.
func (s *GPURenderSession) encodeBlitToEncoder(
	encoder hal.CommandEncoder,
	view hal.TextureView,
	w, h uint32,
	grpRes []groupResources,
	baseLayerRes *imageFrameResources,
	damageRects []image.Rectangle,
) error {
	if err := s.ensureImageBlitPipeline(); err != nil {
		return fmt.Errorf("ensure blit pipeline: %w", err)
	}

	// Shared-encoder composite
	// onto frameScratch must LoadOpLoad so base+HUD survive dual-tex overlays.
	if view != s.lastView {
		s.frameRendered = false
		s.lastView = view
	}
	hasDamage := len(damageRects) > 0
	loadOp := types.LoadOpClear
	if s.viewRendered(view) || hasDamage || s.hasColorContent(view) {
		loadOp = types.LoadOpLoad
	}
	// Same offscreen/surface clear split as encodeBlitOnlyPass.
	clearAlpha := 1.0
	if s.offscreenBlitTarget {
		clearAlpha = 0
	}

	rp, err := encoder.BeginRenderPass(&hal.RenderPassDescriptor{
		Label: "session_shared_blit_pass",
		ColorAttachments: []hal.RenderPassColorAttachment{{
			View:       view,
			LoadOp:     loadOp,
			StoreOp:    types.StoreOpStore,
			ClearValue: types.Color{R: 0, G: 0, B: 0, A: clearAlpha},
		}},
	})
	if err != nil {
		return fmt.Errorf("begin shared blit pass: %w", err)
	}
	rp.SetViewport(0, 0, float32(w), float32(h), 0, 1)

	// ADR-028: base layer per-rect scissor (same as encodeBlitOnlyPass).
	if hasDamage {
		for _, dr := range damageRects {
			dx, dy, dw, dh, valid := computeDamageScissor(nil, w, h, dr)
			if valid {
				rp.SetScissorRect(dx, dy, dw, dh)
				s.imagePipeline.RecordBlitDraws(rp, baseLayerRes, s.noClipBindGroup)
			}
		}
	} else {
		s.imagePipeline.RecordBlitDraws(rp, baseLayerRes, s.noClipBindGroup)
	}

	// overlay scissor uses per-rect group damage (same as encodeBlitOnlyPass):
	// the AABB of distant damage rects would repaint the non-damaged gap.
	for i := range grpRes {
		gr := &grpRes[i]
		if gr.gpuTexRes == nil || len(gr.gpuTexRes.drawCalls) == 0 {
			continue
		}
		if len(damageRects) == 0 {
			if s.applyGroupScissor(rp, gr.scissorRect, w, h) {
				s.imagePipeline.RecordBlitDraws(rp, gr.gpuTexRes, s.blitClipBG(gr))
			}
			continue
		}
		for _, dr := range damageRectsForGroup(gr.scissorRect, w, h, damageRects) {
			rr := [4]uint32{uint32(dr.Min.X), uint32(dr.Min.Y), uint32(dr.Dx()), uint32(dr.Dy())}
			if s.applyGroupScissor(rp, &rr, w, h) {
				s.imagePipeline.RecordBlitDraws(rp, gr.gpuTexRes, s.blitClipBG(gr))
			}
		}
	}

	if endErr := rp.End(); endErr != nil {
		slogger().Warn("shared blit pass End failed", "err", endErr)
	}

	s.frameRendered = true
	s.markViewRendered(view)
	return nil
}

// SDFPipeline returns the SDF render pipeline.
func (s *GPURenderSession) SDFPipeline() *SDFRenderPipeline {
	return s.sdfPipeline
}

// StencilRendererRef returns the stencil renderer.
func (s *GPURenderSession) StencilRendererRef() *StencilRenderer {
	return s.stencilRenderer
}

// SetSDFPipeline sets an external SDF pipeline for the session to use.
// The session does not own the pipeline and will not destroy it.
func (s *GPURenderSession) SetSDFPipeline(p *SDFRenderPipeline) {
	s.sdfPipeline = p
	s.ownsShapePipelines = false
	s.pipelinesReady = false
}

// ConvexRendererRef returns the convex renderer.
func (s *GPURenderSession) ConvexRendererRef() *ConvexRenderer {
	return s.convexRenderer
}

// SetConvexRenderer sets an external convex renderer for the session to use.
// The session does not own the renderer and will not destroy it.
// SetMaskBindLayout injects the shared mask bind layout for standalone
// sessions: production sessions receive it from GPUShared
// (gpu_render_context.go hands sharedMask over); tests building sessions
// without a shared must inject it or pipelines needing the mask layout fail
// validation (J5 campaign, P2.4e).
func (s *GPURenderSession) SetMaskBindLayout(layout hal.BindGroupLayout) {
	if s == nil || layout == nil {
		return
	}
	s.maskBindLayout = layout
}

func (s *GPURenderSession) SetConvexRenderer(r *ConvexRenderer) {
	s.convexRenderer = r
	s.ownsShapePipelines = false
	s.pipelinesReady = false
}

// SetStencilRenderer sets an external stencil renderer for the session to use.
// The session does not own the renderer and will not destroy it.
func (s *GPURenderSession) SetStencilRenderer(r *StencilRenderer) {
	s.stencilRenderer = r
	s.ownsShapePipelines = false
	s.pipelinesReady = false
}

// MarkOwnsShapePipelines forces this session to create and retain its own
// SDF/convex/stencil pipelines (effect offscreens with preferSampleCount1).
func (s *GPURenderSession) MarkOwnsShapePipelines() {
	if s != nil {
		s.ownsShapePipelines = true
		s.pipelinesReady = false
	}
}

// RenderSessionStats holds diagnostic statistics for the render session.
type RenderSessionStats struct {
	SDFBindGroup     bool
	ConvexBindGroup  bool
	ImageBindGroups  int
	TextBindGroups   int
	GlyphBindGroups  int
	GPUTexBindGroups int
	PendingRelease   int
	StencilPoolSize  int
}

// Stats returns render session statistics for diagnostics.
func (s *GPURenderSession) Stats() RenderSessionStats {
	return RenderSessionStats{
		SDFBindGroup:     s.sdfBindGroup != nil,
		ConvexBindGroup:  s.convexBindGroup != nil,
		ImageBindGroups:  len(s.imageBindGroups),
		TextBindGroups:   len(s.textBindGroups),
		GlyphBindGroups:  len(s.glyphMaskBindGroups),
		GPUTexBindGroups: s.gpuTexBGCacheCount(),
		PendingRelease:   len(s.pendingBindGroupRelease),
		StencilPoolSize:  len(s.stencilBufPool),
	}
}
