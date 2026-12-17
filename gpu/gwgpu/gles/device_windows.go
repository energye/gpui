//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

//go:build windows && !(js && wasm)

package gles

import (
	"fmt"
	"time"
	"unsafe"

	"github.com/energye/gpui/gpu/gwgpu/gles/gl"
	"github.com/energye/gpui/gpu/hal"
	"github.com/energye/gpui/gpu/shader/glsl"
	gputypes "github.com/energye/gpui/gpu/types"
)

// Device implements hal.Device for OpenGL.
// Holds a shared *AdapterContext (owned by Instance). All GL operations
// acquire the context lock, do MakeCurrent, execute, and unlock.
type Device struct {
	ctx             *AdapterContext
	vao             uint32 // persistent VAO (Core Profile requires one bound)
	maxTextureUnits int32  // GL_MAX_TEXTURE_IMAGE_UNITS (queried at init)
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
	glCtx.BufferData(target, int(desc.Size), nil, usage)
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

// MapBuffer establishes a CPU-visible mapping for a GL buffer.
func (d *Device) MapBuffer(buffer hal.Buffer, offset, size uint64) (hal.BufferMapping, error) {
	buf, ok := buffer.(*Buffer)
	if !ok || buf == nil {
		return hal.BufferMapping{}, hal.ErrInvalidMapRange
	}
	if offset+size > buf.size {
		return hal.BufferMapping{}, hal.ErrInvalidMapRange
	}
	if buf.mapped == nil {
		buf.mapped = make([]byte, buf.size)

		if buf.usage&gputypes.BufferUsageMapRead != 0 {
			glCtx, err := d.ctx.TryLock()
			if err != nil {
				return hal.BufferMapping{}, fmt.Errorf("gles: MapBuffer bind failed: %w", err)
			}
			func() {
				defer d.ctx.Unlock()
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
			}()
		}
	}
	return hal.BufferMapping{
		Ptr:        unsafe.Pointer(&buf.mapped[offset]),
		IsCoherent: true,
	}, nil
}

// UnmapBuffer releases a GL buffer mapping.
func (d *Device) UnmapBuffer(buffer hal.Buffer) error {
	buf, ok := buffer.(*Buffer)
	if !ok || buf == nil {
		return nil
	}
	if buf.mapped == nil {
		return nil
	}
	// Flush the CPU-side shadow buffer to the GL buffer. This must happen for
	// ALL writable mappings, not only MapWrite buffers. MappedAtCreation works
	// with any buffer usage (Uniform, Vertex, Index, CopyDst) per the WebGPU
	// spec: "mappedAtCreation does not require MAP_WRITE usage." Without this
	// flush, data written via MappedRange is silently discarded and the GL
	// buffer remains zero-filled — uniform buffers get zero matrices, vertex
	// buffers get zero positions, etc.
	if buf.id != 0 {
		glCtx, err := d.ctx.TryLock()
		if err != nil {
			return fmt.Errorf("gles: UnmapBuffer bind failed: %w", err)
		}
		defer d.ctx.Unlock()
		glCtx.BindBuffer(buf.target, buf.id)
		glCtx.BufferSubData(buf.target, 0, len(buf.mapped), unsafe.Pointer(&buf.mapped[0]))
		glCtx.BindBuffer(buf.target, 0)
	}
	buf.mapped = nil
	return nil
}

// CreateTexture creates a GPU texture.
func (d *Device) CreateTexture(desc *TextureDescriptor) (hal.Texture, error) {
	if desc == nil {
		return nil, fmt.Errorf("BUG: texture descriptor is nil in GLES.CreateTexture — core validation gap")
	}
	need := hal.VramTextureBytes(
		gputypes.Extent3D{Width: desc.Size.Width, Height: desc.Size.Height, DepthOrArrayLayers: desc.Size.DepthOrArrayLayers},
		desc.Size.DepthOrArrayLayers, desc.MipLevelCount, maxUint32(1, desc.SampleCount), desc.Format)
	if err := hal.VramCheck("GLES.CreateTexture", need); err != nil {
		return nil, err
	}

	glCtx := d.ctx.Lock()
	defer d.ctx.Unlock()

	id := glCtx.GenTextures(1)

	sampleCount := desc.SampleCount
	if sampleCount == 0 {
		sampleCount = 1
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
				width, height, 0, format, dataType, nil)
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
					width, height, 0, format, dataType, nil)
				if glErr := glCtx.GetError(); glErr != 0 {
					glCtx.DeleteTextures(id)
					return nil, glAllocErr("TexImage2D-cube", glErr,
						fmt.Sprintf("format=0x%x, face=%d, level=%d, %dx%d", internalFormat, face, level, width, height))
				}
			}
		}
	}

	if target != gl.TEXTURE_2D_MULTISAMPLE {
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
	if desc == nil {
		return nil, fmt.Errorf("BUG: shader module descriptor is nil in GLES.CreateShaderModule — core validation gap")
	}
	return &ShaderModule{
		wgsl:  desc.WGSL,
		spirv: desc.SPIRV,
		glCtx: d.ctx.GL(),
		ctx:   d.ctx,
	}, nil
}

