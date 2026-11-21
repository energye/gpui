//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package rendering

import (
	"time"

	"github.com/energye/gpui/ui/gestures"
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/platform"
)

// Scrollable is a pointer→scroll adapter for RenderViewport.
//
// # Nested scroll competition (P5b)
//
// Default rules (Flutter-like minimum set):
//
//  1. Deepest scrollable handles the gesture first (hit path / Parent chain).
//  2. Child not at edge: only the child ScrollOffset changes; parent stays put.
//  3. Child at edge and drag continues in the overscroll direction: residual
//     delta is transferred to Parent (no double-apply of the absorbed part).
//  4. Wheel: deepest consumes first; residual bubbles to Parent when BubbleWheel
//     is true (default).
//
// Arena note: when multiple Scrollables join a GestureArena, only one pan wins.
// Nested handoff does **not** re-open the arena mid-gesture; it uses the Parent
// chain residual after the winner applies ScrollBy. Wire Parent for nesting;
// JoinPointer path should list deepest first for fair arena entry order.
//
// Non-goals: multi-axis simultaneous competition, overscroll glow, platform
// pixel-perfect parity.
//
// P5a: drag uses gestures.PanGestureRecognizer. Wheel bypasses the arena.
type Scrollable struct {
	Viewport *RenderViewport

	// Parent is the outer scrollable for edge handoff (nil = root).
	Parent *Scrollable

	// TransferAtEdge enables drag residual handoff to Parent (default true).
	// Set false to pin scrolling to this viewport only.
	TransferAtEdge bool

	// BubbleWheel enables wheel residual handoff to Parent (default true).
	BubbleWheel bool

	// TouchSlop overrides pan slop when > 0 (logical px).
	TouchSlop float64

	pan *gestures.PanGestureRecognizer
	mgr *gestures.GestureArenaManager

	// LayoutDuringDrag counts layout flushes observed by tests (external).

	// lastPan sample for fling velocity (scroll-space py/s).
	lastPanAt time.Time
	lastPanDY float64 // finger dy of last update
	velY      float64 // estimated scroll velocity (px/s), finger→scroll already negated in apply

	// 滚动条滑块拖拽状态（2026-11-21）：Down 落在滚动条带（视口右缘 10px）时
	// 进入滑块拖拽模式，绕过内容 pan 手势；Move 按 thumb 比例映射 scrollY。
	thumbDrag    bool
	thumbGrabDY  float64 // 按下点相对滑块顶的偏移（视口坐标）
}

// NewScrollable wraps a viewport with default nested-handoff enabled.
func NewScrollable(vp *RenderViewport) *Scrollable {
	s := &Scrollable{
		Viewport:       vp,
		mgr:            gestures.NewManager(),
		TransferAtEdge: true,
		BubbleWheel:    true,
	}
	s.pan = gestures.NewPan()
	s.wirePan()
	return s
}

// SetParent links an outer scrollable for residual handoff.
func (s *Scrollable) SetParent(parent *Scrollable) {
	if s == nil {
		return
	}
	s.Parent = parent
}

func (s *Scrollable) wirePan() {
	if s == nil || s.pan == nil {
		return
	}
	if s.TouchSlop > 0 {
		s.pan.TouchSlop = s.TouchSlop
	}
	s.pan.OnPanUpdate = func(e gestures.PointerEvent, dx, dy float64) {
		// Finger dy>0 (down) → content follows → scrollY decreases → ScrollBy(0,-dy).
		now := time.Now()
		if !s.lastPanAt.IsZero() {
			dt := now.Sub(s.lastPanAt).Seconds()
			if dt > 1e-4 && dt < 0.1 {
				// Scroll-space velocity: applyFingerDrag uses -dy.
				s.velY = (-dy) / dt
			}
		}
		s.lastPanAt = now
		s.lastPanDY = dy
		s.applyFingerDrag(dx, dy)
	}
	s.pan.OnPanEnd = func(e gestures.PointerEvent) {
		if s.Viewport != nil && s.Viewport.Physics != nil && s.velY != 0 {
			s.Viewport.Fling(s.velY)
		}
		s.lastPanAt = time.Time{}
		s.velY = 0
	}
}

