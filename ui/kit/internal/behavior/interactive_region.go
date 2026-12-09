//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package behavior

import (
	"fmt"
	"github.com/energye/gpui/ui/gestures"
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"os"
)

// InteractiveRegion is the Listener/InkWell hit target (KIT_FRAME_BINDING_PLAN
// 件 3 node side): a render node that wraps the visual subtree and joins the
// gesture arena automatically once the input router walks the down hit path.
// Zero window-side wiring — no manual hit tests, no hand-fed arenas.
//
// Behavior mapping:
//   - Down: router hands the path to the arena; this node's tap recognizer
//     joins via JoinPointer and pressed sets (arena members see the down
//     through Manager.Route in the same walk).
//   - Up within slop: tap wins → OnTap; pressing clears. Out of slop or
//     arena loss → tap rejects and pressing clears ( recognizer.Reject path).
//   - Move: hover on; exit is synthesized by the router when the hit path
//     stops containing this node (PointerExitHandler).
//
// The pressed/hover bits live in the composed Interactive machine, so the
// region reuses the five-state semantics (disabled swallows, loading guards)
// instead of a parallel state store.
type InteractiveRegion struct {
	*rendering.RenderBox

	ctl *Interactive
	tap *gestures.TapGestureRecognizer
	// drag 独立 pan：拖拽手柄抢先滚动 pan（Flutter ReorderableDragStartListener）.
	drag           *gestures.PanGestureRecognizer
	dragDX, dragDY float64

	// hitX/hitY record the region-LOCAL point of the most recent successful
	// hit-test descent. The router dispatches pointer events with
	// window-logical coords; this box's Offset() is parent-local, and under
	// a scrolled viewport the two spaces differ by the whole ancestor chain
	// plus the scroll offset — hitLocal must judge against the descent's
	// local point (Flutter PointerEvent.localPosition semantics), not the
	// window coords.
	hitX, hitY   float64
	downX, downY float64

	// OnTap fires once per arena-winning tap (up within slop).
	OnTap func()
	// OnTapAt fires with the region-LOCAL hit point (descent 命中点) on the
	// same arena-winning tap——组合面控件按命中坐标解析语义（Rate 半区命中/
	// Slider 吸附），比 OnTap 多带坐标的通道。
	OnTapAt func(x, y float64)
	// OnDragStart fires once on Down with the region-LOCAL press point
	// （拖拽起始语义：手柄类控件据此判定本次 press 是否落在拖拽区，
	// 与 OnDragMove 的绝对点配合完成相对位移计算）.
	OnDragStart func(x, y float64)
	// OnDragMove fires with the region-LOCAL point on each Move while
	// pressed（press-drag 语义——Slider 拖动吸附/后续画布选区共用；up/cancel
	// 后不再触发，配合 OnDragEnd 收尾）。
	OnDragMove func(x, y float64)
	// OnDragEnd fires once on up/cancel after a press（drag 收尾——
	// Slider onAfterChange 语义）。
	OnDragEnd func()
	// OnStateChange fires after a visible state bit flips (hover/pressed);
	// hosts repaint their state-resolved appearance from it.
	OnStateChange func()
	// OnDragDelta fires on Move while pressed with the finger delta from the
	// Down point（跨区域拖拽：行/列拖拽需要走出自身 bounds 仍持续上报）.
	OnDragDelta func(dx, dy float64)

	// OnHoverPoint fires on Move with the region-LOCAL point while hovered
	// (range 预览/后续 Tooltip/Popover 共用).
	OnHoverPoint func(x, y float64)

	// OnPointerForward forwards raw pointer samples to the wrapped content's
	// own handler (textinput.Box focus/caret). Region 语义接管 tap 后，
	// 内层编辑内核不在路由 handler 链上，点击聚焦必须显式转发。
	OnPointerForward func(ev input.PointerEvent)
}

// NewInteractiveRegion wraps child with arena participation. cfg feeds the
// composed state machine (Disabled/Loading/Focusable semantics included).
// OnWheel implements router WheelConsumer (nil hook = not consumed).
func (r *InteractiveRegion) OnWheel(ev input.PointerEvent) bool {
	if r == nil || r.ctl == nil || r.ctl.cfg.OnWheel == nil {
		return false
	}
	return r.ctl.cfg.OnWheel(ev)
}

