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

// radio_render.go — Radio 实例模式（Checkbox 同款：region 五态机 + 状态解析
// 油漆——圆盒/圆点/按钮面读活态，hover/toggle 零重建）。Radio.Button 面的
// 组内首尾圆角与相邻边框折叠由 Group 摆位层消费。

import (
	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// RadioInstance owns one mounted Radio render tree.
type RadioInstance struct {
	props   RadioProps
	grp     RadioGroupProps
	ctx     ScopeCtx
	r       ResolvedRadio
	checked bool // 非受控活态（受控/Group 时读 props.Checked）

	box         *rendering.RenderBox  // 状态解析油漆（圆盒+圆点 / 按钮面）
	label       *rendering.RenderText // 文案（SetColor 活态）
	labelX      float64               // 文案 x 起点（RTL 镜像）
	labelY      float64
	circleY     float64
	iconX       float64
	iconY       float64
	iconEdge    float64
	region      *behavior.InteractiveRegion
	outer       rendering.RenderObject
	wave        *wavePaint
	onWaveStart func()
}

// BuildRadio constructs one radio render subtree（grp 供 Button 面消费；
// 独立 Radio 传零值）.
func BuildRadio(ctx ScopeCtx, p RadioProps, grp RadioGroupProps) *RadioInstance {
	c := ctx.Normalize()
	in := &RadioInstance{props: p, grp: grp, ctx: c, wave: &wavePaint{}}
	if p.Button {
		in.r = ResolveRadioButtonFace(c.Theme, grp, p)
	} else {
		in.r = ResolveRadio(c.Theme, p)
	}
	in.checked = p.DefaultChecked
	in.refresh()
	return in
}

// Checked reports the live checked face.
func (in *RadioInstance) Checked() bool {
	if in.props.CheckedSet {
		return in.props.Checked
	}
	return in.checked
}

// hoverActive reports the live region hover state.
func (in *RadioInstance) hoverActive() bool {
	return in.region != nil && in.region.States().Has(scope.StateHover)
}

// refresh rebuilds all paint surfaces（根链身份稳定，只内容重建）.
func (in *RadioInstance) refresh() {
	p := in.props
	r := in.r
	seed := in.ctx.Theme

	if p.Label != "" {
		color := r.LabelColor
		if p.Disabled {
			color = r.LabelColorDisabled
		}
		font := r.TextFontSize
		if p.Button {
			font = r.BtnTextFontSize
		}
		in.label = prim.NewLabel(prim.LabelProps{
			Text:  p.Label,
			Style: prim.TextStyle{FontSize: font, Color: color, HasColor: true, Weight: 400, LineMult: seed.LineHeight},
			Seed:  seed,
			Face:  in.ctx.Face,
		})
		in.label.SetDebugName("radio-label-" + p.TrackID)
	} else {
		in.label = nil
	}

	var w, h float64
	in.labelX, in.labelY, in.circleY, in.iconX, in.iconY, in.iconEdge = 0, 0, 0, 0, 0, 0
	if p.Button {
		w, h = radioButtonSize(seed, in.ctx.Face, r, p.Label)
		if in.label != nil {
			in.labelX = r.BtnPadInline
			in.labelY = (h - seed.FontSize*seed.LineHeight) / 2
		}
	} else {
		lay := resolveRadioLayout(seed, in.ctx.Face, r, p.Label, p.Icon, in.rtl())
		w, h = lay.W, lay.H
		in.labelX, in.labelY = lay.LabelX, lay.LabelY
		in.circleY, in.iconX, in.iconY, in.iconEdge = lay.CircleY, lay.IconX, lay.IconY, lay.IconEdge
	}
	canvas := rendering.NewAbsoluteBox(w, h)
	if in.label != nil {
		canvas.Place(in.label, in.labelX, in.labelY)
	}
	in.box = prim.NewCustomPaint(w, h, in.paintBox, true, canvas)
	in.box.SetDebugName("radio-box-" + p.TrackID)

	outer := rendering.RenderObject(in.box)
	if !p.Disabled {
		in.region = behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Label: p.TrackID, Disabled: false, Focusable: true,
		}, in.box)
		in.region.SetDebugName("radio-" + p.TrackID)
		in.region.OnTap = in.toggle
		in.region.OnStateChange = in.repaintState
		outer = in.region
		if node := in.FocusNode(); node != nil {
			// 组内 roving tab stop：只选中项（无选中=首个可选项）进 Tab 序；
			// 独立 radio 恒为 tab stop（官方原生 input）。
			node.TabIndex = -1
			if p.tabStop || p.onKey == nil {
				node.TabIndex = 0
			}
			node.OnKey = in.keyDown
			node.OnActivate = nil // 激活走 keyDown 的 Space（官方 Space 选中，Enter 不选中）
		}
	}
	in.outer = outer
}

