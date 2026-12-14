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

// tabs_render.go — Tabs 实例（标签栏 + 内容面板）。line 类型：标签 + 底部 ink bar
// （当前标签下）；card 类型：标签卡片 + 边框；点击标签切 active，画对应面板。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// TabsInstance owns one mounted Tabs render tree.
type TabsInstance struct {
	props    TabsProps
	ctx      ScopeCtx
	r        TabsResolved
	active   string
	region   *behavior.InteractiveRegion
	face     *rendering.RenderBox
	canvas   *rendering.AbsoluteBox
	outer    rendering.RenderObject
	tabRects map[string]rendering.Rect
	// editable-card 增删：关闭热点按 key、加号按钮一个（官方 nav-add）。
	closeRects   map[string]rendering.Rect
	addRect      rendering.Rect
	closeRegions map[string]*behavior.InteractiveRegion
	addRegion    *behavior.InteractiveRegion
	// placement（normalize 后 top|bottom|left|right）
	placement string
	// 溢出折叠：more 按钮 + 隐藏项弹层
	moreRect    rendering.Rect
	moreVisible bool
	moreOpen    bool
	morePopupID string
	moreHidden  []string
	moreFace    *rendering.RenderBox
	morePopupW  float64
	morePopupH  float64
	moreRegion  *behavior.InteractiveRegion
	popups      *PopupRegistry
	onChanged   func()
	// tabBarExtraContent 预留宽度（state 层测量后写入）
	extraLeftW, extraRightW float64
	// renderTabBar 自定义 bar：实例只画 body（state 层组合 bar）
	customBar  bool
	customBarH float64
	barW       float64
	contentX   float64
	contentY   float64
	bodyW      float64
	bodyHv     float64
	w, h       float64
	// 官方 animated：inkBar left/width 滑动（默认开）+ tabPane opacity 交叉
	// （animated.tabPane 显式开）；同为 motionDurationSlow/default ease。
	inkFromX, inkFromW float64
	swechPhase         float64
	swechAnimating     bool
	paneOld            string
	motionOn           bool
	motionDur          float64
	onMotionStart      func()
}

// BuildTabs constructs one Tabs render subtree.
func BuildTabs(ctx ScopeCtx, p TabsProps) *TabsInstance {
	c := ctx.Normalize()
	in := &TabsInstance{props: p, ctx: c, r: ResolveTabs(c.Theme, p), tabRects: map[string]rendering.Rect{}}
	in.active = TabsActiveKey(p)
	in.swechPhase = 1
	in.refresh()
	return in
}

// ActiveKey reports the live active key (facts).
func (in *TabsInstance) ActiveKey() string { return in.active }

// TabCount reports the tab count (facts).
func (in *TabsInstance) TabCount() int { return len(in.props.Items) }

// VisibleTabCount reports laid-out tabs (overflow folds the rest).
func (in *TabsInstance) VisibleTabCount() int { return len(in.tabRects) }

// CloseCount reports visible close hot zones (editable-card facts).
func (in *TabsInstance) CloseCount() int { return len(in.closeRects) }

// AddFrac returns the nav-add center as a fraction of the tabs box.
func (in *TabsInstance) AddFrac() (x, y float64, ok bool) {
	if in == nil || in.addRect.Max.X <= in.addRect.Min.X || in.w <= 0 || in.h <= 0 {
		return 0, 0, false
	}
	return (in.addRect.Min.X + in.addRect.Max.X) / 2 / in.w, in.barHeight() / 2 / in.h, true
}

// CloseFrac returns one close hit center as a fraction of the tabs box.
func (in *TabsInstance) CloseFrac(key string) (x, y float64, ok bool) {
	rc, hit := in.closeRects[key]
	if !hit || in.w <= 0 || in.h <= 0 {
		return 0, 0, false
	}
	return (rc.Min.X + rc.Max.X) / 2 / in.w, (rc.Min.Y + rc.Max.Y) / 2 / in.h, true
}

// Size reports the tabs edges.
func (in *TabsInstance) Size() (float64, float64) { return in.w, in.h }

func (in *TabsInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 480
}

