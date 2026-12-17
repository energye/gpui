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

// 实现模式：INSTANCE（State 持 *CollapseInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

import "github.com/energye/gpui/ui/rendering"

// collapse_state.go — Collapse。

// Collapse builds one antd Collapse.
func Collapse(props CollapseProps) Widget { return collapseWidget{props: props} }

type collapseWidget struct{ props CollapseProps }

func (w collapseWidget) CreateState() State { return &collapseState{props: w.props} }

type collapseState struct {
	StateBase
	props  CollapseProps
	inst   *CollapseInstance
	ticker *kitMotionTicker
}

func (s *collapseState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(collapseWidget); ok {
		s.props = w.props
	}
}

func (s *collapseState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildCollapse(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	s.inst.onMotionStart = func() {
		syncKitMotionTicker(ctx, &s.ticker, true, s.advanceMotion)
	}
	syncKitMotionTicker(ctx, &s.ticker, s.inst.motionRunning(), s.advanceMotion)
	if len(s.props.Items) == 0 {
		return SizedBox(0, 0, nil)
	}
	inst := s.inst
	if s.props.ExpandIcon == nil && !collapseHasExtraWidget(s.props) {
		return renderObjectWidget{ro: inst.Outer()}
	}
	overlays := []Widget{renderObjectWidget{ro: inst.Outer()}}
	for _, it := range s.props.Items {
		rc, ok := inst.headerRects[it.Key]
		if !ok {
			continue
		}
		headerH := rc.Size().Height
		showArrow := !(it.ShowArrowSet && !it.ShowArrow)
		active := CollapseHasKey(inst.active, it.Key)
		if s.props.ExpandIcon != nil && showArrow {
			iconX := inst.r.HeaderPadL + inst.r.IconGapStart
			if s.props.ExpandIconPlacement == "end" {
				iconX = inst.w - inst.r.HeaderPadR - inst.r.IconSize
			}
			w := s.props.ExpandIcon(active)
			iconOverlay := Widget(hitTransparentWidget{child: SizedBox(inst.r.IconSize, inst.r.IconSize, Center(w))})
			if s.props.TrackID != "" {
				iconOverlay = TrackedRect(s.props.TrackID+"#icon-"+it.Key, iconOverlay)
			}
			overlays = append(overlays, Positioned(iconX, rc.Min.Y+(headerH-inst.r.IconSize)/2, iconOverlay))
		}
		if it.ExtraWidget != nil {
			extra := Flex(FlexProps{Justify: FlexJustifyEnd, Align: FlexAlignCenter, AlignSet: true, Width: inst.w},
				Padding(EdgeInsets{Right: inst.r.HeaderPadR}, it.ExtraWidget))
			extraOverlay := Widget(hitTransparentWidget{child: SizedBox(inst.w, headerH, extra)})
			if s.props.TrackID != "" {
				extraOverlay = TrackedRect(s.props.TrackID+"#extra-"+it.Key, extraOverlay)
			}
			overlays = append(overlays, Positioned(0, rc.Min.Y, extraOverlay))
		}
	}
	return Stack(overlays...)
}

func collapseHasExtraWidget(p CollapseProps) bool {
	for _, it := range p.Items {
		if it.ExtraWidget != nil {
			return true
		}
	}
	return false
}

// hitTransparentWidget marks the produced render object as paint-only.
type hitTransparentWidget struct{ child Widget }

func (w hitTransparentWidget) childWidgets() []Widget { return []Widget{w.child} }

func (w hitTransparentWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	if len(children) == 0 {
		return nil
	}
	ro := children[0]
	if ht, ok := ro.(interface{ SetHitTransparent(bool) }); ok {
		ht.SetHitTransparent(true)
	}
	return ro
}

// advanceMotion steps the body/arrow transition and re-layouts the face.
func (s *collapseState) advanceMotion(dt float64) bool {
	active := s.inst.advanceMotion(dt)
	s.SetState(func() {})
	return active
}

func (s *collapseState) Dispose() {
	if s.ticker != nil {
		removeStateTicker(s.Context(), s.ticker)
		s.ticker = nil
	}
	s.inst = nil
}
