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
	"errors"
	"image"
	"sync"

	"github.com/energye/gpui/ui/application"
	"github.com/energye/gpui/ui/embedder"
	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/platform"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/scheduler"
)

// Window is the kit user-facing window: a stable render root, the widget
// Element tree, and the application window controls.
type Window struct {
	app *App
	aw  *application.Window

	tree    *elementTree
	root    *rendering.AbsoluteBox
	content rendering.RenderObject
	widget  Widget

	mu             sync.Mutex
	flushing       bool
	closed         bool
	scrollables    []*rendering.Scrollable
	focusMgr       *focus.FocusManager
	router         *embedder.InputRouter
	pendingTickers []scheduler.Ticker
	lastStats      FrameStats

	onCloseRequested func() bool
	onResize         func(width, height float64)
	resizeWidth      float64
	onScale          func(scale float64)
	onKey            func(input.KeyEvent)
	// keyHandlers are overlay key interceptors (topmost last). A handler
	// returning true consumes the event before it reaches onKey.
	keyHandlers []*keyHandler
	// scrollHandlers observe page scroll changes (Affix follow).
	scrollHandlers []*scrollHandler
	onPointer      func(input.PointerEvent)
	onEvent        func(platform.Event)
	// overlayCounts is the per-window overlay band counter registry
	// (production semantic: automated/remote/a11y read the live popup stack
	// depth). Components register their band count at Build.
	overlayCounts map[string]int
	// popups is the F4 floating-popup registry read by the window/popup host.
	popups *PopupRegistry
}

func newKitWindow(a *App, aw *application.Window, root Widget) (*Window, error) {
	if a == nil || aw == nil {
		return nil, errors.New("kit: nil app/window")
	}
	ctx, face := a.context()
	w := &Window{app: a, aw: aw, widget: root}
	w.popups = NewPopupRegistry()
	// 焦点管理器/输入路由先于建树：控件在首建 Build 注册焦点节点，
	// 若此时 FocusManager 尚不存在，注册被跳过且后续不再重试（输入框
	// 点击不聚焦根因）。
	w.focusMgr = focus.NewManager()
	w.router = embedder.NewInputRouter(nil, w.focusMgr)
	w.tree = newElementTreeFor(ctx, face, w, a, root)
	w.root = rendering.NewAbsoluteBox(0, 0)
	w.root.SetDebugName("kit-root")
	w.setBackground(ctx)
	if ro := w.tree.RenderObject(); ro != nil {
		w.root.Place(ro, 0, 0)
		w.content = ro
	}

	// Input router: the pipeline binds its hit test to this window; key and
	// pointer observers are chained through the application window callbacks.
	aw.SetInput(w.router)
	aw.OnCloseRequested(func() bool {
		w.mu.Lock()
		fn := w.onCloseRequested
		w.mu.Unlock()
		if fn == nil {
			return true
		}
		return fn()
	})
	aw.OnResize(w.handleResize)
	aw.OnScale(w.handleScale)
	aw.OnKey(func(ev input.KeyEvent) {
		w.dispatchKey(ev)
	})
	aw.OnPointer(w.dispatchPointer)
	aw.OnEvent(func(ev platform.Event) {
		if ev.Type == platform.EventClose {
			w.cleanup()
		}
		w.mu.Lock()
		fn := w.onEvent
		w.mu.Unlock()
		if fn != nil {
			fn(ev)
		}
	})
	w.tree.SetOnSchedule(w.onTreeSchedule)
	if err := aw.SetRoot(w.root); err != nil {
		w.tree.Unmount()
		return nil, err
	}
	w.flushPendingTickers()
	// The pipeline is on-demand: initial layout alone does not present. Ask
	// for the first frame here, otherwise the window stays on the clear color
	// until a pointer/resize event wakes the loop.
	aw.Invalidate()
	return w, nil
}

