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
)

// Checkbox builds one antd Checkbox（render 实例模式）.
func Checkbox(props CheckboxProps) Widget { return checkboxWidget{props: props} }

type checkboxWidget struct{ props CheckboxProps }

func (w checkboxWidget) CreateState() State { return &checkboxState{props: w.props} }

type checkboxState struct {
	StateBase
	props       CheckboxProps
	inst        *CheckboxInstance
	ticker      *kitMotionTicker
	node        *focus.FocusNode
	autoFocused bool
}

func (s *checkboxState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(checkboxWidget); ok {
		s.props = w.props
	}
}

func (s *checkboxState) Build(ctx BuildContext) Widget {
	p := s.props
	if p.Controller != nil {
		p.Controller.state = s
	}
	if p.Children != nil {
		// The instance paints only the box; the rich child renders beside it and
		// owns the remaining width.
		p.Label = ""
	}
	if s.inst == nil {
		s.inst = BuildCheckbox(ctx.ScopeCtx(), p)
	} else {
		s.inst.updateProps(p)
	}
	s.inst.onWaveStart = func() { s.syncWaveTicker(ctx) }
	s.syncWaveTicker(ctx)
	s.registerFocus(ctx)
	outer := Widget(renderObjectWidget{ro: s.inst.Outer()})
	if s.props.Children != nil {
		inst := s.inst
		child := GestureBox(s.props.Children, GestureProps{Label: "checkbox-child", OnTap: func() {
			inst.toggle()
			if n := inst.FocusNode(); n != nil {
				n.RequestFocus()
			}
		}})
		pad := ResolveCheckbox(ctx.Theme(), s.props).LabelPad
		return RowSpacing(pad, outer, child)
	}
	return outer
}

// bindCheckboxFocus wires focus callbacks and the Group identity label.
func bindCheckboxFocus(n *focus.FocusNode, p CheckboxProps) {
	if n == nil {
		return
	}
	if p.groupName != "" {
		n.DebugLabel = p.groupName + "." + p.Value
	}
	n.OnFocusChange = func(focused bool) {
		if focused {
			if p.OnFocus != nil {
				p.OnFocus()
			}
		} else if p.OnBlur != nil {
			p.OnBlur()
		}
	}
}

// syncWaveTicker 启停 wave 波纹 ticker.
func (s *checkboxState) syncWaveTicker(ctx BuildContext) {
	syncKitMotionTicker(ctx, &s.ticker, s.inst != nil && s.inst.waveRunning(), s.inst.advanceWave)
}

func (s *checkboxState) registerFocus(ctx BuildContext) {
	n, autoFocused := syncFocusRegistration(ctx, s.inst.FocusNode(), s.node, s.props.AutoFocus, s.autoFocused)
	s.autoFocused = autoFocused
	bindCheckboxFocus(n, s.props)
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
			groupName:  s.props.Name,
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
		var optionW Widget = SizedBox(w, h, Checkbox(p))
		if o.LabelWidget != nil {
			p.Label = ""
			p.Children = o.LabelWidget
			optionW = Checkbox(p)
		}
		items = append(items, TrackedRect(s.props.TrackID+"opt"+itoaKit(i), optionW))
	}
	if len(s.props.Children) == 0 {
		return RowSpacing(gap, items...)
	}
	// Typed group children with 24-grid spans.
	var childRows []Widget
	var row []Widget
	used := 0
	width := s.props.Width
	flush := func() {
		if len(row) > 0 {
			childRows = append(childRows, RowSpacing(gap, row...))
			row, used = nil, 0
		}
	}
	for ci, ch := range s.props.Children {
		ci, ch := ci, ch
		span := ch.Span
		if span <= 0 || span > 24 {
			span = 24
		}
		if used+span > 24 {
			flush()
		}
		var cw Widget
		if width > 0 {
			cw = SizedBox(width*float64(span)/24, 0, ch.Build(checked[ch.Value], func(next bool) {
				s.toggleOption(ch.Value, next)
			}))
		} else {
			cw = ch.Build(checked[ch.Value], func(next bool) {
				s.toggleOption(ch.Value, next)
			})
		}
		if s.props.TrackID != "" {
			cw = TrackedRect(s.props.TrackID+"child"+itoaKit(ci), cw)
		}
		row = append(row, cw)
		used += span
		if used == 24 {
			flush()
		}
	}
	flush()
	if len(items) > 0 {
		childRows = append([]Widget{RowSpacing(gap, items...)}, childRows...)
	}
	return ColumnSpacing(gap, childRows...)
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
