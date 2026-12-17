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

// 实现模式：INSTANCE（State 持 *TabsInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// tabs_state.go — Tabs。

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// Tabs builds one antd Tabs.
func Tabs(props TabsProps) Widget { return tabsWidget{props: props} }

type tabsWidget struct{ props TabsProps }

func (w tabsWidget) CreateState() State { return &tabsState{props: w.props} }

type tabsState struct {
	StateBase
	props      TabsProps
	inst       *TabsInstance
	ticker     *kitMotionTicker
	extraTrees map[string]*elementTree
	barTree    *elementTree
	retry      bool
}

func (s *tabsState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(tabsWidget); ok {
		s.props = w.props
	}
}

func (s *tabsState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildTabs(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	s.inst.onMotionStart = func() {
		syncKitMotionTicker(ctx, &s.ticker, true, s.advanceMotion)
	}
	syncKitMotionTicker(ctx, &s.ticker, s.inst.swechRunning(), s.advanceMotion)
	s.inst.onChanged = func() { s.SetState(func() {}) }

	if len(s.props.Items) == 0 {
		return SizedBox(0, 0, nil)
	}

	// tabBarExtraContent：measure Widget slots and reserve bar width.
	if s.props.TabBarExtra != nil {
		lw := s.measureExtra(ctx, "left", s.props.TabBarExtra.Left)
		rw := s.measureExtra(ctx, "right", s.props.TabBarExtra.Right)
		s.inst.SetBarExtras(lw, rw)
	} else {
		s.inst.SetBarExtras(0, 0)
		s.unmountExtra("left")
		s.unmountExtra("right")
	}

	// PopupHost wiring for the overflow menu.
	if w := ctx.Window(); w != nil {
		s.inst.SetPopups(w.Popups())
		n := 0
		if s.inst.moreOpen {
			n = 1
		}
		w.SetOverlayCount("tabs-popup", n)
		s.inst.SyncMorePopup()
		if s.inst.moreOpen && s.inst.face != nil && !s.retry {
			if abs := AbsRenderRect(s.inst.face); abs.Max.X-abs.Min.X <= 0 {
				s.retry = true
				w.Post(func() {
					s.retry = false
					s.SetState(func() {})
				})
			}
		}
	}

	var out Widget = renderObjectWidget{ro: s.inst.Outer()}
	if s.props.TabBarRender != nil {
		out = s.buildCustomBar(ctx)
	} else {
		s.unmountBar()
	}
	if s.props.TabBarExtra != nil && s.props.TabBarRender == nil {
		out = s.composeExtras(out)
	}
	return out
}

// measureExtra lays out one extra Widget slot and returns its width.
func (s *tabsState) measureExtra(ctx BuildContext, side string, w Widget) float64 {
	if w == nil {
		s.unmountExtra(side)
		return 0
	}
	if s.extraTrees == nil {
		s.extraTrees = map[string]*elementTree{}
	}
	t := s.extraTrees[side]
	if t == nil {
		t = newElementTreeFor(ctx.ScopeCtx(), ctx.Face(), ctx.Window(), ctx.App(), w)
		s.extraTrees[side] = t
	} else {
		t.SetCtx(ctx.ScopeCtx())
		t.SetRoot(w)
	}
	ro := t.RenderObject()
	if ro == nil {
		return 0
	}
	sz := ro.Layout(rendering.Constraints{MinWidth: 0, MaxWidth: s.inst.width() / 2, MinHeight: 0, MaxHeight: 200})
	return sz.Width
}

func (s *tabsState) unmountExtra(side string) {
	if s.extraTrees == nil {
		return
	}
	if t := s.extraTrees[side]; t != nil {
		t.Unmount()
		delete(s.extraTrees, side)
	}
}

// composeExtras overlays left/right extra Widget trees on the tab bar.
func (s *tabsState) composeExtras(base Widget) Widget {
	bar := s.inst.BarRect()
	items := []rendering.StackItem{{Child: s.inst.Outer()}}
	place := func(side string, right bool) {
		if s.extraTrees == nil {
			return
		}
		t := s.extraTrees[side]
		if t == nil {
			return
		}
		ro := t.RenderObject()
		if ro == nil {
			return
		}
		sz := ro.Layout(rendering.Constraints{MinWidth: 0, MaxWidth: s.inst.width() / 2, MinHeight: 0, MaxHeight: 200})
		x := bar.Min.X
		if right {
			x = bar.Max.X - sz.Width
		}
		y := bar.Min.Y + (bar.Max.Y-bar.Min.Y-sz.Height)/2
		items = append(items, rendering.StackItem{Child: ro, Positioned: true, X: x, Y: y, Width: sz.Width, Height: sz.Height})
	}
	place("left", false)
	place("right", true)
	_ = base
	return renderObjectWidget{ro: prim.NewStackBox(items)}
}

// buildCustomBar composes the renderTabBar slot above the body-only instance.
func (s *tabsState) buildCustomBar(ctx BuildContext) Widget {
	info := TabsBarInfo{Items: s.props.Items, ActiveKey: s.inst.ActiveKey(), OnSelect: func(key string) {
		s.inst.SelectKey(key)
		s.SetState(func() {})
	}}
	bar := s.props.TabBarRender(info)
	if bar == nil {
		return renderObjectWidget{ro: s.inst.Outer()}
	}
	if s.barTree == nil {
		s.barTree = newElementTreeFor(ctx.ScopeCtx(), ctx.Face(), ctx.Window(), ctx.App(), bar)
	} else {
		s.barTree.SetCtx(ctx.ScopeCtx())
		s.barTree.SetRoot(bar)
	}
	ro := s.barTree.RenderObject()
	if ro == nil {
		return renderObjectWidget{ro: s.inst.Outer()}
	}
	sz := ro.Layout(rendering.Constraints{MinWidth: s.inst.width(), MaxWidth: s.inst.width(), MinHeight: 0, MaxHeight: 400})
	s.inst.SetCustomBar(sz.Height)
	bodyY := sz.Height + s.inst.r.NavGap
	return renderObjectWidget{ro: prim.NewStackBox([]rendering.StackItem{
		{Child: ro, Positioned: true, X: 0, Y: 0, Width: s.inst.width(), Height: sz.Height},
		{Child: s.inst.Outer(), Positioned: true, X: 0, Y: bodyY, Width: s.inst.width(), Height: s.inst.bodyHv},
	})}
}

func (s *tabsState) unmountBar() {
	if s.barTree != nil {
		s.barTree.Unmount()
		s.barTree = nil
	}
}

func (s *tabsState) advanceMotion(dt float64) bool {
	return s.inst.advanceSwech(dt)
}

func (s *tabsState) Dispose() {
	if s.ticker != nil {
		removeStateTicker(s.Context(), s.ticker)
		s.ticker = nil
	}
	s.unmountExtra("left")
	s.unmountExtra("right")
	s.unmountBar()
	s.inst = nil
}
