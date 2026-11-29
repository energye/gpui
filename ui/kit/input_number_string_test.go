package kit

import "testing"

func TestInputNumberStringModeDecimal(t *testing.T) {
	// exact decimal add (float would give 0.30000000000000004).
	if got := inNumStepStr(DefaultInputNumberProps(), "0.1", 0.2); got != "0.3" {
		t.Fatalf("0.1+0.2 = %q want 0.3", got)
	}
	// precision rounding half away from zero.
	p := DefaultInputNumberProps()
	p.PrecisionSet, p.Precision = true, 2
	if got := inNumClampRound(p, "1.005"); got != "1.01" {
		t.Fatalf("round 1.005@2 = %q want 1.01", got)
	}
	// clamp to max.
	p2 := DefaultInputNumberProps()
	p2.MaxSet, p2.Max = true, 5
	if got := inNumClampRound(p2, "9"); got != "5" {
		t.Fatalf("clamp 9@max5 = %q want 5", got)
	}
	// huge high-precision number keeps every digit.
	huge := "123456789012345678901234567890.123456789"
	if got := inNumStepStr(DefaultInputNumberProps(), huge, 0); got != huge {
		t.Fatalf("huge = %q want %q (precision lost)", got, huge)
	}
}

func TestInputNumberStringModeInstance(t *testing.T) {
	p := DefaultInputNumberProps()
	p.StringMode = true
	p.DefaultStrSet, p.DefaultValueStr = true, "1.50"
	in := BuildInputNumber(DefaultScopeCtx(), p)
	in.stepBy(0.25, "key")
	if got := in.ValueStr(); got != "1.75" {
		t.Fatalf("stringMode step = %q want 1.75", got)
	}
	// typed commit (changeOnBlur off) clamps+normalizes into string.
	p2 := DefaultInputNumberProps()
	p2.StringMode = true
	p2.ChangeOnBlur = false
	p2.PrecisionSet, p2.Precision = true, 1
	in2 := BuildInputNumber(DefaultScopeCtx(), p2)
	in2.commitText("3.14159")
	if got := in2.ValueStr(); got != "3.1" {
		t.Fatalf("stringMode commit = %q want 3.1", got)
	}
}
