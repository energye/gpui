//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

import (
	"testing"

	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
)

func TestPopupRegistrySetClearOrderAndNotify(t *testing.T) {
	r := NewPopupRegistry()
	n := 0
	r.SetOnChange(func() { n++ })

	e1 := PopupEntry{Anchor: rendering.NewRect(0, 0, 10, 10), Width: 10, Height: 10, Placement: overlay.Bottom}
	e2 := PopupEntry{Anchor: rendering.NewRect(0, 50, 20, 20), Width: 20, Height: 20, Placement: overlay.Bottom}

	r.Set("a", e1)
	r.Set("b", e2)
	if r.Len() != 2 {
		t.Fatalf("Len=%d want 2", r.Len())
	}
	if n != 2 {
		t.Fatalf("onChange should fire on each Set: n=%d want 2", n)
	}
	es := r.Entries()
	if len(es) != 2 || es[0].Width != 10 || es[1].Width != 20 {
		t.Fatalf("Entries order/size wrong: %+v", es)
	}
	// replace keeps order + fires
	r.Set("a", PopupEntry{Width: 11})
	if es2 := r.Entries(); len(es2) != 2 || es2[0].Width != 11 {
		t.Fatalf("replace wrong: %+v", es2)
	}
	if n != 3 {
		t.Fatalf("replace should notify: n=%d want 3", n)
	}
	// clear missing = no notify
	r.Clear("zzz")
	if n != 3 {
		t.Fatalf("clear missing must not notify: n=%d", n)
	}
	// clear present removes + fires
	r.Clear("a")
	if r.Len() != 1 || n != 4 {
		t.Fatalf("clear present wrong: len=%d n=%d", r.Len(), n)
	}
	if es3 := r.Entries(); len(es3) != 1 || es3[0].Width != 20 {
		t.Fatalf("after clear wrong: %+v", es3)
	}
}
