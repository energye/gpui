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

// rate_render.go — Rate 实例模式（Switch 同款：region 五态机 + 分层 opacity
// 活态——empty=bg 层 / full=active 层 / half=bg 层+左半 clip active 层，
// toggle 零重建；hover 星预览/scale 动效挂账 DIFF）。

import (
	"math"

	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// rateStarFace is one star's three-layer faces（bg/active/clip-active）.
type rateStarFace struct {
	bg                                  *rendering.RenderOpacity // 空星层（starBg 色）
	active                              *rendering.RenderOpacity // 满星层（starColor 色）
	halfAct                             *rendering.RenderOpacity // 左半 clip 层（allowHalf；nil=整星）
	scale                               *rendering.RenderTransform
	scaleStart, scaleTarget, scalePhase float64
}

// RateInstance owns one mounted Rate render tree.
type RateInstance struct {
	props   RateProps
	ctx     ScopeCtx
	r       ResolvedRate
	value   float64 // 非受控活值（受控时读 props.Value）
	stars   []rateStarFace
	region  *behavior.InteractiveRegion
	tracked *rendering.RenderBox
	outer   rendering.RenderObject
	// hover 星预览 + 1.1 缩放（官方 :hover transform，motionDurationMid）。
	hoverVal      float64
	onMotionStart func()
	// tooltip 浮层（F4 PopupHost；按星文本）。
	popups               *PopupRegistry
	popupID              string
	tipFace              *rendering.RenderBox
	tipText              string
	tipW                 float64
	tipH                 float64
	tooltipStar          int
	viewportW, viewportH float64
}

// BuildRate constructs one rate render subtree.
func BuildRate(ctx ScopeCtx, p RateProps) *RateInstance {
	c := ctx.Normalize()
	in := &RateInstance{props: p, ctx: c, r: ResolveRate(c.Theme, p), tooltipStar: -1, popupID: "rate-tip-" + p.TrackID}
	in.value = p.DefaultValue
	in.refresh()
	return in
}

// Value reports the live value face.
func (in *RateInstance) Value() float64 {
	if in.props.ValueSet {
		return in.props.Value
	}
	return in.value
}

// refresh rebuilds all paint surfaces（根链身份稳定：三层 opacity 活态翻转）.
func (in *RateInstance) refresh() {
	p := in.props
	r := in.r
	canvas := rendering.NewAbsoluteBox(r.Width, r.Height)
	in.stars = make([]rateStarFace, 0, r.Count)
	pitch := r.StarSize + r.Gap
	in.hoverVal = 0
	for i := 0; i < r.Count; i++ {
		face := in.buildStar(i)
		sx := float64(i) * pitch
		if in.rtl() {
			sx = r.Width - r.StarSize - float64(i)*pitch
		}
		box := rendering.NewAbsoluteBox(r.StarSize, r.StarSize)
		box.Place(face.bg, 0, 0)
		box.Place(face.active, 0, 0)
		if face.halfAct != nil {
			box.Place(face.halfAct, 0, 0)
		}
		tr := prim.NewTransformed(0, 1, 1, box)
		tr.FixedWidth, tr.FixedHeight = r.StarSize, r.StarSize
		face.scale = tr
		face.scaleStart, face.scaleTarget, face.scalePhase = 1, 1, 1
		canvas.Place(tr, sx, 0)
		in.stars = append(in.stars, face)
	}
	in.tracked = prim.NewCustomPaint(r.Width, r.Height, func(pc *rendering.PaintContext, size rendering.Size) {}, true, canvas)
	in.tracked.SetDebugName("rate-track-" + p.TrackID)

	outer := rendering.RenderObject(in.tracked)
	if !p.Disabled {
		in.region = behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Label: p.TrackID, Disabled: false, Focusable: true, OnHoverPoint: in.onHoverPoint,
		}, in.tracked)
		in.region.SetDebugName("rate-" + p.TrackID)
		in.region.OnTap = in.toggle
		in.region.OnStateChange = func() {
			if !in.region.States().Has(scope.StateHover) {
				in.clearHover()
			}
		}
		outer = in.region
		if node := in.FocusNode(); node != nil {
			node.TabIndex = 0
			node.OnKey = in.keyDown
			node.OnActivate = nil
		}
	}
	in.outer = outer
	in.syncFaces()
}

