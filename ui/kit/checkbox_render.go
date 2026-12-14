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

// checkbox_render.go — Checkbox 实例模式（Switch 同款：region 五态机 + 状态
// 解析油漆——盒底/边框/勾笔/半选方块/文案色读活态，hover/toggle 零重建）。

import (
	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// CheckboxInstance owns one mounted Checkbox render tree.
type CheckboxInstance struct {
	props   CheckboxProps
	ctx     ScopeCtx
	r       ResolvedCheckbox
	checked bool // 非受控活态（受控/Group 时读 props.Checked）

	box         *rendering.RenderBox  // 状态解析油漆（盒底+边框+勾笔+半选方块）
	label       *rendering.RenderText // 文案（SetColor 活态）
	region      *behavior.InteractiveRegion
	outer       rendering.RenderObject
	wave        *wavePaint
	onWaveStart func()
}

// BuildCheckbox constructs one checkbox render subtree.
func BuildCheckbox(ctx ScopeCtx, p CheckboxProps) *CheckboxInstance {
	c := ctx.Normalize()
	in := &CheckboxInstance{props: p, ctx: c, r: ResolveCheckbox(c.Theme, p), wave: &wavePaint{}}
	in.checked = p.DefaultChecked
	in.refresh()
	return in
}

// Checked reports the live checked face.
func (in *CheckboxInstance) Checked() bool {
	if in.props.CheckedSet {
		return in.props.Checked
	}
	return in.checked
}

// hoverActive reports the live region hover state.
func (in *CheckboxInstance) hoverActive() bool {
	return in.region != nil && in.region.States().Has(scope.StateHover)
}

// refresh rebuilds all paint surfaces（根链身份稳定，只内容重建）.
func (in *CheckboxInstance) refresh() {
	p := in.props
	r := in.r
	seed := in.ctx.Theme

	if p.Label != "" {
		color := r.LabelColor
		if p.Disabled {
			color = r.LabelColorDisabled
		}
		in.label = prim.NewLabel(prim.LabelProps{
			Text:  p.Label,
			Style: prim.TextStyle{FontSize: r.TextFontSize, Color: color, HasColor: true, Weight: 400, LineMult: seed.LineHeight},
			Seed:  seed,
			Face:  in.ctx.Face,
		})
		in.label.SetDebugName("checkbox-label-" + p.TrackID)
	} else {
		in.label = nil
	}

	w, h := checkboxWrapSize(seed, in.ctx.Face, r, p.Label)
	canvas := rendering.NewAbsoluteBox(w, h)
	if in.label != nil {
		canvas.Place(in.label, checkboxLabelX(in.ctx.Dir == ScopeDirRTL, w, r.Size, r.LabelPad, in.label.MeasureWidth(p.Label)), (h-seed.FontSize*seed.LineHeight)/2)
	}
	in.box = prim.NewCustomPaint(w, h, in.paintBox, true, canvas)
	in.box.SetDebugName("checkbox-box-" + p.TrackID)

	outer := rendering.RenderObject(in.box)
	if !p.Disabled {
		in.region = behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Label: p.TrackID, Disabled: false, Focusable: true,
		}, in.box)
		in.region.SetDebugName("checkbox-" + p.TrackID)
		in.region.OnTap = in.toggle
		in.region.OnStateChange = in.repaintState
		if node := in.FocusNode(); node != nil {
			node.TabIndex = 0
			node.OnKey = in.keyDown
			node.OnActivate = nil
		}
		outer = in.region
	}
	in.outer = outer
}

// FocusNode exposes the keyboard focus node.
func (in *CheckboxInstance) FocusNode() *focus.FocusNode {
	if in == nil || in.region == nil {
		return nil
	}
	return in.region.Ctl().FocusNode()
}

// keyDown toggles on Space（官方原生 checkbox 键盘语义）.
func (in *CheckboxInstance) keyDown(e focus.KeyEvent) bool {
	if in == nil || !e.Pressed || in.props.Disabled {
		return false
	}
	if e.KeyCode != 0x0020 { // Space
		return false
	}
	in.toggle()
	return true
}

