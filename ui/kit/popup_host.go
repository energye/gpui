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
	// ID is the stable registry id (filled by PopupRegistry.Entries); the host
	// wraps Content in a TrackedRect of this id so audit can locate the popup.
	ID            string
	Anchor        rendering.Rect
	Width, Height float64
	Placement     overlay.Placement
	// Gap is the popup-to-anchor offset（0 = overlay 默认 12）。
	Gap float64
	Content       Widget
	// OnDismiss closes the owning dropdown (outside-click). Window calls it when
	// a pointer-down lands outside both the popup bounds and the trigger anchor.
	OnDismiss func()
	// OnHoverInside fires when the pointer moves inside the popup bounds
	// (hover 型弹层据此取消“离开触发区即关”的待定动作，允许指针进入菜单).
	OnHoverInside func()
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
	scroll := 0.0
	if w := ctx.Window(); w != nil {
		scroll = w.PageScrollY()
	}
	return popupLayer{entries: entries, vw: vw, vh: vh, scroll: scroll}
}

// popupLayer composes the entries into a full-window pass-through AbsoluteBox.
type popupLayer struct {
	entries []PopupEntry
	vw, vh  float64
	// scroll is the page scroll offset at build time: entry anchors are page
	// coords, this layer paints in window coords (K9).
	scroll float64
}

func (l popupLayer) childWidgets() []Widget {
	out := make([]Widget, 0, len(l.entries))
	for _, e := range l.entries {
		c := e.Content
		if c == nil {
			c = SizedBox(0, 0, nil)
		}
		// 让审计（TrackedRects）能定位出流弹层的真实屏幕矩形。
		if e.ID != "" {
			c = TrackedRect(e.ID, c)
			MarkTrackedWindowSpace(e.ID) // 弹层是窗口坐标：审计不做页面滚动换算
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
		anchor := popupAnchorWindow(e.Anchor, l.scroll)
		res := overlay.Resolve(anchor, e.Width, e.Height, e.Placement,
			&overlay.ResolveOptions{ViewportW: l.vw, ViewportH: l.vh, Flip: true, Shift: true})
		box.Place(children[i], res.X, res.Y)
	}
	return box
}

// ResolvePopupPlacement is the canonical placement entry for popups: anchor rect
// + popup size + viewport through overlay.Resolve (placement + flip + shift).
// popupAnchorWindow converts a page-space anchor to window space (K9):
// overload content is painted by a window-space layer, entries carry page coords.
func popupAnchorWindow(anchor rendering.Rect, scroll float64) rendering.Rect {
	if scroll == 0 {
		return anchor
	}
	anchor.Min.Y -= scroll
	anchor.Max.Y -= scroll
	return anchor
}

// popupHitInEntry reports whether a window-space pointer is inside the popup
// or its trigger anchor (outside-click dismissal).
func popupHitInEntry(e PopupEntry, px, py, scroll, vw, vh float64) (inPopup, inTrigger bool) {
	anchor := popupAnchorWindow(e.Anchor, scroll)
	res := ResolvePopupPlacementGap(anchor, e.Width, e.Height, vw, vh, e.Placement, e.Gap)
	inPopup = px >= res.X && py >= res.Y && px < res.X+e.Width && py < res.Y+e.Height
	inTrigger = px >= anchor.Min.X && py >= anchor.Min.Y && px < anchor.Max.X && py < anchor.Max.Y
	return
}

func ResolvePopupPlacement(anchor rendering.Rect, ow, oh, vw, vh float64, want overlay.Placement) overlay.Resolved {
	return ResolvePopupPlacementGap(anchor, ow, oh, vw, vh, want, 0)
}

// ResolvePopupPlacementGap is ResolvePopupPlacement with an explicit gap
// (Dropdown 官方与触发区偏移 4；0 = overlay 默认 12）。
func ResolvePopupPlacementGap(anchor rendering.Rect, ow, oh, vw, vh float64, want overlay.Placement, gap float64) overlay.Resolved {
	return overlay.Resolve(anchor, ow, oh, want,
		&overlay.ResolveOptions{ViewportW: vw, ViewportH: vh, Flip: true, Shift: true, Gap: gap})
}

// AbsRenderRect returns n's absolute window rect by summing offsets to the root
// (与 TrackedRects 同一偏移累加，滚动正确）。出流弹层锚点必须在事件时刻用本函数
// 从"上一帧已布局的触发器"计算——新造触发器未布局、paint 快照在保留视口滚动后过期。
func AbsRenderRect(n rendering.RenderObject) rendering.Rect {
	if n == nil {
		return rendering.Rect{}
	}
	x, y := 0.0, 0.0
	for cur := n; cur != nil; cur = cur.Parent() {
		off := cur.Offset()
		x += off.X
		y += off.Y
	}
	sz := n.Size()
	return rendering.NewRect(x, y, sz.Width, sz.Height)
}
