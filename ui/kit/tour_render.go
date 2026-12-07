//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// tour_render.go — Tour 实例（打洞遮罩 + 引导卡片）。几何复用 G3
// ComputeTourMaskHole + ComputeTourPanelFit（内容定宽、最大 520）；
// 卡片分区：close / cover / header(title) / description / footer(indicators+actions)。
// 点击分区路由到 G3 TourMaskInstance 语义（Next/Prev/Close）。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// Tour geometry defaults aligned to antd 6.5.1 tour tokens.
const (
	TourPanelWidth    = 520.0
	TourPanelPad      = 16.0
	TourPanelPadXS    = 8.0
	TourPanelGap      = 12.0
	TourIndicatorSize = 6.0
	TourCloseBtnSize  = 22.0 // fontSize * lineHeight (14 * 1.5714 ≈ 22)
)

// TourInstance owns one mounted Tour render tree.
type TourInstance struct {
	props      TourProps
	steps      []TourStepProps
	ctx        ScopeCtx
	host       *TourMaskInstance
	open       bool
	current    int
	chrome     TourChrome
	hole       TourMaskHoleRect
	panel      TourMaskPanelRect
	// 官方 placeholder-animated：洞口 SVG rect 的 x/y/width/height/rx 走
	// `transition: all motionDurationSlow`（CSS 默认 ease）。
	shownHole  TourMaskHoleRect
	holeFrom   TourMaskHoleRect
	holeT      float64
	holeAnim   bool
	holeInit   bool
	motionOn   bool
	onMotionStart func()
	descLines  []string
	headerH    float64
	footerH    float64
	rowH       float64
	region     *behavior.InteractiveRegion
	face       *rendering.RenderBox
	outer      rendering.RenderObject
	closeRect  rendering.Rect
	prevRect   rendering.Rect
	nextRect   rendering.Rect
	indicators []rendering.Rect
}

// BuildTour constructs one Tour render subtree.
func BuildTour(ctx ScopeCtx, p TourProps) *TourInstance {
	c := ctx.Normalize()
	in := &TourInstance{props: p, steps: append([]TourStepProps(nil), p.Steps...), ctx: c}
	in.host = BuildTourMask(c, TourToMaskProps(p), TourStepsToMask(p.Steps))
	in.open = p.Open
	if p.CurrentSet {
		in.current = p.Current
	} else {
		in.current = 0
	}
	in.host.SetOnChange(func(cur int) {
		in.current = cur
		if p.OnChange != nil {
			p.OnChange(cur)
		}
	})
	in.host.SetOnClose(func() {
		in.open = false
		if p.OnClose != nil {
			p.OnClose()
		}
	})
	in.host.SetOnFinish(func() {
		in.open = false
		if p.OnFinish != nil {
			p.OnFinish()
		}
	})
	in.refresh()
	return in
}

// IsOpen reports whether the tour shows.
func (in *TourInstance) IsOpen() bool { return in.open }

// SetOpen flips the tour visibility.
func (in *TourInstance) SetOpen(o bool) {
	was := in.open
	in.open = o
	in.host.SetOpen(o)
	if o && !was {
		in.holeInit = false // 官方重开是新 SVG rect：瞬现不播 transition
	}
	in.refresh()
}

// SetCurrent drives the visible step.
func (in *TourInstance) SetCurrent(cur int) {
	in.current = cur
	in.host.SetCurrent(cur)
	in.refresh()
}

// Current reports the visible step index.
func (in *TourInstance) Current() int { return in.current }

// PanelRect reports panel geometry (facts).
func (in *TourInstance) PanelRect() TourMaskPanelRect { return in.panel }

// HoleRect reports the highlight hole geometry (facts).
func (in *TourInstance) HoleRect() TourMaskHoleRect { return in.hole }

// StepCount reports total steps.
func (in *TourInstance) StepCount() int { return len(in.steps) }

