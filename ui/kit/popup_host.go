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
	"github.com/energye/gpui/ui/scheduler"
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
	// Overflow selects the popup overflow behavior (viewport flip/shift vs scroll).
	Overflow ScopeOverflowMode
	// Motion 入场/离场动效预设（空=瞬现；slide-up=官方下拉上滑淡入）.
	Motion string
	// Gap is the popup-to-anchor offset（0 = overlay 默认 12）。
	Gap     float64
	Content Widget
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

	phases    map[string]float64
	prev      map[string]PopupEntry
	ghosts    []popupGhost
	ticker    *popupHostTicker
	motionDur float64
	motionOn  bool
}

// popupGhost is one leaving popup kept for the exit animation（no TrackedRect）.
type popupGhost struct {
	entry    PopupEntry
	progress float64
}

// popupMotionItem is one rendered popup with its motion progress.
type popupMotionItem struct {
	entry    PopupEntry
	progress float64
	ghost    bool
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
	// 动效时钟参数（主题 motionDurationMid）.
	s.motionOn = ctx.ScopeCtx().Motion.MotionEnabled() && !ctx.ScopeCtx().Motion.ReducedMotion
	s.motionDur = motionSeconds(ctx.Theme().MotionDurationMid)
	if s.motionDur <= 0 {
		s.motionDur = 0.2
	}
	if s.phases == nil {
		s.phases = map[string]float64{}
		s.prev = map[string]PopupEntry{}
	}
	// 新条目起步 phase=0（无 Motion 的条目直接 1）；消失条目转 ghost.
	newPrev := make(map[string]PopupEntry, len(entries))
	var items []popupMotionItem
	for _, e := range entries {
		if e.ID == "" {
			items = append(items, popupMotionItem{entry: e, progress: 1})
			continue
		}
		newPrev[e.ID] = e
		p, ok := s.phases[e.ID]
		if !ok {
			p = 1
			if e.Motion != "" && s.motionOn {
				p = 0
			}
			s.phases[e.ID] = p
		}
		items = append(items, popupMotionItem{entry: e, progress: p})
	}
	for id, old := range s.prev {
		if _, ok := newPrev[id]; ok {
			continue
		}
		if old.Motion != "" && s.motionOn {
			p := s.phases[id]
			if p <= 0 {
				p = 1
			}
			s.ghosts = append(s.ghosts, popupGhost{entry: old, progress: p})
		}
		delete(s.phases, id)
	}
	s.prev = newPrev
	for i := range s.ghosts {
		items = append(items, popupMotionItem{entry: s.ghosts[i].entry, progress: s.ghosts[i].progress, ghost: true})
	}
	// Ticker 启停：存在未完成 enter/leave 时持续.
	active := false
	for _, it := range items {
		if it.entry.Motion != "" && it.progress < 1 {
			active = true
			break
		}
	}
	if active && s.ticker == nil && ctx.Window() != nil {
		s.ticker = &popupHostTicker{state: s}
		ctx.Window().AddTicker(s.ticker)
	}
	if !active && s.ticker != nil {
		if w := ctx.Window(); w != nil {
			w.RemoveTicker(s.ticker)
		}
		s.ticker = nil
	}
	scroll := 0.0
	if w := ctx.Window(); w != nil {
		scroll = w.PageScrollY()
	}
	return popupLayer{items: items, vw: vw, vh: vh, scroll: scroll}
}

// popupHostTicker advances popup enter/leave phases.
type popupHostTicker struct{ state *popupHostState }

var _ scheduler.Ticker = (*popupHostTicker)(nil)

func (t *popupHostTicker) Tick(dt float64) bool {
	s := t.state
	if s == nil {
		return false
	}
	step := dt / s.motionDur
	active := false
	for id, p := range s.phases {
		if p < 1 {
			p += step
			if p >= 1 {
				p = 1
			}
			s.phases[id] = p
		}
		if p < 1 {
			active = true
		}
	}
	if len(s.ghosts) > 0 {
		kept := s.ghosts[:0]
		for _, g := range s.ghosts {
			g.progress -= step
			if g.progress > 0 {
				kept = append(kept, g)
				active = true
			}
		}
		s.ghosts = kept
	}
	if active {
		s.SetState(func() {})
		return true
	}
	if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
		ctx.Window().RemoveTicker(t)
	}
	s.ticker = nil
	s.SetState(func() {})
	return false
}

// popupLayer composes the entries into a full-window pass-through AbsoluteBox.
type popupLayer struct {
	items  []popupMotionItem
	vw, vh float64
	// scroll is the page scroll offset at build time: entry anchors are page
	// coords, this layer paints in window coords (K9).
	scroll float64
}

func (l popupLayer) childWidgets() []Widget {
	out := make([]Widget, 0, len(l.items))
	for _, it := range l.items {
		c := it.entry.Content
		if c == nil {
			c = SizedBox(0, 0, nil)
		}
		if it.entry.ID != "" && !it.ghost {
			c = TrackedRect(it.entry.ID, c)
			MarkTrackedWindowSpace(it.entry.ID)
		}
		if it.entry.Motion != "" && it.progress < 1 {
			c = popupFadeWidget{child: c, progress: it.progress}
		}
		out = append(out, c)
	}
	return out
}

func (l popupLayer) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	box := rendering.NewAbsoluteBox(l.vw, l.vh)
	box.Passthrough = true
	box.SetDebugName("popup-host")
	for i, it := range l.items {
		if i >= len(children) || children[i] == nil {
			continue
		}
		e := it.entry
		anchor := popupAnchorWindow(e.Anchor, l.scroll)
		flip := e.Overflow != ScopeOverflowScroll
		res := overlay.Resolve(anchor, e.Width, e.Height, e.Placement,
			&overlay.ResolveOptions{ViewportW: l.vw, ViewportH: l.vh, Flip: flip, Shift: flip})
		if e.Motion == "slide-up" && it.progress < 1 {
			res.Y -= (1 - it.progress) * 8
		}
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

// AbsRenderRectMounted returns n's absolute rect only while the node is still
// attached to the kit window root (parent chain tops out at the root
// AbsoluteBox). A rebuild detaches the previous generation before the new one
// mounts; summing a detached subtree's local offsets loses every ancestor
// position (K28: DatePicker popup anchor y=0 → panel min.y=44). Callers keep
// their last mounted anchor when ok=false.
func AbsRenderRectMounted(n rendering.RenderObject) (rendering.Rect, bool) {
	if n == nil {
		return rendering.Rect{}, false
	}
	top := n
	for top.Parent() != nil {
		top = top.Parent()
	}
	if _, ok := top.(*rendering.AbsoluteBox); !ok {
		return rendering.Rect{}, false
	}
	return AbsRenderRect(n), true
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
