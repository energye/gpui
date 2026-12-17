//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

//go:build linux && !(js && wasm)

package gles

import (
	"fmt"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/energye/gpui/gpu/gwgpu/gles/egl"
	"github.com/energye/gpui/gpu/gwgpu/gles/gl"
	"github.com/energye/gpui/gpu/hal"
	"github.com/energye/gpui/gpu/shader/glsl"
	gputypes "github.com/energye/gpui/gpu/types"
)

// Device implements hal.Device for OpenGL on Linux.
// Holds a shared *AdapterContext (owned by Instance or Surface). All GL
// operations acquire the context lock, do MakeCurrent, execute, and unlock.
// vao access: created lazily under the context lock (Mesa d3d12 gallium
// invalidates pbuffer-born objects on the window surface, so it must be born
// on the window surface, not at Open). After creation it is read-only and
// read via atomic so the steady-state CreateCommandEncoder fast path skips
// the Lock/Unlock round trip (pprof: 110ms/2.32s on spin_min).
type Device struct {
	ctx *AdapterContext
	// lost marks the device Released/unusable (campaign): ensureGPU checks
	// IsLost to re-create instead of handing sessions a released device.
	lost            atomic.Bool
	displayHandle   uintptr
	windowHandle    uintptr
	vao             atomic.Uint32 // persistent VAO (Core Profile requires one bound)
	maxTextureUnits int32         // GL_MAX_TEXTURE_IMAGE_UNITS (queried at init)
	maxMSAA         int32         // GL_MAX_SAMPLES (validate MSAA in CreateTexture)
	features        gputypes.Features
	limits          gputypes.Limits
	queue           hal.Queue

	// glslVersion is the target GLSL version for shader compilation, detected
	// from the adapter's GL_SHADING_LANGUAGE_VERSION at Open time.
	glslVersion glsl.Version

	// shaderBindingLayout is true when the driver supports layout(binding=N)
	// in shaders (GLSL >= 420 desktop or >= 310 ES). When false, bindings must
	// be assigned at runtime after linking via glGetUniformBlockIndex etc.
	shaderBindingLayout bool
}

// CreateBuffer creates a GPU buffer.
func (d *Device) CreateBuffer(desc *BufferDescriptor) (hal.Buffer, error) {
	if desc == nil {
		return nil, fmt.Errorf("BUG: buffer descriptor is nil in GLES.CreateBuffer — core validation gap")
	}
	if err := hal.VramCheck("GLES.CreateBuffer", desc.Size); err != nil {
		return nil, err
	}

	glCtx := d.ctx.Lock()
	defer d.ctx.Unlock()

	id := glCtx.GenBuffers(1)

	// Determine GL buffer target from usage
	target := uint32(gl.ARRAY_BUFFER)
	switch {
	case desc.Usage&gputypes.BufferUsageIndex != 0:
		target = gl.ELEMENT_ARRAY_BUFFER
	case desc.Usage&gputypes.BufferUsageUniform != 0:
		target = gl.UNIFORM_BUFFER
	case desc.Usage&gputypes.BufferUsageCopySrc != 0, desc.Usage&gputypes.BufferUsageCopyDst != 0:
		target = gl.COPY_READ_BUFFER
	}

	// Determine usage hint.
	usage := uint32(gl.DYNAMIC_DRAW)
	if desc.Usage&gputypes.BufferUsageMapRead != 0 {
		usage = gl.DYNAMIC_READ
	}

	glCtx.BindBuffer(target, id)
	glCtx.BufferData(target, int(desc.Size), 0, usage)
	glCtx.BindBuffer(target, 0)

	buf := &Buffer{
		id:     id,
		target: target,
		size:   desc.Size,
		usage:  desc.Usage,
		label:  desc.Label,
		glCtx:  glCtx,
		ctx:    d.ctx,
	}

	// Handle MappedAtCreation
	if desc.MappedAtCreation {
		buf.mapped = make([]byte, desc.Size)
	}
	hal.VramAdd(vramBufferHandle(buf.id), desc.Size)

	return buf, nil
}

