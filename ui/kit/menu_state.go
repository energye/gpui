//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// 实现模式：INSTANCE（State 持 *MenuInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// menu_state.go — Menu。子菜单浮层（纵向/横向）经窗口 PopupHost 出流。

import (
	"github.com/energye/gpui/ui/rendering"
)

// Menu builds one antd Menu.
func Menu(props MenuProps) Widget { return menuWidget{props: props} }

type menuWidget struct{ props MenuProps }

func (w menuWidget) CreateState() State { return &menuState{props: w.props} }

type menuState struct {
	StateBase
	props MenuProps
	inst  *MenuInstance
}

func (s *menuState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(menuWidget); ok {
		s.props = w.props
	}
}

func (s *menuState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildMenu(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	s.inst.onChanged = func() { s.SetState(func() {}) }
	if w := ctx.Window(); w != nil {
		s.inst.SetWindow(w)
		s.inst.popups = w.Popups()
		if a, b := w.Size(); a > 0 && b > 0 {
			s.inst.viewportW, s.inst.viewportH = float64(a), float64(b)
		}
		s.inst.scroll = w.PageScrollY()
		n := 0
		if s.inst.activeKey != "" {
			n = 1
		}
		w.SetOverlayCount("popup", n)
	}
	base := Widget(menuWrapWidget{child: renderObjectWidget{ro: s.inst.outer}, inst: s.inst})
	if !menuHasItemWidgets(s.props.Items) {
		return base
	}
	overlays := []Widget{base}
	for _, row := range s.inst.rows {
		if row.kind == MenuItemKindDivider {
			continue
		}
		r := s.inst.r
		x := row.x + row.padH
		if row.item.Icon != "" {
			x += r.IconSize + r.IconGap
		}
		right := row.x + row.w - row.padH
		if row.item.LabelWidget != nil {
			lab := Widget(hitTransparentWidget{child: SizedBox(right-x, row.h,
				Flex(FlexProps{Justify: FlexJustifyStart, Align: FlexAlignCenter, AlignSet: true, Width: right - x}, row.item.LabelWidget))})
			if s.props.TrackID != "" {
				lab = TrackedRect(s.props.TrackID+"#label-"+row.item.Key, lab)
			}
			overlays = append(overlays, Positioned(x, row.y, lab))
		}
		if row.item.ExtraWidget != nil {
			ex := Widget(hitTransparentWidget{child: SizedBox(row.w, row.h,
				Padding(EdgeInsets{Right: row.padH}, Flex(FlexProps{Justify: FlexJustifyEnd, Align: FlexAlignCenter, AlignSet: true, Width: row.w - row.padH}, row.item.ExtraWidget)))})
			if s.props.TrackID != "" {
				ex = TrackedRect(s.props.TrackID+"#extra-"+row.item.Key, ex)
			}
			overlays = append(overlays, Positioned(row.x, row.y, ex))
		}
	}
	return Stack(overlays...)
}

func menuHasItemWidgets(items []MenuItem) bool {
	for _, it := range items {
		if it.LabelWidget != nil || it.ExtraWidget != nil {
			return true
		}
		if menuHasItemWidgets(it.Children) {
			return true
		}
	}
	return false
}

func (s *menuState) Dispose() {
	if s.inst != nil {
		s.inst.delay.Cancel()
		s.inst.closePopup(false)
	}
	s.inst = nil
}

// menuWrapWidget captures the laid-out menu render object (popup anchor source).
type menuWrapWidget struct {
	child Widget
	inst  *MenuInstance
}

func (w menuWrapWidget) childWidgets() []Widget { return []Widget{w.child} }

func (w menuWrapWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	if len(children) == 0 {
		return nil
	}
	w.inst.triggerRO = children[0]
	return children[0]
}