// applyFingerDrag converts finger delta to scroll and hands residual to Parent.
func (s *Scrollable) applyFingerDrag(dx, dy float64) {
	if s == nil {
		return
	}
	// Intended scroll delta:
	s.applyScrollDelta(-dx, -dy)
}

// applyScrollDelta applies ScrollBy(dx,dy) with clamp; residual goes to Parent
// when TransferAtEdge is set.
func (s *Scrollable) applyScrollDelta(dx, dy float64) {
	if s == nil || s.Viewport == nil {
		return
	}
	before := s.Viewport.ScrollOffset()
	s.Viewport.ScrollBy(dx, dy)
	after := s.Viewport.ScrollOffset()
	appliedX := after.X - before.X
	appliedY := after.Y - before.Y
	resX := dx - appliedX
	resY := dy - appliedY
	if (resX != 0 || resY != 0) && s.TransferAtEdge && s.Parent != nil {
		s.Parent.applyScrollDelta(resX, resY)
	}
}

// applyWheel applies wheel deltas (platform ScrollX/Y) with optional bubble.
// Wheel deltas arrive in scroll space: wheel down (ScrollY+) moves content
// up (offset+). Do NOT negate (drag uses finger space and negates there;
// wheel must not copy that convention).
// Discrete notches arrive as integer deltas — X11 buttons 4/5/6/7 report
// exactly ±1 per notch, Wayland reports the frame's notch count — and scale
// by WheelStepPx; continuous valuators (Wayland touchpad axis values,
// trackpads) already arrive in logical pixels as fractions and pass through.
func (s *Scrollable) applyWheel(scrollX, scrollY float64) {
	if s == nil || s.Viewport == nil {
		return
	}
	dx, dy := wheelToScroll(scrollX), wheelToScroll(scrollY)
	before := s.Viewport.ScrollOffset()
	s.Viewport.ScrollBy(dx, dy)
	after := s.Viewport.ScrollOffset()
	resX := dx - (after.X - before.X)
	resY := dy - (after.Y - before.Y)
	if (resX != 0 || resY != 0) && s.BubbleWheel && s.Parent != nil {
		// Parent receives residual as ScrollBy (already in scroll space).
		s.Parent.applyScrollDelta(resX, resY)
	}
}

// WheelStepPx converts one discrete wheel notch to logical pixels
// (3-line convention: 3 × 16px base line). Integer deltas are discrete
// notches (X11 buttons report ±1; Wayland reports the frame's notch count)
// and scale by the step; fractional values are continuous smooth-scroll
// pixels (trackpads) and pass through unscaled.
const WheelStepPx = 48.0

func wheelToScroll(v float64) float64 {
	if v == float64(int64(v)) {
		return v * WheelStepPx
	}
	return v
}

// AtMinY reports scrollY is at the top (cannot scroll further "up" content-wise:
// decreasing scrollY is blocked).
func (s *Scrollable) AtMinY() bool {
	if s == nil || s.Viewport == nil {
		return true
	}
	return s.Viewport.ScrollOffset().Y <= 1e-6
}

// AtMaxY reports scrollY is at the bottom clamp.
func (s *Scrollable) AtMaxY() bool {
	if s == nil || s.Viewport == nil {
		return true
	}
	max := s.Viewport.MaxScrollY()
	if max < 0 {
		return false
	}
	return s.Viewport.ScrollOffset().Y >= max-1e-6
}

// Pan returns the underlying pan recognizer (for multi-recognizer arenas).
func (s *Scrollable) Pan() *gestures.PanGestureRecognizer {
	if s == nil {
		return nil
	}
	return s.pan
}

