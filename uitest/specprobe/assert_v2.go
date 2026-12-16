//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package specprobe

// Assertion set v2 (COMPONENT_DEV_MODE §6.3): structured then[] kinds fed by a
// Controller-supplied EvalContext — Rects/Texts/Counts are registered by the
// EXAMPLE layer (kit.TrackedRect), facts come from the component PUBLIC resolve
// surface. 求值器零渲染树内部依赖（零侵入归位, 2026-11-21）。Pixel kinds Skip
// when no snapshot (headless) — never silently pass.

import (
	"fmt"
	"image"
	"strings"

	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// AssertionV2 is one structured then[] assertion (spec.json 用例块).
type AssertionV2 struct {
	Kind string `json:"kind"` // exists|absent|count|geometry|color|colorRatio|colorDelta|borderWidth|borderColor|text|focus|overlay|scroll|centeredIn|sideIn|inkBand|fact|token|state|a11y
	// L4 数值通道: Kind=fact|token|state|a11y 时 Expr = 探针路径, Expect = 期望值。
	Expr   string `json:"expr,omitempty"`
	Expect any    `json:"expect,omitempty"`

	Anchor     string      `json:"anchor,omitempty"`
	Index      int         `json:"index,omitempty"` // -1 = 最后一个
	Ref        string      `json:"ref,omitempty"`
	Region     *[4]float64 `json:"region,omitempty"`
	Min        int         `json:"min,omitempty"`
	Relation   string      `json:"relation,omitempty"`
	Gap        *float64    `json:"gap,omitempty"`
	InView     bool        `json:"in_view,omitempty"`
	SizeMin    *float64    `json:"size_min,omitempty"`
	SizeMax    *float64    `json:"size_max,omitempty"`
	HMin       *float64    `json:"h_min,omitempty"`
	HMax       *float64    `json:"h_max,omitempty"`
	WMin       *float64    `json:"w_min,omitempty"`
	WMax       *float64    `json:"w_max,omitempty"`
	Color      string      `json:"color,omitempty"`
	Tolerance  float64     `json:"tolerance,omitempty"`
	MinRatio   *float64    `json:"min_ratio,omitempty"`
	MaxDelta   *float64    `json:"max_delta,omitempty"`
	MinDelta   *float64    `json:"min_delta,omitempty"`
	MaxOffset  *float64    `json:"max_offset,omitempty"` // inkBand: 墨带中心-矩形中心容差(px)
	BorderEdge string      `json:"border_edge,omitempty"`
	BorderW    *float64    `json:"border_w,omitempty"`
	Substr     string      `json:"substr,omitempty"`
	FocusName  string      `json:"focus_name,omitempty"`
	Band       string      `json:"band,omitempty"`
	Count      *int        `json:"count,omitempty"`
	Note       string      `json:"note,omitempty"`
}

// EvalContext is the Controller/Driver-supplied assertion surface.
type EvalContext struct {
	// Rects: 已登记元素绝对矩形（kit.TrackedRects(root)），id 如 "divider#3"。
	Rects map[string]rendering.Rect
	// Texts: 已登记元素子树收集文本。
	Texts map[string]string
	// Snapshot: 当前帧（nil = headless，pixel 类 Skip）。
	Snapshot image.Image
	// Baseline: case 起始帧（colorDelta；nil → Skip）。
	Baseline image.Image
	Tokens   theme.Tokens
	// Counts: 前缀计数（exists/count 语义: "divider"→33）。
	Counts map[string]int
	// Viewport bounds (inView checks); nil = 不判视口.
	Viewport *rendering.Rect
	// StateFlags: 状态布尔面（hover/pressed/...，驱动采集）。
	StateFlags    map[string]bool
	FocusedAnchor string
	Overlays      map[string]int
	ScrollY       float64
	// Facts: 组件 resolve 事实（"divider#N.margin_block"）。
	Facts     map[string]any
	Role      string
	AriaLabel string
}

// EvalV2 evaluates one v2 assertion; Skip carries the reason when the kind
// cannot run here (缺帧/缺事实) — never silently pass.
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
	case "inkBand":
		return evalInkBand(a, ctx)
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
	case "fact", "token", "state", "a11y":
		return evalL4(a, ctx)
	}
	return Result{Skip: fmt.Sprintf("unknown assertion kind %q", a.Kind)}
}

// ---- id 解析 ----