// HeaderHeight reports the header band height (facts).
func (in *TourInstance) HeaderHeight() float64 { return in.headerH }

// FooterHeight reports the footer band height (facts).
func (in *TourInstance) FooterHeight() float64 { return in.footerH }

// effectiveStep returns the visible step and whether one exists.
func (in *TourInstance) effectiveStep() (TourStepProps, bool) {
	if len(in.steps) == 0 {
		return TourStepProps{}, false
	}
	if in.current < 0 || in.current >= len(in.steps) {
		return in.steps[len(in.steps)-1], true
	}
	return in.steps[in.current], true
}

// effectivePlacement resolves step placement over host placement.
func (in *TourInstance) effectivePlacement() TourMaskPlacement {
	if s, ok := in.effectiveStep(); ok && s.PlacementSet {
		return TourMaskPlacement(s.Placement)
	}
	if in.props.PlacementSet {
		return TourMaskPlacement(in.props.Placement)
	}
	return TourMaskPlacementBottom
}

// effectiveType resolves step type over host type.
func (in *TourInstance) effectiveType() TourMaskType {
	if s, ok := in.effectiveStep(); ok && s.TypeSet {
		return TourMaskType(s.Type)
	}
	if in.props.Type != "" {
		return TourMaskType(in.props.Type)
	}
	return TourMaskTypeDefault
}

// effectiveMask resolves step mask over host mask.
func (in *TourInstance) effectiveMask() bool {
	if s, ok := in.effectiveStep(); ok && s.MaskSet {
		return s.Mask
	}
	if in.props.MaskSet {
		return in.props.Mask
	}
	return true
}

// effectiveArrow resolves step arrow over host arrow.
func (in *TourInstance) effectiveArrow() bool {
	if s, ok := in.effectiveStep(); ok && s.ArrowSet {
		return s.Arrow
	}
	if in.props.ArrowSet {
		return in.props.Arrow
	}
	return true
}

// effectiveCloseIcon resolves step closeIcon over host closeIcon.
func (in *TourInstance) effectiveCloseIcon() bool {
	if s, ok := in.effectiveStep(); ok && s.CloseIconSet {
		return s.CloseIcon
	}
	if in.props.CloseIconSet {
		return in.props.CloseIcon
	}
	return true
}

// effectiveGap resolves host gap (steps carry no gap in official API).
func (in *TourInstance) effectiveGap() TourGap {
	if in.props.GapSet {
		return in.props.Gap
	}
	return DefaultTourGap()
}

func (in *TourInstance) measure(text string, size float64, weight int) float64 {
	return measureKitText(in.ctx, text, size, weight)
}

// measurePanel resolves the content-driven panel size.
func (in *TourInstance) measurePanel(step TourStepProps, prevText, nextText string) (float64, float64) {
	ch := in.chrome
	contentW := in.measure(step.Title, ch.TitleFont, 600) + ch.CloseSize
	if d := in.measure(step.Description, ch.DescFont, 400); d > contentW {
		contentW = d
	}
	indW := float64(len(in.steps))*ch.Indicator + float64(maxInt(len(in.steps)-1, 0))*ch.IndicatorGap
	actW := in.measure(nextText, ch.BtnFont, 400) + ch.BtnPad*2
	if in.current > 0 {
		actW += ch.BtnGap + in.measure(prevText, ch.BtnFont, 400) + ch.BtnPad*2
	}
	if f := indW + ch.BtnGap + actW; f > contentW {
		contentW = f
	}
	w := contentW + ch.Pad*2
	if w > ch.MaxWidth {
		w = ch.MaxWidth
	}
	if w < ch.CloseSize+ch.Pad*2+8 {
		w = ch.CloseSize + ch.Pad*2 + 8
	}

	headerH := ch.Pad + ch.PadXS + ch.DescLine
	innerW := w - ch.Pad*2
	in.descLines = wrapNotificationText(func(s string, size float64, weight int) float64 { return in.measure(s, size, weight) }, step.Description, innerW, ch.DescFont, 400)
	descH := float64(len(in.descLines)) * ch.DescLine
	rowH := ch.BtnH
	if ch.DescLine+2 > rowH {
		rowH = ch.DescLine + 2
	}
	in.rowH = rowH
	in.headerH = headerH
	in.footerH = ch.PadXS + rowH + ch.Pad
	h := headerH + descH + in.footerH
	if step.CoverSet && step.Cover {
		h += 96
	}
	return w, h
}