// FocusNode exposes the keyboard focus node（窗口焦点注册/组内导航用）.
func (in *RadioInstance) FocusNode() *focus.FocusNode {
	if in == nil || in.region == nil {
		return nil
	}
	return in.region.Ctl().FocusNode()
}

// rtl reports the inline base direction.
func (in *RadioInstance) rtl() bool { return in.ctx.Dir == ScopeDirRTL }

// circleOffset reports the radio circle x origin (RTL puts it at the right
// edge of the wrapper).
func (in *RadioInstance) circleOffset(width float64) float64 {
	if in.rtl() {
		return width - in.r.RadioSize
	}
	return 0
}

// keyDown routes keys: Space toggles this radio (native radio activation);
// arrows go to the group router (roving selection).
func (in *RadioInstance) keyDown(e focus.KeyEvent) bool {
	if in == nil {
		return false
	}
	if e.Pressed && e.KeyCode == focus.KeySpace && !in.props.Disabled {
		in.toggle()
		return true
	}
	if in.props.onKey != nil {
		return in.props.onKey(e)
	}
	return false
}

// paintBox draws the circle+dot or button face per live state（官方
// getRadioBasicStyle/getRadioButtonStyle）.
func (in *RadioInstance) paintBox(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	checked := in.Checked()
	hover := in.hoverActive()
	if in.props.Button {
		in.paintButton(pc, size, checked, hover)
		return
	}

	// 圆盒：未选 container/colorBorder（hover 边 primary）；已选
	// radioBgColor=colorPrimary 底 + colorPrimary 边（hover bg primaryHover
	// + 边透明）；失效 containerDisabled/colorBorder。RTL 圆盒贴右缘。
	bg := r.BoxBg
	border := r.BoxBorder
	if in.props.Disabled {
		bg = r.BoxBgDisabled
	} else if checked {
		bg = r.BoxBgChecked
		border = r.BoxBorderChecked
		if hover {
			bg = r.BoxBgCheckedHover
			border = theme.Color{}
		}
	} else if hover {
		border = r.BoxBorderChecked
	}
	x0 := in.circleOffset(size.Width)
	if in.wave != nil {
		in.wave.Paint(pc, x0, in.circleY, r.RadioSize, r.RadioSize, r.RadioSize/2)
	}
	cx, cy := x0+r.RadioSize/2, in.circleY+r.RadioSize/2
	rendering.FillCircle(pc, cx, cy, r.RadioSize/2, bg.R, bg.G, bg.B, bg.A)
	if border.A > 0 {
		rendering.StrokeCircle(pc, cx, cy, (r.RadioSize-r.LineWidth)/2,
			r.LineWidth, border.R, border.G, border.B, border.A)
	}
	// 圆点：checked 实心 radioColor=colorWhite；失效 dotColorDisabled。
	if checked {
		c := r.DotColor
		if in.props.Disabled {
			c = r.DotColorDisabled
		}
		rendering.FillCircle(pc, cx, cy, r.DotSize/2, c.R, c.G, c.B, c.A)
	}
	// 组合 label 图标：18px antd glyph，纵排于文案上方、水平居中。
	if in.props.Icon != "" && in.iconEdge > 0 {
		c := r.LabelColor
		if in.props.Disabled {
			c = r.LabelColorDisabled
		}
		PaintAffix(pc, in.ctx.Theme, in.ctx.Face, in.props.Icon,
			in.iconX, in.iconY+in.iconEdge/2, in.iconEdge, in.iconEdge, c, c, true)
	}
}