func (a *App) context() (scope.Ctx, Face) {
	if a == nil {
		return scope.DefaultCtx(), nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.scope, a.cfg.Face
}

func (w *Window) setBackground(ctx scope.Ctx) {
	if w == nil || w.root == nil {
		return
	}
	c := ctx.Theme.ColorBgContainer
	w.root.Background = &rendering.Color{R: c.R, G: c.G, B: c.B, A: c.A}
}

// onTreeSchedule flushes pending builds immediately on the UI thread and
// updates the stable render root. Nested schedules during a build are folded
// into the outer Flush loop.
func (w *Window) onTreeSchedule() {
	if w == nil {
		return
	}
	w.mu.Lock()
	if w.flushing || w.closed {
		w.mu.Unlock()
		return
	}
	w.flushing = true
	w.mu.Unlock()

	w.tree.Flush()
	w.syncContent()
	// 一次 Flush 可能只替换 ScrollView 内容子树（viewport 复用、顶层指针
	// 不变）：新子树的祖先链尚未 Layout，尺寸仍为 0，而 syncContent 只在
	// 顶层指针变化时才标脏。这里显式把内容根标脏，保证本次重建后的下一帧
	// 真正布局新子树；否则 TrackedRects/命中会读到零尺寸半量树（K21）。
	if w.content != nil {
		w.content.MarkNeedsLayout()
	}

	w.mu.Lock()
	w.flushing = false
	w.mu.Unlock()
	if w.aw != nil {
		w.aw.Invalidate()
	}
}

func (w *Window) syncContent() {
	if w == nil || w.root == nil || w.tree == nil {
		return
	}
	ro := w.tree.RenderObject()
	if ro == w.content {
		return
	}
	if w.content != nil {
		w.root.RemoveChild(w.content)
	}
	w.content = ro
	if ro != nil {
		w.root.Place(ro, 0, 0)
	}
	w.root.MarkNeedsLayout()
}

func (w *Window) applyScopePreservingScroll(ctx scope.Ctx, face Face) {
	offsets := w.takeScrollOffsets()
	w.applyScope(ctx, face)
	w.restoreScrollOffsets(offsets)
}

func (w *Window) takeScrollOffsets() []rendering.Point {
	w.mu.Lock()
	scrollers := w.scrollables
	w.scrollables = nil
	w.mu.Unlock()
	offsets := make([]rendering.Point, len(scrollers))
	for i, s := range scrollers {
		if s != nil && s.Viewport != nil {
			offsets[i] = s.Viewport.ScrollOffset()
		}
	}
	return offsets
}

func (w *Window) restoreScrollOffsets(offsets []rendering.Point) {
	if len(offsets) == 0 {
		return
	}
	w.mu.Lock()
	scrollers := append([]*rendering.Scrollable{}, w.scrollables...)
	w.mu.Unlock()
	for i, s := range scrollers {
		if i >= len(offsets) {
			break
		}
		if s != nil && s.Viewport != nil {
			s.Viewport.SetScrollOffset(offsets[i].X, offsets[i].Y)
		}
	}
	if w.aw != nil {
		w.aw.Invalidate()
	}
}

func (w *Window) applyScope(ctx scope.Ctx, face Face) {
	if w == nil {
		return
	}
	w.mu.Lock()
	if w.closed || w.flushing {
		w.mu.Unlock()
		return
	}
	w.flushing = true
	w.mu.Unlock()

	w.tree.face = face
	w.tree.SetCtx(ctx)
	w.tree.Flush()
	w.syncContent()
	w.setBackground(ctx)

	w.mu.Lock()
	w.flushing = false
	w.mu.Unlock()
	if w.aw != nil && !w.aw.Closed() {
		w.aw.Invalidate()
	}
}

func (w *Window) handleResize(width, height float64) {
	if w == nil {
		return
	}
	// Resize is a LAYOUT concern, not a scope change (Flutter: MediaQuery
	// rebuilds only subscribed widgets; the render tree re-layouts under the
	// new viewport constraints). The scope ctx/face are unchanged here, and
	// SetCtx unconditionally rebuilds the whole widget tree — on a
	// catalog-sized page that meant a full 848-card rebuild per coalesced
	// resize frame (0.5–1.2s measured), starving the resize-sync protocol
	// until the compositor unstretches against stale content (black flash).
	// The render root re-layouts against the host size at the next frame.
	w.mu.Lock()
	prevWidth := w.resizeWidth
	w.resizeWidth = width
	fn := w.onResize
	w.mu.Unlock()
	// Breakpoint crossing is the desktop equivalent of the official
	// responsiveObserver dispatch: rebuild subscribed component read paths once
	// per breakpoint change (not every pixel of resize).
	if prevWidth > 0 || width > 0 {
		if BreakpointOf(prevWidth) != BreakpointOf(width) && w.app != nil {
			ctx, face := w.app.context()
			w.applyScopePreservingScroll(ctx, face)
		}
	}
	if fn != nil {
		fn(width, height)
	}
}

func (w *Window) handleScale(scale float64) {
	if w == nil {
		return
	}
	ctx, face := w.app.context()
	w.applyScopePreservingScroll(ctx, face)
	w.mu.Lock()
	fn := w.onScale
	w.mu.Unlock()
	if fn != nil {
		fn(scale)
	}
}

// SetContent replaces the widget tree root. Safe after Run on the UI thread.
func (w *Window) SetContent(root Widget) error {
	if w == nil {
		return errors.New("kit: nil window")
	}
	w.mu.Lock()
	if w.closed || w.aw == nil || w.aw.Closed() {
		w.mu.Unlock()
		return errors.New("kit: window closed")
	}
	w.flushing = true
	w.scrollables = nil
	w.mu.Unlock()

	w.tree.SetRoot(root)
	w.widget = root
	w.syncContent()
	w.setBackground(w.tree.ctx)

	w.mu.Lock()
	w.flushing = false
	w.mu.Unlock()
	w.aw.Invalidate()
	return nil
}

// RootNode returns the current laid-out render root (audit/inspection
// read-only access; nil before first layout or after close).
func (w *Window) RootNode() rendering.RenderObject {
	if w == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.content
}

// InjectPointer routes a synthetic pointer sample through the same input
// router the host input uses (归一化同构，DEV_MODE §1#6)。
func (w *Window) InjectPointer(ev input.PointerEvent) {
	if w == nil || w.router == nil {
		return
	}
	w.router.Route(input.Event{Kind: input.KindPointer, Pointer: ev})
}

// InjectKey routes a synthetic key event through the same router.
func (w *Window) InjectKey(ev input.KeyEvent) {
	if w == nil || w.router == nil {
		return
	}
	w.router.Route(input.Event{Kind: input.KindKey, Key: ev})
}

// ScrollToView scrolls the largest registered scrollable (页面级，DEV_MODE §9)
// so the anchor rect is fully visible with margin. Anchor rects from
// CollectAnchors are content-space; scroll math maps them to viewport coords.
// Returns false when no scrollable can reveal the anchor.
// pageScrollable returns the largest registered scrollable (页面级滚动容器,
// DEV_MODE §9: 滚轮默认作用于面积最大的滚动节点). Callers must not retain.
func (w *Window) pageScrollable() *rendering.Scrollable {
	if w == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	var best *rendering.Scrollable
	bestArea := 0.0
	for _, s := range w.scrollables {
		if s == nil || s.Viewport == nil || s.Viewport.Parent() == nil {
			continue // detached viewport（历史重建泄漏）不参与页面滚动判定
		}
		sz := s.Viewport.Size()
		area := sz.Width * sz.Height
		if area > bestArea {
			bestArea, best = area, s
		}
	}
	return best
}

// PageScrollable returns the page-level scrollable (audit probe/scroll ops;
// read-only use, do not retain).
func (w *Window) PageScrollable() *rendering.Scrollable { return w.pageScrollable() }

// PageScrollY returns the page-level scroll offset (scroll 断言通道真值).
func (w *Window) PageScrollY() float64 {
	s := w.pageScrollable()
	if s == nil || s.Viewport == nil {
		return 0
	}
	return s.Viewport.ScrollOffset().Y
}

func (w *Window) ScrollToRect(r rendering.Rect, margin float64) bool {
	if w == nil {
		return false
	}
	best := w.pageScrollable()
	if best == nil || best.Viewport == nil {
		return false
	}
	vp := best.Viewport
	vh := vp.Size().Height
	content := 0.0
	if c := vp.Content(); c != nil {
		content = c.Size().Height
	}
	if vh <= 0 {
		return false
	}
	off := vp.ScrollOffset().Y
	target := off
	if r.Min.Y < off+margin {
		target = r.Min.Y - margin
	}
	if r.Max.Y > off+vh-margin {
		target = r.Max.Y - vh + margin
	}
	maxOff := content - vh
	if maxOff < 0 {
		maxOff = 0
	}
	if target < 0 {
		target = 0
	}
	if target > maxOff {
		target = maxOff
	}
	if target == off {
		return true
	}
	vp.SetScrollOffset(vp.ScrollOffset().X, target)
	w.Invalidate()
	w.notifyScroll()
	return true
}

// ScrollToTracked scrolls to one tracked rect id (TrackedRect registry).
func (w *Window) ScrollToTracked(id string, margin float64) bool {
	if w == nil || id == "" {
		return false
	}
	root := w.RootNode()
	if root == nil {
		return false
	}
	rect, ok := TrackedRects(root)[id]
	if !ok {
		return false
	}
	return w.ScrollToRect(rect, margin)
}

// ScrollToTop scrolls the page back to the top (FloatButton.BackTop semantic;
// durationMs is the host animation budget — this drives an instant jump since
// the scroll host owns the eased animation).
func (w *Window) ScrollToTop(durationMs int) bool {
	if w == nil {
		return false
	}
	_ = durationMs
	s := w.pageScrollable()
	if s == nil || s.Viewport == nil {
		return false
	}
	vp := s.Viewport
	if vp.ScrollOffset().Y == 0 {
		return true
	}
	vp.SetScrollOffset(vp.ScrollOffset().X, 0)
	w.Invalidate()
	w.notifyScroll()
	return true
}

// Snapshot captures the current frame to path (PNG; audit evidence/pixel
// assertions). Safe from non-UI threads.
func (w *Window) Snapshot(path string) bool {
	if w == nil || w.aw == nil {
		return false
	}
	return w.aw.Snapshot(path)
}

// CompositeSurfaceImage returns the window's composite surface (the pixels
// actually presented) IN MEMORY — present-surface numeric evidence channel
// (V1: no image files, 2026-11-21).
func (w *Window) CompositeSurfaceImage() (image.Image, bool) {
	if w == nil || w.aw == nil {
		return nil, false
	}
	return w.aw.CompositeSurfaceImage()
}

// SurfaceImage returns the PRESENTED back buffer IN MEMORY (post-blit, what
// the window actually shows) — resize-time rendering quality verification
// channel (V1: no image files, 2026-11-21).
func (w *Window) SurfaceImage() (image.Image, bool) {
	if w == nil || w.aw == nil {
		return nil, false
	}
	return w.aw.SurfaceImage()
}

// SnapshotImage returns the current retained composite frame IN MEMORY
// (no image file is produced — V1 数字证据通道: 审计/诊断像素证据一律
// 内存读回数字输出, 2026-11-21 用户裁决; see application.Window.SnapshotImage).
func (w *Window) SnapshotImage() (image.Image, bool) {
	if w == nil || w.aw == nil {
		return nil, false
	}
	return w.aw.SnapshotImage()
}

// Content returns the current root widget.
func (w *Window) Content() Widget {
	if w == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.widget
}

// Invalidate requests the next frame.
// Rebuild re-runs the page widget tree so host-controlled state flips flow
// fresh props into controlled components（受控组件宿主控制动词：宿主翻指针
// 后调此刷新 props 流；UI 线程调用，Flutter 宿主 setState 等价）。
func (w *Window) Rebuild() {
	if w == nil {
		return
	}
	w.mu.Lock()
	if w.closed || w.flushing || w.tree == nil || w.widget == nil {
		w.mu.Unlock()
		return
	}
	w.flushing = true
	page := w.widget
	w.mu.Unlock()
	w.tree.SetRoot(page)
	w.tree.Flush()
	w.syncContent()
	w.mu.Lock()
	w.flushing = false
	w.mu.Unlock()
	if w.aw != nil && !w.aw.Closed() {
		w.aw.Invalidate()
	}
}

func (w *Window) Invalidate() {
	if w != nil && w.aw != nil {
		w.aw.Invalidate()
	}
}

// Post queues fn on this window's UI thread.
func (w *Window) Post(fn func()) {
	if w != nil && w.aw != nil {
		w.aw.Post(fn)
	}
}

// ---- events ----

// OnCloseRequested gates the platform close request; false keeps the window.
func (w *Window) OnCloseRequested(fn func() bool) {
	if w == nil {
		return
	}
	w.mu.Lock()
	w.onCloseRequested = fn
	w.mu.Unlock()
}

// OnResize observes client-area resizes (after the tree re-layout).
func (w *Window) OnResize(fn func(width, height float64)) {
	if w == nil {
		return
	}
	w.mu.Lock()
	w.onResize = fn
	w.mu.Unlock()
}

// OnScale observes device-pixel-ratio changes.
func (w *Window) OnScale(fn func(scale float64)) {
	if w == nil {
		return
	}
	w.mu.Lock()
	w.onScale = fn
	w.mu.Unlock()
}

// OnKey observes key events (chained after overlay interceptors).
func (w *Window) OnKey(fn func(input.KeyEvent)) {
	if w == nil {
		return
	}
	w.mu.Lock()
	w.onKey = fn
	w.mu.Unlock()
}

// keyHandler is one registered overlay key interceptor.
type keyHandler struct {
	fn func(input.KeyEvent) bool
}

// AddKeyHandler registers an overlay key interceptor (Modal/Drawer escape
// handling). Handlers run topmost-first; returning true consumes the event.
// The returned func removes this handler.
func (w *Window) AddKeyHandler(fn func(input.KeyEvent) bool) func() {
	if w == nil || fn == nil {
		return func() {}
	}
	h := &keyHandler{fn: fn}
	w.mu.Lock()
	w.keyHandlers = append(w.keyHandlers, h)
	w.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			w.mu.Lock()
			defer w.mu.Unlock()
			for i, cur := range w.keyHandlers {
				if cur == h {
					w.keyHandlers = append(w.keyHandlers[:i], w.keyHandlers[i+1:]...)
					return
				}
			}
		})
	}
}

