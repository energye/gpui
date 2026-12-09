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
	w, h         float64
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
	barH := in.barHeight()
	editable := in.props.Type == "editable-card"
	cardType := in.props.Type == "card" || editable
	gutter := TabsGutter(in.props)
	if cardType {
		gutter = in.r.CardGutter
	}
	in.tabRects = map[string]rendering.Rect{}
	in.closeRects = map[string]rendering.Rect{}
	in.closeRegions = map[string]*behavior.InteractiveRegion{}
	in.addRegion = nil
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.r.TitleFontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	padH := 0.0
	if cardType {
		padH = in.r.CardPadH
	}
	// 先量总宽（centered 居中用）。
	totalW := 0.0
	for _, it := range in.props.Items {
		totalW += probe.MeasureWidth(it.Label) + padH*2 + gutter
		if it.Icon {
			totalW += in.r.TitleFontSize + 4
		}
		if editable && tabsTabClosable(in.props, it) {
			totalW += in.closeSlotWidth(it)
		}
	}
	if len(in.props.Items) > 0 {
		totalW -= gutter
	}
	if editable && !in.props.HideAdd {
		if len(in.props.Items) > 0 {
			totalW += gutter
		}
		totalW += in.r.CardHeight
	}
	if in.props.Centered && totalW < in.width() {
		x := (in.width() - totalW) / 2
		in.layoutItems(x, barH, padH, gutter, editable, probe)
	} else {
		in.layoutItems(0, barH, padH, gutter, editable, probe)
	}
	in.w = in.width()
	bodyH := in.props.ContentHeight
	if bodyH <= 0 {
		bodyH = in.r.TitleFontSize * in.ctx.Theme.LineHeight
	}
	// 官方：标签栏下 margin（16/8）再晒内容面板。
	in.h = barH + in.r.NavGap + bodyH
	in.face = prim.NewCustomPaint(in.w, in.h, in.paint, true, nil)
	in.face.SetDebugName("tabs-" + in.props.TrackID)
	in.canvas = rendering.NewAbsoluteBox(in.w, in.h)
	in.canvas.Place(in.face, 0, 0)
	barY := 0.0
	if in.props.TabPlacement == "bottom" {
		barY = in.h - barH
	}
	// editable-card：每个关闭热点 + 加号按钮（官方 tab-remove / nav-add）。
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
			in.canvas.Place(in.addRegion, in.addRect.Min.X, barY)
		}
	}
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.canvas)
	reg.OnTapAt = in.onTapAt
	in.region = reg
	in.outer = reg
}

// layoutItems fills tabRects/closeRects/addRect（shared by centered/left）.
func (in *TabsInstance) layoutItems(x, barH, padH, gutter float64, editable bool, probe *rendering.RenderText) {
	in.addRect = rendering.Rect{}
	for _, it := range in.props.Items {
		tw := probe.MeasureWidth(it.Label) + padH*2
		if it.Icon {
			tw += in.r.TitleFontSize + 4
		}
		closeW := 0.0
		if editable && tabsTabClosable(in.props, it) {
			closeW = in.closeSlotWidth(it)
			tw += closeW
		}
		rc := rendering.Rect{Min: rendering.Point{X: x, Y: 0}, Max: rendering.Point{X: x + tw, Y: barH}}
		in.tabRects[it.Key] = rc
		if closeW > 0 {
			glyph, gw := in.closeGlyphSize(it)
			_ = glyph
			cx := rc.Min.X + padH + probe.MeasureWidth(it.Label)
			if it.Icon {
				cx += in.r.TitleFontSize + 4
			}
			cx += in.r.InnerGap
			cy := (barH - gw) / 2
			in.closeRects[it.Key] = rendering.Rect{Min: rendering.Point{X: cx, Y: cy}, Max: rendering.Point{X: cx + gw, Y: cy + gw}}
		}
		x += tw + gutter
	}
	if editable && !in.props.HideAdd {
		w := in.r.CardHeight
		in.addRect = rendering.Rect{Min: rendering.Point{X: x, Y: 0}, Max: rendering.Point{X: x + w, Y: barH}}
	}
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

// paint draws the tab bar + active panel.
func (in *TabsInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	barH := in.barHeight()
	cardType := in.props.Type == "card" || in.props.Type == "editable-card"
	// tabPlacement=bottom：标签栏画在底部（内容在上）。
	barY := 0.0
	contentY := barH + in.r.NavGap
	if in.props.TabPlacement == "bottom" {
		barY = size.Height - barH
		contentY = 0
	}
	// 官方 line：标签栏底部 1px colorSplit 分隔线（整幅）。
	if !cardType {
		b := r.CardBorder
		rendering.FillRect(pc, 0, barY+barH-1, size.Width, 1, b.R, b.G, b.B, b.A)
	}
	// 标签。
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
		// icon：标签前图标占位方块。
		if it.Icon {
			rendering.FillRect(pc, tx, barY+barH/2-r.TitleFontSize/2, r.TitleFontSize, r.TitleFontSize, col.R, col.G, col.B, col.A*0.7)
			tx += r.TitleFontSize + 4
		}
		in.paintText(pc, it.Label, tx, barY+barH/2-r.TitleFontSize/2, r.TitleFontSize, col)
	}
	// line 类型 ink bar（切页 left/width 滑动；静态=当前标签）。
	if !cardType {
		if ix, iw := in.inkCurrent(); iw > 0 {
			rendering.FillRect(pc, ix, barY+barH-r.InkBarHeight, iw, r.InkBarHeight, r.InkBarColor.R, r.InkBarColor.G, r.InkBarColor.B, r.InkBarColor.A)
		}
	}
	// 内容面板（animated.tabPane 时新旧面板 opacity 交叉）。
	if TabsPaneAnimated(in.props) && in.swechAnimating && in.paneOld != "" {
		e := motionEase(in.swechPhase)
		oldCol := r.ItemColor
		oldCol.A *= 1 - e
		in.paintText(pc, in.paneOld, 0, contentY, in.ctx.Theme.FontSize, oldCol)
		newCol := r.ItemColor
		newCol.A *= e
		in.paintText(pc, in.contentOf(in.active), 0, contentY, in.ctx.Theme.FontSize, newCol)
		return
	}
	for _, it := range in.props.Items {
		if it.Key != in.active {
			continue
		}
		// forceRender/destroyOnHidden：隐藏面板（非 active）本就不画；active 面板画内容。
		_ = it.ForceRender
		_ = in.props.DestroyOnHidden
		if it.Children != "" {
			in.paintText(pc, it.Children, 0, contentY, in.ctx.Theme.FontSize, r.ItemColor)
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
