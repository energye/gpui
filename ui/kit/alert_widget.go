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

// 实现模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）。

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
)

// Alert builds one antd Alert（官方 root flex center + 四态
// bg/border + icon/title/description/close/actions 面）.
func Alert(props AlertProps) Widget { return alertWidget{props: props} }

type alertWidget struct{ props AlertProps }

func (w alertWidget) CreateState() State { return &alertState{props: w.props} }

type alertState struct {
	StateBase
	props  AlertProps
	closed bool
	// smooth-closed：0→1 关闭相位；透明度/高度按 motionEaseInOutCirc 收起。
	closing    bool
	phase      float64
	afterFired bool
	ticker     *kitMotionTicker
}

func (s *alertState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(alertWidget); ok {
		s.props = w.props
		if s.closed {
			// 宿主重新挂载（受控数据流）→ 复活。
			s.closed = false
			s.afterFired = false
		}
	}
}

func (s *alertState) Build(ctx BuildContext) Widget {
	if s.closed {
		return nil
	}
	p := s.props
	seed := ctx.Theme()
	r := ResolveAlert(seed, p)

	sectionIndex := -1
	var items []Widget
	showIcon := p.ShowIcon
	if p.Banner && !p.ShowIconSet {
		showIcon = true
	}
	rtl := ctx.Dir() == scope.DirRTL
	inline := func(left, right float64) EdgeInsets {
		if rtl {
			return EdgeInsets{Left: right, Right: left}
		}
		return EdgeInsets{Left: left, Right: right}
	}
	// icon（showIcon；IconWidget renders regardless like official custom icon demo）
	if p.IconWidget != nil || showIcon {
		var iconW Widget
		typedIcon := p.SuccessIcon
		switch p.Type {
		case AlertTypeInfo:
			typedIcon = p.InfoIcon
		case AlertTypeWarning:
			typedIcon = p.WarningIcon
		case AlertTypeError:
			typedIcon = p.ErrorIcon
		}
		if p.IconWidget != nil {
			iconW = p.IconWidget
		} else if typedIcon != nil {
			iconW = typedIcon
		} else {
			ip := IconProps{Name: r.IconName, Variant: "filled"}
			size := r.IconSize
			if r.HasDescription {
				size = r.DescIconSize
			}
			ip.Size, ip.SizeSet = size, true
			ip.Color, ip.ColorSet = colorString(r.IconColor), true
			iconW = Icon(ip)
		}
		iconW = Padding(EdgeInsets{Right: inline(0, r.IconMarginEnd).Right, Left: inline(0, r.IconMarginEnd).Left, Top: p.Styles.IconMarginTop}, iconW)
		items = append(items, iconW)
	}
	// section（title + description）
	section := []Widget{}
	if p.TitleWidget != nil || p.Title != "" {
		var titleW Widget
		if p.TitleWidget != nil {
			titleW = p.TitleWidget
		} else {
			tw := []TextOption{TextColor(r.TitleColor)}
			if r.HasDescription {
				tw = append(tw, TextSize(r.TitleFontSize))
			}
			titleW = Text(p.Title, tw...)
		}
		if r.HasDescription {
			section = append(section, Padding(EdgeInsets{Bottom: seed.MarginXS}, titleW))
		} else {
			section = append(section, titleW)
		}
	}
	if p.Description != "" {
		section = append(section, Text(p.Description, TextSize(r.DescFontSize), TextColor(r.DescColor)))
	}
	var sectionW Widget
	if len(section) == 1 {
		sectionW = section[0]
	} else if len(section) > 1 {
		sectionW = ColumnSpacing(0, section...)
	}
	if sectionW != nil {
		sectionIndex = len(items)
		items = append(items, Padding(inline(0, seed.MarginXS),
			timelineSectionStretch(sectionW)))
	}
	// actions
	if p.Action != nil {
		items = append(items, Padding(EdgeInsets{Left: inline(seed.MarginXS, 0).Left, Right: inline(seed.MarginXS, 0).Right, Top: p.Styles.ActionMarginTop}, p.Action))
	}
	// close（closable：CloseOutlined 图标或 closeText 文本）
	if p.Closable || p.CloseIcon != nil {
		var closeW Widget
		if p.CloseIcon != nil {
			closeW = p.CloseIcon
		} else if p.CloseText != "" {
			closeW = Text(p.CloseText, TextSize(r.DescFontSize), TextColor(seed.ColorTextTertiary))
		} else {
			ip := IconProps{Name: "close", Variant: "outlined"}
			ip.Size, ip.SizeSet = r.CloseFontSize, true
			ip.Color, ip.ColorSet = colorString(seed.ColorTextTertiary), true
			closeW = Icon(ip)
		}
		onClose := p.OnClose
		cw := Interactive(closeW, func() {
			s.startClose(ctx, onClose)
		}, false, p.TrackID+"-close")
		if p.TrackID != "" {
			// 关闭热区独立锚（audit 点击直达图标中心，无 frac 猜值）。
			cw = TrackedRect(p.TrackID+"-close-icon", cw)
		}
		items = append(items, Padding(EdgeInsets{Left: inline(seed.MarginXS, 0).Left, Right: inline(seed.MarginXS, 0).Right, Top: p.Styles.CloseMarginTop}, cw))
	}

	align := prim.CrossCenter
	if p.Styles.RootAlign == "flex-start" {
		align = prim.CrossStart
	}
	root := Widget(alertRootWidget{children: items, sectionAt: sectionIndex, align: align})
	padV, padH := r.PadV, r.PadH
	if r.HasDescription {
		padV, padH = r.WithDescPadV, r.WithDescPadH
	}
	// 官方 alert height auto 含 1px 边框（边框盒模型）：边框由 DecoratedBox 画，
	// 但不占尺寸，这里把边框宽计入内边距（否则整体矮 2px；basic 38 vs 官方 40）。
	if r.BorderColor.A > 0 {
		padV += seed.LineWidth
		padH += seed.LineWidth
	}
	root = Padding(EdgeInsets{Top: padV, Bottom: padV, Left: padH, Right: padH}, root)
	spec := PrimDecorSpec{Bg: r.Bg, Radius: r.Radius}
	if r.BorderColor.A > 0 {
		spec.Border = r.BorderColor
		spec.BorderWidth = seed.LineWidth
	}
	box := Widget(DecoratedBox(spec, root))
	if s.closing {
		frac := 1 - alertEaseInOutCirc(s.phase)
		box = Opacity(clamp01(frac), alertHeightWidget{progress: frac, offsetTop: padV, child: box})
	}
	syncKitMotionTicker(ctx, &s.ticker, s.closing, s.advanceClose)
	return box
}

