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

// switch_render.go — Switch 实例模式（Button 同款：region 五态机 + 状态解析
// 油漆——轨道底/把手位/按压拉伸/文字摆位读活态，hover/toggle 零重建；
// checked|value 别名按官方 useControlledState 语义合并）。

import (
	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
)

// SwitchInstance owns one mounted Switch render tree.
type SwitchInstance struct {
	props   SwitchProps
	ctx     ScopeCtx
	r       ResolvedSwitch
	checked bool // 非受控活态（受控时读 props.Checked）

	track       *rendering.RenderBox  // 状态解析油漆（轨道底+把手+按压拉伸+阴影）
	textOn      *rendering.RenderText // checkedChildren（白字活摆位）
	textOff     *rendering.RenderText // unCheckedChildren
	iconOn      *IconBox              // checkedChildren 图标（组合 face）
	iconOff     *IconBox              // unCheckedChildren 图标
	spin        *IconBox              // loading 图标（官方 LoadingOutlined spin:true）
	spinPhase   float64               // ticker 累积相位（0..1）
	region      *behavior.InteractiveRegion
	outer       rendering.RenderObject
	wave        *wavePaint
	onWaveStart func()
}

// BuildSwitch constructs one switch render subtree.
func BuildSwitch(ctx ScopeCtx, p SwitchProps) *SwitchInstance {
	c := ctx.Normalize()
	in := &SwitchInstance{props: p, ctx: c, r: ResolveSwitch(c.Theme, p), wave: &wavePaint{}}
	// 受控初值：checked|value 别名合并（官方 useControlledState：
	// checkedProp ?? value）；否则取 defaultChecked|defaultValue。
	if p.CheckedSet {
		in.checked = p.Checked
	} else {
		in.checked = p.DefaultChecked
	}
	in.refresh()
	return in
}

// Checked reports the live checked face.
func (in *SwitchInstance) Checked() bool {
	if in.props.CheckedSet {
		return in.props.Checked
	}
	return in.checked
}

// hoverActive reports the live region hover state.
func (in *SwitchInstance) hoverActive() bool {
	return in.region != nil && in.region.States().Has(scope.StateHover)
}

// pressedActive reports the live pressed state.
func (in *SwitchInstance) pressedActive() bool {
	return in.region != nil && in.region.States().Has(scope.StatePressed)
}

// muted reports the disabled/loading merged face（官方 mergedDisabled）.
func (in *SwitchInstance) muted() bool { return in.props.Disabled || in.props.Loading }

// rtl reports the inline base direction（官方 -rtl direction:rtl）.
func (in *SwitchInstance) rtl() bool { return in.ctx.Dir == ScopeDirRTL }

// mirrorX mirrors one inline span inside width for RTL.
func (in *SwitchInstance) mirrorX(width, x, span float64) float64 {
	if in.rtl() {
		return width - x - span
	}
	return x
}

// switchWidth computes the track width（官方 inline-block minWidth 语义：
// max(trackMinWidth, 文本行+innerMin/MaxMargin 收缩宽）——与
// MeasureSwitchTrackWidth 单一来源（窗/facts 同款）.
func switchWidth(in *SwitchInstance) float64 {
	return MeasureSwitchTrackWidth(in.ctx.Theme, in.ctx.Face, in.props)
}

