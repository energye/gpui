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

// 实现模式（按组件）：Radio=INSTANCE；RadioGroup=STATE-COMPOSE。

import (
	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"strconv"
)

// Radio builds one antd Radio.
// 模式：INSTANCE（State 持 *Instance，Build 返回 renderObjectWidget{ro: inst.Outer()}）.
func Radio(props RadioProps) Widget { return radioWidget{props: props} }

type radioWidget struct{ props RadioProps }

func (w radioWidget) CreateState() State { return &radioState{props: w.props} }

type radioState struct {
	StateBase
	props       RadioProps
	inst        *RadioInstance
	node        *focus.FocusNode
	autoFocused bool
	ticker      *kitMotionTicker
}

func (s *radioState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(radioWidget); ok {
		s.props = w.props
	}
}

func (s *radioState) Build(ctx BuildContext) Widget {
	p := s.props
	if ctx.Disabled() {
		p.Disabled = true
	}
	if s.inst == nil {
		s.inst = BuildRadio(ctx.ScopeCtx(), p, RadioGroupProps{})
	} else {
		s.inst.updateProps(p, RadioGroupProps{})
	}
	s.inst.onWaveStart = func() { s.syncWaveTicker(ctx) }
	s.syncWaveTicker(ctx)
	s.registerFocus(ctx)
	return renderObjectWidget{ro: s.inst.Outer()}
}

// syncWaveTicker 启停 wave 波纹 ticker.
func (s *radioState) syncWaveTicker(ctx BuildContext) {
	syncKitMotionTicker(ctx, &s.ticker, s.inst != nil && s.inst.waveRunning(), s.inst.advanceWave)
}

// registerFocus wires the radio's keyboard node with the window focus ring
// and its group. The instance rebuilds its region on prop refresh, so the
// node identity changes: re-register and carry focus across.
func (s *radioState) registerFocus(ctx BuildContext) {
	n := s.inst.FocusNode()
	if s.props.onNode != nil {
		s.props.onNode(s.props.Value, n)
	}
	n, focused := syncFocusRegistration(ctx, n, s.node, s.props.AutoFocus, s.autoFocused)
	s.node, s.autoFocused = n, focused
}

func (s *radioState) Dispose() {
	unregisterFocusNode(s.Context(), s.node)
	if s.ticker != nil {
		removeStateTicker(s.Context(), s.ticker)
		s.ticker = nil
	}
	s.node = nil
	s.inst = nil
}

// ---- Radio.Group（官方 Group：单值 toggleOption；optionType=button 直出按钮组） ----

// RadioGroup builds one antd Radio.Group.
// 模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）.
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
	if s.props.Controller != nil {
		s.props.Controller.state = s
	}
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
	groupDisabled := s.props.Disabled || ctx.Disabled()
	if groupDisabled {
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
			Disabled:   groupDisabled || o.Disabled,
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
		items = append(items, TrackedRect(s.props.TrackID+"opt"+strconv.Itoa(i), SizedBox(w, h, Radio(p))))
	}
	vertical := RadioGroupVertical(s.props)
	if vertical {
		if s.props.Block {
			for i := range items {
				items[i] = SizedBox(s.props.Width, 0, items[i])
			}
		}
		return ColumnSpacing(0, items...)
	}
	spacing := radioGroupSpacing(s.props, asButton, ResolveRadio(ctx.Theme(), RadioProps{}).WrapperMarginEnd)
	return RowSpacing(spacing, items...)
}

// RadioGroupVertical resolves orientation: explicit horizontal wins over the
// deprecated vertical alias; unset defaults horizontal.
func RadioGroupVertical(p RadioGroupProps) bool {
	if p.Orientation != "" {
		return p.Orientation == "vertical"
	}
	return p.Vertical
}

// radioGroupSpacing is the adjacent spacing; Radio.Button rows collapse the
// 1px double border with a -1px negative gap (official marginInlineStart -1).
func radioGroupSpacing(p RadioGroupProps, asButton bool, marginXS float64) float64 {
	if asButton {
		return -1
	}
	if RadioGroupVertical(p) {
		return 0
	}
	return marginXS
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
	if n == nil {
		if s.nodes != nil {
			delete(s.nodes, value)
		}
		return
	}
	if s.nodes == nil {
		s.nodes = map[string]*focus.FocusNode{}
	}
	s.nodes[value] = n
	if s.props.Name != "" {
		n.DebugLabel = s.props.Name + "." + value
	}
	n.OnFocusChange = func(focused bool) {
		if focused {
			if s.props.OnFocus != nil {
				s.props.OnFocus()
			}
		} else if s.props.OnBlur != nil {
			s.props.OnBlur()
		}
	}
}

// focusGroup focuses the checked option (or the first enabled one).
func (s *radioGroupState) focusGroup() {
	val := s.groupValue()
	for _, opt := range s.props.Options {
		if opt.Value == val && !opt.Disabled {
			if n := s.nodes[val]; n != nil {
				n.RequestFocus()
			}
			return
		}
	}
	for _, opt := range s.props.Options {
		if !opt.Disabled {
			if n := s.nodes[opt.Value]; n != nil {
				n.RequestFocus()
			}
			return
		}
	}
}

// blurGroup unfocuses whichever member currently owns focus.
func (s *radioGroupState) blurGroup() {
	for _, n := range s.nodes {
		if n != nil && n.HasFocus() {
			n.Unfocus()
			return
		}
	}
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