// TabsPlacement normalizes official tabPlacement/tabPosition (start/end are
// direction-aware aliases of left/right).
func TabsPlacement(p TabsProps, rtl bool) string {
	switch p.TabPlacement {
	case "start":
		if rtl {
			return "right"
		}
		return "left"
	case "end":
		if rtl {
			return "left"
		}
		return "right"
	case "left", "right", "bottom":
		return p.TabPlacement
	}
	return "top"
}

func (in *TabsInstance) vertical() bool {
	return in.placement == "left" || in.placement == "right"
}

func (in *TabsInstance) bodyHeight() float64 {
	h := in.props.ContentHeight
	if h <= 0 {
		h = in.r.TitleFontSize * in.ctx.Theme.LineHeight
	}
	return h
}

// SetBarExtras reserves left/right tabBarExtraContent widths (state layer
// measures the Widget slots first).
func (in *TabsInstance) SetBarExtras(leftW, rightW float64) {
	if in.extraLeftW == leftW && in.extraRightW == rightW {
		return
	}
	in.extraLeftW, in.extraRightW = leftW, rightW
	in.refresh()
}

// BarRect reports the tab bar rect in component coordinates (extras/custom
// bar composition uses it).
func (in *TabsInstance) BarRect() rendering.Rect {
	if in.vertical() {
		barH := in.barHeight()
		x := 0.0
		if in.placement == "right" {
			x = in.w - in.barW
		}
		return rendering.Rect{Min: rendering.Point{X: x, Y: 0}, Max: rendering.Point{X: x + in.barW, Y: barH}}
	}
	barH := in.barHeight()
	y := 0.0
	if in.placement == "bottom" {
		y = in.h - barH
	}
	return rendering.Rect{Min: rendering.Point{X: 0, Y: y}, Max: rendering.Point{X: in.w, Y: y + barH}}
}

// SetCustomBar switches the instance to body-only mode for renderTabBar.
func (in *TabsInstance) SetCustomBar(h float64) {
	if in.customBar && in.customBarH == h {
		return
	}
	in.customBar, in.customBarH = true, h
	in.refresh()
}

// SetPopups attaches the owning window registry (more menu).
func (in *TabsInstance) SetPopups(reg *PopupRegistry) {
	in.popups = reg
}

// MoreOpen reports the overflow menu state (facts/tests).
func (in *TabsInstance) MoreOpen() bool { return in.moreOpen }

// Placement reports the normalized tab placement.
func (in *TabsInstance) Placement() string { return in.placement }

// MoreVisible reports whether the overflow button is shown.
func (in *TabsInstance) MoreVisible() bool { return in.moreVisible }

// MoreHiddenCount reports how many tabs are folded into the more menu.
func (in *TabsInstance) MoreHiddenCount() int { return len(in.moreHidden) }

// MoreFrac returns the more button center as a fraction of the tabs box.
func (in *TabsInstance) MoreFrac() (x, y float64, ok bool) {
	if in == nil || !in.moreVisible || in.moreRect.Max.X <= in.moreRect.Min.X || in.w <= 0 || in.h <= 0 {
		return 0, 0, false
	}
	barH := in.barHeight()
	barY := 0.0
	if in.placement == "bottom" {
		barY = in.h - barH
	}
	return (in.moreRect.Min.X + in.moreRect.Max.X) / 2 / in.w, (barY + barH/2) / in.h, true
}

// SelectKey switches the active tab through the same callback path as taps.
func (in *TabsInstance) SelectKey(key string) {
	for _, it := range in.props.Items {
		if it.Key == key && !it.Disabled {
			in.selectItem(it)
			return
		}
	}
}

// selectItem switches active and runs the official callback/motion path.
func (in *TabsInstance) selectItem(it TabItem) {
	if in.props.OnTabClick != nil {
		in.props.OnTabClick(it.Key)
	}
	if in.props.ActiveKeySet {
		return // 受控：只回调
	}
	oldX, oldW := in.inkCurrent()
	oldContent := in.contentOf(in.active)
	in.active = it.Key
	if in.props.OnChange != nil {
		in.props.OnChange(it.Key)
	}
	in.refresh()
	in.startSwech(oldX, oldW, oldContent)
}

