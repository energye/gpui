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
