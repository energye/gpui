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

	"github.com/energye/gpui/gpu/gwgpu/gles/gl"
	"github.com/energye/gpui/gpu/hal"
	gputypes "github.com/energye/gpui/gpu/types"
)

// Adapter implements hal.Adapter for OpenGL on Linux.
// Holds a shared *AdapterContext (owned by Instance on X11/headless, or by
// Surface on Wayland).
type Adapter struct {
	ctx           *AdapterContext
	displayHandle uintptr
	windowHandle  uintptr
	version       string
	renderer      string
	// from (0 = default display / surface context, no device). Info-only
	// enumeration entries carry it without a context; materialized adapters
	// carry both.
	eglDevice uintptr

	// caps holds the probed adapter capabilities (extensions, features,
	// limits, MSAA support). Populated by queryAdapterCapabilities during
	// adapter enumeration.
	caps AdapterCapabilities
}

// Open creates a logical device with the requested features and limits.
func (a *Adapter) Open(features gputypes.Features, limits gputypes.Limits) (hal.OpenDevice, error) {
	// EnumerateAdapters(nil) path returns an adapter with nil ctx because no
	// EGL context can be created without a display/window handle. Return a
	// descriptive error instead of a nil pointer dereference at GenVertexArrays.
	if a.ctx == nil || a.ctx.GL() == nil {
		return hal.OpenDevice{}, fmt.Errorf("gles: adapter has no GL context — pass a surface hint to CreateSurface before RequestDevice")
	}
	// the device borrows this context for its whole life — take
	// the ownership claim BEFORE Lock (Open holds mu to the end; retain
	// re-locks and would self-deadlock inside the held span).
	a.ctx.retain()

	glCtx := a.ctx.Lock()
	defer a.ctx.Unlock()

	// VAO is created lazily in CreateCommandEncoder — ensures it's allocated
	// on the window surface (after Configure), not on the pbuffer (during Open).
	// Device.vao is atomic.Uint32; zero value = not yet created.

	// Query hardware texture unit limit for binding validation.
	var maxTexUnits int32
	glCtx.GetIntegerv(gl.MAX_TEXTURE_IMAGE_UNITS, &maxTexUnits)
	if maxTexUnits <= 0 {
		maxTexUnits = 8 // Conservative default
	}

	vendor := glCtx.GetString(gl.VENDOR)

	hal.Logger().Info("gles: device opened",
		"vendor", vendor,
		"version", a.version,
		"renderer", a.renderer,
		"maxTextureUnits", maxTexUnits,
	)

	glslVer := GLSLVersionToNaga(a.caps.GLSLVersion, a.caps.IsES)

	device := &Device{
		ctx:                 a.ctx,
		displayHandle:       a.displayHandle,
		windowHandle:        a.windowHandle,
		maxTextureUnits:     maxTexUnits,
		maxMSAA:             a.caps.MaxMSAASamples,
		features:            features,
		limits:              limits,
		glslVersion:         glslVer,
		shaderBindingLayout: glslVer.SupportsExplicitLocations(),
	}

	// Queue-local fence disabled: no caller polls Queue.Poll on the steady
	// path (pprof: FenceSync+Maintain cost 60ms/1.87s on spin_min with zero
	// consumers). Submit/Poll both nil-guard fence, so a nil fence simply
	// skips Signal/Maintain and Poll falls back to submissionIndex.
	// Device.CreateFence stays for explicit external sync.
	hal.Logger().Debug("gles: open device", "device", device, "ctx", a.ctx)
	queue := &Queue{
		ctx: a.ctx,
	}
	device.queue = queue

	return hal.OpenDevice{
		Device: device,
		Queue:  queue,
	}, nil
}
