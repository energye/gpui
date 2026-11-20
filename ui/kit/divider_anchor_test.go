//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

// Divider anchor declaration tests: the declarative build output carries the
// official semantic anchors (root/rail/content) in all three orientations —
// the audit executor's targeting substrate (DEV_MODE §1#5).

import (
	"testing"

	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

func anchorNames(root rendering.RenderObject) map[string]int {
	hits := rendering.CollectAnchors(root)
	out := map[string]int{}
	for _, h := range hits {
		out[h.Name]++
	}
	return out
}

func TestDividerAnchorsPlain(t *testing.T) {
	ctx := scope.DefaultCtx()
	ctx.Theme = theme.DefaultTokens()
	root := BuildDividerNode(ctx, DefaultDividerProps())
	got := anchorNames(root)
	if got["divider"] != 1 || got["divider-rail"] != 1 {
		t.Fatalf("plain anchors = %v, want divider×1 rail×1", got)
	}
}

func TestDividerAnchorsWithText(t *testing.T) {
	ctx := scope.DefaultCtx()
	ctx.Theme = theme.DefaultTokens()
	p := DefaultDividerProps()
	p.Children = "标题"
	root := BuildDividerNode(ctx, p)
	got := anchorNames(root)
	if got["divider"] != 1 || got["divider-rail"] != 2 || got["divider-content"] != 1 {
		t.Fatalf("with-text anchors = %v, want divider×1 rail×2 content×1", got)
	}
}

func TestDividerAnchorsVertical(t *testing.T) {
	ctx := scope.DefaultCtx()
	ctx.Theme = theme.DefaultTokens()
	p := DefaultDividerProps()
	p.Orientation = DividerVertical
	root := BuildDividerNode(ctx, p)
	got := anchorNames(root)
	if got["divider"] != 1 || got["divider-rail"] != 1 || got["divider-content"] != 0 {
		t.Fatalf("vertical anchors = %v, want divider×1 rail×1 content×0", got)
	}
}
