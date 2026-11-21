//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

// Headless tree construction (DEV_MODE §1#7 headless probe): build a widget
// tree without a window and lay it out under a bounded canvas — the substrate
// for headless audit lanes (anchor enumeration + geometry/L4 assertions with
// pixel kinds skipped).

import (
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// HeadlessTree builds the widget tree headlessly and lays it out under
// width×height. Returns the laid-out render root and a release func (Unmount).
// Theme = default seed; face unset (components fall back to defaults).
func HeadlessTree(root Widget, width, height float64) (rendering.RenderObject, func()) {
	ctx := DefaultScopeCtx()
	ctx.Theme = theme.DefaultTokens()
	t := newElementTree(ctx, root)
	ro := t.RenderObject()
	if ro != nil {
		_ = ro.Layout(rendering.Constraints{
			MinWidth: 0, MinHeight: 0,
			MaxWidth: width, MaxHeight: height,
		})
	}
	return ro, func() { t.Unmount() }
}

// HeadlessTreeWithTheme is HeadlessTree with an explicit token set (theme
// lanes; dark/compact derivations plug in here once their seeds land).
func HeadlessTreeWithTheme(root Widget, tokens theme.Tokens, width, height float64) (rendering.RenderObject, func()) {
	ctx := DefaultScopeCtx()
	ctx.Theme = tokens
	t := newElementTree(ctx, root)
	ro := t.RenderObject()
	if ro != nil {
		_ = ro.Layout(rendering.Constraints{
			MinWidth: 0, MinHeight: 0,
			MaxWidth: width, MaxHeight: height,
		})
	}
	return ro, func() { t.Unmount() }
}
