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
	"math"
	"testing"

	"github.com/energye/gpui/ui/theme"
)

func TestFormFeedbackStatus(t *testing.T) {
	cases := []struct {
		st   FormFieldState
		want string
	}{
		{FormFieldState{Validating: true, Errors: []string{"e"}}, "validating"},
		{FormFieldState{Errors: []string{"e"}}, "error"},
		{FormFieldState{Warn: []string{"w"}}, "warning"},
		{FormFieldState{Touched: true}, "success"},
		{FormFieldState{}, ""},
	}
	for i, c := range cases {
		if got := formFeedbackStatus(c.st); got != c.want {
			t.Fatalf("case %d status=%q want %q", i, got, c.want)
		}
	}
}

func TestFormFeedbackIconSpec(t *testing.T) {
	seed := theme.DefaultTokens()
	name, variant, color := formFeedbackIconSpec(nil, "success", seed)
	if name != "check-circle" || variant != "filled" || color.R != seed.ColorSuccess.R {
		t.Fatalf("default success=%s/%s", name, variant)
	}
	name, variant, _ = formFeedbackIconSpec(nil, "validating", seed)
	if name != "loading" || variant != "outlined" {
		t.Fatalf("default validating=%s/%s", name, variant)
	}
	custom := &FormFeedbackIcons{Success: "smile", Error: "frown"}
	name, variant, _ = formFeedbackIconSpec(custom, "success", seed)
	if name != "smile" || variant != "outlined" {
		t.Fatalf("custom success=%s/%s", name, variant)
	}
	name, _, _ = formFeedbackIconSpec(custom, "error", seed)
	if name != "frown" {
		t.Fatalf("custom error=%s", name)
	}
}

func TestFormFeedbackIconFrame(t *testing.T) {
	s0, a0 := formFeedbackIconFrame(0)
	if math.Abs(s0-0.2) > 1e-9 || math.Abs(a0) > 1e-9 {
		t.Fatalf("t0 scale=%v alpha=%v", s0, a0)
	}
	s1, a1 := formFeedbackIconFrame(1)
	if math.Abs(s1-1) > 1e-9 || math.Abs(a1-1) > 1e-9 {
		t.Fatalf("t1 scale=%v alpha=%v", s1, a1)
	}
	sm, am := formFeedbackIconFrame(0.5)
	if sm <= s0 || am <= a0 || am > 1 {
		t.Fatalf("mid scale=%v alpha=%v", sm, am)
	}
}
