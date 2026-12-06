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

// popup_motion.go — 弹层 zoom-big-fast 动效内容包装（Tooltip/Popover/
// Popconfirm 共用）：opacity 0→1 + 中心 scale 0.8→1。Popover/Popconfirm
// 通过每帧 syncPopup 更新 PopupEntry.Content 实现，不改宿主放置逻辑。

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// popupZoomContent wraps a popup face with the zoom/fade transform.
func popupZoomContent(face *rendering.RenderBox, progress float64) Widget {
	if face == nil {
		return SizedBox(0, 0, nil)
	}
	if progress >= 1 {
		return renderObjectWidget{ro: face}
	}
	if progress < 0 {
		progress = 0
	}
	s := 0.8 + 0.2*progress
	tr := prim.NewTransformed(0, s, s, face)
	op := prim.NewOpacity(progress, tr)
	return renderObjectWidget{ro: op}
}

// popupFadeWidget applies enter/leave opacity to one popup child; the slide
// displacement is applied by popupLayer placement.
type popupFadeWidget struct {
	child    Widget
	progress float64
}

func (w popupFadeWidget) childWidget() Widget { return w.child }

func (w popupFadeWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	if child == nil {
		return nil
	}
	if w.progress >= 1 {
		return child
	}
	if w.progress < 0 {
		w.progress = 0
	}
	return prim.NewOpacity(w.progress, child)
}
