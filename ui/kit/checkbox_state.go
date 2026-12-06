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
	"github.com/energye/gpui/ui/scheduler"
)

// Checkbox builds one antd Checkbox（render 实例模式）.
func Checkbox(props CheckboxProps) Widget { return checkboxWidget{props: props} }

type checkboxWidget struct{ props CheckboxProps }

func (w checkboxWidget) CreateState() State { return &checkboxState{props: w.props} }

type checkboxState struct {
	StateBase
	props       CheckboxProps
	inst        *CheckboxInstance
	ticker      *checkboxWaveTicker
	node        *focus.FocusNode
	autoFocused bool
}

func (s *checkboxState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(checkboxWidget); ok {
		s.props = w.props
	}
}

func (s *checkboxState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildCheckbox(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	s.inst.onWaveStart = func() { s.syncWaveTicker(ctx) }
	s.syncWaveTicker(ctx)
	s.registerFocus(ctx)
	return renderObjectWidget{ro: s.inst.Outer()}
}

// syncWaveTicker 启停 wave 波纹 ticker.
func (s *checkboxState) syncWaveTicker(ctx BuildContext) {
	w := ctx.Window()
	if w == nil || s.inst == nil {
		return
	}
	want := s.inst.waveRunning()
	if want && s.ticker == nil {
		s.ticker = &checkboxWaveTicker{state: s}
		w.AddTicker(s.ticker)
	}
	if !want && s.ticker != nil {
		w.RemoveTicker(s.ticker)
		s.ticker = nil
	}
}

type checkboxWaveTicker struct{ state *checkboxState }

var _ scheduler.Ticker = (*checkboxWaveTicker)(nil)

func (t *checkboxWaveTicker) Tick(dt float64) bool {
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

func (s *checkboxState) registerFocus(ctx BuildContext) {
	n := s.inst.FocusNode()
	if n == nil {
		return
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

func (s *checkboxState) Dispose() {
	if s.node != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			if mgr := ctx.Window().FocusManager(); mgr != nil {
				mgr.Unregister(s.node)
			}
		}
	}
	s.node = nil
	if s.ticker != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			ctx.Window().RemoveTicker(s.ticker)
		}
		s.ticker = nil
	}
	s.inst = nil
}

// ---- Checkbox.Group（官方 Group：值列表 toggleOption；受控 Value 真值） ----

// CheckboxGroup builds one antd Checkbox.Group.
func CheckboxGroup(props CheckboxGroupProps) Widget { return checkboxGroupWidget{props: props} }

type checkboxGroupWidget struct{ props CheckboxGroupProps }

func (w checkboxGroupWidget) CreateState() State { return &checkboxGroupState{props: w.props} }

type checkboxGroupState struct {
	StateBase
	props  CheckboxGroupProps
	values []string // 非受控活值
}

func (s *checkboxGroupState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(checkboxGroupWidget); ok {
		s.props = w.props
	}
}

func (s *checkboxGroupState) groupValues() []string {
	if s.props.ValueSet {
		return s.props.Value
	}
	return s.values
}

func (s *checkboxGroupState) Build(ctx BuildContext) Widget {
	if s.values == nil && !s.props.ValueSet {
		s.values = append([]string{}, s.props.DefaultCheckedValues...)
	}
	seed := ctx.Theme()
	checked := map[string]bool{}
	for _, v := range s.groupValues() {
		checked[v] = true
	}
	gap := ResolveCheckbox(seed, DefaultCheckboxProps()).GroupGap
	var items []Widget
	for i, opt := range s.props.Options {
		o := opt
		if o.Label == "" {
			o.Label = o.Value
		}
		p := CheckboxProps{
			Checked:    checked[o.Value],
			CheckedSet: true,
			Disabled:   s.props.Disabled || o.Disabled,
			Label:      o.Label,
			Value:      o.Value,
		}
		id := o.Value
		if s.props.TrackID != "" {
			id = s.props.TrackID + "#" + o.Value
		}
		p.TrackID = id
		p.OnChange = func(next bool) {
			s.toggleOption(o.Value, next)
		}
		w, h := checkboxWrapSize(seed, ctx.Face(), ResolveCheckbox(seed, p), o.Label)
		items = append(items, TrackedRect(s.props.TrackID+"opt"+itoaKit(i), SizedBox(w, h, Checkbox(p))))
	}
	return RowSpacing(gap, items...)
}

// toggleOption flips one option value and fires onChange（官方 toggleOption）.
func (s *checkboxGroupState) toggleOption(value string, next bool) {
	values := append([]string{}, s.groupValues()...)
	has := false
	out := values[:0]
	for _, v := range values {
		if v == value {
			has = true
			if next {
				out = append(out, v)
			}
			continue
		}
		out = append(out, v)
	}
	if next && !has {
		out = append(out, value)
	}
	if s.props.ValueSet {
		// 受控组：只回调最新列表，不落库（渲染面随宿主 props 翻转——官方
		// 'value' in restProps effect 语义）。
	} else {
		s.values = out
	}
	if s.props.OnChange != nil {
		s.props.OnChange(append([]string{}, out...))
	}
}

func (s *checkboxGroupState) Dispose() {}

func itoaKit(i int) string {
	if i == 0 {
		return "0"
	}
	digits := ""
	for i > 0 {
		digits = string(rune('0'+i%10)) + digits
		i /= 10
	}
	return digits
}
