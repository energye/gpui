package kit

import "testing"

func TestInputNumberChangeOnBlur(t *testing.T) {
	calls := 0
	p := DefaultInputNumberProps()
	p.OnChange = func(v float64) { calls++ }
	inst := BuildInputNumber(DefaultScopeCtx(), p)
	if ed := inst.box.Editor(); ed != nil {
		ed.SetTextSimple("5")
	}
	inst.commitText("5")
	if calls != 0 {
		t.Fatalf("typing with changeOnBlur=true fired onChange %d times", calls)
	}
	inst.onFocusChange(false)
	if calls != 1 || inst.Value() != 5 {
		t.Fatalf("blur commit calls/value = %d/%v want 1/5", calls, inst.Value())
	}

	calls = 0
	p2 := DefaultInputNumberProps()
	p2.ChangeOnBlur = false
	p2.OnChange = func(v float64) { calls++ }
	inst2 := BuildInputNumber(DefaultScopeCtx(), p2)
	inst2.commitText("7")
	if calls != 1 || inst2.Value() != 7 {
		t.Fatalf("changeOnBlur=false typing calls/value = %d/%v want 1/7", calls, inst2.Value())
	}
}