// paintButton draws the Radio.Button face（官方 outline/solid checked 消费
// + disabled/checked-disabled 面）.
func (in *RadioInstance) paintButton(pc *rendering.PaintContext, size rendering.Size, checked, hover bool) {
	r := in.r
	if in.wave != nil {
		in.wave.Paint(pc, 0, 0, size.Width, size.Height, r.BtnRadius)
	}
	bg := r.BtnBg
	color := r.BtnColor
	border := r.BtnBorder
	if in.props.Disabled {
		color = r.BtnDisabledColor
		bg = r.BtnDisabledBg
		if checked {
			// checked+disabled：controlItemBgActiveDisabled 底 + textDisabled 字。
			color = r.BtnCheckedDisabledColor
			bg = r.BtnCheckedDisabledBg
		}
	} else if checked {
		if r.Solid {
			bg = r.BtnSolidCheckedBg
			color = r.BtnSolidCheckedColor
			border = r.BtnSolidCheckedBg
			if hover {
				bg = r.BoxBgCheckedHover
				border = r.BoxBgCheckedHover
			}
		} else {
			// outline checked：bg container + text/border primary。
			bg = r.BtnCheckedBg
			color = r.BtnCheckedColor
			border = r.BtnCheckedColor
			if hover {
				color = r.BoxBgCheckedHover
				border = r.BoxBgCheckedHover
			}
		}
	} else if hover {
		color = r.BtnCheckedColor
	}
	// 位次圆角：首项圆左角（UL/LL）、末项圆右角（UR/LR）、中项方角、
	// 独立/单选项四角全圆（官方 border-start/End-radius 面）。
	rad := [4]float64{}
	if in.props.BtnFirst && in.props.BtnLast {
		rad = [4]float64{r.BtnRadius, r.BtnRadius, r.BtnRadius, r.BtnRadius}
	} else if in.props.BtnFirst {
		rad = [4]float64{r.BtnRadius, 0, 0, r.BtnRadius}
	} else if in.props.BtnLast {
		rad = [4]float64{0, r.BtnRadius, r.BtnRadius, 0}
	}
	if in.rtl() {
		// RTL：首项在右（右角圆）、末项在左（左角圆）。
		rad[0], rad[1], rad[2], rad[3] = rad[1], rad[0], rad[3], rad[2]
	}
	if bg.A > 0 {
		rendering.FillRRectRadii(pc, 0, 0, size.Width, size.Height, rad, bg.R, bg.G, bg.B, bg.A)
	}
	if border.A > 0 {
		rendering.StrokeRRectRadii(pc, 0, 0, size.Width, size.Height, rad, r.LineWidth,
			border.R, border.G, border.B, border.A)
	}
	if in.label != nil {
		if color != r.BtnColor && color != r.LabelColor {
			c := color
			in.label.SetColor(c.R, c.G, c.B, c.A)
		}
	}
}

// toggle selects this radio and fires the callbacks（官方 changeHandler：
// 单选恒真——next 恒 true；受控/Group 只回调不落库）.
func (in *RadioInstance) toggle() {
	// 官方原生 input：指针点击同样聚焦（再点已选项也聚焦）。
	if n := in.FocusNode(); n != nil {
		n.RequestFocus()
	}
	in.startWave()
	if in.Checked() {
		return // 单选已选中：重复点击不重复回调（rc 语义）
	}
	if !in.props.CheckedSet {
		in.checked = true
	}
	if in.props.OnChange != nil {
		in.props.OnChange(true)
	}
	in.repaintState()
}

// startWave begins the post-tap ripple（box 面绕圆盒，Button 面绕整段）.
func (in *RadioInstance) startWave() {
	if in.wave == nil {
		return
	}
	r := in.r
	var bg, border theme.Color
	if in.props.Button {
		bg, border = r.BtnBg, r.BtnBorder
		if in.Checked() {
			if r.Solid {
				bg, border = r.BtnSolidCheckedBg, r.BtnSolidCheckedBg
			} else {
				bg, border = r.BtnCheckedBg, r.BtnCheckedColor
			}
		}
	} else {
		bg, border = r.BoxBg, r.BoxBorder
		if in.Checked() {
			bg, border = r.BoxBgChecked, r.BoxBorderChecked
		}
	}
	cfg := BehaviorWaveConfig{Enabled: true, HasBorder: border.A > 0, Disabled: in.props.Disabled}
	if in.wave.Start(in.ctx.Motion, cfg, border, bg) && in.onWaveStart != nil {
		in.onWaveStart()
	}
}

// advanceWave steps the ripple; paints the box while active.
func (in *RadioInstance) advanceWave(dt float64) bool {
	live := in.wave != nil && in.wave.Tick(dt)
	if in.box != nil {
		in.box.MarkNeedsPaint()
	}
	return live
}

// waveRunning reports an active ripple.
func (in *RadioInstance) waveRunning() bool { return in.wave != nil && in.wave.Running() }

// repaintState repaints paint-only faces on hover/active flip.
func (in *RadioInstance) repaintState() {
	if in.box != nil {
		in.box.MarkNeedsPaint()
	}
	if in.label != nil && !in.props.Button {
		color := in.r.LabelColor
		if in.props.Disabled {
			color = in.r.LabelColorDisabled
		}
		in.label.SetColor(color.R, color.G, color.B, color.A)
	}
}

// Outer returns the render root.
func (in *RadioInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the wrapper edges.
func (in *RadioInstance) Size() (float64, float64) {
	if in.props.Button {
		return radioButtonSize(in.ctx.Theme, in.ctx.Face, in.r, in.props.Label)
	}
	return radioWrapSize(in.ctx.Theme, in.ctx.Face, in.r, in.props.Label, in.props.Icon)
}

// updateProps swaps props and refreshes.
func (in *RadioInstance) updateProps(p RadioProps, grp RadioGroupProps) {
	in.props = p
	in.grp = grp
	if p.Button {
		in.r = ResolveRadioButtonFace(in.ctx.Theme, grp, p)
	} else {
		in.r = ResolveRadio(in.ctx.Theme, p)
	}
	in.refresh()
}
