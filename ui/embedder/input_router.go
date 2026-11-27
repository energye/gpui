//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package embedder

import (
	"fmt"
	"os"
	"sync"

	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/gestures"
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/platform"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/textinput"
)

// HitTestFunc returns the top-most render object at logical (x, y) plus the
// overlay band / entry, matching PipelineApp.HitTestPointer's shape.
type HitTestFunc func(x, y float64) (overlay.Band, rendering.RenderObject, *overlay.Entry)

// When attached to a PipelineApp (PipelineOptions.Input), platform events are
// normalized via input.FromPlatform into the cross-platform input.Event and
// routed automatically:
//
//	Pointer/Touch/Scroll → hit test → every control implementing
//	                        input.PointerHandler on the hit path receives
//	                        OnPointer; plus the optional OnPointer callback.
//	Key → focus manager (when provided) and the optional
//	                        OnKey callback; logical modifiers tracked.
//	Text/IME → optional OnText / OnIME callbacks (textinput
//	                        milestone consumes these).
//
// Any RenderObject implementing the input.EventTarget sub-interfaces
// (PointerHandler/KeyHandler/…) is auto-wired — no per-control platform code.
// Attaching an InputRouter is opt-in: windows without it keep the existing
// OnEvent path byte-for-byte, so current examples are unaffected.
type InputRouter struct {
	hit   HitTestFunc
	focus *focus.FocusManager
	// arena owns the unified gesture-arena manager: pointer downs on the
	// hit path auto-join recognizers (gestures.PointerTarget) into one
	// arena per pointer id, then move/up route through it — the
	// GestureBinding.dispatchEvent chain, with per-window managers gone.
	arena *gestures.GestureArenaManager
	// hoverPath remembers the previous move's PointerHandler set for
	// exit synthesis: handlers dropped from the path get PointerLeave.
	hoverPath map[input.PointerHandler]bool
	// downPaths remembers, per pointer id, the PointerHandler chain captured
	// at PointerDown (deepest first). Flutter GestureBinding dispatches
	// up/cancel to the DOWN-time hit test result, not a re-hit-test: a
	// press-drag that relocates the pointer (scroll drag, slider) would
	// otherwise leave the origin handler without an Up and stick its pressed
	// bit (observed: icon catalog cards stuck highlighted after a drag).
	// Cleared when that pointer's Up/Cancel routes.
	downPaths map[int][]input.PointerHandler

	// OnPointer receives every pointer/touch/scroll sample plus the
	// hit-tested target (nil when nothing hit). Handy for gesture arenas.
	OnPointer func(ev input.PointerEvent, target rendering.RenderObject)
	// OnKey receives every logical key event (before focus consumes it).
	OnKey func(ev input.KeyEvent)
	// OnText receives committed text (keyboard chars, paste, IME commits).
	OnText func(ev input.TextEvent)
	// OnIME receives in-progress IME events.
	OnIME func(ev input.IMEEvent)
	// OnEvent receives every normalized event without dedicated handling
	// (window close/move/scale/occluded/hidden/focus/state/theme, frame and
	// sync notices, monitor/locale changes, stylus, pinch/rotate, drag and
	// device events...). It is a fallback observer: events with a dedicated
	// path (pointer/key/text/IME) never reach it, and KindNone never does.
	OnEvent func(ev input.Event)
	// OnDelta receives TextEditingDelta when enableDeltaModel==true.
	OnDelta func(delta textinput.TextEditingDelta)

	// TextEditor is the FALLBACK editable control used when no focused
	// TextEditTarget resolves (single-editor windows / tests). A focused
	// target takes precedence (plan I5).
	TextEditor *textinput.Editor

	// ime + session implement automatic IME session management (I4): the
	// session belongs to the currently focused TextEditTarget.
	ime       platform.IME
	clipboard platform.Clipboard
	session   TextEditTarget
	// SurroundingUpdates enables periodic set_surrounding_text reporting
	// (context for IME reconversion). OFF by default: each push is a
	// commit_state round-trip and chatty reporting starved the input
	// method (observed: engine switching stopped responding). Enable
	// deliberately when a target needs context-aware IME features.
	SurroundingUpdates bool
	lastSurrEpoch      uint64
	lastSurrValid      bool // false until the first push of the session
	hasAnchor          bool // lastAnchor valid?
	lastAnchor         platform.Rect
	// delta tracking
	lastDeltaText string
	lastDeltaSel  textinput.TextRange
	lastDeltaComp textinput.TextRange
	// dupCommit/dupArmed drop the trailing duplicate commit the platform
	// sends for the session that just closed: blur confirms the live
	// pre-edit into its own field, so the late commit belongs to that
	// closed session and must never land in the newly focused field.
	dupCommit string
	dupArmed  bool

	mu   sync.Mutex
	mods input.Modifiers
	// B17 dedup: AddFocusObserver is not deduped by FocusManager, so router must guard double-add
	imeObserverAdded bool
	imeObserverFocus *focus.FocusManager
}

