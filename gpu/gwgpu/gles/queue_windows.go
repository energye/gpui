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
	"context"
	"fmt"
	"image"
	"log/slog"
	"unsafe"

	"github.com/energye/gpui/gpu/gwgpu/gles/gl"
	"github.com/energye/gpui/gpu/gwgpu/gles/wgl"
	"github.com/energye/gpui/gpu/hal"
	gputypes "github.com/energye/gpui/gpu/types"
)

// Queue implements hal.Queue for OpenGL.
// Holds a shared *AdapterContext (owned by Instance).
type Queue struct {
	ctx             *AdapterContext
	submissionIndex uint64
	fence           *Fence // signaled at each submit for GPU completion tracking
	batch           writeBatch
}

// Submit submits command buffers to the GPU.
// One Lock for the whole submit: staged uploads flush first, then all GL
// commands run under a per-submit state cache that drops repeated setup.
// Keeps the binding on unlock (Linux twin: same change, pprof-driven).
func (q *Queue) Submit(commandBuffers ...hal.CommandBuffer) (uint64, error) {
	glCtx := q.ctx.Lock()
	defer q.ctx.UnlockKeepBinding()
	st := newGLExecState()
	if list := q.batch.drain(); len(list) > 0 {
		flushWriteBatch(glCtx, st, list)
	}

	for _, cb := range commandBuffers {
		cmdBuf, ok := cb.(*CommandBuffer)
		if !ok {
			return 0, fmt.Errorf("gles: invalid command buffer type")
		}

		// Execute recorded commands with GL error checking.
		// Per-command GetError is a full FFI round trip each: only pay it
		// in debug (hal debug logger on); otherwise one check per command
		// buffer below. Same switch as queue_linux.go (cross-platform
		// parity): GL errors are sticky, so detection is preserved and only
		// the per-command index is debug-only detail.
		cmdDbg := hal.Logger().Enabled(context.Background(), slog.LevelDebug)
		for i, cmd := range cmdBuf.commands {
			cmd.Execute(glCtx, st)
			if cmdDbg {
				if glErr := glCtx.GetError(); glErr != 0 {
					hal.Logger().Warn("gles: GL error after command", "error", fmt.Sprintf("0x%x", glErr), "index", i, "command", fmt.Sprintf("%T", cmd))
				}
			}
			// Same pool release as queue_linux.go (cross-platform parity).
			releasePooledCommand(cmd)
			cmdBuf.commands[i] = nil
		}
		// Recycle the command slice backing (see commandListPool).
		recycleCommandList(cmdBuf.commands)
		cmdBuf.commands = nil
		if !cmdDbg {
			if glErr := glCtx.GetError(); glErr != 0 {
				hal.Logger().Warn("gles: GL error in submit", "error", fmt.Sprintf("0x%x", glErr))
			}
		}
	}

	q.submissionIndex++

	// FenceSync must be inserted BEFORE Flush so the sync object tracks the
	// commands being flushed. Flushing first would leave the fence un-flushed.
	if q.fence != nil {
		q.fence.Maintain()
		if err := q.fence.Signal(q.submissionIndex); err != nil {
			return 0, err
		}
	}

	glCtx.Flush()

	return q.submissionIndex, nil
}

// WriteTexture writes data to a texture immediately.
func (q *Queue) WriteTexture(dst *hal.ImageCopyTexture, data []byte, layout *hal.ImageDataLayout, size *hal.Extent3D) error {
	tex, ok := dst.Texture.(*Texture)
	if !ok {
		return fmt.Errorf("gles: invalid texture type for WriteTexture")
	}

	glCtx := q.ctx.Lock()
	defer q.ctx.Unlock()

	// Staged buffer uploads predate this call: flush first to keep GL order.
	if list := q.batch.drain(); len(list) > 0 {
		flushWriteBatch(glCtx, newGLExecState(), list)
	}

	_, format, dataType := textureFormatToGL(tex.format)

	glCtx.BindTexture(tex.target, tex.id)

	if tex.target == gl.TEXTURE_2D {
		// Padded sources arrive with BytesPerRow > tight width; tell GL the
		// row length in pixels (UNPACK_ROW_LENGTH) so TexSubImage2D reads the
		// right row starts — mirrors queue_linux.go (both ends must honor
		// the same GL ES 3.0 pixel-storage semantics).
		if layout != nil && layout.BytesPerRow > 0 {
			pixelBytes := uint32(4)
			switch tex.format {
			case gputypes.TextureFormatR8Unorm:
				pixelBytes = 1
			}
			if rowLen := layout.BytesPerRow / pixelBytes; rowLen > size.Width {
				glCtx.PixelStorei(gl.UNPACK_ROW_LENGTH, int32(rowLen))
				defer glCtx.PixelStorei(gl.UNPACK_ROW_LENGTH, 0)
			}
		}
		if tex.format == gputypes.TextureFormatR8Unorm {
			glCtx.PixelStorei(gl.UNPACK_ALIGNMENT, 1)
		}
		// Honor Origin: dirty-rect uploads (glyph atlas pages) arrive with a
		// non-zero origin — writing at (0,0) misplaces ink into wrong cells.
		glCtx.TexSubImage2D(tex.target, int32(dst.MipLevel),
			int32(dst.Origin.X), int32(dst.Origin.Y),
			int32(size.Width), int32(size.Height), format, dataType,
			unsafe.Pointer(&data[0]))
		if tex.format == gputypes.TextureFormatR8Unorm {
			glCtx.PixelStorei(gl.UNPACK_ALIGNMENT, 4)
		}
	}

	glCtx.BindTexture(tex.target, 0)

	hal.Logger().Debug("gles: texture written",
		"format", tex.format,
		"width", size.Width,
		"height", size.Height,
	)

	return nil
}

// Present presents a surface texture to the screen.
//
// Makes the GL context current on the user window's DC (via LockForDC),
// blits the swapchain FBO to the default framebuffer with Y-flip, then
// SwapBuffers.
//
// damageRects is accepted but ignored on Windows WGL — WGL has no
// damage-aware swap API.
func (q *Queue) Present(surface hal.Surface, tex hal.SurfaceTexture, _ []image.Rectangle) error {
	surf, ok := surface.(*Surface)
	if !ok {
		return fmt.Errorf("gles: invalid surface type")
	}

	hdc := wgl.GetDC(surf.hwnd)
	if hdc == 0 {
		return fmt.Errorf("gles: GetDC failed for hwnd 0x%x", surf.hwnd)
	}
	defer wgl.ReleaseDC(surf.hwnd, hdc)

	// MakeCurrent to user window DC for presentation.
	glCtx := q.ctx.LockForDC(hdc)
	defer q.ctx.Unlock()

	if list := q.batch.drain(); len(list) > 0 {
		flushWriteBatch(glCtx, newGLExecState(), list)
	}
	surf.blitSwapchainToDefaultWith(glCtx)

	if err := wgl.SwapBuffers(hdc); err != nil {
		return err
	}
	surf.DiscardTexture(tex)

	return nil
}
