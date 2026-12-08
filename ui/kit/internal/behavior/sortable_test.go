//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package behavior

import "testing"

func TestSortableStartUpdateEnd(t *testing.T) {
	var s Sortable
	s.Start(2)
	s.Update(4, 5)
	from, to, moved := s.End()
	if from != 2 || to != 4 || !moved {
		t.Fatalf("End = %d/%d/%v, want 2/4/true", from, to, moved)
	}
	if s.Active {
		t.Fatal("End must reset Active")
	}
}

func TestSortableClampAndUpdateBy(t *testing.T) {
	var s Sortable
	s.Start(1)
	s.Update(-3, 10)
	if s.To != 0 {
		t.Fatalf("clamp low = %d, want 0", s.To)
	}
	s.Update(99, 10)
	if s.To != 9 {
		t.Fatalf("clamp high = %d, want 9", s.To)
	}
	s.Start(2)
	s.UpdateBy(3.2, 1, 10)
	if s.To != 5 {
		t.Fatalf("UpdateBy = %d, want 5", s.To)
	}
	if from, to, moved := s.End(); from != 2 || to != 5 || !moved {
		t.Fatalf("End = %d/%d/%v", from, to, moved)
	}
}

func TestSortableCancel(t *testing.T) {
	var s Sortable
	s.Start(3)
	s.Cancel()
	if s.Active || s.From != -1 || s.To != -1 {
		t.Fatalf("Cancel = %+v", s)
	}
	if _, _, moved := s.End(); moved {
		t.Fatal("cancelled drag must not move")
	}
}

func TestSortableMove(t *testing.T) {
	items := []string{"a", "b", "c", "d"}
	got, ok := SortableMove(items, 1, 3)
	if !ok || len(got) != 4 || got[0] != "a" || got[1] != "c" || got[2] != "d" || got[3] != "b" {
		t.Fatalf("move down = %v/%v", got, ok)
	}
	got, ok = SortableMove(items, 3, 1)
	if !ok || got[0] != "a" || got[1] != "d" || got[2] != "b" || got[3] != "c" {
		t.Fatalf("move up = %v/%v", got, ok)
	}
	if _, ok := SortableMove(items, 0, 0); ok {
		t.Fatal("same index must not move")
	}
	if _, ok := SortableMove(items, -1, 2); ok {
		t.Fatal("out-of-range must not move")
	}
	if items[1] != "b" || items[2] != "c" {
		t.Fatalf("source slice mutated: %v", items)
	}
}