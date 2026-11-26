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
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// Alert builds one antd Alert（widget 组合；官方 root flex center + 四态
// bg/border + icon/title/description/close/actions 面）.
func Alert(props AlertProps) Widget { return alertWidget{props: props} }

type alertWidget struct{ props AlertProps }

func (w alertWidget) CreateState() State { return &alertState{props: w.props} }

type alertState struct {
	StateBase
	props  AlertProps
	closed bool
}

func (s *alertState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(alertWidget); ok {
		s.props = w.props
		if s.closed {
			// 宿主重新挂载（受控数据流）→ 复活。
			s.closed = false
		}
	}
}

func (s *alertState) Build(ctx BuildContext) Widget {
	if s.closed {
		return nil // 官方 smooth-closed：关闭即移除
	}
	p := s.props
	seed := ctx.Theme()
	r := ResolveAlert(seed, p)

	sectionIndex := -1
	var items []Widget
	// icon（showIcon）
	if p.ShowIcon {
		ip := IconProps{Name: r.IconName, Variant: "filled"}
		size := r.IconSize
		if r.HasDescription {
			size = r.DescIconSize
		}
		ip.Size, ip.SizeSet = size, true
		ip.Color, ip.ColorSet = colorString(r.IconColor), true
		padEnd := r.IconMarginEnd
		items = append(items, Padding(EdgeInsets{Right: padEnd}, Icon(ip)))
	}
	// section（title + description）
	section := []Widget{}
	if p.Title != "" {
		tw := []TextOption{TextColor(r.TitleColor)}
		if r.HasDescription {
			tw = append(tw, TextSize(r.TitleFontSize))
			section = append(section, Padding(EdgeInsets{Bottom: seed.MarginXS},
				Text(p.Title, tw...)))
		} else {
			section = append(section, Text(p.Title, tw...))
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
		items = append(items, Padding(EdgeInsets{Right: seed.MarginXS},
			timelineSectionStretch(sectionW)))
	}
	// actions
	if p.Action != nil {
		items = append(items, Padding(EdgeInsets{Left: seed.MarginXS}, p.Action))
	}
	// close（closable：CloseOutlined 图标或 closeText 文本）
	if p.Closable {
		var closeW Widget
		if p.CloseText != "" {
			closeW = Text(p.CloseText, TextSize(r.DescFontSize), TextColor(seed.ColorTextTertiary))
		} else {
			ip := IconProps{Name: "close", Variant: "outlined"}
			ip.Size, ip.SizeSet = r.CloseFontSize, true
			ip.Color, ip.ColorSet = colorString(seed.ColorTextTertiary), true
			closeW = Icon(ip)
		}
		onClose := p.OnClose
		cw := Interactive(closeW, func() {
			s.closed = true
			if onClose != nil {
				onClose()
			}
			s.SetState(func() {})
		}, false, p.TrackID+"-close")
		if p.TrackID != "" {
			// 关闭热区独立锚（audit 点击直达图标中心，无 frac 猜值）。
			cw = TrackedRect(p.TrackID+"-close-icon", cw)
		}
		items = append(items, Padding(EdgeInsets{Left: seed.MarginXS}, cw))
	}

	var root Widget = alertRootWidget{children: items, sectionAt: sectionIndex}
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
	return DecoratedBox(spec, root)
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
	return prim.NewFlexBoxItems(true, 0, prim.CrossCenter, ctx.Dir(), items)
}