// scrollHandler is one page-scroll observer.
type scrollHandler struct {
	fn func(y float64)
}

// AddScrollHandler observes page scroll changes; returns a remove func.
func (w *Window) AddScrollHandler(fn func(y float64)) func() {
	if w == nil || fn == nil {
		return func() {}
	}
	h := &scrollHandler{fn: fn}
	w.mu.Lock()
	w.scrollHandlers = append(w.scrollHandlers, h)
	w.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			w.mu.Lock()
			defer w.mu.Unlock()
			for i, cur := range w.scrollHandlers {
				if cur == h {
					w.scrollHandlers = append(w.scrollHandlers[:i], w.scrollHandlers[i+1:]...)
					return
				}
			}
		})
	}
}

// notifyScroll fans the live page scroll offset out to observers.
func (w *Window) notifyScroll() {
	w.mu.Lock()
	handlers := make([]*scrollHandler, len(w.scrollHandlers))
	copy(handlers, w.scrollHandlers)
	w.mu.Unlock()
	if len(handlers) == 0 {
		return
	}
	y := w.PageScrollY()
	for _, h := range handlers {
		h.fn(y)
	}
}

// dispatchKey runs overlay interceptors topmost-first, then the observer.
func (w *Window) dispatchKey(ev input.KeyEvent) {
	w.mu.Lock()
	handlers := make([]*keyHandler, len(w.keyHandlers))
	copy(handlers, w.keyHandlers)
	fn := w.onKey
	w.mu.Unlock()
	for i := len(handlers) - 1; i >= 0; i-- {
		if handlers[i].fn(ev) {
			return
		}
	}
	if fn != nil {
		fn(ev)
	}
}