// NewInputRouter creates a router. Pass a hit-test function (typically
// PipelineApp.HitTestPointer) and optionally the focus manager to auto-route
// Tab/Enter/activation keys.
func NewInputRouter(hit HitTestFunc, f *focus.FocusManager) *InputRouter {
	return &InputRouter{hit: hit, focus: f, arena: gestures.NewManager()}
}

// SetHitTest overrides the hit-test function (e.g. after the app is bound).
func (r *InputRouter) SetHitTest(h HitTestFunc) {
	if r == nil {
		return
	}
	r.mu.Lock()
	r.hit = h
	r.mu.Unlock()
}

// SetFocus attaches the focus manager for key routing. When the IME
// capability is already attached, focus observation starts here.
func (r *InputRouter) SetFocus(f *focus.FocusManager) {
	if r == nil {
		return
	}
	r.mu.Lock()
	r.focus = f
	ime := r.ime
	r.mu.Unlock()
	if ime != nil && f != nil {
		r.ensureIMEFocusObserver(f)
		r.onFocusChange(nil, f.Primary())
	}
}

func (r *InputRouter) ensureIMEFocusObserver(fm *focus.FocusManager) {
	if r == nil || fm == nil {
		return
	}
	r.mu.Lock()
	if r.imeObserverAdded && r.imeObserverFocus == fm {
		r.mu.Unlock()
		return
	}
	r.imeObserverAdded = true
	r.imeObserverFocus = fm
	r.mu.Unlock()
	fm.AddFocusObserver(r.onFocusChange)
}