// buildStar builds one star's three layers（icon glyph 或文本面）.
func (in *RateInstance) buildStar(index int) rateStarFace {
	r := in.r
	iconName := r.CharacterIcon
	text := r.CharacterText
	if v, ok := r.CharacterIconsByIndex[index]; ok {
		iconName = v
		text = ""
	}
	if v, ok := r.CharacterTextsByIndex[index]; ok {
		text = v
		iconName = ""
	}
	size := r.StarSize
	buildGlyph := func(c theme.Color) rendering.RenderObject {
		if iconName != "" {
			ip := IconProps{Name: iconName, Variant: "filled"}
			ip.Size, ip.SizeSet = size, true
			ip.Color, ip.ColorSet = colorString(c), true
			return BuildIconBox(in.ctx, ip, size, "rate-star").Outer
		}
		lb := prim.NewLabel(prim.LabelProps{
			Text:  text,
			Style: prim.TextStyle{FontSize: size, Color: c, HasColor: true, Weight: 400, LineMult: 1},
			Seed:  in.ctx.Theme,
			Face:  in.ctx.Face,
		})
		lb.SetDebugName("rate-char")
		return lb
	}
	opacityNode := func(child rendering.RenderObject) *rendering.RenderOpacity {
		op := prim.NewOpacity(1, child)
		op.FixedWidth, op.FixedHeight = size, size
		return op
	}
	face := rateStarFace{
		bg:     opacityNode(buildGlyph(r.StarBg)),
		active: opacityNode(buildGlyph(r.StarColor)),
	}
	face.bg.SetDebugName("rate-star-bg")
	face.active.SetDebugName("rate-star-active")
	if in.props.AllowHalf {
		clip := rendering.NewRenderClipRRect(face.active)
		clip.FixedWidth, clip.FixedHeight = size/2, size
		half := prim.NewOpacity(1, clip)
		half.FixedWidth, half.FixedHeight = size/2, size
		half.SetDebugName("rate-star-half")
		face.halfAct = half
	}
	return face
}

// syncFaces flips the three-layer opacities per live value（零重建）.
func (in *RateInstance) syncFaces() {
	v := in.displayValue()
	for i, face := range in.stars {
		full := v >= float64(i+1)
		half := !full && in.props.AllowHalf && v >= float64(i)+0.5
		face.bg.SetOpacity(boolOpacity(!full))
		face.bg.MarkNeedsPaint()
		face.active.SetOpacity(boolOpacity(full))
		face.active.MarkNeedsPaint()
		if face.halfAct != nil {
			face.halfAct.SetOpacity(boolOpacity(half))
			face.halfAct.MarkNeedsPaint()
		}
	}
}

// displayValue is the hover preview when present, else the live value.
func (in *RateInstance) displayValue() float64 {
	if in.hoverVal > 0 {
		return in.hoverVal
	}
	return in.Value()
}

// onHoverPoint previews stars under the pointer and scales the hovered star
// 1.1（官方 :hover transform，motionDurationMid）。
func (in *RateInstance) onHoverPoint(x, y float64) {
	if x < 0 || y < 0 || x >= in.r.Width || y >= in.r.Height {
		in.clearHover()
		return
	}
	if in.rtl() {
		x = in.r.Width - x
	}
	val := in.r.RateStarStep(x, in.props.AllowHalf)
	if val == in.hoverVal {
		return
	}
	in.hoverVal = val
	in.applyHoverScale()
	in.syncFaces()
	in.updateTooltip(x, y)
	if in.props.OnHoverChange != nil {
		in.props.OnHoverChange(val)
	}
}

// clearHover resets the preview and all star scales to 1.
func (in *RateInstance) clearHover() {
	if in.hoverVal == 0 {
		return
	}
	in.hoverVal = 0
	in.applyHoverScale()
	in.syncFaces()
	in.clearTooltip()
	if in.props.OnHoverChange != nil {
		in.props.OnHoverChange(0)
	}
}