// addScrollable registers a scroll adapter for wheel handling. Deduped by
// pointer; a static page registers once at build time.
func (w *Window) addScrollable(s *rendering.Scrollable) {
	if w == nil || s == nil {
		return
	}
	w.mu.Lock()
	for _, old := range w.scrollables {
		if old == s {
			w.mu.Unlock()
			return
		}
	}
	w.scrollables = append(w.scrollables, s)
	w.mu.Unlock()
}

// dispatchPointer routes wheel samples to registered scrollables, then to the
// user observer. Drag scroll remains on the arena path (JoinPointer).
func (w *Window) dispatchPointer(ev input.PointerEvent) {
	if w == nil {
		return
	}
	w.mu.Lock()
	scrollers := append([]*rendering.Scrollable{}, w.scrollables...)
	fn := w.onPointer
	w.mu.Unlock()
	changed := false
	for _, s := range scrollers {
		if s != nil && s.HandleInputPointer(ev) {
			changed = true
		}
	}
	if changed {
		w.Invalidate()
		w.notifyScroll()
	}
	// F4 出流弹层外点关闭：按下时若落在弹层与触发锚点之外，关掉该弹层（antd 语义；
	// 同时避免上一用例/上次点击留下的弹层拦截后续点击）。
	if ev.Kind == input.PointerMove {
		w.hoverInsidePopups(ev.X, ev.Y)
	}
	if ev.Kind == input.PointerDown {
		w.dismissOutsidePopups(ev.X, ev.Y)
	}
	if fn != nil {
		fn(ev)
	}
}