func rectOfTracked(rects map[string]rendering.Rect, anchor string, index int) (rendering.Rect, bool) {
	if index < 0 {
		last := -1
		for k := range rects {
			if strings.HasPrefix(k, anchor+"#") {
				if i, ok := atoiTail(k, anchor+"#"); ok && i > last {
					last = i
				}
			} else if k == anchor {
				last = 0
			}
		}
		if last < 0 {
			return rendering.Rect{}, false
		}
		index = last
	}
	if index == 0 {
		if r, ok := rects[anchor]; ok {
			return r, true
		}
	}
	if r, ok := rects[fmt.Sprintf("%s#%d", anchor, index)]; ok {
		return r, true
	}
	return rendering.Rect{}, false
}

func atoiTail(s, prefix string) (int, bool) {
	tail := strings.TrimPrefix(s, prefix)
	v := 0
	for _, c := range tail {
		if c < '0' || c > '9' {
			return 0, false
		}
		v = v*10 + int(c-'0')
	}
	return v, tail != ""
}

func countOfTracked(rects map[string]rendering.Rect, anchor string) int {
	n := 0
	for k := range rects {
		if strings.HasPrefix(k, anchor+"#") || k == anchor {
			n++
		}
	}
	return n
}

func anchorRect(ctx *EvalContext, anchor string, index int) (rendering.Rect, bool) {
	return rectOfTracked(ctx.Rects, anchor, index)
}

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

// evalInkBand 扫描线判形:锚矩形内逐行统计"墨迹占比"(与背景色偏离 > inkTol
// 的像素),占比 ≥ minInk 的行构成墨迹带,带中心须落在矩形垂直中心 ± maxOffset
// 内——文字骑线/垂直居中语义的几何通道(2026-11-21 新增: divider 骑线用例,
// 旧断言面只有 resolve 层 fact,量不到墨迹位置,V2/假绿复盘补的判形原语)。
func evalInkBand(a *AssertionV2, ctx *EvalContext) Result {
	if ctx.Snapshot == nil {
		return Result{Skip: "inkBand needs a snapshot (headless)"}
	}
	r, ok := anchorRect(ctx, a.Anchor, a.Index)
	if !ok {
		return Result{Skip: fmt.Sprintf("anchor %q not found", a.Anchor)}
	}
	region := regionOf(r, a.Region)
	x0, y0, x1, y1 := clampRegion(ctx.Snapshot, region)
	if x0 >= x1 || y0 >= y1 {
		return Result{Skip: "region empty or out of frame"}
	}
	// 背景基准 = 区域四角像素均值(骑线场景角上是纯底色;分段底色仍以角为准)
	var bg [3]float64
	corners := [4][2]int{{x0, y0}, {x1 - 1, y0}, {x0, y1 - 1}, {x1 - 1, y1 - 1}}
	for _, c := range corners {
		rr, gg, bb, _ := ctx.Snapshot.At(c[0], c[1]).RGBA()
		bg[0] += float64(rr >> 8)
		bg[1] += float64(gg >> 8)
		bg[2] += float64(bb >> 8)
	}
	for i := range bg {
		bg[i] /= float64(len(corners))
	}
	inkTol := 24.0
	if a.Tolerance > 0 {
		inkTol = a.Tolerance
	}
	minInk := 0.02
	if a.MinRatio != nil {
		minInk = *a.MinRatio
	}
	first, last := -1, -1
	w := x1 - x0
	for y := y0; y < y1; y++ {
		ink := 0
		for x := x0; x < x1; x++ {
			rr, gg, bb, aa := ctx.Snapshot.At(x, y).RGBA()
			if aa == 0 {
				continue
			}
			got := [3]float64{float64(rr >> 8), float64(gg >> 8), float64(bb >> 8)}
			if !colorNear(got, bg, inkTol) {
				ink++
			}
		}
		if float64(ink)/float64(w) >= minInk {
			if first < 0 {
				first = y
			}
			last = y
		}
	}
	if first < 0 {
		return Result{Value: "no ink rows", OK: false}
	}
	center := float64(first+last+1) / 2
	rectCenter := (region.Min.Y + region.Max.Y) / 2
	off := center - rectCenter
	if off < 0 {
		off = -off
	}
	maxOff := 4.0
	if a.MaxOffset != nil {
		maxOff = *a.MaxOffset
	}
	if off > maxOff {
		return Result{Value: fmt.Sprintf("ink band [%.1f,%.1f] center=%.1f rect center=%.1f off=%.2f",
			float64(first), float64(last+1), center, rectCenter, off), OK: false}
	}
	return Result{Value: fmt.Sprintf("ink band [%.1f,%.1f] center=%.1f rect center=%.1f off=%.2f",
		float64(first), float64(last+1), center, rectCenter, off), OK: true}
}