func (in *TabsInstance) barHeight() float64 {
	if in.props.Type == "card" || in.props.Type == "editable-card" {
		return in.r.CardHeight
	}
	return in.r.ItemPadV*2 + in.r.TitleFontSize*in.ctx.Theme.LineHeight
}

// refresh rebuilds the paint face + tab rects.
func (in *TabsInstance) refresh() {
	in.r = ResolveTabs(in.ctx.Theme, in.props)
	in.motionOn = in.ctx.Motion.MotionEnabled() && !in.ctx.Motion.ReducedMotion
	in.motionDur = motionSeconds(in.ctx.Theme.MotionDurationSlow)
	if in.motionDur <= 0 {
		in.motionDur = 0.3
	}
	in.placement = TabsPlacement(in.props, in.ctx.Dir == ScopeDirRTL)
	in.tabRects = map[string]rendering.Rect{}
	in.closeRects = map[string]rendering.Rect{}
	in.closeRegions = map[string]*behavior.InteractiveRegion{}
	in.addRegion = nil
	in.moreVisible = false
	in.moreRect = rendering.Rect{}
	in.moreHidden = nil
	in.moreRegion = nil
	in.barW = 0
	in.bodyW, in.bodyHv = in.width(), in.bodyHeight()
	in.contentX, in.contentY = 0, 0
	if in.customBar {
		in.refreshCustom()
		return
	}
	if in.vertical() {
		in.refreshVertical()
	} else {
		in.refreshHorizontal()
	}
	in.finishFace()
}

// refreshCustom builds the body-only face used by renderTabBar composition.
func (in *TabsInstance) refreshCustom() {
	in.w, in.h = in.width(), in.bodyHeight()
	in.bodyW, in.bodyHv = in.w, in.h
	in.contentX, in.contentY = 0, 0
	in.face = prim.NewCustomPaint(in.w, in.h, in.paintBody, true, nil)
	in.face.SetDebugName("tabs-body-" + in.props.TrackID)
	in.outer = in.face
	in.region = nil
}

// refreshHorizontal lays out top/bottom tabs with overflow folding.
func (in *TabsInstance) refreshHorizontal() {
	barH := in.barHeight()
	editable := in.props.Type == "editable-card"
	cardType := in.props.Type == "card" || editable
	gutter := TabsGutter(in.props)
	if cardType {
		gutter = in.r.CardGutter
	}
	padH := 0.0
	if cardType {
		padH = in.r.CardPadH
	}
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.r.TitleFontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	widths := make([]float64, len(in.props.Items))
	total := 0.0
	for i, it := range in.props.Items {
		widths[i] = in.itemWidth(it, probe, padH, editable)
		total += widths[i]
		if i > 0 {
			total += gutter
		}
	}
	addW := 0.0
	if editable && !in.props.HideAdd {
		addW = in.r.CardHeight
	}
	avail := in.width() - in.extraLeftW - in.extraRightW
	if avail < 0 {
		avail = 0
	}
	need := total
	if addW > 0 {
		if len(in.props.Items) > 0 {
			need += gutter
		}
		need += addW
	}
	x := in.extraLeftW
	if need <= avail {
		if in.props.Centered && need < avail {
			x += (avail - need) / 2
		}
		x = in.layoutHorizontalItems(x, barH, padH, gutter, editable, probe)
		if addW > 0 {
			in.addRect = rendering.Rect{Min: rendering.Point{X: x, Y: 0}, Max: rendering.Point{X: x + addW, Y: barH}}
		}
	} else {
		in.moreVisible = true
		moreW := in.r.MoreW
		used := 0.0
		vis := 0
		for i := 0; i < len(widths); i++ {
			step := widths[i]
			if i > 0 {
				step += gutter
			}
			if used+step+moreW+gutter > avail {
				break
			}
			used += step
			vis++
		}
		if vis == 0 && len(widths) > 0 && widths[0]+moreW+gutter <= avail {
			vis = 1
		}
		x = in.layoutHorizontalItems(x, barH, padH, gutter, editable, probe)
		_ = x
		// layoutHorizontalItems above lays out all items; redo only visible.
		in.tabRects = map[string]rendering.Rect{}
		in.closeRects = map[string]rendering.Rect{}
		x = in.extraLeftW
		for i := 0; i < vis; i++ {
			x = in.layoutOneHorizontal(in.props.Items[i], x, barH, padH, gutter, editable, probe)
		}
		if addW > 0 && x+addW+gutter+moreW <= avail {
			in.addRect = rendering.Rect{Min: rendering.Point{X: x, Y: 0}, Max: rendering.Point{X: x + addW, Y: barH}}
			x += addW + gutter
		}
		in.moreRect = rendering.Rect{Min: rendering.Point{X: x, Y: 0}, Max: rendering.Point{X: x + moreW, Y: barH}}
		for i := vis; i < len(in.props.Items); i++ {
			in.moreHidden = append(in.moreHidden, in.props.Items[i].Key)
		}
		in.morePopupID = in.props.TrackID + ".more"
		if in.props.TrackID == "" {
			in.morePopupID = "tabs-more"
		}
	}
	in.w = in.width()
	in.bodyW = in.w
	in.bodyHv = in.bodyHeight()
	in.h = barH + in.r.NavGap + in.bodyHv
	in.contentY = barH + in.r.NavGap
	if in.placement == "bottom" {
		in.contentY = 0
	}
	if in.props.barOnly {
		in.h = barH
		in.bodyHv = 0
		in.contentY = 0
	}
}

