package util

import (
	"math"
	"testing"
)

func TestIsPresetColor(t *testing.T) {
	cases := []struct {
		color          string
		includeInverse bool
		want           bool
	}{
		{"blue", true, true},
		{"blue", false, true},
		{"blue-inverse", true, true},
		{"blue-inverse", false, false},
		{"gold", true, true},
		{"unknown", true, false},
		{"", true, false},
		{"-inverse", true, false}, // base empty not preset
	}
	for _, c := range cases {
		if got := IsPresetColor(c.color, c.includeInverse); got != c.want {
			t.Errorf("IsPresetColor(%q,%v)=%v want %v", c.color, c.includeInverse, got, c.want)
		}
	}
}

func TestIsPresetStatusColor(t *testing.T) {
	for _, k := range PresetStatusColors {
		if !IsPresetStatusColor(k) {
			t.Errorf("status %q should be preset", k)
		}
	}
	for _, k := range []string{"blue", "primary", "", "error-inverse"} {
		if IsPresetStatusColor(k) {
			t.Errorf("%q should not be preset status", k)
		}
	}
}

func TestIsNonNullableAndTyped(t *testing.T) {
	if IsNonNullable(nil) {
		t.Error("nil should be false")
	}
	var p *int
	if IsNonNullable(p) || IsNonNullable((*int)(nil)) {
		t.Error("typed nil should be false")
	}
	if !IsNonNullable(0) || !IsNonNullable("") || !IsNonNullable([]int{}) {
		t.Error("zero/non-nil values should be true")
	}
}

func TestIsNumberStringFunction(t *testing.T) {
	if !IsNumber(3.0) || !IsNumber(7) {
		t.Error("numbers should be numbers")
	}
	if IsNumber(math.NaN()) {
		t.Error("NaN is not a number")
	}
	if IsNumber("3") {
		t.Error("string is not a number")
	}
	if !IsString("x") || IsString(1) {
		t.Error("IsString mismatch")
	}
	if !IsFunction(func() {}) || IsFunction(1) {
		t.Error("IsFunction mismatch")
	}
}

func TestToList(t *testing.T) {
	if got := ToList("a"); len(got) != 1 || got[0] != "a" {
		t.Fatalf("ToList=%v", got)
	}
	x := 5
	if got := ToListPointer(&x); len(got) != 1 || got[0] != 5 {
		t.Fatalf("ToListPointer=%v", got)
	}
	if got := ToListPointer[int](nil); got != nil {
		t.Fatalf("nil pointer → nil slice, got %v", got)
	}
}

func TestCapitalize(t *testing.T) {
	cases := map[string]string{"abc": "Abc", "A": "A", "": "", "aBC": "ABC", "1x": "1x"}
	for in, want := range cases {
		if got := Capitalize(in); got != want {
			t.Errorf("Capitalize(%q)=%q want %q", in, got, want)
		}
	}
}

func TestTransKeys(t *testing.T) {
	m := GroupKeysMap([]string{"a", "b", "c"})
	if len(m) != 3 || m["c"] != 2 {
		t.Fatalf("GroupKeysMap=%v", m)
	}
	dm := GroupDisabledKeysMap([]KeyDisabled{{Key: "a"}, {Key: "b", Disabled: true}, {Key: "c", Disabled: true}})
	if len(dm) != 2 || dm["b"] != 1 || dm["c"] != 2 {
		t.Fatalf("GroupDisabledKeysMap=%v", dm)
	}
	if _, ok := dm["a"]; ok {
		t.Fatal("enabled key should be absent")
	}
}

func TestEaseInOutCubic(t *testing.T) {
	const b, c, d = 10.0, 90.0, 4.0
	if got := EaseInOutCubic(0, b, c, d); math.Abs(got-b) > 1e-9 {
		t.Errorf("t=0 got %v want %v", got, b)
	}
	if got := EaseInOutCubic(d, b, c, d); math.Abs(got-c) > 1e-9 {
		t.Errorf("t=d got %v want %v", got, c)
	}
	if got := EaseInOutCubic(d/2, b, c, d); math.Abs(got-(b+(c-b)/2)) > 1e-9 {
		t.Errorf("t=mid got %v want mid", got)
	}
	if got := EaseInOutCubic(0, b, c, 0); got != b {
		t.Errorf("d=0 should return b, got %v", got)
	}
}