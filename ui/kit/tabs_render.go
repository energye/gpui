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
	outer    rendering.RenderObject
	tabRects map[string]rendering.Rect
	w, h     float64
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
	gutter := TabsGutter(in.props)
	in.tabRects = map[string]rendering.Rect{}
	x := 0.0
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.r.TitleFontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	cardType := in.props.Type == "card" || in.props.Type == "editable-card"
	padH := 0.0
	if cardType {
		padH = in.r.CardPadH
	}
	// 先量总宽（centered 居中用）。
	totalW := 0.0
	for _, it := range in.props.Items {
		totalW += probe.MeasureWidth(it.Label) + padH*2 + gutter
	}
	if len(in.props.Items) > 0 {
		totalW -= gutter
	}
	if in.props.Centered && totalW < in.width() {
		x = (in.width() - totalW) / 2
	}
	for _, it := range in.props.Items {
		tw := probe.MeasureWidth(it.Label) + padH*2
		// icon：标签前图标占位。
		if it.Icon {
			tw += in.r.TitleFontSize + 4
		}
		// closable：标签后关闭按钮占位。
		if it.Closable {
			tw += in.r.TitleFontSize
		}
		in.tabRects[it.Key] = rendering.Rect{Min: rendering.Point{X: x, Y: 0}, Max: rendering.Point{X: x + tw, Y: barH}}
		x += tw + gutter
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
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.face)
	reg.OnTapAt = in.onTapAt
	in.region = reg
	in.outer = reg
}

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
		tw := in.measure(it.Label, r.TitleFontSize)
		in.paintText(pc, it.Label, tx, barY+barH/2-r.TitleFontSize/2, r.TitleFontSize, col)
		// closable：标签后关闭按钮占位。
		if it.Closable {
			in.paintText(pc, "×", tx+tw+4, barY+barH/2-r.TitleFontSize/2, r.TitleFontSize, col)
		}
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
