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

import (
	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/scheduler"
)

// Radio builds one antd Radio（render 实例模式）.
func Radio(props RadioProps) Widget { return radioWidget{props: props} }

type radioWidget struct{ props RadioProps }

func (w radioWidget) CreateState() State { return &radioState{props: w.props} }

type radioState struct {
	StateBase
	props       RadioProps
	inst        *RadioInstance
	node        *focus.FocusNode
	autoFocused bool
	ticker      *radioWaveTicker
}

func (s *radioState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(radioWidget); ok {
		s.props = w.props
	}
}

func (s *radioState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildRadio(ctx.ScopeCtx(), s.props, RadioGroupProps{})
	} else {
		s.inst.updateProps(s.props, RadioGroupProps{})
	}
	s.inst.onWaveStart = func() { s.syncWaveTicker(ctx) }
	s.syncWaveTicker(ctx)
	s.registerFocus(ctx)
	return renderObjectWidget{ro: s.inst.Outer()}
}

// syncWaveTicker 启停 wave 波纹 ticker.
func (s *radioState) syncWaveTicker(ctx BuildContext) {
	w := ctx.Window()
	if w == nil || s.inst == nil {
		return
	}
	want := s.inst.waveRunning()
	if want && s.ticker == nil {
		s.ticker = &radioWaveTicker{state: s}
		w.AddTicker(s.ticker)
	}
	if !want && s.ticker != nil {
		w.RemoveTicker(s.ticker)
		s.ticker = nil
	}
}

type radioWaveTicker struct{ state *radioState }

var _ scheduler.Ticker = (*radioWaveTicker)(nil)

func (t *radioWaveTicker) Tick(dt float64) bool {
	s := t.state
	if s == nil || s.inst == nil {
		return false
	}
	if !s.inst.advanceWave(dt) {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			ctx.Window().RemoveTicker(t)
			s.ticker = nil
		}
		return false
	}
	return true
}

// registerFocus wires the radio's keyboard node with the window focus ring
// and its group. The instance rebuilds its region on prop refresh, so the
// node identity changes: re-register and carry focus across.
func (s *radioState) registerFocus(ctx BuildContext) {
	n := s.inst.FocusNode()
	if n == nil {
		return
	}
	if s.props.onNode != nil {
		s.props.onNode(s.props.Value, n)
	}
	w := ctx.Window()
	if w == nil {
		return
	}
	mgr := w.FocusManager()
	if mgr == nil {
		return
	}
	if n == s.node {
		if s.props.AutoFocus && !s.autoFocused {
			s.autoFocused = true
			n.RequestFocus()
		}
		return
	}
	hadFocus := s.node != nil && s.node.HasFocus()
	if s.node != nil {
		mgr.Unregister(s.node)
	}
	mgr.Register(n)
	if hadFocus || (s.props.AutoFocus && !s.autoFocused) {
		s.autoFocused = true
		n.RequestFocus()
	}
	s.node = n
}

func (s *radioState) Dispose() {
	if s.node != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			if mgr := ctx.Window().FocusManager(); mgr != nil {
				mgr.Unregister(s.node)
			}
		}
	}
	if s.ticker != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			ctx.Window().RemoveTicker(s.ticker)
		}
		s.ticker = nil
	}
	s.node = nil
	s.inst = nil
}

// ---- Radio.Group（官方 Group：单值 toggleOption；optionType=button 直出按钮组） ----

// RadioGroup builds one antd Radio.Group.
func RadioGroup(props RadioGroupProps) Widget { return radioGroupWidget{props: props} }

type radioGroupWidget struct{ props RadioGroupProps }

func (w radioGroupWidget) CreateState() State { return &radioGroupState{props: w.props} }

type radioGroupState struct {
	StateBase
	props   RadioGroupProps
	value   string // 非受控活值
	dir     scope.Direction
	nodes   map[string]*focus.FocusNode
	focusFn func(value string) // test seam for roving focus
}

func (s *radioGroupState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(radioGroupWidget); ok {
		s.props = w.props
	}
}

func (s *radioGroupState) groupValue() string {
	if s.props.ValueSet {
		return s.props.Value
	}
	return s.value
}