// applyHoverScale targets 1.1 on the hovered star and 1 elsewhere.
func (in *RateInstance) applyHoverScale() {
	idx := -1
	if in.hoverVal > 0 {
		idx = int(math.Ceil(in.hoverVal)) - 1
	}
	for i := range in.stars {
		target := 1.0
		if i == idx {
			target = 1.1
		}
		f := &in.stars[i]
		if f.scale == nil || f.scaleTarget == target {
			continue
		}
		if !in.rateMotionOn() {
			f.scaleStart, f.scaleTarget, f.scalePhase = target, target, 1
			f.scale.SetScale(target, target)
			continue
		}
		cur := rateScaleAt(*f)
		f.scaleStart, f.scaleTarget, f.scalePhase = cur, target, 0
		f.scale.SetScale(cur, cur)
	}
	if in.onMotionStart != nil && in.rateMotionOn() && in.motionRunning() {
		in.onMotionStart()
	}
}

func rateScaleAt(f rateStarFace) float64 {
	if f.scalePhase >= 1 {
		return f.scaleTarget
	}
	return f.scaleStart + (f.scaleTarget-f.scaleStart)*motionEase(f.scalePhase)
}

func (in *RateInstance) rateMotionOn() bool {
	return in.ctx.Motion.MotionEnabled() && !in.ctx.Motion.ReducedMotion
}

// motionRunning reports an active star scale transition.
func (in *RateInstance) motionRunning() bool {
	for _, f := range in.stars {
		if f.scalePhase < 1 {
			return true
		}
	}
	return false
}

// advanceMotion steps star scale transitions（motionDurationMid）。
func (in *RateInstance) advanceMotion(dt float64) bool {
	dur := motionSeconds(in.ctx.Theme.MotionDurationMid)
	if dur <= 0 {
		dur = 0.2
	}
	step := dt / dur
	for i := range in.stars {
		f := &in.stars[i]
		if f.scalePhase >= 1 || f.scale == nil {
			continue
		}
		f.scalePhase += step
		if f.scalePhase >= 1 {
			f.scalePhase = 1
		}
		cur := rateScaleAt(*f)
		f.scale.SetScale(cur, cur)
	}
	return in.motionRunning()
}

// rtl reports the inline base direction.
func (in *RateInstance) rtl() bool { return in.ctx.Dir == ScopeDirRTL }

// FocusNode exposes the keyboard focus node.
func (in *RateInstance) FocusNode() *focus.FocusNode {
	if in == nil || in.region == nil {
		return nil
	}
	return in.region.Ctl().FocusNode()
}

// keyDown steps the rating with arrows（Home/End 端点；官方 rc-rate 键盘语义）.
func (in *RateInstance) keyDown(e focus.KeyEvent) bool {
	if in == nil || !e.Pressed || in.props.Disabled || !RateKeyboardEnabled(in.props) {
		return false
	}
	if in.props.OnKeyDown != nil {
		in.props.OnKeyDown(RateKeyEvent{KeyCode: e.KeyCode, Rune: e.Rune, Shift: e.Shift})
	}
	step := 1.0
	if in.props.AllowHalf {
		step = 0.5
	}
	next := in.Value()
	switch e.KeyCode {
	case 0xFF51, 0xFF54: // Left / Down
		next -= step
	case 0xFF53, 0xFF52: // Right / Up
		next += step
	case 0xFF50: // Home
		next = 0
	case 0xFF57: // End
		next = float64(in.r.Count)
	default:
		return false
	}
	if next < 0 {
		next = 0
	}
	if next > float64(in.r.Count) {
		next = float64(in.r.Count)
	}
	next = math.Round(next*2) / 2
	in.setValue(next)
	return true
}