// layoutHorizontalItems lays out every item（非溢出 path）.
func (in *TabsInstance) layoutHorizontalItems(x, barH, padH, gutter float64, editable bool, probe *rendering.RenderText) float64 {
	for _, it := range in.props.Items {
		x = in.layoutOneHorizontal(it, x, barH, padH, gutter, editable, probe)
	}
	return x
}

// layoutOneHorizontal lays out one tab + its close hot zone.
func (in *TabsInstance) layoutOneHorizontal(it TabItem, x, barH, padH, gutter float64, editable bool, probe *rendering.RenderText) float64 {
	tw := in.itemWidth(it, probe, padH, editable)
	rc := rendering.Rect{Min: rendering.Point{X: x, Y: 0}, Max: rendering.Point{X: x + tw, Y: barH}}
	in.tabRects[it.Key] = rc
	if editable && tabsTabClosable(in.props, it) {
		_, gw := in.closeGlyphSize(it)
		cx := rc.Min.X + padH + probe.MeasureWidth(it.Label)
		if it.Icon {
			cx += in.r.TitleFontSize + 4
		}
		cx += in.r.InnerGap
		cy := (barH - gw) / 2
		in.closeRects[it.Key] = rendering.Rect{Min: rendering.Point{X: cx, Y: cy}, Max: rendering.Point{X: cx + gw, Y: cy + gw}}
	}
	return x + tw + gutter
}

// itemWidth measures one horizontal tab slot.
func (in *TabsInstance) itemWidth(it TabItem, probe *rendering.RenderText, padH float64, editable bool) float64 {
	tw := probe.MeasureWidth(it.Label) + padH*2
	if it.Icon {
		tw += in.r.TitleFontSize + 4
	}
	if editable && tabsTabClosable(in.props, it) {
		tw += in.closeSlotWidth(it)
	}
	return tw
}