// hoverInsidePopups notifies popups whose bounds contain the moving pointer
// (hover 型弹层取消待定关闭，允许指针移入菜单).
func (w *Window) hoverInsidePopups(px, py float64) {
	reg := w.Popups()
	if reg == nil || reg.Len() == 0 {
		return
	}
	entries := reg.Entries()
	vw, vh := w.Size()
	sy := w.PageScrollY()
	for _, e := range entries {
		if e.OnHoverInside == nil {
			continue
		}
		if inPopup, _ := popupHitInEntry(e, px, py, sy, float64(vw), float64(vh)); inPopup {
			e.OnHoverInside()
		}
	}
}

// dismissOutsidePopups closes every open popup whose resolved bounds and trigger
// anchor both exclude the pointer-down point.
func (w *Window) dismissOutsidePopups(px, py float64) {
	reg := w.Popups()
	if reg == nil || reg.Len() == 0 {
		return
	}
	entries := reg.Entries()
	vw, vh := w.Size()
	sy := w.PageScrollY()
	var toDismiss []func()
	for _, e := range entries {
		// 锚点是页面坐标；指针是窗口坐标——统一减页面滚动（K9）。
		inPopup, inTrigger := popupHitInEntry(e, px, py, sy, float64(vw), float64(vh))
		if !inPopup && !inTrigger && e.OnDismiss != nil {
			toDismiss = append(toDismiss, e.OnDismiss)
		}
	}
	for _, f := range toDismiss {
		f()
	}
}

