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

// focus_sync.go — 可聚焦组件共用的焦点节点注册/迁移样板。

import "github.com/energye/gpui/ui/focus"

// syncFocusRegistration moves the state's registered node onto n, preserving
// focus across instance rebuilds and honoring autoFocus on first mount.
func syncFocusRegistration(ctx BuildContext, n, cur *focus.FocusNode, autoFocus, autoFocused bool) (*focus.FocusNode, bool) {
	if n == nil {
		if cur != nil {
			if w := ctx.Window(); w != nil {
				if mgr := w.FocusManager(); mgr != nil {
					mgr.Unregister(cur)
				}
			}
		}
		return nil, autoFocused
	}
	w := ctx.Window()
	if w == nil {
		return cur, autoFocused
	}
	mgr := w.FocusManager()
	if mgr == nil {
		return cur, autoFocused
	}
	if n == cur {
		if autoFocus && !autoFocused {
			autoFocused = true
			n.RequestFocus()
		}
		return cur, autoFocused
	}
	hadFocus := cur != nil && cur.HasFocus()
	if cur != nil {
		mgr.Unregister(cur)
	}
	mgr.Register(n)
	if hadFocus || (autoFocus && !autoFocused) {
		autoFocused = true
		n.RequestFocus()
	}
	return n, autoFocused
}

// unregisterFocusNode removes n from the window focus manager, if mounted.
func unregisterFocusNode(ctx BuildContext, n *focus.FocusNode) {
	if ctx == nil {
		return
	}
	unregisterFocusNodeOn(ctx.Window(), n)
}

// unregisterFocusNodeOn removes n from w's focus manager, if any.
func unregisterFocusNodeOn(w *Window, n *focus.FocusNode) {
	if n == nil || w == nil {
		return
	}
	if mgr := w.FocusManager(); mgr != nil {
		mgr.Unregister(n)
	}
}