// refreshVertical lays out left/right tabs.
func (in *TabsInstance) refreshVertical() {
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.r.TitleFontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	editable := in.props.Type == "editable-card"
	itemH := in.r.TitleFontSize*in.ctx.Theme.LineHeight + in.r.VerticalPadV*2
	barW := 0.0
	for _, it := range in.props.Items {
		w := probe.MeasureWidth(it.Label) + in.r.VerticalPadH*2
		if it.Icon {
			w += in.r.TitleFontSize + 4
		}
		if editable && tabsTabClosable(in.props, it) {
			w += in.closeSlotWidth(it)
		}
		if w > barW {
			barW = w
		}
	}
	if barW < 80 {
		barW = 80
	}
	in.barW = barW
	navH := float64(len(in.props.Items)) * itemH
	if len(in.props.Items) > 1 {
		navH += float64(len(in.props.Items)-1) * in.r.VerticalGap
	}
	addW := 0.0
	if editable && !in.props.HideAdd {
		addW = in.r.CardHeight
		if len(in.props.Items) > 0 {
			navH += in.r.VerticalGap
		}
		navH += addW
	}
	in.w = in.width()
	in.bodyHv = in.bodyHeight()
	if navH > in.bodyHv {
		in.h = navH
	} else {
		in.h = in.bodyHv
	}
	in.bodyW = in.w - barW - in.r.NavGap
	if in.bodyW < 0 {
		in.bodyW = 0
	}
	barX := 0.0
	in.contentX = barW + in.r.NavGap
	if in.placement == "right" {
		barX = in.w - barW
		in.contentX = 0
	}
	in.contentY = 0
	y := 0.0
	for _, it := range in.props.Items {
		rc := rendering.Rect{Min: rendering.Point{X: barX, Y: y}, Max: rendering.Point{X: barX + barW, Y: y + itemH}}
		in.tabRects[it.Key] = rc
		if editable && tabsTabClosable(in.props, it) {
			_, gw := in.closeGlyphSize(it)
			cx := rc.Max.X - in.r.VerticalPadH - gw
			cy := y + (itemH-gw)/2
			in.closeRects[it.Key] = rendering.Rect{Min: rendering.Point{X: cx, Y: cy}, Max: rendering.Point{X: cx + gw, Y: cy + gw}}
		}
		y += itemH + in.r.VerticalGap
	}
	if addW > 0 {
		in.addRect = rendering.Rect{Min: rendering.Point{X: barX, Y: y - in.r.VerticalGap}, Max: rendering.Point{X: barX + barW, Y: y - in.r.VerticalGap + addW}}
	}
}

// finishFace builds the painted face + nested hot zones.
func (in *TabsInstance) finishFace() {
	barH := in.barHeight()
	editable := in.props.Type == "editable-card"
	in.face = prim.NewCustomPaint(in.w, in.h, in.paint, true, nil)
	in.face.SetDebugName("tabs-" + in.props.TrackID)
	in.canvas = rendering.NewAbsoluteBox(in.w, in.h)
	in.canvas.Place(in.face, 0, 0)
	barY := 0.0
	if !in.vertical() && in.placement == "bottom" {
		barY = in.h - barH
	}
	if editable {
		for _, it := range in.props.Items {
			rc, ok := in.closeRects[it.Key]
			if !ok {
				continue
			}
			content, _ := in.closeContent(it)
			reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{
				Disabled: it.Disabled,
				Label:    "remove",
				Role:     "button",
			}, content)
			key := it.Key
			reg.SetDebugName("tabs-close-" + key)
			reg.OnTap = func() { in.emitEdit(key, "remove") }
			reg.OnStateChange = func() { content.MarkNeedsPaint() }
			in.closeRegions[key] = reg
			in.canvas.Place(reg, rc.Min.X, barY+rc.Min.Y)
		}
		if in.addRegion = in.buildAddRegion(barH); in.addRegion != nil {
			ay := in.addRect.Min.Y
			in.canvas.Place(in.addRegion, in.addRect.Min.X, barY+ay)
		}
	}
	if in.moreVisible {
		if reg := in.buildMoreRegion(barH); reg != nil {
			in.moreRegion = reg
			in.canvas.Place(reg, in.moreRect.Min.X, barY)
		}
	}
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.canvas)
	reg.OnTapAt = in.onTapAt
	in.region = reg
	in.outer = reg
}

// tabsTabClosable resolves official editable-card closable (default true).
func tabsTabClosable(p TabsProps, it TabItem) bool {
	if p.Type != "editable-card" {
		return false
	}
	if it.ClosableSet {
		return it.Closable
	}
	return true
}

// closeSlotWidth is the label→tab-edge slot（marginXS + glyph - marginXXS）.
func (in *TabsInstance) closeSlotWidth(it TabItem) float64 {
	_, gw := in.closeGlyphSize(it)
	return in.r.InnerGap + gw - in.r.CloseOverhang
}

// closeGlyphSize resolves the close glyph edge (icon box or literal width).
func (in *TabsInstance) closeGlyphSize(it TabItem) (string, float64) {
	name := it.CloseIcon
	if name == "" {
		name = in.props.RemoveIcon
	}
	if name == "" {
		name = "close"
	}
	if isIconName(name) {
		return name, in.r.FontSizeSM
	}
	return name, in.measure(name, in.r.FontSizeSM)
}

