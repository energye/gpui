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

import "strconv"

// steps_state.go — Steps 声明式 Widget（Flutter W1-W7）。

// Steps builds one antd Steps（声明式入口）.
func Steps(props StepsProps) Widget { return stepsWidget{props: props} }

type stepsWidget struct{ props StepsProps }

func (w stepsWidget) CreateState() State { return &stepsState{props: w.props} }

type stepsState struct {
	StateBase
	props StepsProps
	inst  *StepsInstance
}

func (s *stepsState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(stepsWidget); ok {
		s.props = w.props
	}
}

func (s *stepsState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildSteps(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	if len(s.props.Items) == 0 {
		return SizedBox(0, 0, nil)
	}
	if s.props.IconRender == nil {
		return renderObjectWidget{ro: s.inst.Outer()}
	}
	overlays := []Widget{renderObjectWidget{ro: s.inst.Outer()}}
	for i := 0; i < s.inst.DisplayCount(); i++ {
		orig := s.inst.OriginIndex(i)
		if orig < 0 || orig >= len(s.props.Items) {
			continue
		}
		x, y, w, h := s.inst.IconRect(i)
		icon := Widget(hitTransparentWidget{child: SizedBox(w, h, Center(s.props.IconRender(s.props.Items[orig], orig, s.inst.ItemStatus(i))))})
		if s.props.TrackID != "" {
			icon = TrackedRect(s.props.TrackID+"#icustom"+strconv.Itoa(orig), icon)
		}
		overlays = append(overlays, Positioned(x, y, icon))
	}
	return Stack(overlays...)
}

func (s *stepsState) Dispose() { s.inst = nil }
