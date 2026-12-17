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

// 实现模式：INSTANCE（State 持 *AnchorInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// anchor_state.go — Anchor。

// Anchor builds one antd Anchor.
func Anchor(props AnchorProps) Widget { return anchorWidget{props: props} }

type anchorWidget struct{ props AnchorProps }

func (w anchorWidget) CreateState() State { return &anchorState{props: w.props} }

type anchorState struct {
	StateBase
	props         AnchorProps
	inst          *AnchorInstance
	removeScroll  func()
	anchorTop     float64
	anchorTopRead bool
	topProbe      bool
}

func (s *anchorState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(anchorWidget); ok {
		s.props = w.props
	}
}

func (s *anchorState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildAnchor(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	if len(s.props.Items) == 0 {
		return SizedBox(0, 0, nil)
	}
	if w := ctx.Window(); w != nil {
		s.inst.SetWindow(w)
		if s.removeScroll == nil {
			s.removeScroll = w.AddScrollHandler(func(y float64) { s.inst.updateScroll(y) })
		}
	}
	content := Widget(renderObjectWidget{ro: s.inst.Outer()})
	if AnchorAffix(s.props) {
		id := s.props.TrackID + "#affix-self"
		content = TrackedRect(id, content)
		if w := ctx.Window(); w != nil && !s.anchorTopRead && !s.topProbe {
			s.topProbe = true
			w.Post(func() {
				s.topProbe = false
				if rc, ok := TrackedRects(w.RootNode())[id]; ok {
					s.anchorTop = rc.Min.Y
					s.anchorTopRead = true
					s.SetState(func() {})
				}
			})
		}
		return Affix(AffixProps{
			OffsetTop:   s.props.OffsetTop,
			Top:         s.anchorTop,
			Width:       s.props.Width,
			ChildHeight: s.inst.h,
			TrackID:     s.props.TrackID + "#affix",
		}, content)
	}
	return content
}

func (s *anchorState) Dispose() {
	if s.removeScroll != nil {
		s.removeScroll()
		s.removeScroll = nil
	}
	s.inst = nil
}