// paintBox draws the box + checkmark/indeterminate per live state（官方
// genCheckboxStyle：盒底四态/勾笔/半选方块）.
func (in *CheckboxInstance) paintBox(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	checked := in.Checked()
	hover := in.hoverActive()
	boxX := checkboxBoxX(in.ctx.Dir == ScopeDirRTL, size.Width, r.Size)

	// 盒底+边框（官方：未选 container/colorBorder；hover 边框 primary；
	// 已选 primary；hover 已选 primaryHover+边透明；半选 container/colorBorder；
	// 失效 containerDisabled/colorBorder）。
	bg := r.BoxBg
	border := r.BoxBorder
	radius := r.Radius
	if in.wave != nil {
		in.wave.Draw(pc, boxX, 0, r.Size, r.Size, radius)
	}
	if in.props.Disabled {
		// 失效盒：containerDisabled 底 + colorBorder 边（勾笔/方块走 disabled 色）。
		bg = r.BoxBgDisabled
	} else if in.props.Indeterminate {
		if hover {
			border = r.BoxBorderHover
		}
	} else if checked {
		bg = r.BoxBgChecked
		border = r.BoxBgChecked
		if hover {
			bg = r.BoxBgCheckedHover
			border = theme.Color{} // hover 已选边透明（官方 transparent）
		}
	} else if hover {
		border = r.BoxBorderHover
	}
	if bg.A > 0 {
		rendering.FillRoundRect(pc, boxX, 0, r.Size, r.Size, radius, bg.R, bg.G, bg.B, bg.A)
	}
	if border.A > 0 {
		rendering.StrokeRectBorder(pc, boxX, 0, r.Size, r.Size, radius, r.LineWidth,
			border.R, border.G, border.B, border.A)
	}
	if n := in.FocusNode(); n != nil && n.HasFocus() {
		fc := in.ctx.Theme.ColorPrimaryBorder
		rendering.StrokeRoundRect(pc, boxX-1, -1, r.Size+2, r.Size+2, radius+1,
			in.ctx.Theme.LineWidthFocus, fc.R, fc.G, fc.B, fc.A)
	}

	// 勾笔/半选方块（官方 ::after；失效色 colorTextDisabled）。
	if in.props.Indeterminate {
		c := r.IndeterminateColor
		if in.props.Disabled {
			c = r.IndeterminateDisabledCol
		}
		s := r.IndeterminateSize
		mid := r.Size / 2
		rendering.FillRect(pc, boxX+mid-s/2, mid-s/2, s, s, c.R, c.G, c.B, c.A)
	} else if checked {
		c := r.CheckColor
		if in.props.Disabled {
			c = r.CheckDisabledCol
		}
		segs := CheckMarkSegs(r.Size)
		rendering.StrokeLine(pc, boxX+segs[0], segs[1], boxX+(segs[0]+segs[2])/2, (segs[1]+segs[3])/2,
			r.LineWidthBold, c.R, c.G, c.B, c.A)
		rendering.StrokeLine(pc, boxX+(segs[0]+segs[2])/2, (segs[1]+segs[3])/2, boxX+segs[2], segs[3],
			r.LineWidthBold, c.R, c.G, c.B, c.A)
	}
}

// toggle flips checked and fires the callbacks（官方 changeHandler：
// setInnerChecked + onChange；受控/Group 只回调不落库）.
func (in *CheckboxInstance) toggle() {
	next := !in.Checked()
	if !in.props.CheckedSet {
		in.checked = next
	}
	in.startWave()
	if in.props.OnChange != nil {
		in.props.OnChange(next)
	}
	in.repaintState()
}

// startWave begins the post-tap ripple around the checkbox box.
func (in *CheckboxInstance) startWave() {
	if in.wave == nil {
		return
	}
	r := in.r
	bg, border := r.BoxBg, r.BoxBorder
	if in.props.Indeterminate {
		border = r.BoxBorder
	} else if in.Checked() {
		bg, border = r.BoxBgChecked, r.BoxBgChecked
	}
	cfg := BehaviorWaveConfig{Enabled: true, HasBorder: border.A > 0, Disabled: in.props.Disabled}
	if in.wave.Start(in.ctx.Motion, cfg, border, bg) && in.onWaveStart != nil {
		in.onWaveStart()
	}
}

// advanceWave steps the ripple; paints the box while active.
func (in *CheckboxInstance) advanceWave(dt float64) bool {
	live := in.wave != nil && in.wave.Tick(dt)
	if in.box != nil {
		in.box.MarkNeedsPaint()
	}
	return live
}

// waveRunning reports an active ripple.
func (in *CheckboxInstance) waveRunning() bool { return in.wave != nil && in.wave.Running() }

// repaintState repaints paint-only faces on hover/active flip.
func (in *CheckboxInstance) repaintState() {
	if in.box != nil {
		in.box.MarkNeedsPaint()
	}
	if in.label != nil {
		color := in.r.LabelColor
		if in.props.Disabled {
			color = in.r.LabelColorDisabled
		}
		in.label.SetColor(color.R, color.G, color.B, color.A)
	}
}

// Outer returns the render root.
func (in *CheckboxInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the wrapper edges.
func (in *CheckboxInstance) Size() (float64, float64) {
	return checkboxWrapSize(in.ctx.Theme, in.ctx.Face, in.r, in.props.Label)
}

// updateProps swaps props and refreshes.
func (in *CheckboxInstance) updateProps(p CheckboxProps) {
	in.props = p
	in.r = ResolveCheckbox(in.ctx.Theme, p)
	in.refresh()
}

// checkboxBoxX mirrors the box to the inline end under RTL.
func checkboxBoxX(rtl bool, wrapW, box float64) float64 {
	if rtl {
		return wrapW - box
	}
	return 0
}

// checkboxLabelX places the label beside the box in reading order.
func checkboxLabelX(rtl bool, wrapW, box, pad, labelW float64) float64 {
	if rtl {
		return wrapW - box - pad - labelW
	}
	return box + pad
}
