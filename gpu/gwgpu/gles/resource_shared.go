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
	"fmt"

	"github.com/energye/gpui/gpu/hal"
	gputypes "github.com/energye/gpui/gpu/types"
)

// AcquireTexture returns the next surface texture for rendering.
//
// Strict codes: nil receiver, unconfigured surface
// (!configured/config==nil) or a lost context (ctx==nil) all report
// hal.ErrSurfaceLost (errors.Is-compatible); a previous in-flight frame is
// discarded first.
// Timeout/NotReady do not apply: GL acquire is synchronous and always
// succeeds once configured.
func (s *Surface) AcquireTexture(_ hal.Fence) (*hal.AcquiredSurfaceTexture, error) {
	if s == nil {
		return nil, fmt.Errorf("gles: surface is nil: %w", hal.ErrSurfaceLost)
	}
	if !s.configured || s.config == nil {
		return nil, fmt.Errorf("gles: surface not configured: %w", hal.ErrSurfaceLost)
	}
	if s.ctx == nil {
		return nil, fmt.Errorf("gles: surface context lost: %w", hal.ErrSurfaceLost)
	}
	// One in-flight frame at a time: drop the previous one first.
	s.current = nil
	st := &SurfaceTexture{
		surface: s,
	}
	s.current = st
	return &hal.AcquiredSurfaceTexture{
		Texture:    st,
		Suboptimal: false,
	}, nil
}

// DiscardTexture discards a previously acquired texture without presenting.
// Nil-safe; drops the tracked in-flight frame when tex is nil or matches it,
// ignores foreign textures.
func (s *Surface) DiscardTexture(tex hal.SurfaceTexture) {
	if s == nil || s.current == nil {
		return
	}
	if tex == nil {
		s.current = nil
		return
	}
	if st, ok := tex.(*SurfaceTexture); ok && st == s.current {
		s.current = nil
	}
}

// ActualExtent returns the configured surface dimensions.
// GLES does not clamp the extent, so these always match the requested values.
// Returns (0, 0) if the surface is not configured.
func (s *Surface) ActualExtent() (width, height uint32) {
	if s.config == nil {
		return 0, 0
	}
	return s.config.Width, s.config.Height
}

// CurrentUsage returns 0 — GLES surface textures have no state tracking.
func (t *SurfaceTexture) CurrentUsage() gputypes.TextureUsage { return 0 }

func (t *SurfaceTexture) AddPendingRef() {}

func (t *SurfaceTexture) DecPendingRef() {}

// Format returns the surface configuration format, or Undefined if unconfigured.
func (t *SurfaceTexture) Format() gputypes.TextureFormat {
	if t.surface != nil && t.surface.config != nil {
		return t.surface.config.Format
	}
	return gputypes.TextureFormatUndefined
}

// NativeHandle returns 0 (OpenGL default framebuffer has no handle).
func (t *SurfaceTexture) NativeHandle() uintptr { return 0 }