// JoinPointer implements gestures.PointerTarget (deepest-first path).
func (s *Scrollable) JoinPointer(m *gestures.GestureArenaManager, pointerID int, e gestures.PointerEvent) {
	if s == nil || s.pan == nil || m == nil {
		return
	}
	if s.TouchSlop > 0 {
		s.pan.TouchSlop = s.TouchSlop
	}
	// Fresh pan per down when joining external arena.
	s.pan = gestures.NewPan()
	s.wirePan()
	a := m.Arena(pointerID)
	a.Add(s.pan)
	s.pan.AddPointer(pointerID, e)
}

// scrollbarGeom 镜像 paintScrollbar 的几何（track/thumb 位置，视口坐标）。
// ok=false = 滚动条未显示（无滑块可拖）。
func (s *Scrollable) scrollbarGeom() (vw, vh, trackY, trackH, thumbY, thumbH float64, ok bool) {
	v := s.Viewport
	if v == nil {
		return 0, 0, 0, 0, 0, 0, false
	}
	sz := v.Size()
	if !v.ShowScrollbar || v.contentHeight <= sz.Height+1 || sz.Height < 24 || v.maxScrollY <= 0 {
		return 0, 0, 0, 0, 0, 0, false
	}
	vw, vh = sz.Width, sz.Height
	trackY, trackH = 4, vh-8
	thumbH = trackH * vh / v.contentHeight
	if thumbH < 24 {
		thumbH = 24
	}
	if thumbH > trackH {
		thumbH = trackH
	}
	maxThumbY := trackH - thumbH
	thumbY = trackY + maxThumbY*(v.scrollY/v.maxScrollY)
	return vw, vh, trackY, trackH, thumbY, thumbH, true
}

// handleScrollbarDrag 处理滚动条带内的按下/拖动/抬起（滑块拖拽 + 轨道点击跳转）。
// 事件坐标为视口坐标（视口占满窗口的标准页式布局下与窗口坐标一致）。
// 返回 true = 事件被滚动条消费。
func (s *Scrollable) handleScrollbarDrag(ev input.PointerEvent) bool {
	v := s.Viewport
	if v == nil {
		return false
	}
	vw, vh, trackY, trackH, thumbY, thumbH, ok := s.scrollbarGeom()
	if !ok {
		s.thumbDrag = false
		return false
	}
	// 滚动条带 = 视口右缘 10px（与 paintScrollbar 的 trackX 对齐）
	inBand := ev.X >= vw-10 && ev.X <= vw && ev.Y >= 0 && ev.Y <= vh
	if ev.Kind == input.PointerDown {
		if !inBand {
			s.thumbDrag = false
			return false
		}
		inThumb := ev.Y >= thumbY && ev.Y <= thumbY+thumbH
		if inThumb {
			// 按住滑块：记录抓取偏移
			s.thumbDrag = true
			s.thumbGrabDY = ev.Y - thumbY
		} else {
			// 轨道点击：滑块中心跳到点击处，随后进入拖拽
			page := v.contentHeight
			maxThumbY := trackH - thumbH
			clickFrac := (ev.Y - trackY - thumbH/2) / maxThumbY
			if clickFrac < 0 {
				clickFrac = 0
			}
			if clickFrac > 1 {
				clickFrac = 1
			}
			v.SetScrollOffset(0, clickFrac * (page - vh))
			s.thumbDrag = true
			s.thumbGrabDY = ev.Y - s.scrollbarGeomThumbY()
		}
		return true
	}
	if !s.thumbDrag {
		return false
	}
	switch ev.Kind {
	case input.PointerMove:
		_, _, _, _, _, th, _ := s.scrollbarGeom()
		maxThumbY := trackH - th
		thumbTop := ev.Y - s.thumbGrabDY - trackY
		frac := 0.0
		if maxThumbY > 0 {
			frac = thumbTop / maxThumbY
		}
		if frac < 0 {
			frac = 0
		}
		if frac > 1 {
			frac = 1
		}
		v.SetScrollOffset(0, frac * (v.contentHeight - vh))
		return true
	case input.PointerUp, input.PointerCancel:
		s.thumbDrag = false
		return true
	}
	return false
}

