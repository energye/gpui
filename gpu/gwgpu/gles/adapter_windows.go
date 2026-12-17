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

	"github.com/energye/gpui/gpu/gwgpu/gles/gl"
	"github.com/energye/gpui/gpu/hal"
	gputypes "github.com/energye/gpui/gpu/types"
)

// Adapter implements hal.Adapter for OpenGL.
// Holds a shared *AdapterContext (owned by Instance, not by Adapter).
type Adapter struct {
	ctx      *AdapterContext
	version  string
	renderer string

	// caps holds the probed adapter capabilities (extensions, features,
	// limits, MSAA support). Populated by queryAdapterCapabilities during
	// adapter enumeration.
	caps AdapterCapabilities
}

// Open creates a logical device with the requested features and limits.
// The GL context is owned by Instance's AdapterContext; Device and Queue
// share the same *AdapterContext pointer.
func (a *Adapter) Open(features gputypes.Features, limits gputypes.Limits) (hal.OpenDevice, error) {
	if a.ctx == nil {
		return hal.OpenDevice{}, fmt.Errorf("gles: adapter context not initialized")
	}

	glCtx := a.ctx.Lock()
	defer a.ctx.Unlock()

	// Create and bind a persistent VAO. OpenGL Core Profile requires a VAO
	// to be bound for any draw call. We keep one bound for the device lifetime.
	vao := glCtx.GenVertexArrays(1)
	glCtx.BindVertexArray(vao)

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
		vao:                 vao,
		maxTextureUnits:     maxTexUnits,
		features:            features,
		limits:              limits,
		glslVersion:         glslVer,
		shaderBindingLayout: glslVer.SupportsExplicitLocations(),
	}

	// Queue-local fence disabled (Linux twin: same change, pprof-driven):
	// no caller polls Queue.Poll on the steady path. Submit/Poll nil-guard
	// fence; Device.CreateFence stays for explicit external sync.
	queue := &Queue{
		ctx: a.ctx,
	}
	device.queue = queue

	return hal.OpenDevice{
		Device: device,
		Queue:  queue,
	}, nil
}
