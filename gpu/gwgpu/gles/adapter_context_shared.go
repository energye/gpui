//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

//go:build (windows || linux) && !(js && wasm)

package gles

import (
	"github.com/energye/gpui/gpu/gwgpu/gles/gl"
)

// retain adds one ownership claim (Device.Open).
func (c *AdapterContext) retain() {
	c.mu.Lock()
	c.refs++
	c.mu.Unlock()
}

// GL returns the GL function table.
// Safe to read without Lock; GL calls on the returned context require Lock.
func (c *AdapterContext) GL() *gl.Context {
	return c.gl
}
