//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package specprobe

// Assertion set v2 (COMPONENT_DEV_MODE §6.3): the structured then[] kinds a
// case file uses. One evaluator per kind, fed an EvalContext that carries the
// laid-out tree (anchor enumeration), the optional pixel snapshot, theme
// tokens, state bits and environment counters. Pixel kinds Skip when no
// snapshot exists (headless) — never silently pass; skip accounting is the
// report's job (skip budget discipline).
//
// Geometry/color units: anchors give absolute logical rects; region/fraction
// fields are relative to the target anchor rect (no absolute coordinates —
// DEV_MODE §6.1 铁律).

import (
	"fmt"
	"image"
	"strings"

	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// AssertionV2 is one structured then[] assertion (spec.json 用例块).
// Exactly one Kind; the remaining fields parameterize it.
type AssertionV2 struct {
	Kind string `json:"kind"` // exists|absent|count|geometry|color|colorRatio|colorDelta|borderWidth|borderColor|text|focus|overlay|scroll|centeredIn|sideIn

	// Target anchors (geometry/color/描边/对齐类需要;结构类用 Anchor 名).
	Anchor string `json:"anchor,omitempty"`
	Index  int    `json:"index,omitempty"` // -1 = 最后一个
	// Reference anchor for relations (rightOf/below/centeredIn/sideIn).
	Ref string `json:"ref,omitempty"`

	// Region relative to the target anchor rect, in fractions [0,1]:
	// {X,Y,W,H}; nil = the whole anchor rect.
	Region *[4]float64 `json:"region,omitempty"`

	// Exists/count/absent: which anchor + how many.
	Min int `json:"min,omitempty"` // count 下限 (exists 隐含 min 1)

	// Geometry relations.
	Relation string   `json:"relation,omitempty"` // rightOf|below|leftOf|above
	Gap      *float64 `json:"gap,omitempty"`      // 最小间距(逻辑像素)
	InView   bool     `json:"in_view,omitempty"`  // geometry: 需在视口内
	SizeMin  *float64 `json:"size_min,omitempty"` // 宽高区间(相对锚)
	SizeMax  *float64 `json:"size_max,omitempty"`

	// Color expectations. Color accepts "token:<name>" or "#rrggbb[aa]".
	Color      string   `json:"color,omitempty"`
	Tolerance  float64  `json:"tolerance,omitempty"` // 通道容差 (0-255)
	MinRatio   *float64 `json:"min_ratio,omitempty"` // colorRatio 下限
	MaxDelta   *float64 `json:"max_delta,omitempty"` // colorDelta 上限(禁用零变化反向断言)
	MinDelta   *float64 `json:"min_delta,omitempty"` // colorDelta 下限(hover/按压必须变化,G-03/G-04)
	BorderEdge string   `json:"border_edge,omitempty"`
	BorderW    *float64 `json:"border_w,omitempty"` // borderWidth 期望宽 ±0.5px

	// Text / focus / overlay / scroll.
	Substr    string `json:"substr,omitempty"`     // text 子串
	FocusName string `json:"focus_name,omitempty"` // focus 归属锚("" = 无焦点)
	Band      string `json:"band,omitempty"`       // overlay 分带 popup|tooltip|modal|toast
	Count     *int   `json:"count,omitempty"`      // overlay/scroll 期望值

	// Note keeps the human annotation (v1 括号注迁移地).
	Note string `json:"note,omitempty"`
}

// EvalContext carries everything one assertion evaluation may read.
type EvalContext struct {
	// Root is the laid-out tree; Anchors its enumeration (recomputed lazily
	// when nil).
	Root    rendering.RenderObject
	Anchors []rendering.AnchorHit
	// Viewport bounds (inView checks); nil = 不判视口.
	Viewport *rendering.Rect
	// Snapshot is the rendered frame; nil disables pixel kinds (Skip).
	Snapshot image.Image
	// Baseline is the case 起始帧 (colorDelta); nil → colorDelta Skip.
	Baseline image.Image
	Tokens   theme.Tokens
	// States carries widget state bits (focus 借 StateFocused).
	States        interface{ Has(mask uint32) bool }
	FocusedAnchor string
	Overlays      map[string]int
	ScrollY       float64
}

// EvalV2 evaluates one v2 assertion. Skip carries the reason when the kind
// cannot run in this context (missing snapshot etc.).
func EvalV2(a *AssertionV2, ctx *EvalContext) Result {
	if ctx == nil {
		return Result{Skip: "nil eval context"}
	}
	switch a.Kind {
	case "exists", "absent", "count":
		return evalCount(a, ctx)
	case "geometry":
		return evalGeometry(a, ctx)
	case "centeredIn":
		return evalCenteredIn(a, ctx)
	case "sideIn":
		return evalSideIn(a, ctx)
	case "color":
		return evalColor(a, ctx)
	case "colorRatio":
		return evalColorRatio(a, ctx)
	case "colorDelta":
		return evalColorDelta(a, ctx)
	case "borderWidth":
		return evalBorderWidth(a, ctx)
	case "borderColor":
		return evalBorderColor(a, ctx)
	case "text":
		return evalText(a, ctx)
	case "focus":
		return evalFocus(a, ctx)
	case "overlay":
		return evalOverlay(a, ctx)
	case "scroll":
		return evalScroll(a, ctx)
	}
	return Result{Skip: fmt.Sprintf("unknown assertion kind %q", a.Kind)}
}

// anchorRect resolves the target anchor rect (Index -1 = 最后一个).
func anchorRect(ctx *EvalContext, anchor string, index int) (rendering.Rect, bool) {
	if ctx.Anchors == nil {
		ctx.Anchors = rendering.CollectAnchors(ctx.Root)
	}
	return rectOfAnchor(ctx.Anchors, anchor, index)
}

func rectOfAnchor(hits []rendering.AnchorHit, anchor string, index int) (rendering.Rect, bool) {
	if index < 0 {
		last := -1
		for i := range hits {
			if hits[i].Name == anchor {
				last = i
			}
		}
		if last < 0 {
			return rendering.Rect{}, false
		}
		index = hits[last].Index
	}
	for i := range hits {
		if hits[i].Name == anchor && hits[i].Index == index {
			return hits[i].Rect, true
		}
	}
	return rendering.Rect{}, false
}

// regionOf computes the assertion region: anchor rect scaled by Region frac.
func regionOf(r rendering.Rect, reg *[4]float64) rendering.Rect {
	if reg == nil {
		return r
	}
	x := r.Min.X + reg[0]*(r.Max.X-r.Min.X)
	y := r.Min.Y + reg[1]*(r.Max.Y-r.Min.Y)
	w := reg[2] * (r.Max.X - r.Min.X)
	h := reg[3] * (r.Max.Y - r.Min.Y)
	return rendering.Rect{Min: rendering.Point{X: x, Y: y}, Max: rendering.Point{X: x + w, Y: y + h}}
}

// ---- 结构类 ----

func evalCount(a *AssertionV2, ctx *EvalContext) Result {
	if ctx.Anchors == nil {
		ctx.Anchors = rendering.CollectAnchors(ctx.Root)
	}
	n := 0
	for _, h := range ctx.Anchors {
		if h.Name == a.Anchor {
			n++
		}
	}
	min := a.Min
	if a.Kind == "exists" {
		min = 1
	}
	switch a.Kind {
	case "absent":
		if n != 0 {
			return Result{Value: n, OK: false}
		}
		return Result{Value: n, OK: true}
	default:
		if n < min {
			return Result{Value: n, OK: false}
		}
		return Result{Value: n, OK: true}
	}
}

// ---- 几何类 ----

func evalGeometry(a *AssertionV2, ctx *EvalContext) Result {
	r, ok := anchorRect(ctx, a.Anchor, a.Index)
	if !ok {
		return Result{Skip: fmt.Sprintf("anchor %q not found", a.Anchor)}
	}
	if a.SizeMin != nil || a.SizeMax != nil {
		w, h := r.Max.X-r.Min.X, r.Max.Y-r.Min.Y
		if a.SizeMin != nil && (w < *a.SizeMin-0.5 || h < *a.SizeMin-0.5) {
			return Result{Value: fmt.Sprintf("%gx%g", w, h), OK: false}
		}
		if a.SizeMax != nil && (w > *a.SizeMax+0.5 || h > *a.SizeMax+0.5) {
			return Result{Value: fmt.Sprintf("%gx%g", w, h), OK: false}
		}
	}
	if a.Ref != "" {
		ref, ok := anchorRect(ctx, a.Ref, -1)
		if !ok {
			return Result{Skip: fmt.Sprintf("ref anchor %q not found", a.Ref)}
		}
		gap := 0.0
		if a.Gap != nil {
			gap = *a.Gap
		}
		switch a.Relation {
		case "rightOf":
			if r.Min.X < ref.Max.X+gap-0.5 {
				return Result{Value: fmt.Sprintf("min.x %.1f ref.max.x %.1f", r.Min.X, ref.Max.X), OK: false}
			}
		case "below":
			if r.Min.Y < ref.Max.Y+gap-0.5 {
				return Result{Value: fmt.Sprintf("min.y %.1f ref.max.y %.1f", r.Min.Y, ref.Max.Y), OK: false}
			}
		case "leftOf":
			if r.Max.X > ref.Min.X-gap+0.5 {
				return Result{Value: fmt.Sprintf("max.x %.1f ref.min.x %.1f", r.Max.X, ref.Min.X), OK: false}
			}
		case "above":
			if r.Max.Y > ref.Min.Y-gap+0.5 {
				return Result{Value: fmt.Sprintf("max.y %.1f ref.min.y %.1f", r.Max.Y, ref.Min.Y), OK: false}
			}
		default:
			return Result{Skip: fmt.Sprintf("unknown relation %q", a.Relation)}
		}
	}
	if a.InView && ctx.Viewport != nil {
		if !ctx.Viewport.Contains(r.Min) || !ctx.Viewport.Contains(rendering.Point{X: r.Max.X - 1, Y: r.Max.Y - 1}) {
			return Result{Value: rectStr(r), OK: false}
		}
	}
	return Result{Value: rectStr(r), OK: true}
}

func evalCenteredIn(a *AssertionV2, ctx *EvalContext) Result {
	r, ok := anchorRect(ctx, a.Anchor, a.Index)
	if !ok {
		return Result{Skip: fmt.Sprintf("anchor %q not found", a.Anchor)}
	}
	ref, ok := anchorRect(ctx, a.Ref, -1)
	if !ok {
		return Result{Skip: fmt.Sprintf("ref anchor %q not found", a.Ref)}
	}
	cx := (r.Min.X + r.Max.X) / 2
	lo := ref.Min.X + (ref.Max.X-ref.Min.X)/2 - 2 // 2px 居中容差
	hi := lo + 4
	vertical := ref.Max.Y-ref.Min.Y < ref.Max.X-ref.Min.X // 细高参照=垂直居中判
	if vertical {
		cy := (r.Min.Y + r.Max.Y) / 2
		lo = ref.Min.Y + (ref.Max.Y-ref.Min.Y)/2 - 2
		hi = lo + 4
		if cy < lo || cy > hi {
			return Result{Value: cy, OK: false}
		}
		return Result{Value: cy, OK: true}
	}
	if cx < lo || cx > hi {
		return Result{Value: cx, OK: false}
	}
	return Result{Value: cx, OK: true}
}

func evalSideIn(a *AssertionV2, ctx *EvalContext) Result {
	r, ok := anchorRect(ctx, a.Anchor, a.Index)
	if !ok {
		return Result{Skip: fmt.Sprintf("anchor %q not found", a.Anchor)}
	}
	ref, ok := anchorRect(ctx, a.Ref, -1)
	if !ok {
		return Result{Skip: fmt.Sprintf("ref anchor %q not found", a.Ref)}
	}
	switch a.Relation {
	case "right":
		if r.Min.X >= ref.Max.X-0.5 {
			return Result{Value: "right", OK: true}
		}
	case "left":
		if r.Max.X <= ref.Min.X+0.5 {
			return Result{Value: "left", OK: true}
		}
	case "below":
		if r.Min.Y >= ref.Max.Y-0.5 {
			return Result{Value: "below", OK: true}
		}
	case "above":
		if r.Max.Y <= ref.Min.Y+0.5 {
			return Result{Value: "above", OK: true}
		}
	default:
		return Result{Skip: fmt.Sprintf("unknown side %q", a.Relation)}
	}
	return Result{Value: fmt.Sprintf("not %s", a.Relation), OK: false}
}

// ---- 颜色类(像素;无快照=Skip) ----

func evalColor(a *AssertionV2, ctx *EvalContext) Result {
	if ctx.Snapshot == nil {
		return Result{Skip: "color needs a snapshot (headless)"}
	}
	r, ok := anchorRect(ctx, a.Anchor, a.Index)
	if !ok {
		return Result{Skip: fmt.Sprintf("anchor %q not found", a.Anchor)}
	}
	region := regionOf(r, a.Region)
	want, skip := resolveColorExpect(a.Color, ctx)
	if skip != "" {
		return Result{Skip: skip}
	}
	got, ok := regionAvgColor(ctx.Snapshot, region)
	if !ok {
		return Result{Skip: "region empty or out of frame"}
	}
	if !colorNear(got, want, a.Tolerance) {
		return Result{Value: got, OK: false}
	}
	return Result{Value: got, OK: true}
}

func evalColorRatio(a *AssertionV2, ctx *EvalContext) Result {
	if ctx.Snapshot == nil {
		return Result{Skip: "colorRatio needs a snapshot (headless)"}
	}
	r, ok := anchorRect(ctx, a.Anchor, a.Index)
	if !ok {
		return Result{Skip: fmt.Sprintf("anchor %q not found", a.Anchor)}
	}
	region := regionOf(r, a.Region)
	want, skip := resolveColorExpect(a.Color, ctx)
	if skip != "" {
		return Result{Skip: skip}
	}
	ratio, total, ok := regionColorRatio(ctx.Snapshot, region, want, a.Tolerance)
	if !ok {
		return Result{Skip: "region empty or out of frame"}
	}
	min := 0.5
	if a.MinRatio != nil {
		min = *a.MinRatio
	}
	if ratio < min {
		return Result{Value: fmt.Sprintf("%.4f (%d px)", ratio, total), OK: false}
	}
	return Result{Value: fmt.Sprintf("%.4f (%d px)", ratio, total), OK: true}
}

func evalColorDelta(a *AssertionV2, ctx *EvalContext) Result {
	if ctx.Snapshot == nil || ctx.Baseline == nil {
		return Result{Skip: "colorDelta needs snapshot + baseline"}
	}
	r, ok := anchorRect(ctx, a.Anchor, a.Index)
	if !ok {
		return Result{Skip: fmt.Sprintf("anchor %q not found", a.Anchor)}
	}
	region := regionOf(r, a.Region)
	delta, ok := regionMeanAbsDelta(ctx.Baseline, ctx.Snapshot, region)
	if !ok {
		return Result{Skip: "region empty or out of frame"}
	}
	if a.MinDelta != nil && delta < *a.MinDelta {
		return Result{Value: fmt.Sprintf("%.3f", delta), OK: false}
	}
	max := 2.0
	if a.MaxDelta != nil {
		max = *a.MaxDelta
	}
	if delta > max {
		return Result{Value: fmt.Sprintf("%.3f", delta), OK: false}
	}
	return Result{Value: fmt.Sprintf("%.3f", delta), OK: true}
}

// ---- 描边类(扫描线;无快照=Skip) ----

func evalBorderWidth(a *AssertionV2, ctx *EvalContext) Result {
	if ctx.Snapshot == nil {
		return Result{Skip: "borderWidth needs a snapshot (headless)"}
	}
	r, ok := anchorRect(ctx, a.Anchor, a.Index)
	if !ok {
		return Result{Skip: fmt.Sprintf("anchor %q not found", a.Anchor)}
	}
	edge := a.BorderEdge
	if edge == "" {
		edge = "top"
	}
	want, skip := resolveColorExpect(a.Color, ctx)
	if skip != "" {
		return Result{Skip: skip}
	}
	w, ok := scanBorderWidth(ctx.Snapshot, r, edge, want, a.Tolerance)
	if !ok {
		return Result{Skip: fmt.Sprintf("no border pixels on %s edge", edge)}
	}
	wantW := 1.0
	if a.BorderW != nil {
		wantW = *a.BorderW
	}
	if w < wantW-0.5 || w > wantW+0.5 {
		return Result{Value: fmt.Sprintf("%.1fpx", w), OK: false}
	}
	return Result{Value: fmt.Sprintf("%.1fpx", w), OK: true}
}

func evalBorderColor(a *AssertionV2, ctx *EvalContext) Result {
	if ctx.Snapshot == nil {
		return Result{Skip: "borderColor needs a snapshot (headless)"}
	}
	r, ok := anchorRect(ctx, a.Anchor, a.Index)
	if !ok {
		return Result{Skip: fmt.Sprintf("anchor %q not found", a.Anchor)}
	}
	edge := a.BorderEdge
	if edge == "" {
		edge = "top"
	}
	want, skip := resolveColorExpect(a.Color, ctx)
	if skip != "" {
		return Result{Skip: skip}
	}
	got, ok := scanBorderColor(ctx.Snapshot, r, edge)
	if !ok {
		return Result{Skip: fmt.Sprintf("no border pixels on %s edge", edge)}
	}
	if !colorNear(got, want, a.Tolerance) {
		return Result{Value: got, OK: false}
	}
	return Result{Value: got, OK: true}
}

// ---- 文本/状态/环境 ----

func evalText(a *AssertionV2, ctx *EvalContext) Result {
	if a.Substr == "" {
		return Result{Skip: "text assertion needs substr"}
	}
	// 文本子串读锚节点所在子树:walk to the anchor node and collect text.
	r, ok := anchorRect(ctx, a.Anchor, a.Index)
	_ = r
	if !ok {
		return Result{Skip: fmt.Sprintf("anchor %q not found", a.Anchor)}
	}
	node := anchorNode(ctx, a.Anchor, a.Index)
	if node == nil {
		return Result{Skip: "anchor node not resolvable"}
	}
	txt := collectText(node)
	if !strings.Contains(txt, a.Substr) {
		return Result{Value: txt, OK: false}
	}
	return Result{Value: txt, OK: true}
}

func evalFocus(a *AssertionV2, ctx *EvalContext) Result {
	if ctx.FocusedAnchor == a.FocusName {
		return Result{Value: ctx.FocusedAnchor, OK: true}
	}
	return Result{Value: ctx.FocusedAnchor, OK: false}
}

func evalOverlay(a *AssertionV2, ctx *EvalContext) Result {
	band := a.Band
	if band == "" {
		band = "popup"
	}
	n := ctx.Overlays[band]
	want := 0
	if a.Count != nil {
		want = *a.Count
	}
	if n != want {
		return Result{Value: n, OK: false}
	}
	return Result{Value: n, OK: true}
}

func evalScroll(a *AssertionV2, ctx *EvalContext) Result {
	want := 0.0
	if a.Count != nil {
		want = float64(*a.Count)
	}
	if ctx.ScrollY != want {
		return Result{Value: ctx.ScrollY, OK: false}
	}
	return Result{Value: ctx.ScrollY, OK: true}
}

// ---- 支撑 ----

// anchorNode walks the tree to the index-th node tagged with the anchor.
func anchorNode(ctx *EvalContext, anchor string, index int) rendering.RenderObject {
	if ctx.Anchors == nil {
		ctx.Anchors = rendering.CollectAnchors(ctx.Root)
	}
	if index < 0 {
		last := -1
		for i := range ctx.Anchors {
			if ctx.Anchors[i].Name == anchor {
				last = i
			}
		}
		if last < 0 {
			return nil
		}
		index = ctx.Anchors[last].Index
	}
	seen := -1
	var found rendering.RenderObject
	var walk func(n rendering.RenderObject)
	walk = func(n rendering.RenderObject) {
		if found != nil || n == nil {
			return
		}
		if name, kind := rendering.AnchorOf(n); kind != rendering.AnchorNone && name == anchor {
			seen++
			if seen == index {
				found = n
				return
			}
		}
		for _, ch := range n.Children() {
			walk(ch)
		}
	}
	walk(ctx.Root)
	return found
}

// resolveColorExpect decodes "token:<name>" or "#hex" into RGB (0-255).
func resolveColorExpect(expr string, ctx *EvalContext) ([3]float64, string) {
	var out [3]float64
	if expr == "" {
		return out, "color expectation missing"
	}
	if strings.HasPrefix(expr, "token:") {
		// 保留 token: 前缀走 readToken 通道（剥前缀会误入 fact 通道）。
		v, skip := Read(expr, &Subject{Tokens: ctx.Tokens})
		if skip != "" {
			return out, skip
		}
		c, ok := v.(theme.Color)
		if !ok {
			return out, fmt.Sprintf("token %q is not a color", expr)
		}
		out = [3]float64{c.R * 255, c.G * 255, c.B * 255}
		return out, ""
	}
	hex := strings.TrimPrefix(expr, "#")
	if len(hex) < 6 {
		return out, fmt.Sprintf("bad hex color %q", expr)
	}
	var r, g, b int
	if _, err := fmt.Sscanf(hex[:6], "%02x%02x%02x", &r, &g, &b); err != nil {
		return out, fmt.Sprintf("bad hex color %q", expr)
	}
	out = [3]float64{float64(r), float64(g), float64(b)}
	return out, ""
}