// refresh rebuilds all paint surfaces（根链身份稳定，只内容重建）.
func (in *SwitchInstance) refresh() {
	p := in.props
	r := in.r
	seed := in.ctx.Theme

	if p.CheckedChildren != "" {
		in.textOn = prim.NewLabel(prim.LabelProps{
			Text:  p.CheckedChildren,
			Style: prim.TextStyle{FontSize: r.TextFontSize, Color: r.TextColor, HasColor: true, Weight: 400, LineMult: r.Height / r.TextFontSize},
			Seed:  seed,
			Face:  in.ctx.Face,
		})
		in.textOn.SetDebugName("switch-text-on")
	} else {
		in.textOn = nil
	}
	if p.UncheckedChildren != "" {
		in.textOff = prim.NewLabel(prim.LabelProps{
			Text:  p.UncheckedChildren,
			Style: prim.TextStyle{FontSize: r.TextFontSize, Color: r.TextColor, HasColor: true, Weight: 400, LineMult: r.Height / r.TextFontSize},
			Seed:  seed,
			Face:  in.ctx.Face,
		})
		in.textOff.SetDebugName("switch-text-off")
	} else {
		in.textOff = nil
	}
	in.iconOn, in.iconOff = nil, nil
	for _, row := range []struct {
		name   string
		key    string
		holder **IconBox
	}{
		{p.CheckedIcon, "switch-icon-on", &in.iconOn},
		{p.UncheckedIcon, "switch-icon-off", &in.iconOff},
	} {
		if row.name == "" {
			continue
		}
		ip := IconProps{Name: row.name, Variant: "outlined"}
		ip.Color, ip.ColorSet = colorString(r.TextColor), true
		*row.holder = BuildIconBox(in.ctx, ip, r.TextFontSize, row.key)
	}

	w := switchWidth(in)
	canvas := rendering.NewAbsoluteBox(w, r.Height)
	if p.Loading {
		ip := IconProps{Name: "loading", Variant: "outlined"}
		ip.Size, ip.SizeSet = r.LoadingIconSize, true
		ip.Color, ip.ColorSet = colorString(r.LoadingIconColor), true
		in.spin = BuildIconBox(in.ctx, ip, r.LoadingIconSize, "switch-loading-icon")
	}
	in.placeChildren(canvas, w)

	// 轨道油漆（状态解析：底/把手位/按压拉伸读活态）。
	in.track = prim.NewCustomPaint(w, r.Height, in.paintTrack, true, canvas)
	in.track.SetDebugName("switch-track-" + p.TrackID)

	outer := rendering.RenderObject(in.track)
	if !p.Disabled {
		in.region = behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Label: p.TrackID, Loading: p.Loading, Focusable: !p.Loading,
		}, in.track)
		in.region.SetDebugName("switch-" + p.TrackID)
		in.region.OnTap = in.toggle
		in.region.OnStateChange = in.repaintState
		outer = in.region
		if node := in.FocusNode(); node != nil {
			node.TabIndex = 0
			if p.Loading {
				node.TabIndex = -1
			}
			node.OnKey = in.keyDown
			node.OnActivate = nil // 激活走 keyDown（官方 button 的 Space/Enter）
		}
	}
	in.outer = outer
	in.reposition()
}

// placeChildren lays out text rows + loading icon（官方 inner 滑块语义静态
// 初始位；toggle 后由 reposition 换边）.
func (in *SwitchInstance) placeChildren(canvas *rendering.AbsoluteBox, w float64) {
	r := in.r
	if in.spin != nil {
		// loading 图标居中于把手（把手不因 toggle 移动；RTL 把手贴右）。
		hx := r.TrackPadding
		if in.rtl() {
			hx = w - r.TrackPadding - r.Handle
			if in.Checked() {
				hx = r.TrackPadding
			}
		} else if in.Checked() {
			hx = w - r.TrackPadding - r.Handle
		}
		canvas.Place(in.spin.Outer, hx+(r.Handle-r.LoadingIconSize)/2, (r.Height-r.LoadingIconSize)/2)
	}
	in.layoutTexts(canvas)
}

// switchIconGap is the official Flex gap={4} between icon and text.
const switchIconGap = 4

