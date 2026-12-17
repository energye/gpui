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

	// ScopeCtx projects this context into the component-layer Ctx. Use the
	// accessors above for the seven inherited fields (Theme/Size/Disabled/
	// Dir/Motion/Locale/Face); read ScopeCtx only for scope-only fields
	// (Variant, PopupContainer, RenderEmpty, ...) or to pass the whole value
	// to a Build* constructor.
	ScopeCtx() ScopeCtx

	// ScheduleFrame / Invalidate request a UI frame.
	ScheduleFrame()
	Invalidate()
}

type buildContext struct {
	tree *elementTree
	// el is the element this context belongs to; the effective scope is derived
	// lazily by walking the ancestor chain and applying each scopeProvider's
	// override (so provider prop changes are always seen — no stale cache).
	el elementInternal
}

// effectiveScope resolves the ctx for this element's subtree: tree base ctx,
// then each scopeProvider ancestor applied outermost→innermost.
func (c *buildContext) effectiveScope() scope.Ctx {
	if c == nil || c.tree == nil {
		return scope.DefaultCtx()
	}
	ctx := c.tree.ctx
	if c.el != nil {
		var chain []elementInternal
		for p := c.el; p != nil; p = p.parentElement() {
			chain = append(chain, p)
		}
		for i := len(chain) - 1; i >= 0; i-- {
			if sp, ok := chain[i].Widget().(scopeProvider); ok && sp != nil {
				ctx = sp.ProvideScope(ctx)
			}
		}
	}
	ctx.Face = c.tree.face
	return ctx
}

func (c *buildContext) Theme() theme.Tokens { return c.effectiveScope().Theme }

func (c *buildContext) Size() SizeType { return c.effectiveScope().Size }

func (c *buildContext) Disabled() bool { return c.effectiveScope().Disabled }

func (c *buildContext) Dir() Direction { return c.effectiveScope().Dir }

func (c *buildContext) Motion() MotionConfig { return c.effectiveScope().Motion }

func (c *buildContext) Locale() string { return c.effectiveScope().Locale }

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
	return c.effectiveScope()
}

func (c *buildContext) ScheduleFrame() {
	if c != nil && c.tree != nil {
		c.tree.schedule()
	}
}

func (c *buildContext) Invalidate() {
	c.ScheduleFrame()
}
