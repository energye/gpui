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
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// Timeline builds one antd Timeline（vertical 三 mode；head 列 = dot 固定 +
// rail flex 吃满行高（官方 tail 语义），行 cross-stretch 拉伸；horizontal
// orientation 与 titleSpan 挂账 DIFF-004）.
func Timeline(props TimelineProps) Widget { return timelineWidget{props: props} }

type timelineWidget struct{ props TimelineProps }

func (w timelineWidget) CreateState() State { return &timelineState{props: w.props} }

type timelineState struct {
	StateBase
	props TimelineProps
}

func (s *timelineState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(timelineWidget); ok {
		s.props = w.props
	}
}

func (s *timelineState) Build(ctx BuildContext) Widget {
	p := s.props
	seed := ctx.Theme()
	r := ResolveTimeline(seed, p)

	ordered := make([]TimelineItem, len(p.Items))
	copy(ordered, p.Items)
	if p.Reverse {
		for i, j := 0, len(ordered)-1; i < j; i, j = i+1, j-1 {
			ordered[i], ordered[j] = ordered[j], ordered[i]
		}
	}

	var rows []Widget
	n := len(ordered)
	for i, it := range ordered {
		rows = append(rows, timelineItemWidget{
			item: it, r: r, seed: seed,
			last:  i == n-1,
			index: i,
			mode:  p.Mode,
		})
	}
	if p.Pending != "" {
		rows = append(rows, timelineItemWidget{
			item: TimelineItem{Content: p.Pending, Loading: p.PendingDot == ""},
			r:    r, seed: seed,
			last:       true,
			index:      n,
			mode:       p.Mode,
			pending:    true,
			pendingDot: p.PendingDot,
		})
	}
	return timelineRootWidget{children: rows}
}

// timelineItemWidget is one row（head 列 dot+rail + 内容列；cross-stretch）.
type timelineItemWidget struct {
	item       TimelineItem
	r          ResolvedTimeline
	seed       theme.Tokens
	last       bool
	index      int
	mode       string
	pending    bool
	pendingDot string
}

func (w timelineItemWidget) childWidgets() []Widget {
	r := w.r
	hasRail := !w.last // 末项无下 rail（官方 row:last-child tail none）
	head := timelineHeadWidget{
		r:       r,
		dot:     w.buildDot(),
		hasRail: hasRail,
	}
	content := w.buildContent()
	switch w.mode {
	case TimelineModeAlternate:
		// 奇偶交错：偶数项 label 左/content 右；奇数项反向（v6 placement）。
		label := Text(w.item.Label, TextSize(r.ContentFontSize), TextColor(r.ContentColor))
		if w.index%2 == 1 {
			return []Widget{
				timelineSideWidget{child: content, flex: 1},
				head,
				timelineSideWidget{child: label, flex: 1},
			}
		}
		return []Widget{
			timelineSideWidget{child: label, flex: 1},
			head,
			timelineSideWidget{child: content, flex: 1, padLeft: r.ContentGap},
		}
	case TimelineModeEnd:
		return []Widget{timelineSideWidget{child: content, flex: 1}, head}
	default:
		return []Widget{head, timelineSideWidget{child: content, flex: 1, padLeft: r.ContentGap}}
	}
}

func (w timelineItemWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	// 官方垂直 item：paddingBottom = itemPaddingBottom(padding×1.25=20)。
	// 此前未消费该 token，容器高度按纯内容累加（4 项 88 vs 官方 192 类塌陷）。
	flexes := w.flexes()
	items := make([]prim.FlexItem, 0, len(children))
	for i, ro := range children {
		flex := 0
		if i < len(flexes) {
			flex = flexes[i]
		}
		items = append(items, prim.FlexItem{Child: ro, Flex: flex})
	}
	row := prim.NewFlexBoxItems(true, 0, prim.CrossStretch, ctx.Dir(), items)
	padded := prim.NewPaddingBox(prim.EdgeInsets{Bottom: w.r.ItemPaddingBottom}, row)
	// 官方 item 真值（DOM 计算样式）：minHeight 48 主导行距，内容更矮时垫高。
	return prim.NewMinHeightBox(w.r.ItemMinHeight, padded)
}

// flexes returns the per-cell main-axis weights（head 列收缩、side 列平分）.
func (w timelineItemWidget) flexes() []int {
	switch w.mode {
	case TimelineModeAlternate:
		return []int{1, 0, 1}
	case TimelineModeEnd:
		return []int{1, 0}
	default:
		return []int{0, 1}
	}
}