// toggle selects from the tap point（OnTapAt 通道：region 命中点 →
// RateStarStep 半区/整星解析；allowClear 点击已选值清零——rc-rate 语义）.
func (in *RateInstance) toggle() {
	if in.region == nil {
		return
	}
	x, _ := in.region.HitPoint()
	if x < 0 {
		return
	}
	if in.rtl() {
		x = in.r.Width - x
	}
	next := in.r.RateStarStep(x, in.props.AllowHalf)
	clear := true
	if !in.props.AllowClearSet || in.props.AllowClear {
		clear = true
	} else {
		clear = false
	}
	if clear && next == in.Value() {
		next = 0
	}
	in.setValue(next)
}

func (in *RateInstance) setValue(next float64) {
	if !in.props.ValueSet {
		in.value = next
	}
	if in.props.OnChange != nil {
		in.props.OnChange(next)
	}
	in.syncFaces()
}

// SetWindow wires the popup registry/viewport for per-star tooltips.
func (in *RateInstance) SetWindow(w *Window) {
	if w == nil {
		return
	}
	in.popups = w.Popups()
	if a, b := w.Size(); a > 0 && b > 0 {
		in.viewportW, in.viewportH = float64(a), float64(b)
	}
}

// updateTooltip opens the matching tooltip for the hovered star.
func (in *RateInstance) updateTooltip(x, y float64) {
	idx := int(math.Ceil(in.hoverVal)) - 1
	if idx < 0 || idx >= len(in.props.Tooltips) || in.props.Tooltips[idx] == "" {
		in.clearTooltip()
		return
	}
	in.tooltipStar = idx
	in.tipText = in.props.Tooltips[idx]
	in.buildTipFace()
	in.syncTooltip()
}

func (in *RateInstance) buildTipFace() {
	if in.tipText == "" {
		in.tipFace = nil
		return
	}
	tt := ResolveTooltip(in.ctx.Theme, TooltipProps{})
	lbl := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: tt.FontSize, Color: tt.Fg, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	in.tipW = lbl.MeasureWidth(in.tipText) + tt.PadH*2
	in.tipH = tt.FontSize*in.ctx.Theme.LineHeight + tt.PadV*2
	in.tipFace = prim.NewCustomPaint(in.tipW, in.tipH, func(pc *rendering.PaintContext, size rendering.Size) {
		if pc == nil || pc.DC == nil {
			return
		}
		rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, tt.Radius, tt.Bg.R, tt.Bg.G, tt.Bg.B, tt.Bg.A)
		text := prim.NewLabel(prim.LabelProps{Text: in.tipText, Style: prim.TextStyle{FontSize: tt.FontSize, Color: tt.Fg, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
		pc.PaintChildAt(text, tt.PadH, tt.PadV)
	}, true, nil)
	in.tipFace.SetDebugName("rate-tip-face-" + in.props.TrackID)
}

func (in *RateInstance) syncTooltip() {
	if in.popups == nil || in.tipFace == nil || in.tooltipStar < 0 {
		return
	}
	base := AbsRenderRect(in.tracked)
	pitch := in.r.StarSize + in.r.Gap
	sx := float64(in.tooltipStar) * pitch
	if in.rtl() {
		sx = in.r.Width - in.r.StarSize - float64(in.tooltipStar)*pitch
	}
	anchor := rendering.NewRect(base.Min.X+sx, base.Min.Y, in.r.StarSize, in.r.StarSize)
	in.popups.Set(in.popupID, PopupEntry{
		Anchor: anchor, Width: in.tipW, Height: in.tipH, Placement: overlay.Top,
		Content: renderObjectWidget{ro: in.tipFace},
	})
}

func (in *RateInstance) clearTooltip() {
	in.tooltipStar = -1
	in.tipText = ""
	in.tipFace = nil
	if in.popups != nil {
		in.popups.Clear(in.popupID)
	}
}

// ClearPopup unregisters the tooltip on dispose.
func (in *RateInstance) ClearPopup() { in.clearTooltip() }

// Outer returns the render root.
func (in *RateInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the rate row edges.
func (in *RateInstance) Size() (float64, float64) { return in.r.Width, in.r.Height }

// updateProps swaps props and refreshes.
func (in *RateInstance) updateProps(p RateProps) {
	in.props = p
	in.r = ResolveRate(in.ctx.Theme, p)
	in.refresh()
}

func boolOpacity(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
