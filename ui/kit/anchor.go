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

// Anchor facade: declarative-case targeting for component windows
// (COMPONENT_DEV_MODE §1#5/§6.1). Components tag assertable/clickable nodes
// while building (declarative: part of the Build output, not instance state);
// the audit executor resolves case targets {anchor, index, frac} against the
// laid-out tree.

import (
	"github.com/energye/gpui/ui/rendering"
)

// AnchorKind mirrors rendering.AnchorKind.
type AnchorKind = rendering.AnchorKind

const (
	// AnchorInteractive — 参与命中的交互锚（click/keyboard target）。
	AnchorInteractive = rendering.AnchorInteractive
	// AnchorPassive — 被动锚：仅路径与断言定位，不挡交互。
	AnchorPassive = rendering.AnchorPassive
)

// TagAnchor tags n with a kebab-case, component-prefixed anchor name and
// returns n (composable in Build output). Tagging is pure metadata.
func TagAnchor(n rendering.RenderObject, name string, kind AnchorKind) rendering.RenderObject {
	if n == nil || name == "" {
		return n
	}
	rendering.SetAnchor(n, name, kind)
	return n
}

// AnchorTarget is one case-file target reference (spec.json 用例块 target).
// Frac is a pointer so an explicit (0,0) corner stays distinguishable from
// unset (C6 zero-value discipline); unset defaults to center.
type AnchorTarget struct {
	Anchor string      `json:"anchor"`
	Index  int         `json:"index,omitempty"` // -1 = 最后一个（单锚场景）
	Frac   *[2]float64 `json:"frac,omitempty"`  // [0,1] 相对锚矩形；nil = 中心
}

// ResolveTarget resolves a case target against the laid-out tree: enumerates
// anchors (DFS build order) and returns the absolute point + hit rect.
func ResolveTarget(root rendering.RenderObject, t AnchorTarget) (rendering.Point, rendering.Rect, bool) {
	hits := rendering.CollectAnchors(root)
	fx, fy := 0.5, 0.5
	if t.Frac != nil {
		fx, fy = t.Frac[0], t.Frac[1]
	}
	p, ok := rendering.ResolveAnchorPoint(hits, t.Anchor, t.Index, fx, fy)
	if !ok {
		return p, rendering.Rect{}, false
	}
	for _, h := range hits {
		if h.Name == t.Anchor && h.Index == indexOrLast(hits, t.Anchor, t.Index) {
			return p, h.Rect, true
		}
	}
	return p, rendering.Rect{}, false
}

func indexOrLast(hits []rendering.AnchorHit, anchor string, want int) int {
	if want < 0 {
		last := -1
		for _, h := range hits {
			if h.Name == anchor {
				last = h.Index
			}
		}
		return last
	}
	return want
}

// AnchorHits enumerates all anchors of the tree (case generation / coverage).
func AnchorHits(root rendering.RenderObject) []rendering.AnchorHit {
	return rendering.CollectAnchors(root)
}
