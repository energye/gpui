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
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/rendering"
)

// Interactive wraps a child with a tap region（Flutter GestureDetector 语义
// 的 widget 面原语：链接徽标/可点击卡片等）。组件行为在组件层，示例只传回调。
func Interactive(child Widget, onTap func(), disabled bool, label string) Widget {
	return interactiveWidget{child: child, onTap: onTap, disabled: disabled, label: label}
}

type interactiveWidget struct {
	child    Widget
	onTap    func()
	disabled bool
	label    string
}

func (w interactiveWidget) childWidget() Widget { return w.child }

func (w interactiveWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	r := behavior.NewInteractiveRegion(behavior.InteractiveConfig{
		Disabled: w.disabled || ctx.Disabled(),
		Label:    w.label,
	}, child)
	r.SetDebugName("interactive-" + w.label)
	r.OnTap = w.onTap
	return r
}

// GestureProps configures one GestureBox（tap / tap-at / drag / state 观察）.
type GestureProps struct {
	Label       string
	Disabled    bool
	Loading     bool
	OnTap       func()
	OnTapAt     func(x, y float64)
	OnDragMove  func(x, y float64)
	OnDragDelta func(dx, dy float64)
	OnDragEnd   func()
	// OnWheel consumes wheel over the region (virtual list scroll); true=consumed.
	OnWheel func(input.PointerEvent) bool
	// OnHoverPoint reports region-local pointer moves while hovered.
	OnHoverPoint func(x, y float64)
	// DragCapture 让拖拽手柄抢先于滚动 pan 赢得手势竞技场.
	DragCapture bool
	OnState     func(WidgetState)
}

// GestureBox wraps a child with a full gesture region（表头排序点击/筛选图标/
// 行 hover/行拖拽/列拖拽的组件层原语）.
func GestureBox(child Widget, g GestureProps) Widget {
	return gestureBoxWidget{child: child, g: g}
}

type gestureBoxWidget struct {
	child Widget
	g     GestureProps
}

func (w gestureBoxWidget) childWidget() Widget { return w.child }

func (w gestureBoxWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	r := behavior.NewInteractiveRegion(behavior.InteractiveConfig{
		Disabled:     w.g.Disabled || ctx.Disabled(),
		Loading:      w.g.Loading,
		DragCapture:  w.g.DragCapture,
		Label:        w.g.Label,
		OnWheel:      w.g.OnWheel,
		OnHoverPoint: w.g.OnHoverPoint,
	}, child)
	r.SetDebugName("gesture-" + w.g.Label)
	r.OnTap = w.g.OnTap
	r.OnTapAt = w.g.OnTapAt
	r.OnDragMove = w.g.OnDragMove
	r.OnDragDelta = w.g.OnDragDelta
	r.OnDragEnd = w.g.OnDragEnd
	if w.g.OnState != nil {
		r.OnStateChange = func() { w.g.OnState(r.States()) }
	}
	return r
}

// InteractiveConfigForTest/NewInteractiveRegionForTest expose the five-state
// machine for headless facts assertions (F0-4 interact v2 recert lane).
func InteractiveConfigForTest(label string, disabled, loading bool) behavior.InteractiveConfig {
	return behavior.InteractiveConfig{Label: label, Disabled: disabled, Loading: loading}
}

func NewInteractiveRegionForTest(cfg behavior.InteractiveConfig) *behavior.InteractiveRegion {
	return behavior.NewInteractiveRegion(cfg, rendering.NewRenderColorBox(10, 10, 1, 1, 1, 1))
}
