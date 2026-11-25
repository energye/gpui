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

// popup_host.go — F4 数据录入弹层通用宿主。
//
// 让下拉/面板类弹层浮动在全窗层，按 overlay.Resolve 做 placement + 视口
// flip/shift，而不是被限制为 in-flow 贴下方、撑高组件、被父裁剪。
//
// 关键：
//   - 宿主是普通 in-tree widget（多子 renderWithChildren），挂窗口/页面根的全窗
//     层 → 弹层内容仍在主渲染树里，TrackedRects/审计照常可见。
//   - 全窗 AbsoluteBox 开 Passthrough：空白处指针穿透到背后主内容，只有弹层内容
//     （自带 InteractiveRegion）捕获点击。
//   - placement/flip 一律委托 overlay.Resolve。

import (
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
)

// PopupEntry describes one floating popup placed relative to an anchor rect in
// logical window coordinates.
type PopupEntry struct {
	Anchor        rendering.Rect
	Width, Height float64
	Placement     overlay.Placement
	Content       Widget
}

// PopupHost renders floating popups in a full-window pass-through layer.
//
// Two modes:
//   - Entries set (static, used by tests/atomic probes): renders them directly.
//   - Entries empty: reads the owning window's PopupRegistry (production), and
//     re-renders when the registry notifies (open/close/filter change).
type PopupHost struct {
	// ViewportW/H is the window client size in logical px; 0 → read from window.
	ViewportW, ViewportH float64
	Entries              []PopupEntry
}

func (h PopupHost) CreateState() State { return &popupHostState{props: h} }

type popupHostState struct {
	StateBase
	props PopupHost
	reg   *PopupRegistry
}

func (s *popupHostState) Build(ctx BuildContext) Widget {
	entries := s.props.Entries
	vw, vh := s.props.ViewportW, s.props.ViewportH
	if w := ctx.Window(); w != nil {
		if vw <= 0 || vh <= 0 {
			if a, b := w.Size(); a > 0 && b > 0 {
				vw, vh = float64(a), float64(b)
			}
		}
		if len(s.props.Entries) == 0 {
			if r := w.Popups(); r != nil {
				if s.reg != r {
					s.reg = r
					r.SetOnChange(func() { s.SetState(func() {}) })
				}
				entries = r.Entries()
			}
		}
	}
	return popupLayer{entries: entries, vw: vw, vh: vh}
}

// popupLayer composes the entries into a full-window pass-through AbsoluteBox.
type popupLayer struct {
	entries []PopupEntry
	vw, vh  float64
}

func (l popupLayer) childWidgets() []Widget {
	out := make([]Widget, 0, len(l.entries))
	for _, e := range l.entries {
		c := e.Content
		if c == nil {
			c = SizedBox(0, 0, nil)
		}
		out = append(out, c)
	}
	return out
}

func (l popupLayer) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	box := rendering.NewAbsoluteBox(l.vw, l.vh)
	box.Passthrough = true
	box.SetDebugName("popup-host")
	for i, e := range l.entries {
		if i >= len(children) || children[i] == nil {
			continue
		}
		res := overlay.Resolve(e.Anchor, e.Width, e.Height, e.Placement,
			&overlay.ResolveOptions{ViewportW: l.vw, ViewportH: l.vh, Flip: true, Shift: true})
		box.Place(children[i], res.X, res.Y)
	}
	return box
}

// ResolvePopupPlacement is the canonical placement entry for popups: anchor rect
// + popup size + viewport through overlay.Resolve (placement + flip + shift).
func ResolvePopupPlacement(anchor rendering.Rect, ow, oh, vw, vh float64, want overlay.Placement) overlay.Resolved {
	return overlay.Resolve(anchor, ow, oh, want,
		&overlay.ResolveOptions{ViewportW: vw, ViewportH: vh, Flip: true, Shift: true})
}