// ---- 结构类 ----

func evalCount(a *AssertionV2, ctx *EvalContext) Result {
	n := ctx.Counts[a.Anchor]
	if n == 0 {
		n = countOfTracked(ctx.Rects, a.Anchor)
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
	if a.SizeMin != nil || a.SizeMax != nil || a.HMin != nil || a.HMax != nil || a.WMin != nil || a.WMax != nil {
		w, h := r.Max.X-r.Min.X, r.Max.Y-r.Min.Y
		if a.WMin != nil && w < *a.WMin-0.5 {
			return Result{Value: fmt.Sprintf("%gx%g", w, h), OK: false}
		}
		if a.WMax != nil && w > *a.WMax+0.5 {
			return Result{Value: fmt.Sprintf("%gx%g", w, h), OK: false}
		}
		if a.HMin != nil && h < *a.HMin-0.5 {
			return Result{Value: fmt.Sprintf("%gx%g", w, h), OK: false}
		}
		if a.HMax != nil && h > *a.HMax+0.5 {
			return Result{Value: fmt.Sprintf("%gx%g", w, h), OK: false}
		}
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
				return Result{Value: fmt.Sprintf("min.x %.1f ref.max.x %.1f r=%s ref=%s", r.Min.X, ref.Max.X, rectStr(r), rectStr(ref)), OK: false}
			}
		case "below":
			if r.Min.Y < ref.Max.Y+gap-0.5 {
				return Result{Value: fmt.Sprintf("min.y %.1f ref.max.y %.1f r=%s ref=%s", r.Min.Y, ref.Max.Y, rectStr(r), rectStr(ref)), OK: false}
			}
		case "leftOf":
			if r.Max.X > ref.Min.X-gap+0.5 {
				return Result{Value: fmt.Sprintf("max.x %.1f ref.min.x %.1f r=%s ref=%s", r.Max.X, ref.Min.X, rectStr(r), rectStr(ref)), OK: false}
			}
		case "above":
			if r.Max.Y > ref.Min.Y-gap+0.5 {
				return Result{Value: fmt.Sprintf("max.y %.1f ref.min.y %.1f r=%s ref=%s", r.Max.Y, ref.Min.Y, rectStr(r), rectStr(ref)), OK: false}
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
	if ref.Max.Y-ref.Min.Y < ref.Max.X-ref.Min.X {
		cy := (r.Min.Y + r.Max.Y) / 2
		lo := ref.Min.Y + (ref.Max.Y-ref.Min.Y)/2 - 2
		hi := lo + 4
		if cy < lo || cy > hi {
			return Result{Value: cy, OK: false}
		}
		return Result{Value: cy, OK: true}
	}
	cx := (r.Min.X + r.Max.X) / 2
	lo := ref.Min.X + (ref.Max.X-ref.Min.X)/2 - 2
	hi := lo + 4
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
	region := rendering.Rect{}
	if a.Anchor != "" {
		r, ok := anchorRect(ctx, a.Anchor, a.Index)
		if !ok {
			return Result{Skip: fmt.Sprintf("anchor %q not found", a.Anchor)}
		}
		region = regionOf(r, a.Region)
	} else {
		// 空 anchor = 整帧比较(位移检测: 滚动/动画使任意像素变化即非零)。
		b := ctx.Snapshot.Bounds()
		region = rendering.Rect{Min: rendering.Point{X: float64(b.Min.X), Y: float64(b.Min.Y)},
			Max: rendering.Point{X: float64(b.Max.X), Y: float64(b.Max.Y)}}
	}
	delta, ok := regionMeanAbsDelta(ctx.Baseline, ctx.Snapshot, region)
	if !ok {
		return Result{Skip: "region empty or out of frame"}
	}
	if a.MinDelta != nil && delta < *a.MinDelta {
		return Result{Value: fmt.Sprintf("%.3f", delta), OK: false}
	}
	// 上限只在显式设置时生效: 位移/动效类断言只设 MinDelta(期望大变化),
	// 隐式默认上限会把它们误杀(9.853 > 隐式 2.0, DIV-S-h4 2026-11-21)。
	// 显式 MaxDelta 的用例(G-12 静止零差/H3 noOp)语义不变。
	if a.MaxDelta != nil && delta > *a.MaxDelta {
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
	txt := ctx.Texts[a.Anchor]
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
	// Min(下限)与 Count(等值)独立: 滚轮惯性使精确值不可测。
	if a.Min > 0 && ctx.ScrollY < float64(a.Min) {
		return Result{Value: ctx.ScrollY, OK: false}
	}
	if a.Count != nil {
		if ctx.ScrollY != float64(*a.Count) {
			return Result{Value: ctx.ScrollY, OK: false}
		}
		return Result{Value: ctx.ScrollY, OK: true}
	}
	if a.Min > 0 {
		return Result{Value: ctx.ScrollY, OK: true}
	}
	if ctx.ScrollY != 0 {
		return Result{Value: ctx.ScrollY, OK: false}
	}
	return Result{Value: ctx.ScrollY, OK: true}
}

// ---- L4 数值通道(fact/token/state/a11y) ----

func evalL4(a *AssertionV2, ctx *EvalContext) Result {
	if a.Expr == "" {
		return Result{Skip: "L4 assertion missing expr"}
	}
	if strings.HasPrefix(a.Expr, "fact:") {
		key := strings.TrimPrefix(a.Expr, "fact:")
		val, ok := ctx.Facts[key]
		if !ok {
			return Result{Skip: fmt.Sprintf("fact %q not provided by the component", key)}
		}
		expect := resolveExpectValue(a.Expect, ctx)
		if !compare(val, expect) {
			return Result{Value: val, OK: false}
		}
		return Result{Value: val, OK: true}
	}
	if strings.HasPrefix(a.Expr, "token:") {
		val, skip := readTokenFrom(strings.TrimPrefix(a.Expr, "token:"), ctx.Tokens)
		if skip != "" {
			return Result{Skip: skip}
		}
		expect := resolveExpectValue(a.Expect, ctx)
		if !compare(val, expect) {
			return Result{Value: val, OK: false}
		}
		return Result{Value: val, OK: true}
	}
	if strings.HasPrefix(a.Expr, "state:") {
		bit := strings.TrimPrefix(a.Expr, "state:")
		val := ctx.StateFlags[bit]
		expect := resolveExpectValue(a.Expect, ctx)
		if !compare(val, expect) {
			return Result{Value: val, OK: false}
		}
		return Result{Value: val, OK: true}
	}
	if strings.HasPrefix(a.Expr, "a11y:") {
		field := strings.TrimPrefix(a.Expr, "a11y:")
		var val any
		switch field {
		case "role":
			val = ctx.Role
		case "label":
			val = ctx.AriaLabel
		default:
			return Result{Skip: fmt.Sprintf("unknown a11y field %q", field)}
		}
		expect := resolveExpectValue(a.Expect, ctx)
		if !compare(val, expect) {
			return Result{Value: val, OK: false}
		}
		return Result{Value: val, OK: true}
	}
	return Result{Skip: fmt.Sprintf("unknown L4 expr %q", a.Expr)}
}

func resolveExpectValue(expect any, ctx *EvalContext) any {
	if es, isStr := expect.(string); isStr {
		if strings.HasPrefix(es, "token:") {
			if v, skip := readTokenFrom(strings.TrimPrefix(es, "token:"), ctx.Tokens); skip == "" {
				return v
			}
			return expect
		}
		if strings.HasPrefix(es, "#") {
			return theme.Hex(es)
		}
	}
	return expect
}

func readTokenFrom(path string, tokens theme.Tokens) (any, string) {
	cur := any(tokens)
	for _, part := range strings.Split(path, ".") {
		switch cv := cur.(type) {
		case theme.Tokens:
			m, ok := tokenField(cv, part)
			if !ok {
				return nil, fmt.Sprintf("unknown token %q", part)
			}
			cur = m
		case theme.Color:
			f, ok := colorField(cv, part)
			if !ok {
				return nil, fmt.Sprintf("unknown color field %q", part)
			}
			cur = f
		default:
			return nil, fmt.Sprintf("cannot descend into %T at %q", cur, part)
		}
	}
	return cur, ""
}

func resolveColorExpect(expr string, ctx *EvalContext) ([3]float64, string) {
	var out [3]float64
	if expr == "" {
		return out, "color expectation missing"
	}
	if strings.HasPrefix(expr, "token:") {
		v, skip := readTokenFrom(strings.TrimPrefix(expr, "token:"), ctx.Tokens)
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

// ResolveRect exports the id-rect resolution for drivers (anchor/index 语义).
func ResolveRect(rects map[string]rendering.Rect, anchor string, index int) (rendering.Rect, bool) {
	return rectOfTracked(rects, anchor, index)
}