// layoutTexts swaps the visible text row（官方 checked/unchecked 行滑块语义
// 静态面：活动行 flex 居中于空侧内容盒，非活动行藏于把手侧被 overflow
// hidden 裁掉；icon+text 组合按 icon+gap+text 整块居中）.
func (in *SwitchInstance) layoutTexts(canvas *rendering.AbsoluteBox) {
	if canvas == nil {
		return
	}
	r := in.r
	checked := in.Checked()
	for _, row := range []struct {
		t    *rendering.RenderText
		icon *IconBox
		s    string
		on   bool
	}{
		{in.textOn, in.iconOn, in.props.CheckedChildren, true},
		{in.textOff, in.iconOff, in.props.UncheckedChildren, false},
	} {
		if (row.t == nil || row.s == "") && row.icon == nil {
			continue
		}
		tw := 0.0
		if row.t != nil && row.s != "" {
			tw = row.t.MeasureWidth(row.s)
		}
		iw, gap := 0.0, 0.0
		if row.icon != nil {
			iw = r.TextFontSize
			if tw > 0 {
				gap = switchIconGap
			}
		}
		contentW := iw + gap + tw
		active := row.on == checked
		var x float64
		if active {
			start := r.MinMargin
			if !checked {
				start = r.MaxMargin
			}
			x = start + (r.MaxMargin-r.MinMargin-contentW)/2
		} else if checked {
			x = r.MaxMargin - contentW
		} else {
			x = r.MinMargin
		}
		if active && in.pressedActive() && !in.muted() {
			if checked {
				x -= r.PressShift
			} else {
				x += r.PressShift
			}
		}
		x = in.mirrorX(switchWidth(in), x, contentW)
		if row.icon != nil {
			// RTL：图标仍在文案前（inline 方向反转后为右侧）——整块镜像后
			// 图标落于块尾侧，文案贴块首侧。
			ix := x
			tx := x + iw + gap
			if in.rtl() && row.t != nil && row.s != "" {
				ix = x + tw + gap
				tx = x
			}
			canvas.Place(row.icon.Outer, ix, (r.Height-r.TextFontSize)/2)
			if row.t != nil && row.s != "" {
				canvas.Place(row.t, tx, 0)
				row.t.MarkNeedsPaint()
			}
			continue
		}
		if row.t != nil && row.s != "" {
			canvas.Place(row.t, x, 0)
			row.t.MarkNeedsPaint()
		}
	}
}

// reposition swaps the visible text row on toggle.
func (in *SwitchInstance) reposition() {
	in.layoutTexts(in.trackChild())
}

func (in *SwitchInstance) trackChild() *rendering.AbsoluteBox {
	if in.track == nil {
		return nil
	}
	kids := in.track.Children()
	if len(kids) == 0 {
		return nil
	}
	if ab, ok := kids[0].(*rendering.AbsoluteBox); ok {
		return ab
	}
	return nil
}

// startWave begins the post-tap ripple around the switch track.
func (in *SwitchInstance) startWave() {
	if in.wave == nil {
		return
	}
	r := in.r
	bg := r.switchTrackColor(in.Checked(), false, in.props.Disabled, in.props.Loading)
	cfg := BehaviorWaveConfig{Enabled: true, HasBorder: false, Disabled: in.props.Disabled, Loading: in.props.Loading}
	if in.wave.Start(in.ctx.Motion, cfg, r.TrackBg, bg) && in.onWaveStart != nil {
		in.onWaveStart()
	}
}

// advanceWave steps the ripple; paints the track while active.
func (in *SwitchInstance) advanceWave(dt float64) bool {
	live := in.wave != nil && in.wave.Tick(dt)
	if in.track != nil {
		in.track.MarkNeedsPaint()
	}
	return live
}

// waveRunning reports an active ripple.
func (in *SwitchInstance) waveRunning() bool { return in.wave != nil && in.wave.Running() }

