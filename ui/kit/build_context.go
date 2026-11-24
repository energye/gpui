//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/theme"
)

// SizeType selects the global control-size tier.
type SizeType = scope.SizeType

// Direction selects the inline base direction.
type Direction = scope.Direction

// MotionConfig carries the motion switch plus reduced-motion preference.
type MotionConfig = scope.MotionConfig

// Face is the text face type (aliases the L1 facade).
type Face = prim.Face

// BuildContext is what a widget's Build receives: the resolved context for
// this element plus a way to request the next frame.
type BuildContext interface {
	Theme() theme.Tokens
	Size() SizeType
	Disabled() bool
	Dir() Direction
	Motion() MotionConfig
	Locale() string
	Face() Face

	// Window/App are the owning kit objects (nil in a detached unit tree).
	Window() *Window
	App() *App

	// ScopeCtx projects this context into the component-layer Ctx.
	ScopeCtx() ScopeCtx

	// ScheduleFrame / Invalidate request a UI frame.
	ScheduleFrame()
	Invalidate()
}

type buildContext struct {
	tree *elementTree
}

func (c *buildContext) Theme() theme.Tokens {
	if c == nil || c.tree == nil {
		return theme.DefaultTokens()
	}
	return c.tree.ctx.Theme
}

func (c *buildContext) Size() SizeType {
	if c == nil || c.tree == nil {
		return scope.SizeMedium
	}
	return c.tree.ctx.Size
}

func (c *buildContext) Disabled() bool {
	return c != nil && c.tree != nil && c.tree.ctx.Disabled
}

func (c *buildContext) Dir() Direction {
	if c == nil || c.tree == nil {
		return scope.DirLTR
	}
	return c.tree.ctx.Dir
}

func (c *buildContext) Motion() MotionConfig {
	if c == nil || c.tree == nil {
		return scope.DefaultMotionConfig()
	}
	return c.tree.ctx.Motion
}

func (c *buildContext) Locale() string {
	if c == nil || c.tree == nil {
		return "zh-CN"
	}
	return c.tree.ctx.Locale
}

func (c *buildContext) Face() Face {
	if c == nil || c.tree == nil {
		return nil
	}
	return c.tree.face
}

func (c *buildContext) Window() *Window {
	if c == nil || c.tree == nil {
		return nil
	}
	return c.tree.window
}

func (c *buildContext) App() *App {
	if c == nil || c.tree == nil {
		return nil
	}
	return c.tree.app
}

func (c *buildContext) ScopeCtx() ScopeCtx {
	if c == nil || c.tree == nil {
		return scope.DefaultCtx()
	}
	ctx := c.tree.ctx
	ctx.Face = c.tree.face
	return ctx
}

func (c *buildContext) ScheduleFrame() {
	if c != nil && c.tree != nil {
		c.tree.schedule()
	}
}

func (c *buildContext) Invalidate() {
	c.ScheduleFrame()
}