// FrameStats is a lock-free snapshot for idle/inert acceptance gates.
type FrameStats struct {
	Frames    int64
	Presents  int64
	Schedules int64
	// Built is the last UI-built frame ID; the next frame built after a state
	// change carries Built+1. Completed is the last raster-completed frame ID:
	// Completed >= Built means that frame's packet has reached the surface and
	// is what SnapshotImage replays (causal sync for state-change waits).
	Built     uint64
	Completed uint64
}

// FrameStats returns completed frames, presents, frame requests and the
// built/completed frame IDs.
func (w *Window) FrameStats() FrameStats {
	if w == nil || w.aw == nil {
		return FrameStats{}
	}
	p := w.aw.Pipeline()
	if p == nil {
		w.mu.Lock()
		defer w.mu.Unlock()
		return w.lastStats
	}
	c := p.FrameCounters()
	s := FrameStats{
		Frames: c.Frames, Presents: c.Presents, Schedules: c.Schedules,
		Built: c.Built, Completed: c.Completed,
	}
	w.mu.Lock()
	w.lastStats = s
	w.mu.Unlock()
	return s
}

// OnPointer observes pointer events (chained after the input router).
func (w *Window) OnPointer(fn func(input.PointerEvent)) {
	if w == nil {
		return
	}
	w.mu.Lock()
	w.onPointer = fn
	w.mu.Unlock()
}

// OnEvent is the raw platform-event observer.
func (w *Window) OnEvent(fn func(platform.Event)) {
	if w == nil {
		return
	}
	w.mu.Lock()
	w.onEvent = fn
	w.mu.Unlock()
}

// cleanup releases the widget tree when the native window is already gone.
func (w *Window) cleanup() {
	if w == nil {
		return
	}
	w.mu.Lock()
	if w.closed {
		w.mu.Unlock()
		return
	}
	w.closed = true
	w.mu.Unlock()
	if w.tree != nil {
		w.tree.Unmount()
	}
}

// Close tears down the element tree and the native window. Idempotent.
func (w *Window) Close() {
	if w == nil {
		return
	}
	w.mu.Lock()
	if w.closed {
		w.mu.Unlock()
		return
	}
	w.closed = true
	w.mu.Unlock()
	if w.tree != nil {
		w.tree.Unmount()
	}
	if w.aw != nil {
		w.aw.Close()
	}
}

// Closed reports whether Close was called (or the native window is gone).
func (w *Window) Closed() bool {
	if w == nil {
		return true
	}
	w.mu.Lock()
	closed := w.closed
	w.mu.Unlock()
	if closed {
		return true
	}
	return w.aw == nil || w.aw.Closed()
}

// ---- window controls (delegate to application.Window) ----

// Clipboard returns the platform clipboard capability (host wiring for
// copyable components——组件层不依赖 Window，宿主组合层接线剪贴板末端).
func (w *Window) Clipboard() platform.Clipboard {
	if w == nil || w.aw == nil {
		return nil
	}
	return w.aw.Clipboard()
}

// SetTitle updates the window title.
func (w *Window) SetTitle(title string) {
	if w != nil && w.aw != nil {
		w.aw.SetTitle(title)
	}
}

