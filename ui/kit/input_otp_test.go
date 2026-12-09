package kit

import (
	"reflect"
	"testing"
)

func TestOTPCellsCrop(t *testing.T) {
	p := InputOTPProps{Length: 6}
	cells := otpCells(p, "EXCEED-RANGE", 6)
	if got := cells[0]; got != "E" {
		t.Fatalf("cell0 = %q want E", got)
	}
	if got := cells[5]; got != "D" {
		t.Fatalf("cell5 = %q want D (cropped by rune count)", got)
	}
	// Unicode crop counts runes, not bytes.
	unicodeCells := otpCells(InputOTPProps{Length: 3}, "😀😀😀😀", 3)
	for i, want := range []string{"😀", "😀", "😀"} {
		if unicodeCells[i] != want {
			t.Fatalf("unicode cell%d = %q want %q", i, unicodeCells[i], want)
		}
	}
}

func TestOTPPatchCellsPasteAndFormatter(t *testing.T) {
	p := InputOTPProps{Length: 6}
	empty := make([]string, 6)

	// Paste into the first cell spreads across cells and crops overflow.
	got := otpPatchCells(p, empty, 0, "123456789", 6)
	want := []string{"1", "2", "3", "4", "5", "6"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("paste patch = %#v want %#v", got, want)
	}

	// Formatter applies to the whole joined value (official formatter demo).
	p.Formatter = func(v string) string {
		out := []rune(v)
		for i, r := range out {
			if r >= 'a' && r <= 'z' {
				out[i] = r - 'a' + 'A'
			}
		}
		return string(out)
	}
	got = otpPatchCells(p, empty, 0, "little", 6)
	want = []string{"L", "I", "T", "T", "L", "E"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("formatter patch = %#v want %#v", got, want)
	}

	// Sparse edit keeps gaps and trims trailing blanks for onInput.
	p.Formatter = nil
	got = otpPatchCells(p, []string{"1"}, 2, "3", 6)
	want = []string{"1", "", "3"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("sparse patch = %#v want %#v", got, want)
	}
}

func TestOTPStateCallbacksAndCrop(t *testing.T) {
	var changed string
	var input []string
	p := InputOTPProps{
		Length: 6,
		OnChange: func(v string) {
			changed = v
		},
		OnInput: func(cells []string) {
			input = append([]string(nil), cells...)
		},
	}
	s := &inputOTPState{props: p, cells: make([]string, 6), cellsInit: true, appliedLength: 6}
	s.applyOTPInput(0, "123456789")
	if changed != "123456" {
		t.Fatalf("onChange = %q want 123456", changed)
	}
	if !reflect.DeepEqual(input, []string{"1", "2", "3", "4", "5", "6"}) {
		t.Fatalf("onInput = %#v", input)
	}
	// Editing a filled cell back to empty does not re-fire onChange.
	changed = ""
	s.applyOTPInput(0, "")
	if changed != "" {
		t.Fatalf("empty edit must not fire onChange, got %q", changed)
	}
}

func TestOTPSeparatorFunctionIndex(t *testing.T) {
	var indexes []int
	p := InputOTPProps{SeparatorRender: func(i int) Widget {
		indexes = append(indexes, i)
		return Text("|")
	}}
	for i := 0; i < 3; i++ {
		if w := otpSeparator(p, i, 14); w == nil {
			t.Fatalf("separator %d nil", i)
		}
	}
	if !reflect.DeepEqual(indexes, []int{0, 1, 2}) {
		t.Fatalf("separator indexes = %v want [0 1 2]", indexes)
	}
	// Function wins over static widget/text.
	if otpSeparator(p, 0, 14) == nil {
		t.Fatal("function separator must render")
	}
	static := InputOTPProps{SeparatorWidget: Text("x"), Separator: "/"}
	if w := otpSeparator(static, 0, 14); w == nil {
		t.Fatal("static separator widget must render")
	}
}