// paintTrack draws the track pill + handle per live state（官方 genSwitchStyle
// + genSwitchHandleStyle：底色四态/handle 白圆+阴影/按压 inset 拉伸）.
func (in *SwitchInstance) paintTrack(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	checked := in.Checked()
	hover := in.hoverActive()
	pressed := in.pressedActive() && !in.muted()
	alpha := r.switchAlpha(in.props.Disabled, in.props.Loading)

	bg := r.switchTrackColor(checked, hover, in.props.Disabled, in.props.Loading)
	if in.wave != nil {
		in.wave.Draw(pc, 0, 0, size.Width, size.Height, size.Height/2)
	}
	if bg.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, size.Height/2,
			bg.R, bg.G, bg.B, bg.A*alpha)
	}

	// 把手：未选贴左、已选贴右；按压向 End 侧拉伸 30%（官方
	// switchHandleActiveInset='-30%'）。
	hw := r.Handle
	// 官方把手用 insetInlineStart：RTL 下未选贴右、已选贴左。
	hx := r.TrackPadding
	if in.rtl() {
		hx = size.Width - r.TrackPadding - hw
		if checked {
			hx = r.TrackPadding
		}
	} else if checked {
		hx = size.Width - r.TrackPadding - hw
	}
	if pressed {
		hw = r.Handle * 1.3
		if in.rtl() {
			if checked {
				hx = r.TrackPadding
			} else {
				hx = size.Width - r.TrackPadding - hw
			}
		} else if checked {
			hx = size.Width - r.TrackPadding - hw
		} else {
			hx = r.TrackPadding
		}
	}
	if r.HandleShadow.A > 0 {
		rendering.DrawRoundRectShadow(pc, hx, r.TrackPadding, hw, r.Handle, hw/2, 2,
			r.HandleShadow.R, r.HandleShadow.G, r.HandleShadow.B, r.HandleShadow.A*alpha)
	}
	rendering.FillRoundRect(pc, hx, r.TrackPadding, hw, r.Handle, hw/2,
		r.HandleBg.R, r.HandleBg.G, r.HandleBg.B, r.HandleBg.A*alpha)
}

// AdvanceSpin rotates the loading glyph one tick (outer transform only).
func (in *SwitchInstance) AdvanceSpin(dt float64) {
	if in == nil || in.spin == nil {
		return
	}
	in.spinPhase = IconPhaseAfter(in.spinPhase, dt)
	in.spin.SyncIconTransform(in.spinPhase)
	in.spin.Outer.MarkNeedsPaint()
}

// FocusNode exposes the keyboard focus node（窗口焦点注册用）.
func (in *SwitchInstance) FocusNode() *focus.FocusNode {
	if in == nil || in.region == nil {
		return nil
	}
	return in.region.Ctl().FocusNode()
}

// keyDown activates on Space/Enter（官方 button 元素键盘语义）.
func (in *SwitchInstance) keyDown(e focus.KeyEvent) bool {
	if in == nil || !e.Pressed {
		return false
	}
	switch e.KeyCode {
	case focus.KeySpace, focus.KeyEnter, focus.KeyEnterASCII:
		if in.muted() {
			return true // 禁用/加载中吞键，不切换
		}
		in.toggle()
		return true
	}
	return false
}

// toggle flips checked and fires the callbacks（官方 changeHandler：
// setChecked + onChange；受控只回调不落库；loading 抑制激活）.
func (in *SwitchInstance) toggle() {
	if in.props.Loading {
		return
	}
	// 官方 button：指针点击同样聚焦。
	if n := in.FocusNode(); n != nil {
		n.RequestFocus()
	}
	in.startWave()
	next := !in.Checked()
	if !in.props.CheckedSet {
		in.checked = next
	}
	if in.props.OnClick != nil {
		in.props.OnClick(next)
	}
	if in.props.OnChange != nil {
		in.props.OnChange(next)
	}
	in.reposition()
	in.repaintState()
}

// repaintState repaints paint-only faces and re-seats the inner text row on
// hover/active flip（官方 :active inner margin 微移）.
func (in *SwitchInstance) repaintState() {
	if in.track != nil {
		in.track.MarkNeedsPaint()
	}
	in.reposition()
}

// Outer returns the render root.
func (in *SwitchInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the track edges.
func (in *SwitchInstance) Size() (float64, float64) { return switchWidth(in), in.r.Height }

// updateProps swaps props and refreshes.
func (in *SwitchInstance) updateProps(p SwitchProps) {
	in.props = p
	in.r = ResolveSwitch(in.ctx.Theme, p)
	if p.CheckedSet {
		in.checked = p.Checked
	}
	in.refresh()
}