// Title returns the current title.
func (w *Window) Title() string {
	if w == nil || w.aw == nil {
		return ""
	}
	return w.aw.Title()
}

// SetSize requests a client-area size.
func (w *Window) SetSize(width, height int) {
	if w != nil && w.aw != nil {
		w.aw.SetSize(width, height)
	}
}

// Size returns the client-area size.
func (w *Window) Size() (width, height int) {
	if w == nil || w.aw == nil {
		return 0, 0
	}
	return w.aw.Size()
}

// ScreenWidth returns the live client width: the last resize width when the
// resize callback has fired, else the host size.
func (w *Window) ScreenWidth() float64 {
	if w == nil {
		return 0
	}
	w.mu.Lock()
	resized := w.resizeWidth
	w.mu.Unlock()
	if resized > 0 {
		return resized
	}
	width, _ := w.Size()
	return float64(width)
}

// Screens returns the responsive breakpoint map for the current client width.
// Resize rebuilds are driven by the breakpoint-crossing callback.
func (w *Window) Screens() ScreenMap {
	return ScreensOf(w.ScreenWidth())
}

// Breakpoint returns the largest responsive breakpoint the window satisfies.
func (w *Window) Breakpoint() Breakpoint {
	return BreakpointOf(w.ScreenWidth())
}

// SetPosition moves the window (X11).
func (w *Window) SetPosition(x, y int) error {
	if w == nil || w.aw == nil {
		return platform.ErrUnsupported
	}
	return w.aw.SetPosition(x, y)
}

// Position returns the client-area top-left.
func (w *Window) Position() (x, y int, ok bool) {
	if w == nil || w.aw == nil {
		return 0, 0, false
	}
	return w.aw.Position()
}

// SetMinSize sets the minimum client-area size.
func (w *Window) SetMinSize(width, height int) {
	if w != nil && w.aw != nil {
		w.aw.SetMinSize(width, height)
	}
}

// SetMaxSize sets the maximum client-area size.
func (w *Window) SetMaxSize(width, height int) {
	if w != nil && w.aw != nil {
		w.aw.SetMaxSize(width, height)
	}
}

// SetResizable toggles user resizing.
func (w *Window) SetResizable(v bool) {
	if w != nil && w.aw != nil {
		w.aw.SetResizable(v)
	}
}

// IsResizable reports the effective state.
func (w *Window) IsResizable() bool {
	return w != nil && w.aw != nil && w.aw.IsResizable()
}

// SetDecorations toggles system chrome.
func (w *Window) SetDecorations(v bool) error {
	if w == nil || w.aw == nil {
		return platform.ErrUnsupported
	}
	return w.aw.SetDecorations(v)
}

// IsDecorated reports the effective decoration state.
func (w *Window) IsDecorated() bool {
	return w != nil && w.aw != nil && w.aw.IsDecorated()
}

// SetFullscreen enters/exits fullscreen.
func (w *Window) SetFullscreen(v bool) {
	if w != nil && w.aw != nil {
		w.aw.SetFullscreen(v)
	}
}

// IsFullscreen reports fullscreen state.
func (w *Window) IsFullscreen() bool {
	return w != nil && w.aw != nil && w.aw.IsFullscreen()
}

// Maximize maximizes the window.
func (w *Window) Maximize() {
	if w != nil && w.aw != nil {
		w.aw.Maximize()
	}
}

// Unmaximize restores a maximized window.
func (w *Window) Unmaximize() {
	if w != nil && w.aw != nil {
		w.aw.Unmaximize()
	}
}

// IsMaximized reports maximized state.
func (w *Window) IsMaximized() bool {
	return w != nil && w.aw != nil && w.aw.IsMaximized()
}

// Minimize iconifies the window.
func (w *Window) Minimize() {
	if w != nil && w.aw != nil {
		w.aw.Minimize()
	}
}

// IsMinimized reports minimized state.
func (w *Window) IsMinimized() bool {
	return w != nil && w.aw != nil && w.aw.IsMinimized()
}

// Show maps the window.
func (w *Window) Show() error {
	if w == nil || w.aw == nil {
		return platform.ErrUnsupported
	}
	return w.aw.Show()
}

// Hide unmaps the window.
func (w *Window) Hide() error {
	if w == nil || w.aw == nil {
		return platform.ErrUnsupported
	}
	return w.aw.Hide()
}

// IsVisible reports mapped state.
func (w *Window) IsVisible() bool {
	return w != nil && w.aw != nil && w.aw.IsVisible()
}

