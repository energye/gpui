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
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
)

// Widget is the UI description marker. The framework dispatches by concrete
// interface:
//
//	multiChildRenderWidget -> singleChildRenderWidget -> RenderWidget ->
//	StatefulWidget -> StatelessWidget
//
// User components normally implement StatelessWidget (Build) or
// StatefulWidget (CreateState); the built-in layout/widget constructors in
// this package implement the render interfaces.
type Widget interface{}

// WidgetState is the widget state-bit surface (W3; alias of the scope bit
// plane — 组件状态位是 widget 模型的公开面).
type WidgetState = scope.WidgetState

// State bits (aliases).
const (
	StateHover    = scope.StateHover
	StatePressed  = scope.StatePressed
	StateFocused  = scope.StateFocused
	StateDisabled = scope.StateDisabled
	StateLoading  = scope.StateLoading
	StateSelected = scope.StateSelected
)

// StatelessWidget builds a child widget from its configuration and the
// current BuildContext.
type StatelessWidget interface {
	Widget
	Build(ctx BuildContext) Widget
}

// StatefulWidget creates a State object that survives rebuilds.
type StatefulWidget interface {
	Widget
	CreateState() State
}

// RenderWidget produces a render node directly. Built-in leaf widgets
// (Text/Icon/...) implement it; user components normally use StatelessWidget.
type RenderWidget interface {
	Widget
	Render(ctx BuildContext) rendering.RenderObject
}

// Key identifies a widget across rebuilds. Elements are reused only when the
// concrete widget type and the key match.
type Key string

// KeyedWidget carries a Key.
type KeyedWidget interface {
	Widget
	WidgetKey() Key
}

// Stateless adapts a build function to a StatelessWidget.
func Stateless(build func(ctx BuildContext) Widget) Widget {
	return statelessFunc{build: build}
}

// Stateful adapts a state factory to a StatefulWidget.
func Stateful(create func() State) Widget {
	return statefulFunc{create: create}
}

type statelessFunc struct {
	build func(ctx BuildContext) Widget
}

func (w statelessFunc) Build(ctx BuildContext) Widget {
	if w.build == nil {
		return nil
	}
	return w.build(ctx)
}

type statefulFunc struct {
	create func() State
}

func (w statefulFunc) CreateState() State {
	if w.create == nil {
		return nil
	}
	return w.create()
}

// singleChildRenderWidget is a built-in container that wraps one child.
type singleChildRenderWidget interface {
	Widget
	childWidget() Widget
	renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject
}

// renderChildUpdater is an optional singleChildRenderWidget face: ancestor
// refreshRender (elementTree.Flush 上行重收集) calls it instead of
// renderWithChild so persistent render objects (ScrollView viewport) survive
// descendant rebuilds with their state (scroll offset) intact — Flutter
// Scrollable 持久化语义。旧路径每次 refresh 新建 viewport→scroll 归零+旧
// Scrollable 泄漏（tag close 重建后命中失同步根因，2026-11-22 探针定位）。
type renderChildUpdater interface {
	updateRenderChild(ctx BuildContext, ro rendering.RenderObject, child rendering.RenderObject) rendering.RenderObject
}

// multiChildRenderWidget is a built-in container that wraps many children.
type multiChildRenderWidget interface {
	Widget
	childWidgets() []Widget
	renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject
}

// renderObjectWidget adapts an already-built render object to the Widget
// tree. It is for component render segments whose Build returns a prepared
// render host (e.g. Icon transform layers).
type renderObjectWidget struct{ ro rendering.RenderObject }

func (w renderObjectWidget) Render(ctx BuildContext) rendering.RenderObject { return w.ro }