// buildDot returns the dot face（预设圆点 / 自定义图标 / loading spin）.
func (w timelineItemWidget) buildDot() Widget {
	if w.pending && w.pendingDot == "" {
		ip := IconProps{Name: "loading", Variant: "outlined", Spin: true}
		ip.Size, ip.SizeSet = w.r.PendingIconSize, true
		ip.Color, ip.ColorSet = colorString(w.seed.ColorPrimary), true
		return Icon(ip)
	}
	if w.pending && w.pendingDot != "" {
		ip := IconProps{Name: w.pendingDot, Variant: "outlined", Spin: w.pendingDot == "loading"}
		ip.Size, ip.SizeSet = w.r.PendingIconSize, true
		ip.Color, ip.ColorSet = colorString(w.seed.ColorPrimary), true
		return Icon(ip)
	}
	if w.item.Dot != "" {
		ip := IconProps{Name: w.item.Dot, Variant: "outlined", Spin: w.item.Dot == "loading"}
		ip.Size, ip.SizeSet = w.r.PendingIconSize, true
		ip.Color, ip.ColorSet = colorString(TimelineItemColor(w.seed, w.item.Color)), true
		return Icon(ip)
	}
	if w.item.Loading {
		ip := IconProps{Name: "loading", Variant: "outlined", Spin: true}
		ip.Size, ip.SizeSet = w.r.PendingIconSize, true
		ip.Color, ip.ColorSet = colorString(w.seed.ColorPrimary), true
		return Icon(ip)
	}
	c := TimelineItemColor(w.seed, w.item.Color)
	size := w.r.DotSize
	return CustomPaint(size, size, func(pc *rendering.PaintContext, size rendering.Size) {
		if pc == nil || pc.DC == nil {
			return
		}
		rendering.FillCircle(pc, size.Width/2, size.Height/2, size.Width/2, c.R, c.G, c.B, c.A)
	}, false, nil)
}

// buildContent returns the content face.
func (w timelineItemWidget) buildContent() Widget {
	if w.item.ContentWidget != nil {
		return w.item.ContentWidget
	}
	return Text(w.item.Content, TextSize(w.r.ContentFontSize), TextColor(w.r.ContentColor))
}

// timelineHeadWidget is one head column：dot 固定在上、rail 吃满剩余行高
// （官方 tail；末项无 rail）。
type timelineHeadWidget struct {
	r       ResolvedTimeline
	dot     Widget
	hasRail bool
}

func (w timelineHeadWidget) childWidgets() []Widget {
	r := w.r
	out := []Widget{w.dot}
	if w.hasRail {
		// rail：2px 竖线水平居中于 dot（dotSize/2-tail/2 左缩进），flex 吃满。
		rail := CustomPaint(r.TailWidth, 1, func(pc *rendering.PaintContext, size rendering.Size) {
			if pc == nil || pc.DC == nil {
				return
			}
			rendering.FillRect(pc, 0, 0, size.Width, size.Height, r.TailColor.R, r.TailColor.G, r.TailColor.B, r.TailColor.A)
		}, false, nil)
		indent := (r.DotSize - r.TailWidth) / 2
		out = append(out, Padding(EdgeInsets{Left: indent}, rail))
	}
	return out
}

func (w timelineHeadWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	items := make([]prim.FlexItem, 0, len(children))
	for i, ro := range children {
		flex := 0
		if i == 1 {
			flex = 1 // rail 吃满剩余行高
		}
		items = append(items, prim.FlexItem{Child: ro, Flex: flex})
	}
	return prim.NewFlexBoxItems(false, 0, prim.CrossStart, ctx.Dir(), items)
}

// timelineSideWidget is a flex-1 side（alternate 两侧；padLeft 内容缩进）.
type timelineSideWidget struct {
	child   Widget
	flex    float64
	padLeft float64
}

func (w timelineSideWidget) childWidget() Widget { return w.child }

func (w timelineSideWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	if w.padLeft > 0 {
		return prim.NewPaddingBox(prim.EdgeInsets{Left: w.padLeft}, child)
	}
	return child
}

// timelineRootWidget is a shrink-height start-aligned column.
type timelineRootWidget struct{ children []Widget }

func (w timelineRootWidget) childWidgets() []Widget { return w.children }

func (w timelineRootWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	return prim.NewFlexBoxMin(false, 0, prim.CrossStart, ctx.Dir(), children)
}