// Modifiers returns the tracked modifier state (for FromPlatform).
func (r *InputRouter) Modifiers() input.Modifiers {
	if r == nil {
		return input.Modifiers{}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.mods
}

// RoutePlatform normalizes a platform event and routes it. The router tracks
// modifier state across events (shift/ctrl/alt/meta press/release).
func (r *InputRouter) RoutePlatform(ev platform.Event) {
	if r == nil {
		return
	}
	in := input.FromPlatform(ev, r.Modifiers())
	r.Route(in)
}

// WheelConsumer consumes a wheel over itself (InputNumber changeOnWheel),
// preventing the enclosing scroll container from scrolling.
type WheelConsumer interface {
	OnWheel(ev input.PointerEvent) bool
}

type TextEditTarget interface {
	// Editor returns the editing state this target edits (non-nil).
	Editor() *textinput.Editor
	// IMERect returns the current caret anchor rectangle in logical px,
	// window-relative — candidate windows attach here. Compute it from the
	// caret position (e.g. prefix width), not just the field bounds.
	IMERect() platform.Rect
	// ContentPurpose declares the field type for the input method.
	ContentPurpose() platform.ContentPurpose
}

func targetIsDisabled(t TextEditTarget) bool {
	if t == nil {
		return false
	}
	if d, ok := t.(interface{ Disabled() bool }); ok && d.Disabled() {
		return true
	}
	return false
}

// AttachIME wires the optional IME capability for automatic session
// management: focus transitions of registered TextEditTargets open/close
// sessions; edits refresh the anchor and surrounding text. Re-evaluates the
// current primary immediately; safe before or after SetFocus.
func (r *InputRouter) AttachIME(ime platform.IME) {
	if r == nil || ime == nil {
		return
	}
	r.mu.Lock()
	r.ime = ime
	if ws, ok := ime.(platform.IMEWantsSurrounding); ok && ws.WantsSurrounding() {
		r.SurroundingUpdates = true
	}
	fm := r.focus
	r.mu.Unlock()
	if fm != nil {
		r.ensureIMEFocusObserver(fm)
		r.onFocusChange(nil, fm.Primary())
	}
}

type clipboardSetter interface{ SetClipboard(platform.Clipboard) }

// AttachClipboard wires the optional clipboard capability for automatic
// injection: focused TextEditTargets that implement SetClipboard receive the
// window's clipboard, so apps no longer hand-wire each box.
func (r *InputRouter) AttachClipboard(c platform.Clipboard) {
	if r == nil || c == nil {
		return
	}
	r.mu.Lock()
	r.clipboard = c
	fm := r.focus
	r.mu.Unlock()
	if fm != nil {
		r.ensureIMEFocusObserver(fm)
		r.onFocusChange(nil, fm.Primary())
	}
}

// Clipboard returns the attached clipboard capability (or nil).
func (r *InputRouter) Clipboard() platform.Clipboard {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.clipboard
}

// onFocusChange runs on UI-thread focus transitions and re-syncs the IME
// session with the newly focused target.
func (r *InputRouter) onFocusChange(from, to *focus.FocusNode) {
	r.mu.Lock()
	prev := r.session
	var next TextEditTarget
	if to != nil {
		next, _ = to.Target.(TextEditTarget)
		if targetIsDisabled(next) {
			next = nil
		}
	}
	clip := r.clipboard
	ime := r.ime
	if ime == nil || prev == next {
		r.session = prev // unchanged
		r.mu.Unlock()
		// Still inject clipboard even when IME is nil or session unchanged
		if clip != nil && next != nil {
			if setter, ok := next.(interface{ SetClipboard(platform.Clipboard) }); ok {
				setter.SetClipboard(clip)
			}
		}
		return
	}
	r.session = next
	r.lastSurrValid = false // new session must push fresh surrounding state
	r.hasAnchor = false
	if next != nil && next.Editor() != nil {
		ed := next.Editor()
		r.lastDeltaText = ed.GetText()
		r.lastDeltaSel = ed.SelectionRange()
		r.lastDeltaComp = ed.ComposingRange()
	} else {
		r.lastDeltaText = ""
		r.lastDeltaSel = textinput.TextRange{}
		r.lastDeltaComp = textinput.TextRange{}
	}
	r.mu.Unlock()
	if clip != nil && next != nil {
		if setter, ok := next.(interface{ SetClipboard(platform.Clipboard) }); ok {
			setter.SetClipboard(clip)
		}
	}
	r.syncSession(ime, prev, next)
}

// debugIME logs protocol-relevant session transitions when
// GPUI_IME_DEBUG=1 — the evidence trail for compositor/IME misbehavior.
func (r *InputRouter) debugIME(format string, args ...any) {
	if os.Getenv("GPUI_IME_DEBUG") != "1" {
		return
	}
	fmt.Fprintf(os.Stderr, "[ime-router] "+format+"\n", args...)
}

// syncSession closes the outgoing session (confirm live pre-edit → disable)
// then opens the incoming one (purpose → enable at its anchor).
func (r *InputRouter) syncSession(ime platform.IME, prev, next TextEditTarget) {
	if prev != nil {
		r.debugIME("session close: confirm+disable")
		if ed := prev.Editor(); ed != nil {
			ed.OnAnchor = nil
			// Blur confirms the pre-edit into its own field (browsers,
			// Android closeConnection→finishComposingText and iOS resign
			// all commit marked text on focus loss; the IME daemon shows
			// the same intent by sending a trailing commit). Arm the
			// duplicate guard so that late commit lands nowhere.
			if pre := ed.CompositionText(); pre != "" {
				r.mu.Lock()
				r.dupCommit, r.dupArmed = pre, true
				r.mu.Unlock()
				ed.CommitComposing()
			} else {
				if ed.IsComposing() {
					ed.CommitComposing()
				}
				r.mu.Lock()
				r.dupCommit, r.dupArmed = "", false
				r.mu.Unlock()
			}
		} else {
			r.mu.Lock()
			r.dupCommit, r.dupArmed = "", false
			r.mu.Unlock()
		}
		ime.DisableIME()
	}
	if next != nil {
		if targetIsDisabled(next) {
			r.debugIME("session disabled: skip enable")
			return
		}
		if ed := next.Editor(); ed != nil && ed.IsNone() {
			r.debugIME("session NONE: skip enable (focus_out)")
			return
		}
		r.debugIME("session open: purpose=%v rect=%v", next.ContentPurpose(), next.IMERect())
		if ed := next.Editor(); ed != nil {
			ed.OnAnchor = func() { r.afterEdit() }
		}
		ime.SetContentType(next.ContentPurpose())
		ime.EnableIME(next.IMERect())
	}
}

// filterStaleCommit reports whether ev is the trailing duplicate commit for
// the session that just closed (already confirmed into its own field by
// syncSession) and must not reach the newly focused editor. Any other IME
// event disarms the single-shot guard: a pre-edit always precedes a genuine
// new-session commit, so after the first pre-edit or the first delivered
// commit every later commit is legitimate.
// Residual risk (accepted): a genuine commit that carries no pre-edit and
// happens to equal the closed pre-edit byte-for-byte before any new
// pre-edit (e.g. voice input of the identical string in the guard window)
// is dropped once; retyping recovers.
func (r *InputRouter) filterStaleCommit(ed *textinput.Editor, ev input.IMEEvent) bool {
	if ev.Kind == input.IMECompose {
		r.mu.Lock()
		r.dupCommit, r.dupArmed = "", false
		r.mu.Unlock()
		return false
	}
	if ev.Kind != input.IMECommit {
		return false
	}
	r.mu.Lock()
	armed, dup := r.dupArmed, r.dupCommit
	r.dupCommit, r.dupArmed = "", false
	r.mu.Unlock()
	if !armed || dup == "" || ev.Text != dup {
		return false
	}
	if ed != nil && ed.IsComposing() {
		return false
	}
	r.debugIME("drop stale commit %q for closed session", ev.Text)
	return true
}

// currentTarget resolves the focused control when it is a text edit target.
func (r *InputRouter) currentTarget() TextEditTarget {
	if r.focus != nil {
		n := r.focus.Primary()
		if n != nil {
			if tt, ok := n.Target.(TextEditTarget); ok && tt.Editor() != nil {
				if targetIsDisabled(tt) {
					return nil
				}
				return tt
			}
		}
	}
	return nil
}

// editorFor returns the editor events apply to: the focused target's editor
// when one is focused, else the static fallback (I5).
func (r *InputRouter) editorFor() *textinput.Editor {
	if t := r.currentTarget(); t != nil {
		return t.Editor()
	}
	return r.TextEditor
}

// afterEdit refreshes anchor and surrounding.
func (r *InputRouter) afterEdit() {
	r.mu.Lock()
	t, ime := r.session, r.ime
	fallback := r.TextEditor
	r.mu.Unlock()
	if ime == nil {
		return
	}
	// Focused target path (primary): full anchor + surrounding + delta.
	if t != nil {
		rect := t.IMERect()
		ed := t.Editor()
		r.mu.Lock()
		same := r.hasAnchor && rect == r.lastAnchor
		r.hasAnchor, r.lastAnchor = true, rect
		r.mu.Unlock()
		if !same {
			ime.UpdateCursorRect(rect)
		}
		r.pushSurrounding(ime, t)
		r.pushDelta(ed)
		return
	}
	// Fallback editor path (no focused TextEditTarget, e.g. single-editor
	// window or headless test): still keep surrounding fresh so X11
	// SetSurroundingText stays in sync for every input scenario that
	// mutates the buffer without a focus target. Anchor has no IMERect,
	// so only surrounding/delta are refreshed.
	if fallback != nil {
		r.pushSurroundingForEditor(ime, fallback)
		r.pushDelta(fallback)
	}
}
func (r *InputRouter) pushDelta(ed *textinput.Editor) {
	if r.OnDelta == nil || ed == nil || !ed.EnableDeltaModel() || ed.IsInBatch() {
		return
	}
	r.mu.Lock()
	oldText := r.lastDeltaText
	oldSel := r.lastDeltaSel
	oldComp := r.lastDeltaComp
	r.mu.Unlock()
	d := ed.ToDelta(oldText, oldSel, oldComp)
	// F-D8 要求 IsNonTextUpdate 时 OldText==text，空 delta 去重
	if d.IsNonTextUpdate() && oldText == ed.GetText() && d.Selection == oldSel && d.Composing == oldComp {
		return
	}
	r.mu.Lock()
	r.lastDeltaText = ed.GetText()
	r.lastDeltaSel = ed.SelectionRange()
	r.lastDeltaComp = ed.ComposingRange()
	r.mu.Unlock()
	r.OnDelta(d)
}

// RefreshIMEAnchor re-sends the open session's cursor rect and surrounding
// text. Widgets call it after programmatic buffer/caret mutations that did
// not flow through the router (SetText, click-to-place-caret).
func (r *InputRouter) RefreshIMEAnchor() { r.afterEdit() }

// pushSurrounding reports buffer+caret as surrounding text. Truncates to 4000 bytes centered at cursor.
func (r *InputRouter) pushSurrounding(ime platform.IME, t TextEditTarget) {
	if t == nil || t.Editor() == nil {
		return
	}
	r.pushSurroundingForEditor(ime, t.Editor())
}

// pushSurroundingForEditor is the editor-level surrounding push used by both
// the focused-target path and the fallback TextEditor path.
// X11 D-Bus (WantsSurrounding==true) bypasses the SurroundingUpdates gate
// so every edit keeps SetSurroundingText fresh for all input scenarios.
func (r *InputRouter) pushSurroundingForEditor(ime platform.IME, ed *textinput.Editor) {
	if ime == nil || ed == nil {
		return
	}
	if !r.SurroundingUpdates {
		if ws, ok := ime.(platform.IMEWantsSurrounding); !ok || !ws.WantsSurrounding() {
			return
		}
	}
	text, cursor := ed.Snapshot()
	// dedupe on the Editor epoch (monotonic per edit, O(1)) instead of
	// building the 4000-byte surrounding key string (O(n)) on every push.
	ep := ed.Epoch()
	r.mu.Lock()
	if r.lastSurrValid && ep == r.lastSurrEpoch {
		r.mu.Unlock()
		return
	}
	r.mu.Unlock()
	trText, trCur := textinput.TruncateSurrounding(text, cursor)
	r.mu.Lock()
	r.lastSurrEpoch = ep
	r.lastSurrValid = true
	r.mu.Unlock()
	ime.SetComposing(trText, trCur)
}

// Route dispatches one normalized input event.
func (r *InputRouter) Route(ev input.Event) {
	if r == nil {
		return
	}
	switch ev.Kind {
	case input.KindPointer, input.KindTouch, input.KindScroll:
		r.routePointer(ev)
	case input.KindKey:
		r.routeKey(ev)
	case input.KindModifiersChanged:
		r.mu.Lock()
		r.mods = ev.Modifiers
		r.mu.Unlock()
		if r.OnEvent != nil {
			r.OnEvent(ev)
		}
	case input.KindText:
		if t := r.currentTarget(); t != nil && targetIsDisabled(t) {
			// F-E0d: disabled must not accept text/IME
		} else if ed := r.editorFor(); ed != nil {
			ed.ApplyText(ev.Text)
		}
		if r.OnText != nil {
			r.OnText(ev.Text)
		}
		r.afterEdit()
	case input.KindIME:
		if t := r.currentTarget(); t != nil && targetIsDisabled(t) {
		} else if ed := r.editorFor(); ed != nil {
			if !r.filterStaleCommit(ed, ev.IME) {
				ed.ApplyIME(ev.IME)
			}
		}
		if r.OnIME != nil {
			r.OnIME(ev.IME)
		}
		r.afterEdit()
	default:
		// No dedicated handling for this kind: forward to the observer
		// instead of swallowing it. KindNone (no input meaning) stays
		// dropped.
		if ev.Kind == input.KindNone {
			return
		}
		if r.OnEvent != nil {
			r.OnEvent(ev)
		}
	}
}

func (r *InputRouter) routePointer(ev input.Event) {
	var target rendering.RenderObject
	var band overlay.Band
	var entry *overlay.Entry
	if r.hit != nil {
		band, target, entry = r.hit(ev.Pointer.X, ev.Pointer.Y)
	}
	_ = band
	_ = entry
	// Deliver to every control ON THE HIT PATH implementing PointerHandler:
	// the deepest hit node first, then its ancestors (Flutter dispatches
	// pointer events along the whole hit path). Without the ancestor walk a
	// container-wrapped field (handler on the box, click landing on its text
	// child) never sees the click — observed as click-to-caret doing nothing.
	// The same walk feeds the gesture arena: on Down, every PointerTarget
	// on the path joins the pointer's arena (deepest first), then the down
	// routes to members and the arena closes — Dispatcher.HandleDown order,
	// which mirrors GestureBinding.dispatchEvent → handleEvent → arena.add.
	// Move/Up route through the arena so the winner receives them.
	seen := make(map[input.PointerHandler]bool)
	// upChain is the DOWN-time hit path (Flutter GestureBinding: up/cancel
	// dispatch against the down-time hit test result). Collected before the
	// descent so the walk can skip already-delivered members.
	upChain := r.downPaths[ev.Pointer.ID]
	if ev.Pointer.Kind == input.PointerUp || ev.Pointer.Kind == input.PointerCancel {
		delete(r.downPaths, ev.Pointer.ID)
	}
	upSent := make(map[input.PointerHandler]bool, len(upChain))
	var downChain []input.PointerHandler
	wheelConsumed := false
	for n := target; n != nil; {
		if ev.Pointer.Kind == input.PointerScroll {
			if wc, ok := n.(WheelConsumer); ok && wc.OnWheel(ev.Pointer) {
				// 消费即停止：全局 sink（页面滚动器）不得再收到，否则弹层内
				// 滚轮会同时滚页面（K10：页滚 1179 → 弹层移出屏幕 → 点击判外点）。
				wheelConsumed = true
				break
			}
		}
		if ph, ok := n.(input.PointerHandler); ok {
			ph.OnPointer(ev.Pointer)
			seen[ph] = true
			upSent[ph] = true
			if ev.Pointer.Kind == input.PointerDown {
				downChain = append(downChain, ph)
			}
		}
		if ev.Pointer.Kind == input.PointerDown {
			if pt, ok := n.(gestures.PointerTarget); ok && r.arena != nil {
				pt.JoinPointer(r.arena, ev.Pointer.ID, gestures.PointerEvent(ev.Pointer))
			}
		}
		n = n.Parent()
	}
	if ev.Pointer.Kind == input.PointerDown {
		if r.downPaths == nil {
			r.downPaths = make(map[int][]input.PointerHandler)
		}
		r.downPaths[ev.Pointer.ID] = downChain
	}
	// Up/Cancel to handlers that LEFT the path between Down and Up: a
	// press-drag (scroll drag, slider slop-cancel) relocates the pointer, so
	// the origin handler is no longer on the current hit path and would never
	// see the release — its pressed bit sticks (icon catalog highlight stuck
	// after a drag, 2026-11-20). Flutter dispatches up to the down-time path.
	// Move keeps the current-path dispatch: hover upkeep (hitLocal reads the
	// descent point) and the text-select auto-scroll rely on it, and the
	// down-time replay here must not double-fire moves into the origin.
	if ev.Pointer.Kind == input.PointerUp || ev.Pointer.Kind == input.PointerCancel {
		for _, ph := range upChain {
			if ph != nil && !upSent[ph] {
				ph.OnPointer(ev.Pointer)
				upSent[ph] = true
			}
		}
	}
	// Hover-exit synthesis (Flutter MouseTracker semantics): a handler that
	// was on the previous hit path but is not on this one gets a synthetic
	// PointerLeave, so hover clears even though nothing hit it this frame.
	// The diff runs on EVERY routed pointer event that re-ran the hit
	// descent — not just moves. A wheel scroll relocates content under a
	// stationary pointer exactly like a move does: skipping the diff there
	// overwrites hoverPath with the new path and strays the old handlers
	// hovered forever (observed as catalog cards stuck highlighted after
	// scrolling with the pointer over the grid).
	if r.hoverPath != nil {
		for ph := range r.hoverPath {
			if !seen[ph] {
				leave := ev.Pointer
				leave.Kind = input.PointerLeave
				ph.OnPointer(leave)
			}
		}
	}
	r.hoverPath = seen
	if ev.Pointer.Kind == input.PointerDown && r.arena != nil {
		r.arena.Route(gestures.PointerEvent(ev.Pointer))
		r.arena.CloseArena(ev.Pointer.ID)
	} else if r.arena != nil {
		r.arena.Route(gestures.PointerEvent(ev.Pointer))
	}
	// 拖选时鼠标移出框外，hit 已不在框上，但仍需让获焦的文本框收到 Move 以实现自动滚动选区（Flutter RenderEditable 行为）。
	// Up 不走这里：Up/Cancel 已按 down 时的命中路径补发（上方 upChain，Flutter
	// GestureBinding 语义），文本框作为 down 路径成员会收到收尾 Up——这里再发会重复。
	if ev.Pointer.Kind == input.PointerMove {
		if cur := r.currentTarget(); cur != nil {
			if ph, ok := cur.(input.PointerHandler); ok {
				hitContains := false
				if ro, ok2 := cur.(rendering.RenderObject); ok2 {
					for n := target; n != nil; n = n.Parent() {
						if n == ro {
							hitContains = true
							break
						}
					}
				}
				if !hitContains {
					ph.OnPointer(ev.Pointer)
				}
			}
		}
	}
	if r.OnPointer != nil && !wheelConsumed {
		r.OnPointer(ev.Pointer, target)
	}
	// Click-to-place-caret edits the buffer inside the handler — refresh the
	// session anchor/surrounding like keyboard-driven edits do. ONLY on
	// down events: motion/up never edit, and refreshing per mouse-move
	// spams commit_state hundreds of times a second, starving the input
	// method (observed: engine switching stopped responding).
	if ev.Kind == input.KindPointer && ev.Pointer.Kind == input.PointerDown {
		r.afterEdit()
	}
}

func isComposingFilterKey(k input.Key) bool {
	switch k {
	case input.KeyHome, input.KeyEnd, input.KeyPageUp, input.KeyPageDown,
		input.KeyArrowLeft, input.KeyArrowRight, input.KeyArrowUp, input.KeyArrowDown,
		input.KeyEnter:
		return true
	}
	return false
}

func (r *InputRouter) routeKey(ev input.Event) {
	ke := ev.Key
	// F-E0d: disabled focused target must swallow rune insertion even though currentTarget returns nil
	if r.focus != nil {
		if n := r.focus.Primary(); n != nil {
			if tt, ok := n.Target.(TextEditTarget); ok && targetIsDisabled(tt) {
				if r.OnKey != nil {
					r.OnKey(ke)
				}
				if ke.Pressed {
					switch ke.Key {
					case input.KeyShift:
						r.mods.Shift = true
					case input.KeyControl:
						r.mods.Control = true
					case input.KeyAlt:
						r.mods.Alt = true
					case input.KeyMeta:
						r.mods.Meta = true
					}
				} else {
					switch ke.Key {
					case input.KeyShift:
						r.mods.Shift = false
					case input.KeyControl:
						r.mods.Control = false
					case input.KeyAlt:
						r.mods.Alt = false
					case input.KeyMeta:
						r.mods.Meta = false
					}
				}
				if r.focus != nil {
					fk := focus.KeyEvent{KeyCode: mapFocusKeyCode(ke.Key, ke.Rune), Rune: ke.Rune, Pressed: ke.Pressed, Shift: ke.Mods.Shift}
					_ = r.focus.HandleKey(fk)
				}
				r.afterEdit()
				return
			}
		}
	}
	ed := r.editorFor()
	if ke.Pressed && ed != nil && ed.IsComposing() && isComposingFilterKey(ke.Key) {
		// 命中即拦截：不 Insert，仍让 OnKey 有机会做 IME 侧处理（InputBox 会早退）
	} else if ke.Pressed && ed != nil && ke.Rune != 0 && ke.Rune != '\r' && ke.Rune != '\n' {
		switch ke.Key {
		case input.KeyBackspace, input.KeyDelete,
			input.KeyArrowLeft, input.KeyArrowRight,
			input.KeyArrowUp, input.KeyArrowDown,
			input.KeyHome, input.KeyEnd,
			input.KeyPageUp, input.KeyPageDown,
			input.KeyEnter, input.KeyTab, input.KeyEscape:
			// editing/control keys: leave to OnKey/focus
		default:
			// When an IME composition is active the raw keys feed the
			// pre-edit (handled by the IME); do not double-insert.
			if !r.mods.Control && !r.mods.Alt && !r.mods.Meta && !ed.ComposeActive() {
				ed.Insert(string(ke.Rune))
			}
		}
	}
	// OnKey receives the event-time modifier state (ev.Key.Mods), which does
	// not include the modifier key itself if it is the key being pressed.
	if r.OnKey != nil {
		r.OnKey(ke)
	}
	// Update tracked modifiers for the NEXT event (a modifier press applies
	// from its own event onward; its press event still reports pre-press
	// state per FromPlatform semantics).
	if ke.Pressed {
		switch ke.Key {
		case input.KeyShift:
			r.mods.Shift = true
		case input.KeyControl:
			r.mods.Control = true
		case input.KeyAlt:
			r.mods.Alt = true
		case input.KeyMeta:
			r.mods.Meta = true
		}
	} else {
		switch ke.Key {
		case input.KeyShift:
			r.mods.Shift = false
		case input.KeyControl:
			r.mods.Control = false
		case input.KeyAlt:
			r.mods.Alt = false
		case input.KeyMeta:
			r.mods.Meta = false
		}
	}
	// Editing/control keys go to the focused TextEditTarget (Box.OnKey:
	// arrows/backspace/delete/home/end/page/enter/tab/escape). Printable runes
	// were already inserted above, so no duplicate insertion here.
	if ke.Pressed {
		switch ke.Key {
		case input.KeyBackspace, input.KeyDelete,
			input.KeyArrowLeft, input.KeyArrowRight, input.KeyArrowUp, input.KeyArrowDown,
			input.KeyHome, input.KeyEnd, input.KeyPageUp, input.KeyPageDown,
			input.KeyEnter, input.KeyTab, input.KeyEscape:
			if t := r.currentTarget(); t != nil {
				if kt, ok := t.(interface{ OnKey(input.KeyEvent) }); ok {
					kt.OnKey(ke)
				}
			}
		}
	}
	// Focus routing (Tab / Enter / activation / primary.OnKey).
	if r.focus != nil {
		fk := focus.KeyEvent{
			KeyCode: mapFocusKeyCode(ke.Key, ke.Rune),
			Rune:    ke.Rune,
			Pressed: ke.Pressed,
			Shift:   ke.Mods.Shift,
		}
		_ = r.focus.HandleKey(fk)
	}
	// Editing keys (arrows/backspace via the OnKey consumer above) move the
	// caret too — refresh anchor + surrounding like text edits do.
	r.afterEdit()
}

// mapFocusKeyCode maps logical keys into the legacy focus key code space
// (X11 keysym values used by ui/focus). The focus manager migrates to input
// logical keys in the gestures milestone; this bridge keeps it compatible.
func mapFocusKeyCode(k input.Key, r rune) int {
	switch k {
	case input.KeyTab:
		return focus.KeyTab
	case input.KeyEnter:
		return focus.KeyEnter
	case input.KeySpace:
		return focus.KeySpace
	case input.KeyShift:
		return focus.KeyShiftL
	case input.KeyControl:
		return 0xffe3 // Control_L keysym
	case input.KeyAlt:
		return 0xffe9 // Alt_L keysym
	case input.KeyMeta:
		return 0xffeb // Super_L keysym
	case input.KeyHome:
		return 0xff50 // Home
	case input.KeyEnd:
		return 0xff57 // End
	case input.KeyPageUp:
		return 0xff55 // Page_Up
	case input.KeyPageDown:
		return 0xff56 // Page_Down
	case input.KeyArrowLeft:
		return 0xff51 // Left
	case input.KeyArrowUp:
		return 0xff52 // Up
	case input.KeyArrowRight:
		return 0xff53 // Right
	case input.KeyArrowDown:
		return 0xff54 // Down
	}
	if r != 0 {
		return int(r)
	}
	return 0
}
