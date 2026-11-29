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

// float_button_group.go — FloatButton.Group（普通组 + 菜单模式 click/hover）
// 与 FloatButton.BackTop（滚动到顶）。声明式 Widget，菜单展开走 State。

// FloatButtonGroup builds one FloatButton.Group（声明式入口）.
func FloatButtonGroup(props FloatButtonGroupProps) Widget {
	return floatButtonGroupWidget{props: props}
}

type floatButtonGroupWidget struct{ props FloatButtonGroupProps }

func (w floatButtonGroupWidget) CreateState() State {
	return &floatButtonGroupState{props: w.props}
}

type floatButtonGroupState struct {
	StateBase
	props FloatButtonGroupProps
	open  bool // 非受控展开态
}

func (s *floatButtonGroupState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(floatButtonGroupWidget); ok {
		s.props = w.props
	}
}

func (s *floatButtonGroupState) isOpen() bool {
	if s.props.OpenSet {
		return s.props.Open
	}
	return s.open
}

func (s *floatButtonGroupState) toggle() {
	if s.props.Disabled {
		return
	}
	if s.props.OpenSet {
		// 受控：只回调，外部改 Open。
		if s.props.OnOpenChange != nil {
			s.props.OnOpenChange(!s.props.Open)
		}
		return
	}
	s.open = !s.open
	if s.props.OnOpenChange != nil {
		s.props.OnOpenChange(s.open)
	}
	s.SetState(func() {})
}

func (s *floatButtonGroupState) Build(ctx BuildContext) Widget {
	p := s.props
	// 普通组（无 trigger）：纵向堆叠所有子按钮。
	if !FloatButtonIsMenuMode(p) {
		items := make([]Widget, 0, len(p.Children))
		for _, c := range p.Children {
			items = append(items, c)
		}
		return ColumnSpacing(ctx.Theme().Padding, items...)
	}

	// 菜单模式：trigger 按钮 + 展开列表（open 时显示子项）。
	triggerProps := DefaultFloatButtonProps()
	triggerProps.Type = p.Type
	triggerProps.Shape = p.Shape
	triggerProps.TrackID = p.TrackID + "-trigger"
	triggerProps.OnClick = s.toggle
	if s.isOpen() {
		triggerProps.Icon = p.CloseIcon
		if triggerProps.Icon == "" {
			triggerProps.Icon = "CloseOutlined"
		}
	} else {
		triggerProps.Icon = p.Icon
		if triggerProps.Icon == "" {
			triggerProps.Icon = "FileTextOutlined"
		}
	}
	trigger := FloatButton(triggerProps)
	triggerW := trigger
	if p.Trigger == FloatButtonTriggerHover {
		triggerW = GestureBox(trigger, GestureProps{
			Label: p.TrackID + "-hover",
			OnState: func(st WidgetState) {
				hovered := st.Has(StateHover)
				if hovered && !s.isOpen() {
					s.setOpen(true)
				} else if !hovered && s.isOpen() {
					s.setOpen(false)
				}
			},
		})
	}

	if !s.isOpen() {
		return triggerW
	}
	// 子项绝对浮层（官方 absolute overlay）：Stack 里 trigger 为非定位子（决定
	// Stack 尺寸），展开子项用 Positioned 出流摆放——不撑开布局；placement 决定
	// 方向（默认 top）。RenderStack 命中按子偏移先于自身 bounds，浮层外扩可点。
	r := ResolveFloatButton(ctx.Theme(), triggerProps)
	step := r.Size + ctx.Theme().Padding
	kids := make([]Widget, 0, len(p.Children)+1)
	kids = append(kids, triggerW)
	for i, c := range p.Children {
		d := float64(i+1) * step
		var x, y float64
		switch p.Placement {
		case FloatButtonPlaceBottom:
			y = d
		case FloatButtonPlaceLeft:
			x = -d
		case FloatButtonPlaceRight:
			x = d
		default: // top / 空
			y = -d
		}
		kids = append(kids, Positioned(x, y, c))
	}
	return Stack(kids...)
}

// setOpen applies an open change (controlled: callback only; else state).
func (s *floatButtonGroupState) setOpen(v bool) {
	if s.props.OpenSet {
		if s.props.OnOpenChange != nil {
			s.props.OnOpenChange(v)
		}
		return
	}
	if s.open == v {
		return
	}
	s.open = v
	if s.props.OnOpenChange != nil {
		s.props.OnOpenChange(v)
	}
	s.SetState(func() {})
}

// FloatButtonBackTop builds one FloatButton.BackTop（声明式入口）.
func FloatButtonBackTop(props FloatButtonBackTopProps) Widget {
	return floatButtonBackTopWidget{props: props}
}

type floatButtonBackTopWidget struct{ props FloatButtonBackTopProps }

func (w floatButtonBackTopWidget) CreateState() State {
	return &floatButtonBackTopState{props: w.props}
}

type floatButtonBackTopState struct {
	StateBase
	props        FloatButtonBackTopProps
	lastScroll   float64
	removeScroll func()
}

func (s *floatButtonBackTopState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(floatButtonBackTopWidget); ok {
		s.props = w.props
	}
}

func (s *floatButtonBackTopState) Build(ctx BuildContext) Widget {
	p := s.props
	// 可见性：页滚 < visibilityHeight 隐藏（官方语义）；订阅页滚变化重建。
	sy := 0.0
	if w := ctx.Window(); w != nil {
		if s.removeScroll == nil {
			s.removeScroll = w.AddScrollHandler(func(y float64) {
				if y != s.lastScroll {
					s.lastScroll = y
					s.SetState(func() {})
				}
			})
		}
		sy = w.PageScrollY()
		s.lastScroll = sy
	}
	if !FloatButtonBackTopVisible(p, sy) {
		return SizedBox(0, 0, nil)
	}
	// BackTop 是带向上箭头的 FloatButton；点击回顶（滚动归宿主，此处回调）。
	fb := DefaultFloatButtonProps()
	fb.Icon = "VerticalAlignTopOutlined"
	fb.Shape = FloatButtonShapeCircle
	fb.TrackID = p.TrackID
	// duration 传给宿主回顶动画时长（visibilityHeight 决定显隐，滚动宿主读 PageScrollY）。
	duration := p.Duration
	if duration == 0 {
		duration = 450
	}
	onClick := p.OnClick
	fb.OnClick = func() {
		if onClick != nil {
			onClick()
		}
		// 回顶：宿主滚动宿主链路（duration 毫秒动画）——回调携带时长供宿主驱动。
		if w := ctx.Window(); w != nil {
			w.ScrollToTop(duration)
		}
	}
	return FloatButton(fb)
}

func (s *floatButtonBackTopState) Dispose() {
	if s.removeScroll != nil {
		s.removeScroll()
		s.removeScroll = nil
	}
}

// FloatButtonBackTopVisible reports whether BackTop shows at the given scroll
// height (official: scrollTop >= visibilityHeight; 0 = always visible).
func FloatButtonBackTopVisible(p FloatButtonBackTopProps, scrollTop float64) bool {
	return scrollTop >= float64(p.VisibilityHeight)
}