func NewInteractiveRegion(cfg InteractiveConfig, child rendering.RenderObject) *InteractiveRegion {
	r := &InteractiveRegion{
		RenderBox: rendering.NewRenderBox(),
		ctl:       NewInteractive(cfg),
	}
	if cfg.DragCapture {
		r.drag = gestures.NewPan()
	}
	if r.drag != nil {
		r.drag.OnPanStart = func(e gestures.PointerEvent) {
			r.ctl.SetPressed(true)
			r.dragDX, r.dragDY = 0, 0
		}
		r.drag.OnPanUpdate = func(e gestures.PointerEvent, dx, dy float64) {
			r.dragDX += dx
			r.dragDY += dy
			if r.OnDragDelta != nil {
				r.OnDragDelta(r.dragDX, r.dragDY)
			}
		}
		r.drag.OnPanEnd = func(e gestures.PointerEvent) {
			r.ctl.SetPressed(false)
			if r.OnDragEnd != nil {
				r.OnDragEnd()
			}
		}
	}
	// Init BEFORE AddChild so the child's parent slot records the outer
	// region (the promotion wrapper), not the bare *RenderBox — the
	// router's hit-path walk dispatches by dynamic type, and a wrapper
	// whose parent chain skips it never receives OnPointer/JoinPointer.
	r.RenderBox.Init(r)
	if child != nil {
		r.RenderBox.AddChild(child)
	}
	r.tap = gestures.NewTap()
	r.tap.OnTap = func(gestures.PointerEvent) {
		if r.ctl.activateFromPointer() {
			if r.OnTapAt != nil {
				r.OnTapAt(r.hitX, r.hitY)
			}
			if r.OnTap != nil {
				r.OnTap()
			}
		}
	}
	r.ctl.SetChangeHook(func() {
		if r.OnStateChange != nil {
			r.OnStateChange()
		}
	})
	return r
}

// ObserveTapAt injects a region-local hit point（test 门面：单测直接驱动
// 半区命中/吸附语义——生产面走 router 命中下降）。
func (r *InteractiveRegion) ObserveTapAt(x, y float64) {
	if r == nil {
		return
	}
	r.hitX, r.hitY = x, y
}

// HitPoint returns the most recent descent hit point (region-local;
// -1,-1 before any hit).
func (r *InteractiveRegion) HitPoint() (float64, float64) {
	if r == nil {
		return -1, -1
	}
	return r.hitX, r.hitY
}

// HitTest resolves self-hits to the region (not the embedded box) so the
// router's handler walk starts from a node that carries OnPointer. A
// successful descent also records the region-local point for hitLocal:
// every routed pointer event re-runs the descent before dispatch, so the
// stored point is fresh for the OnPointer that follows.
func (r *InteractiveRegion) HitTest(p rendering.Point) rendering.RenderObject {
	if r == nil || r.RenderBox == nil {
		return nil
	}
	if os.Getenv("GPUI_HITDBG") == "1" && r.ctl != nil && r.ctl.cfg.Label == "typography-link" {
		fmt.Println("[hitdbg] region.HitTest at", p, "size", r.Size())
	}
	ch := r.RenderBox.HitTest(p)
	if ch == nil {
		return nil
	}
	r.hitX, r.hitY = p.X, p.Y
	// 区域语义（Flutter GestureDetector）：bounds 内命中一律归 region——
	// 否则 child 是 Text 这类自命中叶子时（ch=Text≠RenderBox）region 被
	// 跳过，router 的 handler walk 起点不带 tap，点击全部落空（typography
	// Link/操作符实测）。嵌套 region 由下行顺序自然让内层优先。
	if _, ok := ch.(*InteractiveRegion); ok {
		return ch
	}
	return r
}

// JoinPointer implements gestures.PointerTarget: the router calls this on
// the down hit path; the tap recognizer joins the shared arena here.
func (r *InteractiveRegion) JoinPointer(m *gestures.GestureArenaManager, pointerID int, e gestures.PointerEvent) {
	if r == nil || m == nil || r.tap == nil {
		return
	}
	if r.ctl.States().Has(scope.StateDisabled | scope.StateLoading) {
		return
	}
	a := m.Arena(pointerID)
	a.Add(r.tap)
	if r.drag != nil {
		a.Add(r.drag)
		r.drag.AddPointer(pointerID, e)
	}
	r.tap.AddPointer(pointerID, e)
}

