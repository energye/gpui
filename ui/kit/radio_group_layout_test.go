//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

import "testing"

func TestRadioGroupVertical(t *testing.T) {
	if !RadioGroupVertical(RadioGroupProps{Orientation: "vertical"}) {
		t.Fatal("orientation vertical must be true")
	}
	if RadioGroupVertical(RadioGroupProps{Orientation: "horizontal", Vertical: true}) {
		t.Fatal("explicit horizontal must win over deprecated vertical")
	}
	if !RadioGroupVertical(RadioGroupProps{Vertical: true}) {
		t.Fatal("deprecated vertical alias must be true")
	}
	if RadioGroupVertical(RadioGroupProps{}) {
		t.Fatal("default must be horizontal")
	}
}

func TestRadioGroupSpacing(t *testing.T) {
	if got := radioGroupSpacing(RadioGroupProps{}, true, 4); got != -1 {
		t.Fatalf("button spacing = %v, want -1 (official -1px margin collapse)", got)
	}
	if got := radioGroupSpacing(RadioGroupProps{Orientation: "vertical"}, false, 4); got != 0 {
		t.Fatalf("vertical spacing = %v, want 0", got)
	}
	if got := radioGroupSpacing(RadioGroupProps{}, false, 4); got != 4 {
		t.Fatalf("horizontal spacing = %v, want marginXS", got)
	}
}
