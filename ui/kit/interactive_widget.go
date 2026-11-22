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

// InteractiveConfigForTest/NewInteractiveRegionForTest expose the five-state
// machine for headless facts assertions (F0-4 interact v2 recert lane).
func InteractiveConfigForTest(label string, disabled, loading bool) behavior.InteractiveConfig {
	return behavior.InteractiveConfig{Label: label, Disabled: disabled, Loading: loading}
}

func NewInteractiveRegionForTest(cfg behavior.InteractiveConfig) *behavior.InteractiveRegion {
	return behavior.NewInteractiveRegion(cfg, rendering.NewRenderColorBox(10, 10, 1, 1, 1, 1))
}
