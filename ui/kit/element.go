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
	"fmt"
	"reflect"
	"sort"

	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
)

// Element is the live instance of a Widget in the tree. Users do not
// implement it; the framework owns the concrete types.
type Element interface {
	Widget() Widget
	BuildContext() BuildContext
	RenderObject() rendering.RenderObject
	MarkNeedsBuild()
	Mounted() bool
}

// elementInternal is the framework-facing element surface (mount/update/
// rebuild/unmount plus dirty bookkeeping).
type elementInternal interface {
	Element
	mount()
	update(next Widget)
	rebuild()
	refreshRender()
	unmount()
	depth() int
	takeDirty() bool
	self() elementInternal
	parentElement() elementInternal
}

// elementTree owns one mounted widget tree.
type elementTree struct {
	ctx        scope.Ctx
	face       Face
	window     *Window
	app        *App
	root       elementInternal
	dirty      []elementInternal
	onSchedule func()
}

// newElementTree builds a tree from root. Tests and kit.Window call it.
func newElementTree(ctx scope.Ctx, root Widget) *elementTree {
	return newElementTreeFor(ctx, nil, nil, nil, root)
}

func newElementTreeFor(ctx scope.Ctx, face Face, window *Window, app *App, root Widget) *elementTree {
	t := &elementTree{ctx: ctx.Normalize(), face: face, window: window, app: app}
	t.SetRoot(root)
	return t
}

// SetRoot replaces/updates the root widget, then flushes pending builds.
func (t *elementTree) SetRoot(w Widget) {
	if t == nil {
		return
	}
	if t.root != nil {
		if w != nil && canUpdate(t.root.Widget(), w) {
			t.root.update(w)
		} else {
			t.root.unmount()
			t.root = nil
		}
	}
	if t.root == nil && w != nil {
		n := newElement(w, t, nil)
		n.mount()
		t.root = n
	}
	t.Flush()
}

// RenderObject returns the current root render node (nil for an empty tree).
func (t *elementTree) RenderObject() rendering.RenderObject {
	if t == nil || t.root == nil {
		return nil
	}
	return t.root.RenderObject()
}

// SetCtx replaces the context and rebuilds the whole tree (theme/size/dir
// changes land here in P3; call Flush to apply).
func (t *elementTree) SetCtx(ctx scope.Ctx) {
	if t == nil {
		return
	}
	t.ctx = ctx.Normalize()
	if t.root != nil {
		t.root.MarkNeedsBuild()
	}
}

// Unmount tears the whole tree down (State.Dispose runs for live states).
func (t *elementTree) Unmount() {
	if t == nil || t.root == nil {
		return
	}
	t.root.unmount()
	t.root = nil
	t.dirty = nil
}

// SetOnSchedule installs the frame-request hook (kit.Window wires it to
// Invalidate in P3). Nil = no-op.
func (t *elementTree) SetOnSchedule(fn func()) {
	if t == nil {
		return
	}
	t.onSchedule = fn
}

// Flush rebuilds dirty elements, shallowest first, until the queue is empty.
func (t *elementTree) Flush() {
	if t == nil {
		return
	}
	for len(t.dirty) > 0 {
		batch := t.dirty
		t.dirty = nil
		sort.SliceStable(batch, func(i, j int) bool { return batch[i].depth() < batch[j].depth() })
		for _, e := range batch {
			if e == nil || !e.Mounted() || !e.takeDirty() {
				continue
			}
			e.rebuild()
			// A rebuilt child may have produced a new render node; every
			// container ancestor must re-collect its children. This refreshes
			// render objects only — sibling widgets are NOT rebuilt.
			for p := e.parentElement(); p != nil; p = p.parentElement() {
				p.refreshRender()
			}
		}
	}
}

func (t *elementTree) enqueue(e elementInternal) {
	if t == nil || e == nil {
		return
	}
	t.dirty = append(t.dirty, e)
	t.schedule()
}

