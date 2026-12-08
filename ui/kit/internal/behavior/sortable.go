//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package behavior

import (
	"math"
)

// Sortable is the shared drag-sorting index kernel (official drag-sorting
// handler): tracks from → to across a drag, clamps to the item count and
// commits once on End. Coordinates stay in the owning component; this kernel
// only owns the index transitions and data-move helper.
type Sortable struct {
	From   int
	To     int
	Active bool
}

// Start begins one drag at the source index.
func (s *Sortable) Start(index int) {
	if s == nil {
		return
	}
	if index < 0 {
		index = 0
	}
	s.From = index
	s.To = index
	s.Active = true
}

// Update sets the live target index (clamped to [0,count)).
func (s *Sortable) Update(index, count int) {
	if s == nil || !s.Active {
		return
	}
	if index < 0 {
		index = 0
	}
	if count > 0 && index >= count {
		index = count - 1
	}
	s.To = index
}

// UpdateBy computes the target from the fixed source plus a pointer delta
// measured in item units (row pitch / column width).
func (s *Sortable) UpdateBy(delta, unit float64, count int) {
	if s == nil || !s.Active {
		return
	}
	target := s.From
	if unit > 0 {
		target += int(math.Round(delta / unit))
	}
	s.Update(target, count)
}

// End commits the drag and reports the transition. Active resets so the next
// drag starts clean; From/To keep the committed values for callers.
func (s *Sortable) End() (from, to int, moved bool) {
	if s == nil {
		return -1, -1, false
	}
	from, to = s.From, s.To
	moved = s.Active && from >= 0 && to >= 0 && from != to
	s.Active = false
	return
}

// Cancel abandons the drag without a move.
func (s *Sortable) Cancel() {
	if s == nil {
		return
	}
	s.Active = false
	s.From, s.To = -1, -1
}

// SortableMove reorders one item inside a slice copy and returns the new
// slice (shared data reorder for Upload/List hosts).
func SortableMove[T any](items []T, from, to int) ([]T, bool) {
	n := len(items)
	if from < 0 || from >= n || to < 0 || to >= n || from == to {
		return items, false
	}
	item := items[from]
	cp := make([]T, 0, n)
	if from < to {
		cp = append(cp, items[:from]...)
		cp = append(cp, items[from+1:to+1]...)
		cp = append(cp, item)
		cp = append(cp, items[to+1:]...)
	} else {
		cp = append(cp, items[:to]...)
		cp = append(cp, item)
		cp = append(cp, items[to:from]...)
		cp = append(cp, items[from+1:]...)
	}
	return cp, true
}