// scrollbarGeomThumbY 返回当前滑块顶（拖拽起点修正用）。
func (s *Scrollable) scrollbarGeomThumbY() float64 {
	_, _, _, _, thumbY, _, ok := s.scrollbarGeom()
	if !ok {
		return 0
	}
	return thumbY
}

// HandleInputPointer applies a normalized pointer sample. Wheel samples are
// consumed; drag samples are left to the arena path (JoinPointer). Returns
// true when this scrollable changed its offset.
func (s *Scrollable) HandleInputPointer(ev input.PointerEvent) bool {
	if s == nil || s.Viewport == nil {
		return false
	}
	before := s.Viewport.ScrollOffset()
	if ev.Kind == input.PointerScroll {
		s.applyWheel(ev.ScrollX, ev.ScrollY)
	} else if s.handleScrollbarDrag(ev) {
		// 滚动条带内的事件由滑块拖拽消费（不进内容 pan 竞技场）
	} else {
		pev := platform.Event{Type: platform.EventPointer, X: ev.X, Y: ev.Y, Button: ev.Button, ScrollX: ev.ScrollX, ScrollY: ev.ScrollY}
		switch ev.Kind {
		case input.PointerDown:
			pev.Pointer = platform.PointerDown
		case input.PointerUp:
			pev.Pointer = platform.PointerUp
		case input.PointerMove:
			pev.Pointer = platform.PointerMove
		case input.PointerCancel:
			pev.Pointer = platform.PointerCancel
		case input.PointerEnter:
			pev.Pointer = platform.PointerEnter
		case input.PointerLeave:
			pev.Pointer = platform.PointerLeave
		default:
			return false
		}
		if !s.HandlePointer(pev) {
			return false
		}
	}
	after := s.Viewport.ScrollOffset()
	// A frame is demanded only when the visible scroll position changed or a
	// fling is now running. Pointer down/up on inert content must not repaint.
	return after != before || s.Viewport.HasBallistic()
}

// HandlePointer updates scroll from pointer events (logical coords).
// Returns true if the event was consumed.
func (s *Scrollable) HandlePointer(ev platform.Event) bool {
	if s == nil || s.Viewport == nil || ev.Type != platform.EventPointer {
		return false
	}
	e, ok := gestures.FromInput(input.FromPlatform(ev, input.Modifiers{}))
	if !ok {
		return false
	}
	switch e.Kind {
	case input.PointerScroll:
		s.applyWheel(e.ScrollX, e.ScrollY)
		return true
	case input.PointerDown:
		if s.mgr == nil {
			s.mgr = gestures.NewManager()
		}
		s.pan = gestures.NewPan()
		s.wirePan()
		id := e.ID
		a := s.mgr.Arena(id)
		a.Add(s.pan)
		s.pan.AddPointer(id, e)
		s.mgr.Route(e)
		s.mgr.CloseArena(id)
		return true
	case input.PointerMove, input.PointerUp:
		if s.mgr == nil {
			return false
		}
		s.mgr.Route(e)
		return true
	default:
		return false
	}
}

// ApplyScrollDeltaForTest exposes applyScrollDelta for nested unit tests.
func (s *Scrollable) ApplyScrollDeltaForTest(dx, dy float64) {
	s.applyScrollDelta(dx, dy)
}

// HandlePointerLatest applies only the last move in a batch (coalesce).
func (s *Scrollable) HandlePointerLatest(evs []platform.Event) {
	if s == nil {
		return
	}
	var lastMove *platform.Event
	for i := range evs {
		ev := &evs[i]
		if ev.Type == platform.EventPointer && ev.Pointer == platform.PointerMove {
			lastMove = ev
			continue
		}
		if lastMove != nil {
			s.HandlePointer(*lastMove)
			lastMove = nil
		}
		s.HandlePointer(*ev)
	}
	if lastMove != nil {
		s.HandlePointer(*lastMove)
	}
}
