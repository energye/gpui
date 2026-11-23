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

// drawer_state.go — Drawer 声明式 Widget（Flutter W1-W7）。

// Drawer builds one antd Drawer（声明式入口）.
func Drawer(props DrawerProps) Widget { return drawerWidget{props: props} }

type drawerWidget struct{ props DrawerProps }

func (w drawerWidget) CreateState() State { return &drawerState{props: w.props} }

type drawerState struct {
	StateBase
	props DrawerProps
	inst  *DrawerInstance
}

func (s *drawerState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(drawerWidget); ok {
		s.props = w.props
	}
}

func (s *drawerState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildDrawer(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	if w := ctx.Window(); w != nil {
		n := 0
		if s.inst.IsOpen() {
			n = 1
		}
		w.SetOverlayCount("drawer", n)
	}
	if !s.inst.IsOpen() {
		return SizedBox(0, 0, nil)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *drawerState) Dispose() { s.inst = nil }
