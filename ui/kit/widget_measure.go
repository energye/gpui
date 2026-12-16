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

// widget_measure.go — 组件共用的内容 Widget 离树测量（弹层内容槽/角标槽）。

import (
	"github.com/energye/gpui/ui/rendering"
)

// measureDetachedWidget lays out w in a detached tree with the shared content
// slot constraints (MaxWidth 400, unbounded height) and reports its size.
func measureDetachedWidget(ctx BuildContext, w Widget) (float64, float64) {
	tree := newElementTreeFor(ctx.ScopeCtx(), ctx.Face(), nil, nil, SizedBox(0, 0, w))
	defer tree.Unmount()
	ro := tree.RenderObject()
	if ro == nil {
		return 0, 0
	}
	sz := ro.Layout(rendering.Constraints{MinWidth: 0, MaxWidth: 400, MinHeight: 0, MaxHeight: rendering.Unbounded})
	return sz.Width, sz.Height
}