// syncHoleMotion seeds or starts the official placeholder transition.
func (in *TourInstance) syncHoleMotion() {
	if !in.open || !in.motionOn {
		in.shownHole = in.hole
		in.holeInit = true
		in.holeAnim = false
		return
	}
	if !in.holeInit {
		in.shownHole = in.hole
		in.holeInit = true
		in.holeAnim = false
		return
	}
	if tourHoleEqual(in.shownHole, in.hole) {
		in.holeAnim = false
		return
	}
	in.holeFrom = in.shownHole
	in.holeT = 0
	in.holeAnim = true
	if in.onMotionStart != nil {
		in.onMotionStart()
	}
}

func tourHoleEqual(a, b TourMaskHoleRect) bool {
	return a.X == b.X && a.Y == b.Y && a.W == b.W && a.H == b.H && a.Radius == b.Radius
}

func tourLerp(a, b, t float64) float64 { return a + (b-a)*t }

// motionRunning reports the hole transition ticker state.
func (in *TourInstance) motionRunning() bool { return in.holeAnim }

// advanceMotion steps the hole transition (motionDurationSlow=0.3s, CSS ease).
func (in *TourInstance) advanceMotion(dt float64) bool {
	if !in.holeAnim {
		return false
	}
	in.holeT += dt / 0.3
	if in.holeT >= 1 {
		in.holeT = 1
		in.holeAnim = false
		in.shownHole = in.hole
	} else {
		e := motionEase(in.holeT)
		in.shownHole = TourMaskHoleRect{
			X:      tourLerp(in.holeFrom.X, in.hole.X, e),
			Y:      tourLerp(in.holeFrom.Y, in.hole.Y, e),
			W:      tourLerp(in.holeFrom.W, in.hole.W, e),
			H:      tourLerp(in.holeFrom.H, in.hole.H, e),
			Radius: tourLerp(in.holeFrom.Radius, in.hole.Radius, e),
		}
	}
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
	return in.holeAnim
}