// MapBuffer establishes a CPU-visible mapping for a GL buffer via a CPU
// shadow slice. See device.go (Windows variant) for rationale.
func (d *Device) MapBuffer(buffer hal.Buffer, offset, size uint64) (hal.BufferMapping, error) {
	buf, ok := buffer.(*Buffer)
	if !ok || buf == nil {
		return hal.BufferMapping{}, hal.ErrInvalidMapRange
	}
	if offset+size > buf.size {
		return hal.BufferMapping{}, hal.ErrInvalidMapRange
	}

	glCtx := d.ctx.Lock()
	defer d.ctx.Unlock()

	if buf.mapped == nil {
		buf.mapped = make([]byte, buf.size)
		if buf.usage&gputypes.BufferUsageMapRead != 0 {
			switch {
			case len(buf.data) == int(buf.size):
				copy(buf.mapped, buf.data)
			case buf.id != 0:
				glCtx.BindBuffer(gl.COPY_READ_BUFFER, buf.id)
				glPtr := glCtx.MapBuffer(gl.COPY_READ_BUFFER, gl.READ_ONLY)
				if glPtr != 0 {
					basePtr := *(**byte)(unsafe.Pointer(&glPtr))
					src := unsafe.Slice(basePtr, buf.size)
					copy(buf.mapped, src)
					glCtx.UnmapBuffer(gl.COPY_READ_BUFFER)
				}
				glCtx.BindBuffer(gl.COPY_READ_BUFFER, 0)
			}
		}
	}
	return hal.BufferMapping{
		Ptr:        unsafe.Pointer(&buf.mapped[offset]),
		IsCoherent: true,
	}, nil
}

// UnmapBuffer releases a GL buffer mapping. Writable buffers push the
// shadow back into the GL buffer via glBufferSubData; the shadow is then
// released so subsequent MapBuffer calls pick up fresh contents.
func (d *Device) UnmapBuffer(buffer hal.Buffer) error {
	buf, ok := buffer.(*Buffer)
	if !ok || buf == nil {
		return nil
	}
	if buf.mapped == nil {
		return nil
	}

	glCtx := d.ctx.Lock()
	defer d.ctx.Unlock()

	// Flush the CPU-side shadow buffer to the GL buffer. This must happen for
	// ALL writable mappings, not only MapWrite buffers. MappedAtCreation works
	// with any buffer usage (Uniform, Vertex, Index, CopyDst) per the WebGPU
	// spec: "mappedAtCreation does not require MAP_WRITE usage." Without this
	// flush, data written via MappedRange is silently discarded and the GL
	// buffer remains zero-filled — uniform buffers get zero matrices, vertex
	// buffers get zero positions, etc.
	if buf.id != 0 {
		glCtx.BindBuffer(buf.target, buf.id)
		glCtx.BufferSubData(buf.target, 0, len(buf.mapped), unsafe.Pointer(&buf.mapped[0]))
		glCtx.BindBuffer(buf.target, 0)
	}
	buf.mapped = nil
	return nil
}

