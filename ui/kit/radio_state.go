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

// Radio builds one antd Radio（render 实例模式）.
func Radio(props RadioProps) Widget { return radioWidget{props: props} }

type radioWidget struct{ props RadioProps }

func (w radioWidget) CreateState() State { return &radioState{props: w.props} }

type radioState struct {
	StateBase
	props RadioProps
	inst  *RadioInstance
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
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *radioState) Dispose() { s.inst = nil }

// ---- Radio.Group（官方 Group：单值 toggleOption；optionType=button 直出按钮组） ----

// RadioGroup builds one antd Radio.Group.
func RadioGroup(props RadioGroupProps) Widget { return radioGroupWidget{props: props} }

type radioGroupWidget struct{ props RadioGroupProps }

func (w radioGroupWidget) CreateState() State { return &radioGroupState{props: w.props} }

type radioGroupState struct {
	StateBase
	props RadioGroupProps
	value string // 非受控活值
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
		var w, h float64
		seed := ctx.Theme()
		face := ResolveRadio(seed, RadioProps{})
		if asButton {
			face = ResolveRadioButtonFace(seed, gp, p)
			w, h = radioButtonSize(seed, ctx.Face(), face, o.Label)
		} else {
			w, h = radioWrapSize(seed, ctx.Face(), face, o.Label)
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
	}
	if s.props.OnChange != nil {
		s.props.OnChange(value)
	}
}

func (s *radioGroupState) Dispose() {}
