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

// popup_host.go — F4 数据录入弹层通用宿主（foundation）。
//
// 目标：让下拉/面板类弹层（Select/AutoComplete/Mentions/Cascader/TreeSelect/
// DatePicker/TimePicker/ColorPicker）不再被限制为「in-flow 贴触发框下方、撑高
// 组件、被父裁剪」，而是浮动在全窗层、按 overlay.Resolve 做 placement + 视口
// flip/shift。
//
// 设计要点（关键）：
//   - 宿主是 **普通 in-tree widget**（多子 renderWithChildren），挂在窗口根/页面
//     根的全窗层 → 弹层内容仍在主渲染树里，`TrackedRects`/审计照常可见（不像
//     `overlay.State` 出流 band 需要另改审计）。
//   - 全窗 `AbsoluteBox` 开 `Passthrough`：空白处的指针穿透到背后主内容，只有
//     弹层内容（自带 InteractiveRegion）捕获点击。
//   - placement/flip 一律委托 `overlay.Resolve`（不在此重算十二向几何）。

import (
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
)

// PopupEntry describes one floating popup placed relative to an anchor rect in
// logical window coordinates. Width/Height are the popup's outer size (the
// caller knows it before layout; renderWithChildren runs before child layout).
type PopupEntry struct {
	Anchor        rendering.Rect
	Width, Height float64
	Placement     overlay.Placement
	Content       Widget
}

// PopupHost renders floating popups in a full-window pass-through layer,
// positioned via overlay.Resolve (placement + viewport flip/shift). It is a
// normal in-tree multi-child widget: popup content stays in the main render
// tree (TrackedRects/audit see it), and the pass-through layer only captures
// pointer input on the popup content itself.
type PopupHost struct {
	// ViewportW/H is the window client size in logical px (caller supplies).
	ViewportW, ViewportH float64
	Entries              []PopupEntry
}

func (h PopupHost) childWidgets() []Widget {
	out := make([]Widget, 0, len(h.Entries))
	for _, e := range h.Entries {
		c := e.Content
		if c == nil {
			c = SizedBox(0, 0, nil)
		}
		out = append(out, c)
	}
	return out
}

func (h PopupHost) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	pw, ph := h.ViewportW, h.ViewportH
	if (pw <= 0 || ph <= 0) && ctx != nil {
		if wn := ctx.Window(); wn != nil {
			if w, hh := wn.Size(); w > 0 && hh > 0 {
				pw, ph = float64(w), float64(hh)
			}
		}
	}
	box := rendering.NewAbsoluteBox(pw, ph)
	box.Passthrough = true
	box.SetDebugName("popup-host")
	for i, e := range h.Entries {
		if i >= len(children) || children[i] == nil {
			continue
		}
		res := overlay.Resolve(e.Anchor, e.Width, e.Height, e.Placement,
			&overlay.ResolveOptions{ViewportW: pw, ViewportH: ph, Flip: true, Shift: true})
		box.Place(children[i], res.X, res.Y)
	}
	return box
}

// ResolvePopupPlacement is the canonical placement entry for popup hosts: anchor
// rect + popup size + viewport through overlay.Resolve (placement + flip +
// shift), never local twelve-direction math.
func ResolvePopupPlacement(anchor rendering.Rect, ow, oh, vw, vh float64, want overlay.Placement) overlay.Resolved {
	return overlay.Resolve(anchor, ow, oh, want,
		&overlay.ResolveOptions{ViewportW: vw, ViewportH: vh, Flip: true, Shift: true})
}