// refresh recomputes geometry and rebuilds the overlay face.
func (in *TourInstance) refresh() {
	in.chrome = ResolveTourChrome(in.ctx.Theme)
	step, _ := in.effectiveStep()
	in.motionOn = in.ctx.Motion.MotionEnabled() && !in.ctx.Motion.ReducedMotion
	gap := TourMaskGap{OffsetX: in.effectiveGap().OffsetX, OffsetY: in.effectiveGap().OffsetY, Radius: in.effectiveGap().Radius}
	in.hole = ComputeTourMaskHole(step.Target, gap)
	in.syncHoleMotion()
	prevText, nextText := ResolveTourMaskStepButtons(step.PrevButtonProps.Children, step.NextButtonProps.Children, in.current >= len(in.steps)-1, in.props.Locale)
	w, h := in.measurePanel(step, prevText, nextText)
	in.panel = ComputeTourPanelFit(in.props.ViewportW, in.props.ViewportH, in.hole, step.Target, in.effectivePlacement(), ResolveTourMaskZ(TourToMaskProps(in.props)), w, h, in.chrome.PanelGap)

	in.computeChrome(step, prevText, nextText)
	in.face = prim.NewCustomPaint(in.props.ViewportW, in.props.ViewportH, in.paint, true, nil)
	in.face.SetDebugName("tour-" + in.props.TrackID)
	outer := rendering.RenderObject(in.face)
	if in.open {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.face)
		reg.OnTapAt = in.onTapAt
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// computeChrome lays out close/indicators/actions rects inside the panel.
func (in *TourInstance) computeChrome(step TourStepProps, prevText, nextText string) {
	ch := in.chrome
	p := in.panel
	in.closeRect = rectXYWH(p.X+p.W-ch.Pad-ch.CloseSize, p.Y+ch.Pad, ch.CloseSize, ch.CloseSize)

	footerTop := p.Y + p.H - in.footerH
	rowY := footerTop + ch.PadXS
	in.nextRect = rendering.Rect{}
	nextW := in.measure(nextText, ch.BtnFont, 400) + ch.BtnPad*2
	nextX := p.X + p.W - ch.Pad - nextW
	in.nextRect = rectXYWH(nextX, rowY, nextW, ch.BtnH)
	in.prevRect = rendering.Rect{}
	if in.current > 0 {
		prevW := in.measure(prevText, ch.BtnFont, 400) + ch.BtnPad*2
		in.prevRect = rectXYWH(nextX-ch.BtnGap-prevW, rowY, prevW, ch.BtnH)
	}
	in.indicators = in.indicators[:0]
	ix := p.X + ch.Pad
	iy := rowY + (in.rowH-ch.Indicator)/2
	for i := 0; i < len(in.steps); i++ {
		in.indicators = append(in.indicators, rectXYWH(ix, iy, ch.Indicator, ch.Indicator))
		ix += ch.Indicator + ch.IndicatorGap
	}
}

// onTapAt routes close/prev/next/indicator/mask clicks through the G3 host.
func (in *TourInstance) onTapAt(x, y float64) {
	if rectContains(in.closeRect, x, y) && in.effectiveCloseIcon() {
		in.open = false
		in.host.Close()
		return
	}
	if rectContains(in.nextRect, x, y) {
		if in.current >= len(in.steps)-1 {
			if s, ok := in.effectiveStep(); ok && s.NextButtonProps.OnClick != nil {
				s.NextButtonProps.OnClick()
			}
			in.open = false
			in.host.Next()
		} else {
			if s, ok := in.effectiveStep(); ok && s.NextButtonProps.OnClick != nil {
				s.NextButtonProps.OnClick()
			}
			in.host.Next()
			in.current = in.host.Current()
		}
		in.refresh()
		return
	}
	if rectContains(in.prevRect, x, y) && in.current > 0 {
		if s, ok := in.effectiveStep(); ok && s.PrevButtonProps.OnClick != nil {
			s.PrevButtonProps.OnClick()
		}
		in.host.Prev()
		in.current = in.host.Current()
		in.refresh()
		return
	}
	for i, rc := range in.indicators {
		if rectContains(rc, x, y) {
			if i == in.current {
				return
			}
			in.host.SetCurrent(i)
			in.current = i
			in.refresh()
			return
		}
	}
	// mask click: hole passes through when interaction enabled; outside hole closes.
	if in.host.ClickHole(x, y) {
		return
	}
	panel := rectXYWH(in.panel.X, in.panel.Y, in.panel.W, in.panel.H)
	if !rectContains(panel, x, y) {
		if in.host.ClickMask() {
			in.open = false
			in.refresh()
		}
	}
}

func (in *TourInstance) holeEmpty() bool {
	return in.hole.W <= 0 || in.hole.H <= 0
}

// paint draws mask-with-hole + panel + chrome.
func (in *TourInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil || !in.open {
		return
	}
	ch := in.chrome
	res := ResolveTourMask(in.ctx.Theme)
	if in.effectiveMask() {
		m := TourMaskMaskColor(in.ctx.Theme, TourToMaskProps(in.props))
		if !in.holeEmpty() {
			h := in.shownHole
			rendering.FillDRRect(pc, 0, 0, size.Width, size.Height, 0,
				h.X, h.Y, h.W, h.H, h.Radius, m.R, m.G, m.B, m.A)
		} else {
			rendering.FillRect(pc, 0, 0, size.Width, size.Height, m.R, m.G, m.B, m.A)
		}
	}
	p := in.panel
	step, _ := in.effectiveStep()
	typ := in.effectiveType()
	sectionBg := ch.Bg
	textCol := ch.Text
	indOn, indOff := ch.IndicatorOn, ch.IndicatorOff
	if typ == TourMaskTypePrimary {
		sectionBg = ch.Primary
		textCol = ch.OnPrimary
		indOn = ch.OnPrimary
		indOff = theme.RGBA(255, 255, 255, 0.15*255)
	}
	rendering.FillRoundRect(pc, p.X, p.Y, p.W, p.H, ch.Radius, sectionBg.R, sectionBg.G, sectionBg.B, sectionBg.A)
	if in.effectiveArrow() && !in.holeEmpty() {
		in.paintArrow(pc, sectionBg, ch)
	}
	if in.effectiveCloseIcon() {
		iconCol := ch.IndicatorOff
		if typ == TourMaskTypePrimary {
			iconCol = ch.OnPrimary
		} else {
			iconCol = res.IndicatorOff
		}
		cx := (in.closeRect.Min.X + in.closeRect.Max.X) / 2
		cy := (in.closeRect.Min.Y + in.closeRect.Max.Y) / 2
		half := ch.CloseSize * 0.3
		rendering.StrokeLine(pc, cx-half, cy-half, cx+half, cy+half, 1, iconCol.R, iconCol.G, iconCol.B, iconCol.A)
		rendering.StrokeLine(pc, cx+half, cy-half, cx-half, cy+half, 1, iconCol.R, iconCol.G, iconCol.B, iconCol.A)
	}
	// cover placeholder band (official cover is a custom node; DIFF).
	y := p.Y
	if step.CoverSet && step.Cover {
		coverPadTop := ch.Pad + ch.CloseSize + ch.PadXS
		rendering.FillRoundRect(pc, p.X+ch.Pad, y+coverPadTop, p.W-2*ch.Pad, 96, ch.Radius, in.ctx.Theme.ColorFillSecondary.R, in.ctx.Theme.ColorFillSecondary.G, in.ctx.Theme.ColorFillSecondary.B, in.ctx.Theme.ColorFillSecondary.A)
		y += 96
	}
	// header (title).
	in.paintText(pc, step.Title, p.X+ch.Pad, y+ch.Pad+(ch.DescLine-ch.TitleFont*in.ctx.Theme.LineHeight)/2, ch.TitleFont, ch.DescLine, textCol, 600)
	y += in.headerH
	// description.
	for i, line := range in.descLines {
		in.paintText(pc, line, p.X+ch.Pad, y+float64(i)*ch.DescLine+(ch.DescLine-ch.DescFont*in.ctx.Theme.LineHeight)/2, ch.DescFont, ch.DescLine, textCol, 400)
	}
	// indicators.
	for i, rc := range in.indicators {
		c := indOff
		if i == in.current {
			c = indOn
		}
		rendering.FillCircle(pc, (rc.Min.X+rc.Max.X)/2, (rc.Min.Y+rc.Max.Y)/2, ch.Indicator/2, c.R, c.G, c.B, c.A)
	}
	if in.props.IndicatorsRender != nil {
		if txt := in.props.IndicatorsRender(in.current, len(in.steps)); txt != "" {
			in.paintText(pc, txt, p.X+ch.Pad, in.nextRect.Min.Y+(in.rowH-ch.BtnFont*in.ctx.Theme.LineHeight)/2, ch.BtnFont, ch.BtnFont*in.ctx.Theme.LineHeight, textCol, 400)
		}
	}
	// actions: prev (when past first) + next/finish.
	prevText, nextLabel := ResolveTourMaskStepButtons(step.PrevButtonProps.Children, step.NextButtonProps.Children, in.current >= len(in.steps)-1, in.props.Locale)
	if in.current > 0 {
		in.paintButton(pc, in.prevRect, prevText, textCol, theme.RGBA(0, 0, 0, 0), in.ctx.Theme.ColorBorder, ch)
	}
	if in.props.ActionsRender != nil {
		if txt := in.props.ActionsRender(in.current, len(in.steps)); txt != "" {
			in.paintButton(pc, in.nextRect, txt, ch.OnPrimary, ch.Primary, ch.Primary, ch)
			return
		}
	}
	in.paintButton(pc, in.nextRect, nextLabel, ch.OnPrimary, ch.Primary, ch.Primary, ch)
}

// paintArrow draws the official 16×16 diamond half-overlapping the panel edge.
func (in *TourInstance) paintArrow(pc *rendering.PaintContext, bg theme.Color, ch TourChrome) {
	p := in.panel
	half := ch.ArrowSize / 2
	cx := in.hole.X + in.hole.W/2
	var ax, ay, bx, by, tx, ty float64
	switch p.Placement {
	case TourMaskPlacementTop, TourMaskPlacementTopLeft, TourMaskPlacementTopRight:
		ax, ay, bx, by, tx, ty = cx, p.Y+p.H-half, cx-half, p.Y+p.H, cx+half, p.Y+p.H
	case TourMaskPlacementLeft, TourMaskPlacementLeftTop, TourMaskPlacementLeftBottom:
		ax, ay, bx, by, tx, ty = p.X+p.W-half, p.Y+p.H/2, p.X+p.W, p.Y+p.H/2-half, p.X+p.W, p.Y+p.H/2+half
	case TourMaskPlacementRight, TourMaskPlacementRightTop, TourMaskPlacementRightBottom:
		ax, ay, bx, by, tx, ty = p.X+half, p.Y+p.H/2, p.X, p.Y+p.H/2-half, p.X, p.Y+p.H/2+half
	default:
		ax, ay, bx, by, tx, ty = cx, p.Y+half, cx-half, p.Y, cx+half, p.Y
	}
	path := rendering.NewPath()
	path.MoveTo(ax, ay)
	path.LineTo(bx, by)
	path.LineTo(tx, ty)
	path.Close()
	rendering.FillPath(pc, path, bg.R, bg.G, bg.B, bg.A)
}

func (in *TourInstance) paintText(pc *rendering.PaintContext, text string, x, y, fontSize, lineHeight float64, col theme.Color, weight int) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: prim.FontWeight(weight)}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	pc.PaintChildAt(lbl, x, y)
}

