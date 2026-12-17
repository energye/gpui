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

// 实现模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）。

import (
	"fmt"
	"strconv"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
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

	if p.Orientation == "horizontal" {
		return buildTimelineHorizontal(ctx, p, r, ordered, seed)
	}
	var rows []Widget
	n := len(ordered)
	spanPx := timelineTitleSpan(p, r)
	for i, it := range ordered {
		rows = append(rows, timelineItemWidget{
			item: it, r: r, seed: seed,
			last:      i == n-1,
			index:     i,
			mode:      p.Mode,
			variant:   TimelineVariant(p),
			rtl:       ctx.Dir() == scope.DirRTL,
			placement: TimelineItemPlacement(p, it, i),
			titleSpan: spanPx,
		})
	}
	if p.Pending != "" {
		rows = append(rows, timelineItemWidget{
			item: TimelineItem{Content: p.Pending, Loading: p.PendingDot == ""},
			r:    r, seed: seed,
			last:       true,
			index:      n,
			mode:       p.Mode,
			variant:    TimelineVariant(p),
			rtl:        ctx.Dir() == scope.DirRTL,
			placement:  TimelineItemPlacement(p, TimelineItem{}, n),
			titleSpan:  spanPx,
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
	variant    string
	rtl        bool
	placement  string
	titleSpan  float64
	pending    bool
	pendingDot string
}

func (w timelineItemWidget) childWidgets() []Widget {
	r := w.r
	hasRail := !w.last
	span := w.titleSpan
	dotSize := r.DotSize
	if w.item.Dot != "" || w.item.Loading || (w.pending && w.pendingDot != "") {
		dotSize = r.PendingIconSize
	}
	dotCenter := dotSize / 2
	headW := dotSize
	mirror := w.placement == TimelineModeEnd
	if span > 0 {
		headW = span + dotSize/2
		if mirror {
			dotCenter = headW - span
		} else {
			dotCenter = span
		}
	}
	dotLeft := dotCenter - dotSize/2
	railLeft := dotCenter - r.TailWidth/2
	if w.rtl {
		dotLeft = headW - dotLeft - dotSize
		railLeft = headW - railLeft - r.TailWidth
	}
	head := timelineHeadWidget{
		r:        r,
		dot:      w.buildDot(),
		hasRail:  hasRail,
		dotLeft:  dotLeft,
		railLeft: railLeft,
	}
	content := w.buildContent()
	title := w.item.Title
	if title == "" {
		title = w.item.Label
	}
	label := Text(title, TextSize(r.ContentFontSize), TextColor(r.ContentColor))
	if w.mode == TimelineModeAlternate {
		if w.placement == TimelineModeEnd {
			return []Widget{
				timelineSideWidget{child: content, flex: 1, rtl: w.rtl},
				SizedBox(headW, 0, head),
				timelineSideWidget{child: label, flex: 1, rtl: w.rtl},
			}
		}
		return []Widget{
			timelineSideWidget{child: label, flex: 1},
			SizedBox(headW, 0, head),
			timelineSideWidget{child: content, flex: 1, padLeft: r.ContentGap},
		}
	}
	switch w.placement {
	case TimelineModeEnd:
		return []Widget{timelineSideWidget{child: content, flex: 1, rtl: w.rtl}, SizedBox(headW, 0, head)}
	default:
		return []Widget{SizedBox(headW, 0, head), timelineSideWidget{child: content, flex: 1, padLeft: r.ContentGap, rtl: w.rtl}}
	}
}

// timelineItemPlacement resolves per-item placement over mode/parity
// (official placement ?? position ?? alternate parity ?? mode).
func TimelineItemPlacement(p TimelineProps, it TimelineItem, index int) string {
	raw := it.Placement
	if raw == "" {
		raw = it.Position
	}
	switch raw {
	case "left":
		return TimelineModeStart
	case "right":
		return TimelineModeEnd
	case TimelineModeStart, TimelineModeEnd:
		return raw
	}
	switch p.Mode {
	case TimelineModeAlternate:
		if index%2 == 0 {
			return TimelineModeStart
		}
		return TimelineModeEnd
	case TimelineModeEnd:
		return TimelineModeEnd
	default:
		return TimelineModeStart
	}
}

// timelineTitleSpan resolves the dot-center offset (0 = default geometry).
func timelineTitleSpan(p TimelineProps, r ResolvedTimeline) float64 {
	if p.TitleSpan > 0 {
		return p.TitleSpan
	}
	if p.TitleSpanPercent != "" {
		width := p.Width
		if width <= 0 {
			width = 600
		}
		var pct float64
		if _, err := fmt.Sscanf(p.TitleSpanPercent, "%f%%", &pct); err == nil && pct > 0 {
			return width * pct / 100
		}
	}
	return 0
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
	if w.mode == TimelineModeAlternate {
		return []int{1, 0, 1}
	}
	switch w.placement {
	case TimelineModeEnd:
		return []int{1, 0}
	default:
		return []int{0, 1}
	}
}

// buildTimelineHorizontal lays items on a horizontal rail. Same-side modes
// put title+content below (start) or above (end); alternate puts title above
// and content below for placement-start, mirrored for placement-end.
func buildTimelineHorizontal(ctx BuildContext, p TimelineProps, r ResolvedTimeline, ordered []TimelineItem, seed theme.Tokens) Widget {
	items := ordered
	if p.Pending != "" {
		items = append(append([]TimelineItem{}, ordered...), TimelineItem{Content: p.Pending, Loading: p.PendingDot == ""})
	}
	n := len(items)
	if n == 0 {
		return SizedBox(0, 0, nil)
	}
	width := p.Width
	if width <= 0 {
		width = 600
	}
	pad := 16.0
	cellW := (width - 2*pad) / float64(n)
	if cellW < 40 {
		cellW = 40
	}
	bandH := r.ItemMinHeight
	railBand := r.PendingIconSize + 8
	totalH := bandH*2 + railBand
	rtl := ctx.Dir() == scope.DirRTL
	var cells []Widget
	for i, it := range items {
		placement := TimelineItemPlacement(p, it, i)
		title := it.Title
		if title == "" {
			title = it.Label
		}
		var body Widget
		if it.ContentWidget != nil {
			body = it.ContentWidget
		} else {
			body = Text(it.Content, TextSize(r.ContentFontSize), TextColor(r.ContentColor))
		}
		var titleW Widget = SizedBox(0, 0, nil)
		if title != "" {
			titleW = Text(title, TextSize(r.ContentFontSize), TextColor(r.ContentColor), TextWeight(600))
		}
		contentBlock := ColumnSpacingMin(4, titleW, body)
		var above, below Widget = SizedBox(0, 0, nil), SizedBox(0, 0, nil)
		if p.Mode == TimelineModeAlternate {
			if placement == TimelineModeEnd {
				above, below = body, titleW
			} else {
				above, below = titleW, body
			}
		} else if placement == TimelineModeEnd {
			above = contentBlock
		} else {
			below = contentBlock
		}
		dotSize := r.DotSize
		if it.Dot != "" || it.Loading {
			dotSize = r.PendingIconSize
		}
		dot := timelineItemWidget{item: it, r: r, seed: seed, pending: i >= len(ordered), pendingDot: p.PendingDot, variant: TimelineVariant(p)}.buildDot()
		x0, x1 := 0.0, cellW
		if i == 0 {
			x0 = cellW / 2
		}
		if i == n-1 {
			x1 = cellW / 2
		}
		if rtl {
			x0, x1 = cellW-x1, cellW-x0
		}
		tail := r.TailColor
		tw := r.TailWidth
		rail := prim.NewCustomPaint(cellW, railBand, func(pc *rendering.PaintContext, size rendering.Size) {
			if pc == nil || pc.DC == nil || x1 <= x0 {
				return
			}
			rendering.FillRect(pc, x0, (size.Height-tw)/2, x1-x0, tw, tail.R, tail.G, tail.B, tail.A)
		}, false, nil)
		railWidget := Stack(
			renderObjectWidget{ro: rail},
			Positioned(cellW/2-dotSize/2, railBand/2-dotSize/2, dot),
		)
		cellBody := ColumnMin(
			SizedBox(cellW, bandH, Center(Padding(EdgeInsetsAll(4), above))),
			SizedBox(cellW, railBand, railWidget),
			SizedBox(cellW, bandH, Center(Padding(EdgeInsetsAll(4), below))),
		)
		cells = append(cells, TrackedRect(p.TrackID+"#h"+strconv.Itoa(i), SizedBox(cellW, totalH, cellBody)))
	}
	return TrackedRect(p.TrackID+"#horizontal", SizedBox(width, totalH,
		Padding(EdgeInsetsOnly(pad, 0, pad, 0), RowMin(cells...))))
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
	variant := w.variant
	if variant == "" {
		variant = "outlined"
	}
	return CustomPaint(size, size, func(pc *rendering.PaintContext, size rendering.Size) {
		if pc == nil || pc.DC == nil {
			return
		}
		if variant == "filled" {
			rendering.FillCircle(pc, size.Width/2, size.Height/2, size.Width/2, c.R, c.G, c.B, c.A)
			return
		}
		rad := size.Width/2 - w.r.DotBorderWidth/2
		rendering.StrokeCircle(pc, size.Width/2, size.Height/2, rad, w.r.DotBorderWidth, c.R, c.G, c.B, c.A)
	}, false, nil)
}

// buildContent returns the content face.
func (w timelineItemWidget) buildContent() Widget {
	var body Widget
	if w.item.ContentWidget != nil {
		body = w.item.ContentWidget
	} else {
		body = Text(w.item.Content, TextSize(w.r.ContentFontSize), TextColor(w.r.ContentColor))
	}
	if w.placement != TimelineModeAlternate && w.item.Title != "" {
		return ColumnSpacingMin(4,
			Text(w.item.Title, TextSize(w.r.ContentFontSize), TextColor(w.r.ContentColor), TextWeight(600)),
			body)
	}
	return body
}

// timelineHeadWidget is one head column：dot 固定在上、rail 吃满剩余行高
// （官方 tail；末项无 rail）。
type timelineHeadWidget struct {
	r        ResolvedTimeline
	dot      Widget
	hasRail  bool
	dotLeft  float64
	railLeft float64
}

func (w timelineHeadWidget) childWidgets() []Widget {
	r := w.r
	out := []Widget{}
	if w.dotLeft > 0 {
		out = append(out, Padding(EdgeInsets{Left: w.dotLeft}, w.dot))
	} else {
		out = append(out, w.dot)
	}
	if w.hasRail {
		rail := CustomPaint(r.TailWidth, 1, func(pc *rendering.PaintContext, size rendering.Size) {
			if pc == nil || pc.DC == nil {
				return
			}
			rendering.FillRect(pc, 0, 0, size.Width, size.Height, r.TailColor.R, r.TailColor.G, r.TailColor.B, r.TailColor.A)
		}, false, nil)
		out = append(out, Padding(EdgeInsets{Left: w.railLeft}, rail))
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
	rtl     bool
}

func (w timelineSideWidget) childWidget() Widget { return w.child }

func (w timelineSideWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	if w.padLeft > 0 {
		if w.rtl {
			return prim.NewPaddingBox(prim.EdgeInsets{Right: w.padLeft}, child)
		}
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