// CreateTexture creates a GPU texture.
func (d *Device) CreateTexture(desc *TextureDescriptor) (hal.Texture, error) {
	need := hal.VramTextureBytes(
		gputypes.Extent3D{Width: desc.Size.Width, Height: desc.Size.Height, DepthOrArrayLayers: desc.Size.DepthOrArrayLayers},
		desc.Size.DepthOrArrayLayers, desc.MipLevelCount, maxUint32(1, desc.SampleCount), desc.Format)
	if err := hal.VramCheck("GLES.CreateTexture", need); err != nil {
		return nil, err
	}

	// campaign: a Released device has a nil ctx — fail gracefully instead
	// of SIGSEGV (sessions created before the release hold the stale wrapper;
	// the AutoRecover/ensureGPU path re-creates for subsequent use).
	if d.ctx == nil {
		return nil, fmt.Errorf("gles: CreateTexture on released device")
	}
	glCtx := d.ctx.Lock()
	defer d.ctx.Unlock()

	id := glCtx.GenTextures(1)

	sampleCount := desc.SampleCount
	if sampleCount == 0 {
		sampleCount = 1
	}

	// Validate MSAA sample count against driver capability.
	// Mesa d3d12 GL 4.1 may only support 1x-2x for certain formats.
	if sampleCount > 1 && d.maxMSAA > 0 && int32(sampleCount) > d.maxMSAA {
		hal.Logger().Warn("gles: MSAA sample count clamped",
			"requested", sampleCount, "maxMSAA", d.maxMSAA)
		sampleCount = uint32(d.maxMSAA)
	}

	// Map dimension to GL target
	target := uint32(gl.TEXTURE_2D)
	switch desc.Dimension {
	case gputypes.TextureDimension1D:
		// GL doesn't have 1D textures in ES, use 2D with height=1
		target = gl.TEXTURE_2D
	case gputypes.TextureDimension2D:
		switch {
		case sampleCount > 1:
			target = gl.TEXTURE_2D_MULTISAMPLE
		case desc.Size.DepthOrArrayLayers > 1:
			target = gl.TEXTURE_2D_ARRAY
		default:
			target = gl.TEXTURE_2D
		}
	case gputypes.TextureDimension3D:
		target = gl.TEXTURE_3D
	}

	// Handle cube maps (only for single-sample textures)
	if sampleCount <= 1 && desc.ViewFormats != nil {
		for _, vf := range desc.ViewFormats {
			if vf == desc.Format {
				// Check if this should be a cube map
				if desc.Size.DepthOrArrayLayers == 6 {
					target = gl.TEXTURE_CUBE_MAP
				}
			}
		}
	}

	glCtx.BindTexture(target, id)

	// Get GL format info
	internalFormat, format, dataType := textureFormatToGL(desc.Format)

	// Allocate texture storage
	switch target {
	case gl.TEXTURE_2D_MULTISAMPLE:
		glCtx.TexImage2DMultisample(target, int32(sampleCount), internalFormat,
			int32(desc.Size.Width), int32(desc.Size.Height), true)
		if glErr := glCtx.GetError(); glErr != 0 {
			glCtx.DeleteTextures(id)
			return nil, glAllocErr("TexImage2DMultisample", glErr,
				fmt.Sprintf("format=0x%x, samples=%d, %dx%d", internalFormat, sampleCount, desc.Size.Width, desc.Size.Height))
		}

	case gl.TEXTURE_2D:
		for level := uint32(0); level < desc.MipLevelCount; level++ {
			width := maxInt32(1, int32(desc.Size.Width>>level))
			height := maxInt32(1, int32(desc.Size.Height>>level))
			glCtx.TexImage2D(target, int32(level), int32(internalFormat),
				width, height, 0, format, dataType, 0)
			if glErr := glCtx.GetError(); glErr != 0 {
				glCtx.DeleteTextures(id)
				return nil, glAllocErr("TexImage2D", glErr,
					fmt.Sprintf("format=0x%x, level=%d, %dx%d", internalFormat, level, width, height))
			}
		}

	case gl.TEXTURE_CUBE_MAP:
		for face := uint32(0); face < 6; face++ {
			faceTarget := gl.TEXTURE_CUBE_MAP_POSITIVE_X + face
			for level := uint32(0); level < desc.MipLevelCount; level++ {
				width := maxInt32(1, int32(desc.Size.Width>>level))
				height := maxInt32(1, int32(desc.Size.Height>>level))
				glCtx.TexImage2D(faceTarget, int32(level), int32(internalFormat),
					width, height, 0, format, dataType, 0)
				if glErr := glCtx.GetError(); glErr != 0 {
					glCtx.DeleteTextures(id)
					return nil, glAllocErr("TexImage2D-cube", glErr,
						fmt.Sprintf("format=0x%x, face=%d, level=%d, %dx%d", internalFormat, face, level, width, height))
				}
			}
		}
	}

	// Set default texture parameters (multisample textures don't support these).
	if target != gl.TEXTURE_2D_MULTISAMPLE {
		// Set NEAREST filter and MAX_LEVEL on all textures for completeness.
		// Default GL_TEXTURE_MIN_FILTER is GL_NEAREST_MIPMAP_LINEAR and default
		// GL_TEXTURE_MAX_LEVEL is 1000. For non-mipmapped textures (MipLevelCount=1),
		// this makes the texture INCOMPLETE — sampling returns (0,0,0,0).
		// Setting MAX_LEVEL = MipLevelCount-1 tells GL the actual mip chain length.
		glCtx.TexParameteri(target, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
		glCtx.TexParameteri(target, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
		glCtx.TexParameteri(target, gl.TEXTURE_MAX_LEVEL, int32(desc.MipLevelCount-1))
		glCtx.TexParameteri(target, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
		glCtx.TexParameteri(target, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	}

	glCtx.BindTexture(target, 0)

	hal.Logger().Debug("gles: texture created",
		"label", desc.Label,
		"format", desc.Format,
		"width", desc.Size.Width,
		"height", desc.Size.Height,
	)
	hal.VramAdd(vramTextureHandle(id), need)

	return &Texture{
		id:          id,
		target:      target,
		format:      desc.Format,
		dimension:   desc.Dimension,
		size:        desc.Size,
		mipLevels:   desc.MipLevelCount,
		sampleCount: sampleCount,
		glCtx:       glCtx,
		ctx:         d.ctx,
	}, nil
}

// CreateShaderModule creates a shader module.
func (d *Device) CreateShaderModule(desc *ShaderModuleDescriptor) (hal.ShaderModule, error) {
	// For now, store the source - compilation happens at pipeline creation
	return &ShaderModule{
		wgsl:  desc.WGSL,
		spirv: desc.SPIRV,
		glCtx: d.ctx.GL(),
		ctx:   d.ctx,
	}, nil
}

// CreateRenderPipeline creates a render pipeline.
func (d *Device) CreateRenderPipeline(desc *RenderPipelineDescriptor) (hal.RenderPipeline, error) {
	glCtx := d.ctx.Lock()
	defer d.ctx.Unlock()

	start := time.Now()
	// Handle nil layout (auto-layout for shaders without bindings).
	var layout *PipelineLayout
	if desc.Layout != nil {
		var ok bool
		layout, ok = desc.Layout.(*PipelineLayout)
		if !ok {
			return nil, fmt.Errorf("gles: invalid pipeline layout type")
		}
	} else {
		layout = &PipelineLayout{}
	}

	vertexModule, ok := desc.Vertex.Module.(*ShaderModule)
	if !ok {
		return nil, fmt.Errorf("gles: invalid vertex shader module type")
	}

	// Compile WGSL → GLSL for vertex stage.
	vertexGLSL, vertexTranslationInfo, err := compileWGSLToGLSL(d.glslVersion, vertexModule.wgsl, desc.Vertex.EntryPoint, layout.bindingMap)
	if err != nil {
		return nil, fmt.Errorf("gles: vertex shader: %w", err)
	}

	vertexID := glCtx.CreateShader(gl.VERTEX_SHADER)
	glCtx.ShaderSource(vertexID, vertexGLSL)
	glCtx.CompileShader(vertexID)

	var status int32
	glCtx.GetShaderiv(vertexID, gl.COMPILE_STATUS, &status)
	if status == gl.FALSE {
		log := glCtx.GetShaderInfoLog(vertexID)
		glCtx.DeleteShader(vertexID)
		// A not-current context turns every GL call into a no-op with an
		// empty info log; attach EGL state so the failure points there.
		if log == "" {
			log = fmt.Sprintf("(empty info log; eglErr=0x%x glsl=%s entry=%q glslHead=%.256s)",
				egl.GetError(), d.glslVersion.String(), desc.Vertex.EntryPoint, vertexGLSL)
		}
		return nil, fmt.Errorf("gles: vertex shader compilation failed: %s", log)
	}
	if infoLog := glCtx.GetShaderInfoLog(vertexID); infoLog != "" {
		hal.Logger().Debug("gles: vertex shader compile info", "info", infoLog)
	}

	// Compile fragment shader
	var fragmentID uint32
	var fragmentTranslationInfo glsl.TranslationInfo
	if desc.Fragment != nil {
		var err error
		fragmentID, fragmentTranslationInfo, err = d.compileFragmentShader(desc.Fragment, layout.bindingMap)
		if err != nil {
			glCtx.DeleteShader(vertexID)
			return nil, err
		}
	}

	// Link program
	programID := glCtx.CreateProgram()
	glCtx.AttachShader(programID, vertexID)
	if fragmentID != 0 {
		glCtx.AttachShader(programID, fragmentID)
	}
	glCtx.LinkProgram(programID)

	glCtx.GetProgramiv(programID, gl.LINK_STATUS, &status)
	if status == gl.FALSE {
		log := glCtx.GetProgramInfoLog(programID)
		glCtx.DeleteShader(vertexID)
		if fragmentID != 0 {
			glCtx.DeleteShader(fragmentID)
		}
		glCtx.DeleteProgram(programID)
		return nil, fmt.Errorf("gles: program linking failed: %s", log)
	}
	if infoLog := glCtx.GetProgramInfoLog(programID); infoLog != "" {
		hal.Logger().Debug("gles: program link info", "info", infoLog)
	}

	if !d.shaderBindingLayout {
		if err := assignBindingsAfterLink(glCtx, programID, layout, vertexTranslationInfo, fragmentTranslationInfo); err != nil {
			glCtx.DeleteShader(vertexID)
			if fragmentID != 0 {
				glCtx.DeleteShader(fragmentID)
			}
			glCtx.DeleteProgram(programID)
			return nil, err
		}
	}

	// Shaders can be deleted after linking
	glCtx.DeleteShader(vertexID)
	if fragmentID != 0 {
		glCtx.DeleteShader(fragmentID)
	}

	hal.Logger().Debug("gles: render pipeline created",
		"programID", programID,
		"vertexEntry", desc.Vertex.EntryPoint,
		"elapsed", time.Since(start),
	)

	// Extract per-target blend/write-mask configuration for MRT.
	var colorTargets []ColorTargetDesc
	if desc.Fragment != nil {
		colorTargets = make([]ColorTargetDesc, len(desc.Fragment.Targets))
		for i, ct := range desc.Fragment.Targets {
			colorTargets[i] = ColorTargetDesc{
				Blend:     ct.Blend,
				WriteMask: ct.WriteMask,
			}
		}
	}

	pipeline := &RenderPipeline{
		programID:         programID,
		layout:            layout,
		glCtx:             glCtx,
		ctx:               d.ctx,
		primitiveTopology: desc.Primitive.Topology,
		cullMode:          desc.Primitive.CullMode,
		frontFace:         desc.Primitive.FrontFace,
		depthStencil:      desc.DepthStencil,
		multisample:       desc.Multisample,
		colorTargets:      colorTargets,
		vertexBuffers:     desc.Vertex.Buffers,
	}
	if programID != 0 {
		hal.VramAdd(vramProgramHandle(programID), hal.VramPipelineBytes)
	}

	// Build SamplerBindMap from TextureMappings using pre-computed BindingMap.
	// For each combined sampler2D, map texture's GL slot to sampler's GL slot.
	for i := range pipeline.samplerBindMap {
		pipeline.samplerBindMap[i] = -1 // no sampler
	}
	for _, tm := range fragmentTranslationInfo.TextureMappings {
		if tm.SamplerBinding == nil {
			continue
		}
		texKey := glsl.BindingMapKey{Group: tm.TextureBinding.Group, Binding: tm.TextureBinding.Binding}
		samplerKey := glsl.BindingMapKey{Group: tm.SamplerBinding.Group, Binding: tm.SamplerBinding.Binding}
		texUnit, texOk := layout.bindingMap[texKey]
		samplerUnit, samplerOk := layout.bindingMap[samplerKey]
		if texOk && samplerOk && texUnit < maxTextureSlots {
			pipeline.samplerBindMap[texUnit] = int8(samplerUnit)
		}
	}

	return pipeline, nil
}

// CreateComputePipeline creates a compute pipeline.
func (d *Device) CreateComputePipeline(desc *ComputePipelineDescriptor) (hal.ComputePipeline, error) {
	glCtx := d.ctx.Lock()
	defer d.ctx.Unlock()

	start := time.Now()
	layout, ok := desc.Layout.(*PipelineLayout)
	if !ok {
		return nil, fmt.Errorf("gles: invalid pipeline layout type")
	}

	computeModule, ok := desc.Module.(*ShaderModule)
	if !ok {
		return nil, fmt.Errorf("gles: invalid compute shader module type")
	}

	// Compile WGSL → GLSL for compute stage.
	computeGLSL, computeTranslationInfo, err := compileWGSLToGLSL(d.glslVersion, computeModule.wgsl, desc.EntryPoint, layout.bindingMap)
	if err != nil {
		return nil, fmt.Errorf("gles: compute shader: %w", err)
	}

	computeID := glCtx.CreateShader(gl.COMPUTE_SHADER)
	glCtx.ShaderSource(computeID, computeGLSL)
	glCtx.CompileShader(computeID)

	var status int32
	glCtx.GetShaderiv(computeID, gl.COMPILE_STATUS, &status)
	if status == gl.FALSE {
		log := glCtx.GetShaderInfoLog(computeID)
		glCtx.DeleteShader(computeID)
		return nil, fmt.Errorf("gles: compute shader compilation failed: %s", log)
	}
	if infoLog := glCtx.GetShaderInfoLog(computeID); infoLog != "" {
		hal.Logger().Debug("gles: compute shader compile info", "info", infoLog)
	}

	// Link program
	programID := glCtx.CreateProgram()
	glCtx.AttachShader(programID, computeID)
	glCtx.LinkProgram(programID)

	glCtx.GetProgramiv(programID, gl.LINK_STATUS, &status)
	if status == gl.FALSE {
		log := glCtx.GetProgramInfoLog(programID)
		glCtx.DeleteShader(computeID)
		glCtx.DeleteProgram(programID)
		return nil, fmt.Errorf("gles: compute program linking failed: %s", log)
	}
	if infoLog := glCtx.GetProgramInfoLog(programID); infoLog != "" {
		hal.Logger().Debug("gles: compute program link info", "info", infoLog)
	}

	// Runtime binding fallback for GL < 4.2 (see CreateRenderPipeline).
	if !d.shaderBindingLayout {
		if err := assignBindingsAfterLink(glCtx, programID, layout, computeTranslationInfo); err != nil {
			glCtx.DeleteShader(computeID)
			glCtx.DeleteProgram(programID)
			return nil, err
		}
	}

	glCtx.DeleteShader(computeID)

	if programID != 0 {
		hal.VramAdd(vramProgramHandle(programID), hal.VramPipelineBytes)
	}
	hal.Logger().Debug("gles: compute pipeline created",
		"programID", programID,
		"entryPoint", desc.EntryPoint,
		"elapsed", time.Since(start),
	)

	return &ComputePipeline{
		programID: programID,
		layout:    layout,
		glCtx:     glCtx,
		ctx:       d.ctx,
	}, nil
}

// CreateQuerySet always returns hal.ErrTimestampsNotSupported on Windows.
// Timestamp queries need GL_EXT_disjoint_timer_query (not wired yet);
// the Linux file (device.go) holds the real GL query implementation.
func (d *Device) CreateQuerySet(_ *hal.QuerySetDescriptor) (hal.QuerySet, error) {
	return nil, hal.ErrTimestampsNotSupported
}

// CreateCommandEncoder creates a command encoder.
// VAO is lazily created on first call — ensures it's allocated on the window
// surface (after Configure), not on the pbuffer (during Open). Mesa d3d12
// gallium invalidates GL objects when switching from pbuffer to window surface.
// Steady state skips the Lock/Unlock round trip: the VAO is read-only after
// creation (atomic load) and the encoder only records commands — GL executes
// them later under Queue.Submit's lock. Only the first creation takes the lock.
func (d *Device) CreateCommandEncoder(_ *CommandEncoderDescriptor) (hal.CommandEncoder, error) {
	if v := d.vao.Load(); v != 0 {
		enc := acquireCommandEncoder()
		enc.glCtx = d.ctx.GL()
		enc.vao = v
		enc.maxTextureUnits = d.maxTextureUnits
		return enc, nil
	}
	glCtx := d.ctx.Lock()
	defer d.ctx.Unlock()

	if v := d.vao.Load(); v == 0 {
		v = glCtx.GenVertexArrays(1)
		glCtx.BindVertexArray(v)
		d.vao.Store(v)
		hal.Logger().Debug("gles: lazy VAO created", "vao", v)
	}
	enc := acquireCommandEncoder()
	enc.glCtx = glCtx
	enc.vao = d.vao.Load()
	enc.maxTextureUnits = d.maxTextureUnits
	return enc, nil
}

// WaitIdle waits for all GPU work to complete.
func (d *Device) WaitIdle() error {
	if d.ctx != nil && d.ctx.GL() != nil {
		glCtx, err := d.ctx.TryLock()
		if err != nil {
			return nil
		}
		defer d.ctx.Unlock()
		glCtx.Finish()
	}
	return nil
}

// IsLost reports the device Released/unusable (campaign: Release marks
// lost so GPUShared.ensureGPU re-creates instead of reusing the released
// device).
func (d *Device) IsLost() bool {
	return d != nil && (d.lost.Load() || d.ctx == nil)
}

// Release releases the device. Bind failure (driver gone) still clears
// the VAO bookkeeping: handles die with the driver (Windows twin parity).
func (d *Device) Release() {
	if d == nil {
		return
	}
	if d.vao.Load() != 0 && d.ctx != nil && d.ctx.GL() != nil {
		// Scoped unlock ON PURPOSE (lesson): the release below must run
		// after this block, and a function-wide defer would still hold the
		// claim ordering fine but reads better scoped.
		if glCtx, err := d.ctx.TryLock(); err == nil {
			if glCtx != nil {
				glCtx.DeleteVertexArrays(d.vao.Load())
			}
			d.ctx.Unlock()
		}
		d.vao.Store(0)
	}
	d.lost.Store(true)
	if d.ctx != nil {
		d.ctx.release()
		d.ctx = nil
	}
}

// Type aliases for hal descriptors
type (
	BufferDescriptor          = hal.BufferDescriptor
	TextureDescriptor         = hal.TextureDescriptor
	TextureViewDescriptor     = hal.TextureViewDescriptor
	SamplerDescriptor         = hal.SamplerDescriptor
	BindGroupLayoutDescriptor = hal.BindGroupLayoutDescriptor
	BindGroupDescriptor       = hal.BindGroupDescriptor
	PipelineLayoutDescriptor  = hal.PipelineLayoutDescriptor
	ShaderModuleDescriptor    = hal.ShaderModuleDescriptor
	RenderPipelineDescriptor  = hal.RenderPipelineDescriptor
	ComputePipelineDescriptor = hal.ComputePipelineDescriptor
	CommandEncoderDescriptor  = hal.CommandEncoderDescriptor
)

// compileFragmentShader compiles a fragment shader from WGSL source via GLSL.
func (d *Device) compileFragmentShader(frag *hal.FragmentState, bindingMap map[glsl.BindingMapKey]uint8) (uint32, glsl.TranslationInfo, error) {
	glCtx := d.ctx.GL() // caller must hold AdapterContext lock

	fragmentModule, ok := frag.Module.(*ShaderModule)
	if !ok {
		return 0, glsl.TranslationInfo{}, fmt.Errorf("gles: invalid fragment shader module type")
	}

	fragmentGLSL, translationInfo, err := compileWGSLToGLSL(d.glslVersion, fragmentModule.wgsl, frag.EntryPoint, bindingMap)
	if err != nil {
		return 0, glsl.TranslationInfo{}, fmt.Errorf("gles: fragment shader: %w", err)
	}

	fragmentID := glCtx.CreateShader(gl.FRAGMENT_SHADER)
	glCtx.ShaderSource(fragmentID, fragmentGLSL)
	glCtx.CompileShader(fragmentID)

	var status int32
	glCtx.GetShaderiv(fragmentID, gl.COMPILE_STATUS, &status)
	if status == gl.FALSE {
		log := glCtx.GetShaderInfoLog(fragmentID)
		glCtx.DeleteShader(fragmentID)
		// Same EGL-state attachment as the vertex path above.
		if log == "" {
			log = fmt.Sprintf("(empty info log; eglErr=0x%x glsl=%s entry=%q glslHead=%.256s)",
				egl.GetError(), d.glslVersion.String(), frag.EntryPoint, fragmentGLSL)
		}
		return 0, glsl.TranslationInfo{}, fmt.Errorf("gles: fragment shader compilation failed: %s", log)
	}
	if infoLog := glCtx.GetShaderInfoLog(fragmentID); infoLog != "" {
		hal.Logger().Debug("gles: fragment shader compile info", "info", infoLog)
	}

	return fragmentID, translationInfo, nil
}

// Ensure we use unsafe for later
var _ = unsafe.Pointer(nil)
