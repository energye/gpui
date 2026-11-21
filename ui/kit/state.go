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

// State is the mutable half of a StatefulWidget. Embed StateBase to get
// SetState/Mounted/Context for free.
type State interface {
	Build(ctx BuildContext) Widget
	SetState(fn func())
}

// StateBase is embedded by user State types. It wires SetState to the
// element's dirty queue; before mount (or after unmount) it still runs the
// mutation but never touches the tree.
type StateBase struct {
	element *statefulElement
	mounted bool
}

// bindState is called by the framework when the State is mounted.
func (s *StateBase) bindState(e *statefulElement) {
	s.element = e
	s.mounted = true
}

func (s *StateBase) unbind() {
	s.mounted = false
	s.element = nil
}

// SetState runs fn and schedules a rebuild of this State's subtree. It must
// be called on the UI thread; use App.Post/Window.Post from other goroutines.
func (s *StateBase) SetState(fn func()) {
	if s == nil {
		return
	}
	if fn != nil {
		fn()
	}
	if s.mounted && s.element != nil {
		s.element.MarkNeedsBuild()
	}
}

// Mounted reports whether this State is attached to a live element.
func (s *StateBase) Mounted() bool {
	return s != nil && s.mounted
}

// Context returns the BuildContext of the owning element (nil when unmounted).
func (s *StateBase) Context() BuildContext {
	if s == nil || s.element == nil {
		return nil
	}
	return s.element.BuildContext()
}

// StateWithInit is an optional lifecycle hook.
type StateWithInit interface {
	InitState()
}

// StateWithDispose is an optional lifecycle hook.
type StateWithDispose interface {
	Dispose()
}

// StateWithUpdate is an optional lifecycle hook: the State's widget was
// replaced by a new instance of the same type/key.
type StateWithUpdate interface {
	DidUpdateWidget(old, next Widget)
}
