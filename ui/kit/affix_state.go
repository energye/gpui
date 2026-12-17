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

// 实现模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）。

// affix_state.go — Affix。固定态由窗口滚动
// 驱动：订阅滚动 → 重建；固定时子内容按视口 offsetTop/offsetBottom 摆放。

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// Affix builds one antd Affix (wraps its single child content).
func Affix(props AffixProps, children ...Widget) Widget {
	return affixWidget{props: props, children: children}
}

type affixWidget struct {
	props    AffixProps
	children []Widget
}

func (w affixWidget) CreateState() State {
	return &affixState{props: w.props, children: w.children}
}

type affixState struct {
	StateBase
	props        AffixProps
	children     []Widget
	lastScroll   float64
	lastAffixed  bool
	inited       bool
	removeScroll func()
	affixed      bool
	scrollTarget ScrollTarget
}

func (s *affixState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(affixWidget); ok {
		s.props = w.props
		s.children = w.children
	}
}

func (s *affixState) Build(ctx BuildContext) Widget {
	if p := s.props.Target; p != nil {
		if s.scrollTarget != p {
			if s.removeScroll != nil {
				s.removeScroll()
			}
			s.scrollTarget = p
			s.removeScroll = p.AddScrollHandler(func(y float64) {
				if y != s.lastScroll {
					s.lastScroll = y
					s.SetState(func() {})
				}
			})
		}
		s.props.ScrollY = p.ScrollY()
		s.props.ViewportH = p.ViewportH()
		s.lastScroll = s.props.ScrollY
	} else {
		if s.scrollTarget != nil {
			if s.removeScroll != nil {
				s.removeScroll()
				s.removeScroll = nil
			}
			s.scrollTarget = nil
		}
		if w := ctx.Window(); w != nil {
			if s.removeScroll == nil {
				s.removeScroll = w.AddScrollHandler(func(y float64) {
					if y != s.lastScroll {
						s.lastScroll = y
						s.SetState(func() {})
					}
				})
			}
			s.props.ScrollY = w.PageScrollY()
			s.lastScroll = s.props.ScrollY
		}
	}
	affixed := AffixAffixed(s.props)
	if !s.inited {
		s.inited = true
		s.affixed = affixed
		s.lastAffixed = affixed
	} else if affixed != s.lastAffixed {
		s.lastAffixed = affixed
		s.affixed = affixed
		if s.props.OnChange != nil {
			s.props.OnChange(affixed)
		}
	}
	return affixBodyWidget{st: s, props: s.props, children: s.children}
}

func (s *affixState) Dispose() {
	if s.removeScroll != nil {
		s.removeScroll()
		s.removeScroll = nil
	}
}

// affixBodyWidget lays the wrapped content: in flow when not fixed, pinned at
// viewport offsetTop/offsetBottom (content-space y = scrollY + viewportY - top).
type affixBodyWidget struct {
	st       *affixState
	props    AffixProps
	children []Widget
}

func (w affixBodyWidget) childWidgets() []Widget { return w.children }

func (w affixBodyWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	inst := BuildAffix(ctx.ScopeCtx(), w.props)
	pw, ph := inst.Size()
	canvas := rendering.NewAbsoluteBox(pw, ph)
	y := 0.0
	if inst.Affixed() {
		if w.props.OffsetBottomSet {
			y = w.props.ScrollY + w.props.ViewportH - w.props.OffsetBottom - ph - w.props.Top
		} else {
			y = w.props.ScrollY + inst.FixedTop() - w.props.Top
		}
		if y < 0 {
			y = 0
		}
	}
	if len(children) > 0 && children[0] != nil {
		canvas.Place(prim.NewSizedBox(pw, ph, children[0]), 0, y)
	}
	return canvas
}