func (t *elementTree) schedule() {
	if t != nil && t.onSchedule != nil {
		t.onSchedule()
	}
}

// ---- element base ----

// scopeProvider lets a widget override the inherited scope for its subtree
// (Flutter InheritedWidget analog; used by ConfigProvider). ProvideScope gets
// the parent effective ctx and returns the ctx its descendants build with
// (the override layer is derived lazily from the ancestor chain at build).
type scopeProvider interface {
	ProvideScope(parent scope.Ctx) scope.Ctx
}

type elementBase struct {
	selfE   elementInternal
	widget  Widget
	parent  elementInternal
	tree    *elementTree
	ctx     *buildContext
	mounted bool
	dirty   bool
}

func (e *elementBase) init(self elementInternal, w Widget, t *elementTree, parent elementInternal) {
	e.selfE = self
	e.widget = w
	e.parent = parent
	e.tree = t
	e.ctx = &buildContext{tree: t, el: self}
}

func (e *elementBase) Widget() Widget { return e.widget }

func (e *elementBase) BuildContext() BuildContext { return e.ctx }

func (e *elementBase) Mounted() bool { return e != nil && e.mounted }

func (e *elementBase) MarkNeedsBuild() {
	if e == nil || !e.mounted || e.tree == nil || e.dirty {
		return
	}
	e.dirty = true
	e.tree.enqueue(e.selfE)
}

func (e *elementBase) takeDirty() bool {
	if e == nil || !e.dirty {
		return false
	}
	e.dirty = false
	return true
}

func (e *elementBase) self() elementInternal { return e.selfE }

func (e *elementBase) parentElement() elementInternal { return e.parent }

func (e *elementBase) depth() int {
	d := 0
	for p := e.parent; p != nil; p = p.parentElement() {
		d++
	}
	return d
}

func (e *elementBase) mount() { e.mounted = true }

// refreshRender is a no-op for non-container elements; containers override it
// to re-collect their children's current render nodes.
func (e *elementBase) refreshRender() {}

func (e *elementBase) unmount() {
	e.mounted = false
	e.dirty = false
	e.parent = nil
}

func (e *elementBase) updateChild(old elementInternal, next Widget) elementInternal {
	if next == nil {
		if old != nil {
			old.unmount()
		}
		return nil
	}
	if old != nil && canUpdate(old.Widget(), next) {
		old.update(next)
		return old
	}
	if old != nil {
		old.unmount()
	}
	n := newElement(next, e.tree, e.selfE)
	n.mount()
	return n
}

// ---- stateless ----

type statelessElement struct {
	elementBase
	child elementInternal
}

func (e *statelessElement) mount() {
	e.elementBase.mount()
	e.build()
}

func (e *statelessElement) build() {
	w := e.widget.(StatelessWidget)
	e.child = e.updateChild(e.child, w.Build(e.ctx))
}

func (e *statelessElement) update(next Widget) {
	e.widget = next
	e.build()
}

func (e *statelessElement) rebuild() { e.build() }

func (e *statelessElement) unmount() {
	if e.child != nil {
		e.child.unmount()
		e.child = nil
	}
	e.elementBase.unmount()
}

func (e *statelessElement) RenderObject() rendering.RenderObject {
	if e == nil || e.child == nil {
		return nil
	}
	return e.child.RenderObject()
}

// ---- stateful ----

type statefulElement struct {
	elementBase
	state State
	child elementInternal
}

func (e *statefulElement) mount() {
	e.elementBase.mount()
	w := e.widget.(StatefulWidget)
	e.state = w.CreateState()
	if e.state == nil {
		panic(fmt.Sprintf("kit: %T.CreateState returned nil", w))
	}
	if b, ok := e.state.(interface{ bindState(*statefulElement) }); ok {
		b.bindState(e)
	}
	if init, ok := e.state.(StateWithInit); ok {
		init.InitState()
	}
	e.build()
}