// startClose begins smooth-closed（reduced-motion 直接收尾）.
func (s *alertState) startClose(ctx BuildContext, onClose func()) {
	if s.closed || s.closing {
		return
	}
	if onClose != nil {
		onClose()
	}
	motion := ctx.Motion().MotionEnabled() && !ctx.Motion().ReducedMotion
	if !motion {
		s.closed = true
		s.fireAfterClose()
		s.SetState(func() {})
		return
	}
	s.closing = true
	s.phase = 0
	s.afterFired = false
	s.SetState(func() {})
}

// advanceClose steps the collapse/fade（motionDurationSlow/EaseInOutCirc）.
func (s *alertState) advanceClose(dt float64) bool {
	ctx := s.Context()
	dur := 0.3
	if ctx != nil {
		if d := motionSeconds(ctx.Theme().MotionDurationSlow); d > 0 {
			dur = d
		}
	}
	s.phase += dt / dur
	if s.phase >= 1 {
		s.phase = 1
		s.closing = false
		s.closed = true
		s.fireAfterClose()
		s.SetState(func() {})
		return false
	}
	s.SetState(func() {})
	return true
}

func (s *alertState) fireAfterClose() {
	if s.afterFired {
		return
	}
	s.afterFired = true
	if s.props.AfterClose != nil {
		s.props.AfterClose()
	}
}

// alertEaseInOutCirc = cubic-bezier(0.78, 0.14, 0.15, 0.86)（官方 motionEaseInOutCirc）.
func alertEaseInOutCirc(p float64) float64 {
	return cubicBezierY(p, 0.78, 0.14, 0.15, 0.86)
}

// alertHeightWidget reports Progress×natural content height and clips paint.
type alertHeightWidget struct {
	progress  float64
	offsetTop float64
	child     Widget
}

func (w alertHeightWidget) childWidget() Widget { return w.child }

func (w alertHeightWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	n := rendering.NewHeightTransition(child, w.progress)
	n.OffsetTop = w.offsetTop
	return n
}

// timelineSectionStretch makes the section eat the main axis（官方 section
// flex:1 语义——私有复用命名）.
func timelineSectionStretch(child Widget) Widget { return alertSectionWidget{child: child} }

type alertSectionWidget struct{ child Widget }

func (w alertSectionWidget) childWidget() Widget { return w.child }

func (w alertSectionWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	return prim.NewFlexBoxMin(false, 0, prim.CrossStart, ctx.Dir(), []rendering.RenderObject{child})
}

// alertRootWidget is a full-width center-aligned row（官方 root 块级 flex
// center：主轴铺满父宽、section flex:1 吃中间、close 贴右缘）.
type alertRootWidget struct {
	children  []Widget
	sectionAt int
	align     prim.CrossAlign
}

func (w alertRootWidget) childWidgets() []Widget { return w.children }

func (w alertRootWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	items := make([]prim.FlexItem, 0, len(children))
	for i, ro := range children {
		flex := 0
		if i == w.sectionAt {
			flex = 1 // section 吃主轴（官方块级铺满：close 贴右缘，K6 tight 已通）
		}
		items = append(items, prim.FlexItem{Child: ro, Flex: flex})
	}
	return prim.NewFlexBoxItems(true, 0, w.align, ctx.Dir(), items)
}

func (s *alertState) Dispose() {
	if s.ticker != nil {
		removeStateTicker(s.Context(), s.ticker)
		s.ticker = nil
	}
}
