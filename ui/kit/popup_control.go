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

import "github.com/energye/gpui/ui/input"

// popup_control.go — 弹层组件的受控开合/立即关闭/关闭收尾共用样板。

// setControlledPopupOpen applies the controlled OpenSet gate: cancel any
// pending delay, delegate to the owner callback, otherwise flip internally.
func setControlledPopupOpen(o, openSet bool, onOpenChange func(bool), cancel func(), setInternal func(bool)) {
	if cancel != nil {
		cancel()
	}
	if openSet {
		if onOpenChange != nil {
			onOpenChange(o)
		}
		return
	}
	setInternal(o)
}

// dismissPopupState closes an uncontrolled popup immediately: clear the flag,
// fire OnOpenChange(false), then refresh + notify the host.
func dismissPopupState(open *bool, onOpenChange func(bool), refresh, notify func()) {
	if !*open {
		return
	}
	*open = false
	if onOpenChange != nil {
		onOpenChange(false)
	}
	if refresh != nil {
		refresh()
	}
	if notify != nil {
		notify()
	}
}

// finishPopupWithSync ends a close transition: clear open/motion, sync the
// popup registration, then fire OnOpenChange(false) + host change.
func finishPopupWithSync(open *bool, motion *popupMotionState, sync func(), onOpenChange func(bool), onChanged func()) {
	*open = false
	*motion = popupMotionState{}
	if sync != nil {
		sync()
	}
	if onOpenChange != nil {
		onOpenChange(false)
	}
	if onChanged != nil {
		onChanged()
	}
}

// setAnimatedPopupOpen drives one animated popup open/close transition
// (Modal/Drawer 共用：begin phase → ticker → afterOpen → refresh).
func setAnimatedPopupOpen(o bool, open *bool, motion *popupMotionState, motionOn bool, onMotionStart, finishClose func(), afterOpen func(bool), refresh func()) {
	if o {
		if *open && !motion.Closing {
			return
		}
		*open = true
		motion.BeginOpen(motionOn)
		if motion.Animating && onMotionStart != nil {
			onMotionStart()
		}
	} else {
		if !*open || motion.Closing {
			return
		}
		if motion.BeginClose(motionOn) {
			if onMotionStart != nil {
				onMotionStart()
			}
		} else {
			if finishClose != nil {
				finishClose()
			}
			return
		}
	}
	if afterOpen != nil {
		afterOpen(o)
	}
	if refresh != nil {
		refresh()
	}
}

// advancePopupMotion steps one animated popup transition (duration token
// fallback, finish-close on close end, paint mark / sync hook) and reports
// whether the ticker should keep running.
func advancePopupMotion(motion *popupMotionState, dt, duration, fallback float64, motionOn bool, finishClose, afterStep func()) bool {
	if duration <= 0 {
		duration = fallback
	}
	done := motion.Step(dt, duration, motionOn)
	if done && motion.Closing {
		if finishClose != nil {
			finishClose()
		}
		return false
	}
	if motion.Progress >= 1 {
		motion.Animating = false
	}
	if afterStep != nil {
		afterStep()
	}
	return motion.Running(motionOn)
}

// syncPopupKeyHandler keeps one window escape interceptor while the popup is
// open; remove is the state's stored unregister hook.
func syncPopupKeyHandler(w *Window, open bool, remove *func(), handler func(input.KeyEvent) bool) {
	if open && *remove == nil {
		*remove = w.AddKeyHandler(handler)
	} else if !open && *remove != nil {
		(*remove)()
		*remove = nil
	}
}

// disposeAnimatedPopup releases the shared animated-popup resources: motion
// ticker, window key handler, then any component-specific popup cleanup.
func disposeAnimatedPopup(ctx BuildContext, motionTicker **kitMotionTicker, removeKey *func(), clearPopup func()) {
	if *motionTicker != nil {
		removeStateTicker(ctx, *motionTicker)
		*motionTicker = nil
	}
	if removeKey != nil && *removeKey != nil {
		(*removeKey)()
		*removeKey = nil
	}
	if clearPopup != nil {
		clearPopup()
	}
}
