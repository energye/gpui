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

import (
	"testing"

	"github.com/energye/gpui/ui/focus"
)

// TestButtonWaveStartsAndSettles pins the post-tap ripple lifecycle and the
// text/link suppression rule（官方 Wave：box-shadow 0→6px / opacity .2→0 / 2s）.
func TestButtonWaveStartsAndSettles(t *testing.T) {
	ctx := DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true})
	in := BuildButton(ctx, DefaultButtonProps())
	in.startWave()
	if !in.waveRunning() {
		t.Fatal("tap must start the button wave")
	}
	if !in.advanceWave(0.4) {
		t.Fatal("wave must still be running within 0.4s")
	}
	if !in.advanceWave(1.4) {
		t.Fatal("wave must still be running before 2s")
	}
	if in.advanceWave(0.3) || in.waveRunning() {
		t.Fatal("wave must settle after 2s")
	}
	// text/link variants never ripple.
	tp := DefaultButtonProps()
	tp.Variant = ButtonVariantText
	tp.Title = "text"
	in2 := BuildButton(ctx, tp)
	in2.startWave()
	if in2.waveRunning() {
		t.Fatal("text/link buttons must not ripple")
	}
	// Wave=false disables per-button.
	off := false
	dp := DefaultButtonProps()
	dp.Wave = &off
	inOff := BuildButton(ctx, dp)
	inOff.startWave()
	if inOff.waveRunning() {
		t.Fatal("ButtonProps.Wave=false must suppress the ripple")
	}
	// reduced-motion suppresses.
	rm := DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true, ReducedMotion: true})
	in3 := BuildButton(rm, DefaultButtonProps())
	in3.startWave()
	if in3.waveRunning() {
		t.Fatal("reduced-motion must suppress wave")
	}
}

// TestCheckboxRadioSwitchWave pins the shared ripple lifecycle for the small
// controls（box/track target；disabled/loading suppressed）.
func TestCheckboxRadioSwitchWave(t *testing.T) {
	ctx := DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true})
	cb := BuildCheckbox(ctx, DefaultCheckboxProps())
	cb.startWave()
	if !cb.waveRunning() || !cb.advanceWave(0.1) {
		t.Fatal("checkbox wave must start and run")
	}
	if cb.advanceWave(2.1) || cb.waveRunning() {
		t.Fatal("checkbox wave must settle")
	}
	rd := BuildRadio(ctx, DefaultRadioProps(), RadioGroupProps{})
	rd.startWave()
	if !rd.waveRunning() || !rd.advanceWave(0.1) {
		t.Fatal("radio wave must start and run")
	}
	sw := BuildSwitch(ctx, DefaultSwitchProps())
	sw.startWave()
	if !sw.waveRunning() || !sw.advanceWave(0.1) {
		t.Fatal("switch wave must start and run")
	}
	// disabled suppresses all three.
	dcb := DefaultCheckboxProps()
	dcb.Disabled = true
	cb2 := BuildCheckbox(ctx, dcb)
	cb2.startWave()
	if cb2.waveRunning() {
		t.Fatal("disabled checkbox must not ripple")
	}
	dr := DefaultRadioProps()
	dr.Disabled = true
	rd2 := BuildRadio(ctx, dr, RadioGroupProps{})
	rd2.startWave()
	if rd2.waveRunning() {
		t.Fatal("disabled radio must not ripple")
	}
	ds := DefaultSwitchProps()
	ds.Disabled = true
	sw2 := BuildSwitch(ctx, ds)
	sw2.startWave()
	if sw2.waveRunning() {
		t.Fatal("disabled switch must not ripple")
	}
}

// TestCheckboxKeyboardSpace pins native checkbox Space toggling.
func TestCheckboxKeyboardSpace(t *testing.T) {
	cb := BuildCheckbox(DefaultScopeCtx(), DefaultCheckboxProps())
	ev := focus.KeyEvent{KeyCode: 0x0020, Pressed: true}
	if !cb.keyDown(ev) || !cb.Checked() {
		t.Fatal("space must toggle the checkbox")
	}
	if !cb.keyDown(ev) || cb.Checked() {
		t.Fatal("space must toggle back")
	}
}