func (e *statefulElement) build() {
	if e.state == nil {
		return
	}
	e.child = e.updateChild(e.child, e.state.Build(e.ctx))
}

func (e *statefulElement) update(next Widget) {
	old := e.widget
	e.widget = next
	if u, ok := e.state.(StateWithUpdate); ok {
		u.DidUpdateWidget(old, next)
	}
	e.build()
}

func (e *statefulElement) rebuild() { e.build() }

func (e *statefulElement) unmount() {
	if d, ok := e.state.(StateWithDispose); ok {
		d.Dispose()
	}
	if b, ok := e.state.(interface{ unbind() }); ok {
		b.unbind()
	}
	if e.child != nil {
		e.child.unmount()
		e.child = nil
	}
	e.state = nil
	e.elementBase.unmount()
}

func (e *statefulElement) RenderObject() rendering.RenderObject {
	if e == nil || e.child == nil {
		return nil
	}
	return e.child.RenderObject()
}

// ---- render leaf ----

type renderElement struct {
	elementBase
	ro rendering.RenderObject
}

func (e *renderElement) mount() {
	e.elementBase.mount()
	e.build()
}

func (e *renderElement) build() {
	w := e.widget.(RenderWidget)
	e.ro = w.Render(e.ctx)
}

func (e *renderElement) update(next Widget) {
	e.widget = next
	e.build()
}

func (e *renderElement) rebuild() { e.build() }

func (e *renderElement) unmount() {
	e.ro = nil
	e.elementBase.unmount()
}

func (e *renderElement) RenderObject() rendering.RenderObject {
	if e == nil {
		return nil
	}
	return e.ro
}

// ---- single-child container ----

type singleChildElement struct {
	elementBase
	child elementInternal
	ro    rendering.RenderObject
}

func (e *singleChildElement) mount() {
	e.elementBase.mount()
	e.build()
}

func (e *singleChildElement) build() {
	w := e.widget.(singleChildRenderWidget)
	e.child = e.updateChild(e.child, w.childWidget())
	var cro rendering.RenderObject
	if e.child != nil {
		cro = e.child.RenderObject()
	}
	e.ro = w.renderWithChild(e.ctx, cro)
}

func (e *singleChildElement) update(next Widget) {
	e.widget = next
	e.build()
}

func (e *singleChildElement) rebuild() { e.build() }

func (e *singleChildElement) refreshRender() {
	w := e.widget.(singleChildRenderWidget)
	var cro rendering.RenderObject
	if e.child != nil {
		cro = e.child.RenderObject()
	}
	if e.ro != nil {
		if u, ok := w.(renderChildUpdater); ok {
			e.ro = u.updateRenderChild(e.ctx, e.ro, cro)
			return
		}
	}
	e.ro = w.renderWithChild(e.ctx, cro)
}

func (e *singleChildElement) unmount() {
	if e.child != nil {
		e.child.unmount()
		e.child = nil
	}
	e.ro = nil
	e.elementBase.unmount()
}

func (e *singleChildElement) RenderObject() rendering.RenderObject {
	if e == nil {
		return nil
	}
	return e.ro
}

// ---- multi-child container ----

type multiChildElement struct {
	elementBase
	children []elementInternal
	ro       rendering.RenderObject
}

func (e *multiChildElement) mount() {
	e.elementBase.mount()
	e.build()
}

func (e *multiChildElement) build() {
	w := e.widget.(multiChildRenderWidget)
	e.children = e.reconcile(e.children, w.childWidgets())
	ros := make([]rendering.RenderObject, len(e.children))
	for i, ch := range e.children {
		if ch != nil {
			ros[i] = ch.RenderObject()
		}
	}
	e.ro = w.renderWithChildren(e.ctx, ros)
}