// OnPointer implements input.PointerHandler for the non-arena edges:
// pressed follows down/up arbitration results, hover follows enter/leave
// and in-bounds moves.
func (r *InteractiveRegion) OnPointer(ev input.PointerEvent) {
	if r == nil || r.ctl == nil {
		return
	}
	if r.OnPointerForward != nil {
		r.OnPointerForward(ev)
	}
	switch ev.Kind {
	case input.PointerDown:
		if r.hitLocal(ev) {
			r.ctl.SetPressed(true)
			r.downX, r.downY = ev.X, ev.Y
			if r.OnDragStart != nil {
				r.OnDragStart(r.hitX, r.hitY)
			}
		}
	case input.PointerUp:
		wasPressed := r.ctl.States().Has(scope.StatePressed)
		r.ctl.SetPressed(false)
		if wasPressed && r.OnDragEnd != nil {
			r.OnDragEnd()
		}
	case input.PointerEnter:
		r.ctl.SetHover(true)
	case input.PointerLeave:
		r.ctl.SetHover(false)
	case input.PointerMove:
		if r.drag == nil && r.OnDragDelta != nil && r.ctl.States().Has(scope.StatePressed) {
			r.OnDragDelta(ev.X-r.downX, ev.Y-r.downY)
		}
		r.ctl.SetHover(r.hitLocal(ev))
		if r.ctl.States().Has(scope.StateHover) && r.ctl.cfg.OnHoverPoint != nil {
			r.ctl.cfg.OnHoverPoint(r.hitX, r.hitY)
		}
		// press-drag：按下期间每次 move 带区域局部点（router move 沿当前
		// hit path 分发——按住拖出后 origin 仍收 move，Slider 吸附语义；
		// 点位用 descent 的 region-local 点，与 OnTapAt 同一空间）。
		if r.ctl.States().Has(scope.StatePressed) && r.OnDragMove != nil && r.hitLocal(ev) {
			r.OnDragMove(r.hitX, r.hitY)
		}
	}
}

// ReplaceChild swaps the wrapped visual node (nil-child construction).
// The new child joins under the region node with layout dirtying handled
// by AddChild.
func (r *InteractiveRegion) ReplaceChild(child rendering.RenderObject) {
	if r == nil || r.RenderBox == nil || child == nil {
		return
	}
	for _, old := range r.RenderBox.Children() {
		r.RenderBox.RemoveChild(old)
	}
	r.RenderBox.AddChild(child)
}

// Ctl exposes the composed Interactive machine (focus mounting, keyboard
// activation, click counters for tests/windows).
func (r *InteractiveRegion) Ctl() *Interactive {
	return r.ctl
}

// TapRecognizer exposes the arena member for inspection.
func (r *InteractiveRegion) TapRecognizer() *gestures.TapGestureRecognizer {
	if r == nil {
		return nil
	}
	return r.tap
}

// States reports the composed machine bits (hover/pressed/disabled/loading)
// for windows and tests.
func (r *InteractiveRegion) States() scope.WidgetState {
	if r == nil || r.ctl == nil {
		return 0
	}
	return r.ctl.States()
}

// hoverOn reports the composed hover bit (window/test observation).
func (r *InteractiveRegion) hoverOn() bool {
	return r.ctl.States().Has(scope.StateHover)
}

// hitLocal judges the pointer against this box's bounds using the
// region-local point recorded by the hit-test descent of THIS event (see
// hitX/hitY): a pointer outside the box never reaches this region's
// OnPointer through the hit path, so no fresh point means no hit — false.
func (r *InteractiveRegion) hitLocal(ev input.PointerEvent) bool {
	if r == nil || r.RenderBox == nil {
		return false
	}
	sz := r.RenderBox.Size()
	x, y := r.hitX, r.hitY
	return x >= 0 && y >= 0 && x < sz.Width && y < sz.Height
}