// closeContent builds the close renderable（icon name or literal text）.
func (in *TabsInstance) closeContent(it TabItem) (rendering.RenderObject, float64) {
	name, size := in.closeGlyphSize(it)
	key := it.Key
	colorFn := func() theme.Color {
		if it.Disabled {
			return in.ctx.Theme.ColorTextDisabled
		}
		if reg := in.closeRegions[key]; reg != nil && reg.States().Has(scope.StateHover) {
			return in.r.TextHeading
		}
		return in.r.IconColor
	}
	if isIconName(name) {
		return tagIconPaint(in.ctx, name, size, colorFn), size
	}
	lbl := prim.NewLabel(prim.LabelProps{
		Text:  name,
		Style: prim.TextStyle{FontSize: size, Color: colorFn(), HasColor: true, Weight: 400, LineMult: in.ctx.Theme.LineHeightSM},
		Seed:  in.ctx.Theme,
		Face:  in.ctx.Face,
	})
	return lbl, lbl.MeasureWidth(name)
}

// buildAddRegion builds the official nav-add button（border + plus/text）.
func (in *TabsInstance) buildAddRegion(barH float64) *behavior.InteractiveRegion {
	if in.addRect.Max.X <= in.addRect.Min.X {
		return nil
	}
	w := in.addRect.Max.X - in.addRect.Min.X
	name := in.props.AddIcon
	if name == "" {
		name = "plus"
	}
	iconSize := in.r.TitleFontSize
	colorFn := func() theme.Color {
		if reg := in.addRegion; reg != nil && reg.States().Has(scope.StateHover) {
			return in.r.ItemHoverColor
		}
		return in.r.ItemColor
	}
	bg := prim.NewCustomPaint(w, barH, func(pc *rendering.PaintContext, size rendering.Size) {
		b := in.r.CardBorder
		rendering.StrokeRectBorder(pc, 0, 0, size.Width, size.Height, 0, 1, b.R, b.G, b.B, b.A)
	}, true, nil)
	canvas := rendering.NewAbsoluteBox(w, barH)
	canvas.Place(bg, 0, 0)
	var content rendering.RenderObject
	if isIconName(name) {
		box := tagIconPaint(in.ctx, name, iconSize, colorFn)
		canvas.Place(box, (w-iconSize)/2, (barH-iconSize)/2)
		content = box
	} else {
		lbl := prim.NewLabel(prim.LabelProps{
			Text:  name,
			Style: prim.TextStyle{FontSize: iconSize, Color: colorFn(), HasColor: true, Weight: 400, LineMult: in.ctx.Theme.LineHeight},
			Seed:  in.ctx.Theme,
			Face:  in.ctx.Face,
		})
		lw := lbl.MeasureWidth(name)
		canvas.Place(lbl, (w-lw)/2, (barH-iconSize*in.ctx.Theme.LineHeight)/2)
		content = lbl
	}
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: "add", Role: "button"}, canvas)
	reg.SetDebugName("tabs-add")
	reg.OnTap = func() { in.emitEdit("", "add") }
	reg.OnStateChange = func() {
		bg.MarkNeedsPaint()
		content.MarkNeedsPaint()
	}
	return reg
}

func (in *TabsInstance) emitEdit(key, action string) {
	if in.props.OnEdit != nil {
		in.props.OnEdit(key, action)
	}
}

func (in *TabsInstance) closeAnchor(key string) string { return in.props.TrackID + ".close." + key }
func (in *TabsInstance) addAnchor() string             { return in.props.TrackID + ".add" }

// onTapAt routes a tab click to switch active.
func (in *TabsInstance) onTapAt(x, y float64) {
	for _, it := range in.props.Items {
		rc, ok := in.tabRects[it.Key]
		if !ok || !rectContains(rc, x, y) {
			continue
		}
		if it.Disabled {
			return
		}
		in.selectItem(it)
		return
	}
}

// contentOf returns one tab's children text.
func (in *TabsInstance) contentOf(key string) string {
	for _, it := range in.props.Items {
		if it.Key == key {
			return it.Children
		}
	}
	return ""
}

