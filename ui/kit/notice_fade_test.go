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

import "testing"

// TestNoticeFadeStack pins enter/leave phases and the motion-off snap path
// shared by Message/Notification hosts.
func TestNoticeFadeStack(t *testing.T) {
	var s noticeFadeStack[int]
	s.Sync(map[uint64]int{1: 10}, []uint64{1}, true)
	if got := s.FadeAlpha(1, true); got != 0 {
		t.Fatalf("enter alpha = %v, want 0", got)
	}
	if !s.Animating(true) {
		t.Fatal("enter must animate")
	}
	s.Advance(0.1, 0.2, true)
	if got := s.FadeAlpha(1, true); got <= 0 || got >= 1 {
		t.Fatalf("mid alpha = %v, want partial", got)
	}
	s.Advance(0.2, 0.2, true)
	if s.Animating(true) {
		t.Fatal("enter must settle")
	}
	// leave: id 1 becomes a ghost at its old slot.
	s.Sync(map[uint64]int{2: 20}, []uint64{2}, true)
	if s.GhostCount() != 1 || s.Order()[0] != 2 {
		t.Fatalf("ghosts=%d order=%v", s.GhostCount(), s.Order())
	}
	if g := s.Ghosts()[0]; g.slot != 0 || g.startA != 1 || g.data != 10 {
		t.Fatalf("ghost = %+v", g)
	}
	s.Advance(0.3, 0.2, true)
	if s.Animating(true) || s.GhostCount() != 0 {
		t.Fatalf("leave must finish: anim=%v ghosts=%d", s.Animating(true), s.GhostCount())
	}
	// re-enter while leaving: the ghost is cancelled.
	s.Sync(map[uint64]int{1: 10}, []uint64{1}, true)
	if s.GhostCount() != 1 {
		t.Fatalf("re-enter precondition ghosts=%d", s.GhostCount())
	}
	s.Sync(map[uint64]int{1: 11, 2: 20}, []uint64{1, 2}, true)
	if s.GhostCount() != 0 {
		t.Fatalf("re-enter must cancel ghost: %d", s.GhostCount())
	}
	// motion off: no phases/ghosts linger even for external closes.
	var off noticeFadeStack[int]
	off.Sync(map[uint64]int{1: 10}, []uint64{1}, false)
	if off.FadeAlpha(1, false) != 1 || off.Animating(false) {
		t.Fatal("motion-off must snap entry")
	}
	off.Sync(map[uint64]int{}, nil, false)
	if off.GhostCount() != 0 || off.Animating(false) {
		t.Fatalf("motion-off close must not ghost: ghosts=%d", off.GhostCount())
	}
}
