//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package rendering

// Anchor metadata: the declarative-case targeting substrate (COMPONENT_DEV_MODE
// §1#5/§6.1). A node tagged with an anchor name is addressable by case files
// as 交互锚 (interactive: participates in hit-testing) or 被动锚 (passive:
// assertion/rect targeting only, adds no hit blocking). Index is the nth node
// with the same name in DFS build order.
//
// The tag is pure metadata on Base — no wrapper node, no paint/layout/record
// behavior change; enumeration accumulates logical offsets (the same
// coordinate space HitTest uses), so a frac point resolved from an anchor rect
// lands exactly where hit-testing sees it (A2).

// AnchorKind classifies an anchored node.
type AnchorKind uint8

const (
	// AnchorNone — node carries no anchor (default).
	AnchorNone AnchorKind = iota
	// AnchorInteractive — 参与命中的交互锚 (click/keyboard target).
	AnchorInteractive
	// AnchorPassive — 被动锚: 仅路径与断言定位，不挡交互.
	AnchorPassive
)

// SetAnchor tags this node with a kebab-case, component-prefixed anchor name.
func (b *Base) SetAnchor(name string, kind AnchorKind) {
	if b == nil {
		return
	}
	b.anchorName = name
	b.anchorKind = kind
}

// SetAnchor tags any render object that carries Base (nil-safe no-op for
// foreign implementations).
func SetAnchor(n RenderObject, name string, kind AnchorKind) {
	if n == nil {
		return
	}
	if b, ok := baseOf(n); ok && b != nil {
		b.SetAnchor(name, kind)
	}
}

// AnchorName returns the anchor tag ("" when untagged).
func (b *Base) AnchorName() string {
	if b == nil {
		return ""
	}
	return b.anchorName
}

// AnchorKind returns the anchor kind (AnchorNone when untagged).
func (b *Base) AnchorKind() AnchorKind {
	if b == nil {
		return AnchorNone
	}
	return b.anchorKind
}

// AnchorOf reports the anchor tag of any render object (nil-safe).
func AnchorOf(n RenderObject) (string, AnchorKind) {
	if n == nil {
		return "", AnchorNone
	}
	if b, ok := baseOf(n); ok && b != nil {
		return b.anchorName, b.anchorKind
	}
	return "", AnchorNone
}

// AnchorHit is one enumerated anchor with its absolute rect.
type AnchorHit struct {
	Name  string
	Kind  AnchorKind
	Index int // 同名第 n 个（序 = DFS 构建顺序）
	Rect  Rect
}

// CollectAnchors walks the laid-out tree (DFS pre-order = build order) and
// returns every anchored node with its absolute rect. Logical offsets
// accumulate exactly as HitTest's parent-local walk does, so frac points
// resolved from these rects are consistent with injected hit-testing.
// Untagged subtrees are still traversed — anchors may nest arbitrarily deep.
func CollectAnchors(root RenderObject) []AnchorHit {
	var out []AnchorHit
	counts := map[string]int{}
	var walk func(n RenderObject, ox, oy float64)
	walk = func(n RenderObject, ox, oy float64) {
		if n == nil {
			return
		}
		off := n.Offset()
		x, y := ox+off.X, oy+off.Y
		if name, kind := AnchorOf(n); kind != AnchorNone && name != "" {
			sz := n.Size()
			out = append(out, AnchorHit{
				Name:  name,
				Kind:  kind,
				Index: counts[name],
				Rect:  Rect{Min: Point{X: x, Y: y}, Max: Point{X: x + sz.Width, Y: y + sz.Height}},
			})
			counts[name]++
		}
		for _, ch := range n.Children() {
			walk(ch, x, y)
		}
	}
	walk(root, 0, 0)
	return out
}

// ResolveAnchorPoint resolves target {anchor, index, frac} against the
// enumerated hits: the index-th rect of the named anchor (0-based, -1 = last),
// frac in [0,1] relative to the rect, clamped. Returns ok=false when the
// anchor/index does not exist.
func ResolveAnchorPoint(hits []AnchorHit, anchor string, index int, fx, fy float64) (Point, bool) {
	if index < 0 {
		// -1 addresses the last occurrence (handy for single-anchor cases).
		last := -1
		for i := range hits {
			if hits[i].Name == anchor {
				last = i
			}
		}
		if last < 0 {
			return Point{}, false
		}
		index = hits[last].Index
	}
	for i := range hits {
		if hits[i].Name != anchor || hits[i].Index != index {
			continue
		}
		r := hits[i].Rect
		px := clampFloat(r.Min.X+fx*(r.Max.X-r.Min.X), r.Min.X, r.Max.X)
		py := clampFloat(r.Min.Y+fy*(r.Max.Y-r.Min.Y), r.Min.Y, r.Max.Y)
		return Point{X: px, Y: py}, true
	}
	return Point{}, false
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