// inkCurrent returns the interpolated ink rect（未动画=当前 active 标签）.
func (in *TabsInstance) inkCurrent() (x, w float64) {
	rc, ok := in.tabRects[in.active]
	if !ok {
		return 0, 0
	}
	x, w = rc.Min.X, rc.Max.X-rc.Min.X
	if !in.swechAnimating || !in.motionOn || in.swechPhase >= 1 {
		return x, w
	}
	e := motionEase(in.swechPhase)
	return in.inkFromX + (x-in.inkFromX)*e, in.inkFromW + (w-in.inkFromW)*e
}

// startSwech starts inkBar/tabPane transition after active changed.
func (in *TabsInstance) startSwech(oldX, oldW float64, oldContent string) {
	ink := TabsInkAnimated(in.props) && in.props.Type != "card" && in.props.Type != "editable-card"
	pane := TabsPaneAnimated(in.props)
	if !ink && !pane {
		in.swechAnimating, in.swechPhase, in.paneOld = false, 1, ""
		return
	}
	in.inkFromX, in.inkFromW, in.paneOld = oldX, oldW, oldContent
	if !pane {
		in.paneOld = ""
	}
	in.swechPhase, in.swechAnimating = 0, true
	if !in.motionOn {
		in.swechPhase, in.swechAnimating = 1, false
		in.paneOld = ""
		return
	}
	if in.onMotionStart != nil {
		in.onMotionStart()
	}
}

// swechRunning reports an active ink/pane transition.
func (in *TabsInstance) swechRunning() bool { return in.swechAnimating && in.swechPhase < 1 }

// advanceSwech steps the 0.3s ink/pane transition.
func (in *TabsInstance) advanceSwech(dt float64) bool {
	if !in.motionOn {
		in.swechPhase, in.swechAnimating, in.paneOld = 1, false, ""
		return false
	}
	step := dt / in.motionDur
	in.swechPhase += step
	if in.swechPhase >= 1 {
		in.swechPhase, in.swechAnimating, in.paneOld = 1, false, ""
	}
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
	return in.swechRunning()
}

// paint draws the tab bar + active panel（top/bottom/left/right）.
func (in *TabsInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	cardType := in.props.Type == "card" || in.props.Type == "editable-card"
	if in.vertical() {
		barH := in.barHeight()
		_ = barH
		for _, it := range in.props.Items {
			rc, ok := in.tabRects[it.Key]
			if !ok {
				continue
			}
			w := rc.Max.X - rc.Min.X
			h := rc.Max.Y - rc.Min.Y
			selected := it.Key == in.active
			if cardType {
				bg := r.ContentBg
				if !selected {
					bg = r.CardBg
				}
				rendering.FillRect(pc, rc.Min.X, rc.Min.Y, w, h, bg.R, bg.G, bg.B, bg.A)
				rendering.StrokeRectBorder(pc, rc.Min.X, rc.Min.Y, w, h, 0, 1, r.CardBorder.R, r.CardBorder.G, r.CardBorder.B, r.CardBorder.A)
			}
			col := r.ItemColor
			if selected {
				col = r.ItemSelColor
			}
			if it.Disabled {
				col = in.ctx.Theme.ColorTextDisabled
			}
			tx := rc.Min.X + r.VerticalPadH
			ty := rc.Min.Y + (h-r.TitleFontSize*in.ctx.Theme.LineHeight)/2
			if it.Icon {
				rendering.FillRect(pc, tx, rc.Min.Y+(h-r.TitleFontSize)/2, r.TitleFontSize, r.TitleFontSize, col.R, col.G, col.B, col.A*0.7)
				tx += r.TitleFontSize + 4
			}
			in.paintText(pc, it.Label, tx, ty, r.TitleFontSize, col)
		}
		if ic := in.inkRectCurrent(); ic.Max.X > ic.Min.X && ic.Max.Y > ic.Min.Y && !cardType {
			rendering.FillRect(pc, ic.Min.X, ic.Min.Y, ic.Max.X-ic.Min.X, ic.Max.Y-ic.Min.Y, r.InkBarColor.R, r.InkBarColor.G, r.InkBarColor.B, r.InkBarColor.A)
		}
		in.paintBodyAt(pc, in.contentX, in.contentY)
		return
	}
	barH := in.barHeight()
	barY := 0.0
	if in.placement == "bottom" {
		barY = size.Height - barH
	}
	if !cardType {
		b := r.CardBorder
		rendering.FillRect(pc, 0, barY+barH-1, size.Width, 1, b.R, b.G, b.B, b.A)
	}
	for _, it := range in.props.Items {
		rc, ok := in.tabRects[it.Key]
		if !ok {
			continue
		}
		w := rc.Max.X - rc.Min.X
		selected := it.Key == in.active
		if cardType {
			bg := r.ContentBg
			if !selected {
				bg = r.CardBg
			}
			rendering.FillRect(pc, rc.Min.X, barY, w, barH, bg.R, bg.G, bg.B, bg.A)
			rendering.StrokeRectBorder(pc, rc.Min.X, barY, w, barH, 0, 1, r.CardBorder.R, r.CardBorder.G, r.CardBorder.B, r.CardBorder.A)
		}
		col := r.ItemColor
		if selected {
			col = r.ItemSelColor
		}
		if it.Disabled {
			col = in.ctx.Theme.ColorTextDisabled
		}
		tx := rc.Min.X
		if cardType {
			tx = rc.Min.X + r.CardPadH
		}
		if it.Icon {
			rendering.FillRect(pc, tx, barY+barH/2-r.TitleFontSize/2, r.TitleFontSize, r.TitleFontSize, col.R, col.G, col.B, col.A*0.7)
			tx += r.TitleFontSize + 4
		}
		in.paintText(pc, it.Label, tx, barY+barH/2-r.TitleFontSize*in.ctx.Theme.LineHeight/2, r.TitleFontSize, col)
	}
	if !cardType {
		if ix, iw := in.inkCurrent(); iw > 0 {
			ic := in.inkRectCurrent()
			_ = ix
			rendering.FillRect(pc, ic.Min.X, ic.Min.Y, ic.Max.X-ic.Min.X, ic.Max.Y-ic.Min.Y, r.InkBarColor.R, r.InkBarColor.G, r.InkBarColor.B, r.InkBarColor.A)
		}
	}
	in.paintBodyAt(pc, 0, in.contentY)
}