func (in *TourInstance) paintButton(pc *rendering.PaintContext, rc rendering.Rect, text string, fg, bg, border theme.Color, ch TourChrome) {
	w := rc.Max.X - rc.Min.X
	h := rc.Max.Y - rc.Min.Y
	if w <= 0 || h <= 0 {
		return
	}
	if bg.A > 0 {
		rendering.FillRoundRect(pc, rc.Min.X, rc.Min.Y, w, h, ch.BtnRadius, bg.R, bg.G, bg.B, bg.A)
	}
	if border.A > 0 && border != bg {
		rendering.StrokeRectBorder(pc, rc.Min.X, rc.Min.Y, w, h, ch.BtnRadius, 1, border.R, border.G, border.B, border.A)
	}
	tw := in.measure(text, ch.BtnFont, 400)
	lineH := ch.BtnFont * in.ctx.Theme.LineHeight
	in.paintText(pc, text, rc.Min.X+(w-tw)/2, rc.Min.Y+(h-lineH)/2, ch.BtnFont, lineH, fg, 400)
}

// Outer returns the overlay render root.
func (in *TourInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// updateProps swaps props and refreshes.
func (in *TourInstance) updateProps(p TourProps) {
	in.props = p
	in.steps = append(in.steps[:0], p.Steps...)
	if p.OpenSet {
		in.open = p.Open
	}
	if p.CurrentSet {
		in.current = p.Current
	}
	in.refresh()
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
