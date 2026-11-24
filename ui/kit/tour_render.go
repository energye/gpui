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

// tour_render.go — Tour 实例（打洞遮罩 + 引导卡片）。几何复用 G3
// ComputeTourMaskHole/ComputeTourMaskPanel，主题复用 ResolveTourMask；
// 卡片分区：close / cover / title / description / indicators / actions
// （prev/next）。点击分区路由到 G3 TourMaskInstance 语义（Next/Prev/Close）。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// Tour geometry aligned to antd 6.5.1 tour tokens.
const (
	TourPanelWidth    = 520.0
	TourPanelPad      = 16.0
	TourPanelPadXS    = 8.0
	TourPanelGap      = 12.0
	TourIndicatorSize = 6.0
	TourBtnH          = 32.0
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
	hole       TourMaskHoleRect
	panel      TourMaskPanelRect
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
	in.open = o
	in.host.SetOpen(o)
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

// refresh recomputes geometry and rebuilds the overlay face.
func (in *TourInstance) refresh() {
	step, _ := in.effectiveStep()
	gap := TourMaskGap{OffsetX: in.effectiveGap().OffsetX, OffsetY: in.effectiveGap().OffsetY, Radius: in.effectiveGap().Radius}
	in.hole = ComputeTourMaskHole(step.Target, gap)
	in.panel = ComputeTourMaskPanel(in.props.ViewportW, in.props.ViewportH, in.hole, step.Target, in.effectivePlacement(), ResolveTourMaskZ(TourToMaskProps(in.props)))

	in.computeChrome(step)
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
func (in *TourInstance) computeChrome(step TourStepProps) {
	p := in.panel
	// close (top-right).
	in.closeRect = rendering.Rect{
		Min: rendering.Point{X: p.X + p.W - TourPanelPad - TourCloseBtnSize, Y: p.Y + TourPanelPad},
		Max: rendering.Point{X: p.X + p.W - TourPanelPad, Y: p.Y + TourPanelPad + TourCloseBtnSize},
	}
	// footer buttons (bottom-right).
	prevText, nextLabel := ResolveTourMaskStepButtons(step.PrevButtonProps.Children, step.NextButtonProps.Children, in.current >= len(in.steps)-1, in.props.Locale)
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.ctx.Theme.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	by := p.Y + p.H - TourPanelPad - TourBtnH
	nextW := probe.MeasureWidth(nextLabel) + 24
	nextX := p.X + p.W - TourPanelPad - nextW
	in.nextRect = rendering.Rect{Min: rendering.Point{X: nextX, Y: by}, Max: rendering.Point{X: nextX + nextW, Y: by + TourBtnH}}
	prevW := probe.MeasureWidth(prevText) + 24
	prevX := nextX - TourPanelPadXS - prevW
	in.prevRect = rendering.Rect{Min: rendering.Point{X: prevX, Y: by}, Max: rendering.Point{X: prevX + prevW, Y: by + TourBtnH}}
	// indicators (bottom-left).
	in.indicators = in.indicators[:0]
	ix := p.X + TourPanelPad
	iy := by + (TourBtnH-TourIndicatorSize)/2
	for i := 0; i < len(in.steps); i++ {
		in.indicators = append(in.indicators, rendering.Rect{
			Min: rendering.Point{X: ix, Y: iy},
			Max: rendering.Point{X: ix + TourIndicatorSize, Y: iy + TourIndicatorSize},
		})
		ix += TourIndicatorSize + TourIndicatorSize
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
			in.host.Next() // last step → finish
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
	panel := rendering.Rect{
		Min: rendering.Point{X: in.panel.X, Y: in.panel.Y},
		Max: rendering.Point{X: in.panel.X + in.panel.W, Y: in.panel.Y + in.panel.H},
	}
	if !rectContains(panel, x, y) {
		if in.host.ClickMask() {
			in.open = false
			in.refresh()
		}
	}
}

// paint draws mask-with-hole + panel + chrome.
func (in *TourInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil || !in.open {
		return
	}
	t := in.ctx.Theme
	res := ResolveTourMask(t)
	// mask with hole punched out (even-odd).
	if in.effectiveMask() {
		m := TourMaskMaskColor(t, TourToMaskProps(in.props))
		if !in.holeEmpty() {
			rendering.FillDRRect(pc, 0, 0, size.Width, size.Height, 0,
				in.hole.X, in.hole.Y, in.hole.W, in.hole.H, in.hole.Radius, m.R, m.G, m.B, m.A)
		} else {
			rendering.FillRect(pc, 0, 0, size.Width, size.Height, m.R, m.G, m.B, m.A)
		}
	}
	// panel section.
	p := in.panel
	step, _ := in.effectiveStep()
	panelBg := TourMaskPanelBg(t, in.host)
	textCol := TourMaskPanelText(t, in.host)
	typ := in.effectiveType()
	rendering.FillRoundRect(pc, p.X, p.Y, p.W, p.H, t.RadiusLG, panelBg.R, panelBg.G, panelBg.B, panelBg.A)
	// arrow (small triangle toward the hole).
	if in.effectiveArrow() && !in.holeEmpty() {
		in.paintArrow(pc, panelBg)
	}
	// close icon.
	if in.effectiveCloseIcon() {
		iconCol := res.IndicatorOff
		if typ == TourMaskTypePrimary {
			iconCol = res.PrimaryText
		}
		rendering.StrokeLine(pc, in.closeRect.Min.X+4, in.closeRect.Min.Y+4, in.closeRect.Max.X-4, in.closeRect.Max.Y-4, 1.5, iconCol.R, iconCol.G, iconCol.B, iconCol.A)
		rendering.StrokeLine(pc, in.closeRect.Max.X-4, in.closeRect.Min.Y+4, in.closeRect.Min.X+4, in.closeRect.Max.Y-4, 1.5, iconCol.R, iconCol.G, iconCol.B, iconCol.A)
	}
	// content: title (header) + description.
	y := p.Y + TourPanelPad
	if step.CoverSet && step.Cover {
		coverH := 96.0
		rendering.FillRoundRect(pc, p.X+TourPanelPad, y, p.W-2*TourPanelPad, coverH, t.Radius, t.ColorFillSecondary.R, t.ColorFillSecondary.G, t.ColorFillSecondary.B, t.ColorFillSecondary.A)
		y += coverH + TourPanelPadXS
	}
	if step.Title != "" {
		in.paintText(pc, step.Title, p.X+TourPanelPad, y+10, t.FontSizeLG, textCol, 600)
		y += 24 + TourPanelPadXS
	}
	if step.Description != "" {
		in.paintText(pc, step.Description, p.X+TourPanelPad, y+8, t.FontSize, textCol, 400)
	}
	// indicators (dots).
	indOn, indOff := res.IndicatorOn, res.IndicatorOff
	if typ == TourMaskTypePrimary {
		indOn = res.PrimaryText
		indOff = theme.RGBA(255, 255, 255, 0.15*255)
	}
	for i, rc := range in.indicators {
		c := indOff
		if i == in.current {
			c = indOn
		}
		cx := (rc.Min.X + rc.Max.X) / 2
		cy := (rc.Min.Y + rc.Max.Y) / 2
		rendering.FillCircle(pc, cx, cy, TourIndicatorSize/2, c.R, c.G, c.B, c.A)
	}
	// custom indicatorsRender replaces dots with a text chip.
	if in.props.IndicatorsRender != nil {
		txt := in.props.IndicatorsRender(in.current, len(in.steps))
		if txt != "" {
			in.paintText(pc, txt, p.X+TourPanelPad, in.nextRect.Min.Y+10, t.FontSize, textCol, 400)
		}
	}
	// actions: prev (when past first) + next/finish.
	prevText, nextLabel := ResolveTourMaskStepButtons(step.PrevButtonProps.Children, step.NextButtonProps.Children, in.current >= len(in.steps)-1, in.props.Locale)
	if in.current > 0 {
		if typ == TourMaskTypePrimary {
			rendering.FillRoundRect(pc, in.prevRect.Min.X, in.prevRect.Min.Y, in.prevRect.Max.X-in.prevRect.Min.X, in.prevRect.Max.Y-in.prevRect.Min.Y, t.Radius, 0, 0, 0, 0)
			in.paintButtonText(pc, in.prevRect, prevText, res.PrimaryText)
			rendering.StrokeRoundRect(pc, in.prevRect.Min.X, in.prevRect.Min.Y, in.prevRect.Max.X-in.prevRect.Min.X, in.prevRect.Max.Y-in.prevRect.Min.Y, t.Radius, 1, res.PrimaryText.R, res.PrimaryText.G, res.PrimaryText.B, res.PrimaryText.A*0.4)
		} else {
			in.paintOutlineButton(pc, in.prevRect, prevText, textCol, t.ColorBorder)
		}
	}
	if in.props.ActionsRender != nil {
		if txt := in.props.ActionsRender(in.current, len(in.steps)); txt != "" {
			in.paintButtonText(pc, in.nextRect, txt, res.PrimaryText)
		}
	}
	if typ == TourMaskTypePrimary {
		rendering.FillRoundRect(pc, in.nextRect.Min.X, in.nextRect.Min.Y, in.nextRect.Max.X-in.nextRect.Min.X, in.nextRect.Max.Y-in.nextRect.Min.Y, t.Radius, res.PrimaryText.R, res.PrimaryText.G, res.PrimaryText.B, res.PrimaryText.A)
		in.paintButtonText(pc, in.nextRect, nextLabel, res.PrimaryBg)
	} else {
		rendering.FillRoundRect(pc, in.nextRect.Min.X, in.nextRect.Min.Y, in.nextRect.Max.X-in.nextRect.Min.X, in.nextRect.Max.Y-in.nextRect.Min.Y, t.Radius, t.ColorPrimary.R, t.ColorPrimary.G, t.ColorPrimary.B, t.ColorPrimary.A)
		in.paintButtonText(pc, in.nextRect, nextLabel, theme.Hex("#ffffff"))
	}
}

// paintArrow draws a triangle from the panel edge toward the hole.
func (in *TourInstance) paintArrow(pc *rendering.PaintContext, bg theme.Color) {
	p := in.panel
	cx := in.hole.X + in.hole.W/2
	var ax, ay, bx, by, tx, ty float64
	const s = 8.0
	switch p.Placement {
	case TourMaskPlacementTop, TourMaskPlacementTopLeft, TourMaskPlacementTopRight:
		ax, ay, bx, by, tx, ty = cx-s, p.Y+p.H, cx+s, p.Y+p.H, cx, p.Y+p.H+s
	case TourMaskPlacementLeft, TourMaskPlacementLeftTop, TourMaskPlacementLeftBottom:
		ax, ay, bx, by, tx, ty = p.X+p.W, p.Y+p.H/2-s, p.X+p.W, p.Y+p.H/2+s, p.X+p.W+s, p.Y+p.H/2
	case TourMaskPlacementRight, TourMaskPlacementRightTop, TourMaskPlacementRightBottom:
		ax, ay, bx, by, tx, ty = p.X, p.Y+p.H/2-s, p.X, p.Y+p.H/2+s, p.X-s, p.Y+p.H/2
	default:
		ax, ay, bx, by, tx, ty = cx-s, p.Y, cx+s, p.Y, cx, p.Y-s
	}
	path := rendering.NewPath()
	path.MoveTo(ax, ay)
	path.LineTo(bx, by)
	path.LineTo(tx, ty)
	path.Close()
	rendering.FillPath(pc, path, bg.R, bg.G, bg.B, bg.A)
}

func (in *TourInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color, weight int) {
	if text == "" {
		return
	}
	w := 400
	if weight > 400 {
		w = 600
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: prim.FontWeight(w)}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, x, cy - th/2)
}

func (in *TourInstance) paintButtonText(pc *rendering.PaintContext, rc rendering.Rect, text string, fg theme.Color) {
	if text == "" {
		return
	}
	w := rc.Max.X - rc.Min.X
	h := rc.Max.Y - rc.Min.Y
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.ctx.Theme.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	tw := probe.MeasureWidth(text)
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: in.ctx.Theme.FontSize, Color: fg, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	pc.PaintChildAt(lbl, rc.Min.X + (w-tw)/2, rc.Min.Y + (h-in.ctx.Theme.FontSize*in.ctx.Theme.LineHeight)/2)
}

func (in *TourInstance) paintOutlineButton(pc *rendering.PaintContext, rc rendering.Rect, text string, fg, border theme.Color) {
	w := rc.Max.X - rc.Min.X
	h := rc.Max.Y - rc.Min.Y
	rendering.StrokeRoundRect(pc, rc.Min.X, rc.Min.Y, w, h, in.ctx.Theme.Radius, 1, border.R, border.G, border.B, border.A)
	in.paintButtonText(pc, rc, text, fg)
}

func (in *TourInstance) holeEmpty() bool {
	return in.hole.W <= 0 || in.hole.H <= 0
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
	in.steps = append([]TourStepProps(nil), p.Steps...)
	if p.OpenSet {
		in.open = p.Open
	}
	if p.CurrentSet {
		in.current = p.Current
	}
	in.host.Update(in.ctx, TourToMaskProps(p))
	in.host.SetSteps(TourStepsToMask(p.Steps))
	in.refresh()
}