// FocusManager exposes the per-window keyboard focus manager for controls
// that own a focus scope (radio groups, fields, menus).
func (w *Window) FocusManager() *focus.FocusManager {
	if w == nil {
		return nil
	}
	return w.focusMgr
}

// SetOverlayCount registers the live popup stack depth for a band (production
// semantic: automated/remote/a11y read the popup count). Components call this
// at Build with their current overlay depth; 0 clears the band.
func (w *Window) SetOverlayCount(band string, n int) {
	if w == nil || band == "" {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.overlayCounts == nil {
		w.overlayCounts = map[string]int{}
	}
	if n <= 0 {
		delete(w.overlayCounts, band)
	} else {
		w.overlayCounts[band] = n
	}
}

// OverlayCounts returns a snapshot copy of the per-band popup counts.
func (w *Window) OverlayCounts() map[string]int {
	if w == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make(map[string]int, len(w.overlayCounts))
	for k, v := range w.overlayCounts {
		out[k] = v
	}
	return out
}

// Popups returns the window's floating-popup registry (F4 host reads it;
// components register their open popup via ctx.Window().Popups()).
func (w *Window) Popups() *PopupRegistry {
	if w == nil {
		return nil
	}
	return w.popups
}

// DismissAllPopups closes every open F4 popup (audit per-case reset + "关残留浮层").
func (w *Window) DismissAllPopups() {
	reg := w.Popups()
	if reg == nil {
		return
	}
	for _, e := range reg.Entries() {
		if e.OnDismiss != nil {
			e.OnDismiss()
		}
	}
}

// AddTicker registers a component-owned frame ticker. Tickers must remove
// themselves when their animation stops.
func (w *Window) AddTicker(t scheduler.Ticker) {
	if w == nil || t == nil {
		return
	}
	if w.aw != nil {
		if p := w.aw.Pipeline(); p != nil {
			p.Scheduler().Tickers().Add(t)
			return
		}
	}
	// Component Build runs before aw.SetRoot; queue until the pipeline exists.
	w.mu.Lock()
	w.pendingTickers = append(w.pendingTickers, t)
	w.mu.Unlock()
}

// RemoveTicker unregisters a component-owned frame ticker.
func (w *Window) RemoveTicker(t scheduler.Ticker) {
	if w == nil || t == nil {
		return
	}
	w.mu.Lock()
	for i, x := range w.pendingTickers {
		if x == t {
			w.pendingTickers = append(w.pendingTickers[:i], w.pendingTickers[i+1:]...)
			break
		}
	}
	w.mu.Unlock()
	if w.aw != nil {
		if p := w.aw.Pipeline(); p != nil {
			p.Scheduler().Tickers().Remove(t)
		}
	}
}

func (w *Window) flushPendingTickers() {
	w.mu.Lock()
	tickers := append([]scheduler.Ticker(nil), w.pendingTickers...)
	w.pendingTickers = nil
	w.mu.Unlock()
	if w.aw == nil {
		return
	}
	if p := w.aw.Pipeline(); p != nil {
		for _, t := range tickers {
			p.Scheduler().Tickers().Add(t)
		}
	}
}

// Focus requests keyboard focus.
func (w *Window) Focus() error {
	if w == nil || w.aw == nil {
		return platform.ErrUnsupported
	}
	return w.aw.Focus()
}

// IsFocused reports keyboard focus.
func (w *Window) IsFocused() bool {
	return w != nil && w.aw != nil && w.aw.IsFocused()
}

// SetAlwaysOnTop pins the window.
func (w *Window) SetAlwaysOnTop(on bool) error {
	if w == nil || w.aw == nil {
		return platform.ErrUnsupported
	}
	return w.aw.SetAlwaysOnTop(on)
}

// RequestMove starts an interactive move.
func (w *Window) RequestMove() error {
	if w == nil || w.aw == nil {
		return platform.ErrUnsupported
	}
	return w.aw.RequestMove()
}

// RequestResize starts an interactive edge resize.
func (w *Window) RequestResize(edge platform.WindowEdge) error {
	if w == nil || w.aw == nil {
		return platform.ErrUnsupported
	}
	return w.aw.RequestResize(edge)
}

// SetCursor changes the pointer cursor.
func (w *Window) SetCursor(cursor platform.Cursor) {
	if w != nil && w.aw != nil {
		w.aw.SetCursor(cursor)
	}
}