// paintBody paints only the active body (renderTabBar body-only mode).
func (in *TabsInstance) paintBody(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	in.paintBodyAt(pc, 0, 0)
}

// paintBodyAt draws the active panel content（含 animated.tabPane 交叉）.
func (in *TabsInstance) paintBodyAt(pc *rendering.PaintContext, x, y float64) {
	if in.props.barOnly {
		return
	}
	r := in.r
	if TabsPaneAnimated(in.props) && in.swechAnimating && in.paneOld != "" {
		e := motionEase(in.swechPhase)
		oldCol := r.ItemColor
		oldCol.A *= 1 - e
		in.paintText(pc, in.paneOld, x, y, in.ctx.Theme.FontSize, oldCol)
		newCol := r.ItemColor
		newCol.A *= e
		in.paintText(pc, in.contentOf(in.active), x, y, in.ctx.Theme.FontSize, newCol)
		return
	}
	for _, it := range in.props.Items {
		if it.Key != in.active {
			continue
		}
		_ = it.ForceRender
		_ = in.props.DestroyOnHidden
		_ = in.props.DestroyInactiveTabPane
		if it.Children != "" {
			in.paintText(pc, it.Children, x, y, in.ctx.Theme.FontSize, r.ItemColor)
		}
		break
	}
}

func (in *TabsInstance) paintText(pc *rendering.PaintContext, text string, x, y, fontSize float64, col theme.Color) {
	paintKitText(pc, in.ctx, text, x, y, fontSize, col)
}

func (in *TabsInstance) measure(text string, fontSize float64) float64 {
	return measureKitText(in.ctx, text, fontSize, 400)
}

// Outer returns the render root.
func (in *TabsInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// updateProps swaps props and refreshes.
func (in *TabsInstance) updateProps(p TabsProps) {
	oldX, oldW := in.inkCurrent()
	oldContent := in.contentOf(in.active)
	oldActive := in.active
	in.props = p
	if p.ActiveKeySet {
		in.active = p.ActiveKey
	}
	in.refresh()
	if in.active != oldActive {
		in.startSwech(oldX, oldW, oldContent)
	}
}