// CreateRenderPipeline creates a render pipeline.
func (d *Device) CreateRenderPipeline(desc *RenderPipelineDescriptor) (hal.RenderPipeline, error) {
	if desc == nil {
		return nil, fmt.Errorf("BUG: render pipeline descriptor is nil in GLES.CreateRenderPipeline — core validation gap")
	}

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
		fragmentID, fragmentTranslationInfo, err = compileFragmentShader(glCtx, d.glslVersion, desc.Fragment, layout.bindingMap)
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
	if desc == nil {
		return nil, fmt.Errorf("BUG: compute pipeline descriptor is nil in GLES.CreateComputePipeline — core validation gap")
	}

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

// CreateQuerySet creates a query set with GL query objects.
// Supports QueryTypeTimestamp (requires GL_ARB_timer_query / GL 3.3+).
// Unsupported path returns hal.ErrTimestampsNotSupported (same identity
// as the Windows stub); nil descriptor returns a plain gles error.
func (d *Device) CreateQuerySet(desc *hal.QuerySetDescriptor) (hal.QuerySet, error) {
	if desc == nil {
		return nil, fmt.Errorf("gles: query set descriptor is nil")
	}

	glCtx := d.ctx.Lock()
	defer d.ctx.Unlock()

	// Determine GL query target.
	var target uint32
	switch desc.Type {
	case hal.QueryTypeTimestamp:
		if !glCtx.SupportsTimestampQueries() {
			return nil, hal.ErrTimestampsNotSupported
		}
		target = gl.TIMESTAMP
	default:
		return nil, fmt.Errorf("gles: unsupported query type %d", desc.Type)
	}

	// Create GL query objects.
	queries := make([]uint32, desc.Count)
	for i := uint32(0); i < desc.Count; i++ {
		q := glCtx.GenQueries(1)
		if q == 0 {
			// Clean up already-created queries on failure.
			for j := uint32(0); j < i; j++ {
				glCtx.DeleteQueries(1, &queries[j])
			}
			return nil, fmt.Errorf("gles: failed to create query object %d/%d", i, desc.Count)
		}
		queries[i] = q
	}

	return &QuerySet{
		queries: queries,
		target:  target,
		glCtx:   glCtx,
		ctx:     d.ctx,
	}, nil
}

// CreateCommandEncoder creates a command encoder.
func (d *Device) CreateCommandEncoder(_ *CommandEncoderDescriptor) (hal.CommandEncoder, error) {
	enc := acquireCommandEncoder()
	enc.glCtx = d.ctx.GL()
	enc.vao = d.vao
	enc.maxTextureUnits = d.maxTextureUnits
	return enc, nil
}

// WaitIdle waits for all GPU work to complete. Bind failure (driver gone)
// is a no-op success: there is nothing left to wait for.
func (d *Device) WaitIdle() error {
	glCtx, err := d.ctx.TryLock()
	if err != nil {
		return nil
	}
	defer d.ctx.Unlock()
	glCtx.Finish()
	return nil
}

// IsLost returns false (GLES has no device-lost tracking yet).
func (d *Device) IsLost() bool { return false }

// Release releases the device. Bind failure (driver gone) still clears
// the VAO bookkeeping: handles die with the driver.
func (d *Device) Release() {
	if d == nil || d.vao == 0 {
		return
	}
	if d.ctx == nil || d.ctx.GL() == nil {
		d.vao = 0
		return
	}
	if glCtx, err := d.ctx.TryLock(); err == nil {
		defer d.ctx.Unlock()
		if glCtx != nil {
			glCtx.DeleteVertexArrays(d.vao)
		}
	}
	d.vao = 0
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
// Caller must hold the AdapterContext lock. glCtx is passed explicitly to avoid
// re-locking (this is called from CreateRenderPipeline which already holds the lock).
func compileFragmentShader(glCtx *gl.Context, version glsl.Version, frag *hal.FragmentState, bindingMap map[glsl.BindingMapKey]uint8) (uint32, glsl.TranslationInfo, error) {
	fragmentModule, ok := frag.Module.(*ShaderModule)
	if !ok {
		return 0, glsl.TranslationInfo{}, fmt.Errorf("gles: invalid fragment shader module type")
	}

	fragmentGLSL, translationInfo, err := compileWGSLToGLSL(version, fragmentModule.wgsl, frag.EntryPoint, bindingMap)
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
		return 0, glsl.TranslationInfo{}, fmt.Errorf("gles: fragment shader compilation failed: %s", log)
	}
	if infoLog := glCtx.GetShaderInfoLog(fragmentID); infoLog != "" {
		hal.Logger().Debug("gles: fragment shader compile info", "info", infoLog)
	}

	return fragmentID, translationInfo, nil
}

// Ensure we use unsafe for later
var _ = unsafe.Pointer(nil)