func (e *multiChildElement) reconcile(old []elementInternal, widgets []Widget) []elementInternal {
	next := make([]elementInternal, len(widgets))
	used := make([]bool, len(old))

	// Keyed widgets may move; match by type + key anywhere in the old list.
	for i, w := range widgets {
		if w == nil {
			continue
		}
		k, keyed := widgetKey(w)
		if !keyed {
			continue
		}
		for j, oe := range old {
			if used[j] || oe == nil || !sameType(oe.Widget(), w) {
				continue
			}
			if oj, ok := widgetKey(oe.Widget()); ok && oj == k {
				next[i] = oe
				used[j] = true
				break
			}
		}
	}

	// Unkeyed widgets keep their position when the type still matches.
	for i, w := range widgets {
		if w == nil || next[i] != nil {
			continue
		}
		if _, keyed := widgetKey(w); keyed {
			continue
		}
		if i < len(old) && !used[i] && old[i] != nil && canUpdate(old[i].Widget(), w) {
			next[i] = old[i]
			used[i] = true
		}
	}

	for i, w := range widgets {
		if w == nil {
			continue
		}
		if next[i] != nil {
			next[i].update(w)
			continue
		}
		n := newElement(w, e.tree, e.selfE)
		n.mount()
		next[i] = n
	}
	for j, oe := range old {
		if !used[j] && oe != nil {
			oe.unmount()
		}
	}
	return next
}

func (e *multiChildElement) update(next Widget) {
	e.widget = next
	e.build()
}

func (e *multiChildElement) rebuild() { e.build() }

func (e *multiChildElement) refreshRender() {
	w := e.widget.(multiChildRenderWidget)
	ros := make([]rendering.RenderObject, len(e.children))
	for i, ch := range e.children {
		if ch != nil {
			ros[i] = ch.RenderObject()
		}
	}
	e.ro = w.renderWithChildren(e.ctx, ros)
}

func (e *multiChildElement) unmount() {
	for _, ch := range e.children {
		if ch != nil {
			ch.unmount()
		}
	}
	e.children = nil
	e.ro = nil
	e.elementBase.unmount()
}

func (e *multiChildElement) RenderObject() rendering.RenderObject {
	if e == nil {
		return nil
	}
	return e.ro
}

// ---- element factory / reconciliation ----

func newElement(w Widget, t *elementTree, parent elementInternal) elementInternal {
	switch w.(type) {
	case multiChildRenderWidget:
		e := &multiChildElement{}
		e.init(e, w, t, parent)
		return e
	case singleChildRenderWidget:
		e := &singleChildElement{}
		e.init(e, w, t, parent)
		return e
	case RenderWidget:
		e := &renderElement{}
		e.init(e, w, t, parent)
		return e
	case StatefulWidget:
		e := &statefulElement{}
		e.init(e, w, t, parent)
		return e
	case StatelessWidget:
		e := &statelessElement{}
		e.init(e, w, t, parent)
		return e
	default:
		panic(fmt.Sprintf("kit: unsupported Widget %T (implement StatelessWidget, StatefulWidget or RenderWidget)", w))
	}
}

func canUpdate(oldWidget, newWidget Widget) bool {
	if oldWidget == nil || newWidget == nil {
		return false
	}
	if !sameType(oldWidget, newWidget) {
		return false
	}
	ok, ok2 := widgetKey(oldWidget)
	nk, nk2 := widgetKey(newWidget)
	if ok2 != nk2 {
		return false
	}
	if ok2 && ok != nk {
		return false
	}
	return true
}

func sameType(a, b Widget) bool {
	if a == nil || b == nil {
		return false
	}
	return reflect.TypeOf(a) == reflect.TypeOf(b)
}

func widgetKey(w Widget) (Key, bool) {
	if w == nil {
		return "", false
	}
	if kw, ok := w.(KeyedWidget); ok {
		k := kw.WidgetKey()
		if k != "" {
			return k, true
		}
	}
	return "", false
}