func (s *radioGroupState) Build(ctx BuildContext) Widget {
	if s.value == "" && !s.props.ValueSet {
		s.value = s.props.DefaultValue
	}
	s.dir = ctx.Dir()
	// roving tab stop：选中项优先，无选中=首个可选项；整组失效=无 tab stop。
	tabVal := ""
	for _, opt := range s.props.Options {
		if !opt.Disabled {
			tabVal = opt.Value
			break
		}
	}
	for _, opt := range s.props.Options {
		if opt.Value == s.groupValue() && !opt.Disabled {
			tabVal = opt.Value
			break
		}
	}
	if s.props.Disabled {
		tabVal = ""
	}
	asButton := s.props.OptionType == "button"
	// ConfigProvider ctx：button 面尺寸档随 ctx（显式 group.Size 优先；plain radio 圆点几何固定不受影响）。
	gp := s.props
	gp.Size = scopeSize(ctx, gp.Size)
	var items []Widget
	for i, opt := range s.props.Options {
		o := opt
		if o.Label == "" {
			o.Label = o.Value
		}
		p := RadioProps{
			Checked:    s.groupValue() == o.Value,
			CheckedSet: true,
			Disabled:   s.props.Disabled || o.Disabled,
			Label:      o.Label,
			Icon:       o.Icon,
			Value:      o.Value,
			Button:     asButton,
			BtnFirst:   i == 0,
			BtnLast:    i == len(s.props.Options)-1,
		}
		id := o.Value
		if s.props.TrackID != "" {
			id = s.props.TrackID + "#" + o.Value
		}
		p.TrackID = id
		p.OnChange = func(bool) {
			s.selectOption(o.Value)
		}
		p.tabStop = o.Value == tabVal
		p.onNode = s.bindNode
		p.onKey = s.keyHandler(o.Value)
		var w, h float64
		seed := ctx.Theme()
		face := ResolveRadio(seed, RadioProps{})
		if asButton {
			face = ResolveRadioButtonFace(seed, gp, p)
			w, h = radioButtonSize(seed, ctx.Face(), face, o.Label)
		} else {
			w, h = radioWrapSize(seed, ctx.Face(), face, o.Label, o.Icon)
		}
		items = append(items, TrackedRect(s.props.TrackID+"opt"+itoaKit(i), SizedBox(w, h, Radio(p))))
	}
	spacing := 0.0
	if !asButton {
		// 相邻 wrapper 右距 marginXS（末项 0——RowSpacing 近似桌面等价）。
		spacing = ResolveRadio(ctx.Theme(), RadioProps{}).WrapperMarginEnd
	}
	return RowSpacing(spacing, items...)
}

// selectOption sets the single value and fires onChange（官方 toggleOption）.
func (s *radioGroupState) selectOption(value string) {
	if s.props.ValueSet {
		// 受控组：只回调，不落库（渲染面随宿主 props 翻转）。
	} else {
		s.value = value
		s.SetState(func() {})
	}
	if s.props.OnChange != nil {
		s.props.OnChange(value)
	}
}

// bindNode records one group member's focus node (roving navigation).
func (s *radioGroupState) bindNode(value string, n *focus.FocusNode) {
	if s.nodes == nil {
		s.nodes = map[string]*focus.FocusNode{}
	}
	s.nodes[value] = n
}

// focusValue moves keyboard focus to the group member with value.
func (s *radioGroupState) focusValue(value string) {
	if s.focusFn != nil {
		s.focusFn(value)
		return
	}
	if n := s.nodes[value]; n != nil {
		n.RequestFocus()
	}
}

// stepValue returns the next enabled option in direction delta (+1/-1),
// wrapping around (native radio-group arrow traversal).
func (s *radioGroupState) stepValue(from string, delta int) string {
	n := len(s.props.Options)
	if n == 0 || delta == 0 {
		return from
	}
	start := -1
	for i, opt := range s.props.Options {
		if opt.Value == from {
			start = i
			break
		}
	}
	if start < 0 {
		start = 0
	}
	for k := 1; k <= n; k++ {
		j := (start + delta*k) % n
		if j < 0 {
			j += n
		}
		if !s.props.Options[j].Disabled {
			return s.props.Options[j].Value
		}
	}
	return from
}

// keyHandler routes Left/Up (prev) and Right/Down (next) within the group.
// RTL swaps the horizontal pair (official native dir=rtl behavior).
func (s *radioGroupState) keyHandler(from string) func(focus.KeyEvent) bool {
	return func(e focus.KeyEvent) bool {
		if !e.Pressed {
			return false
		}
		delta := 0
		horizontal := false
		switch e.KeyCode {
		case 0xFF51: // X11 keysym Left
			delta, horizontal = -1, true
		case 0xFF53: // Right
			delta, horizontal = 1, true
		case 0xFF52: // Up
			delta = -1
		case 0xFF54: // Down
			delta = 1
		default:
			return false
		}
		if horizontal && s.dir == scope.DirRTL {
			delta = -delta
		}
		next := s.stepValue(from, delta)
		s.selectOption(next)
		s.focusValue(next)
		return true
	}
}

func (s *radioGroupState) Dispose() {}
