//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

import "testing"

// TestNotificationHostCloseHit pins the close-button hit path end to end:
// tap at the close rect removes the card through Core.ClickNotificationClose.
func TestNotificationHostCloseHit(t *testing.T) {
	in := BuildNotificationHost(DefaultScopeCtx(), DefaultNoticeQueueProps())
	closable := true
	in.OpenCard(NotificationProps{Title: "T", Closable: closable, ClosableSet: true})
	if in.Count() != 1 {
		t.Fatalf("count = %d, want 1", in.Count())
	}
	ch := in.chrome
	x := ch.Width - ch.PadH - ch.CloseSize/2
	y := ch.PadV + ch.CloseSize/2
	in.onTapAt(x, y)
	if in.Count() != 0 {
		t.Fatalf("close hit missed: count = %d", in.Count())
	}
}

// TestMessageHostFadeMotion pins enter/leave fade phases: new toast starts
// transparent, advances to opaque, removal leaves a fading ghost.
func TestMessageHostFadeMotion(t *testing.T) {
	ctx := DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true})
	in := BuildMessageHost(ctx, DefaultNoticeQueueProps())
	in.OpenToast(MessageProps{Content: "x", Duration: 0, DurationSet: true})
	if !in.Animating() {
		t.Fatal("new toast must start the enter fade")
	}
	in.advanceAnim(0.1)
	if !in.Animating() {
		t.Fatal("fade must still be in flight at 0.1s")
	}
	in.advanceAnim(0.2)
	if in.Animating() {
		t.Fatal("fade must settle after motionDurationMid")
	}
	if got := in.fadeAlpha(in.stack.Order()[0]); got != 1 {
		t.Fatalf("settled alpha = %v, want 1", got)
	}
	in.core.closeMessage(in.stack.Order()[0])
	in.refresh()
	if !in.Animating() || in.stack.GhostCount() != 1 {
		t.Fatalf("leave must create a ghost: anim=%v ghosts=%d", in.Animating(), in.stack.GhostCount())
	}
	in.advanceAnim(0.3)
	if in.Animating() || in.stack.GhostCount() != 0 {
		t.Fatalf("ghost must clear after fade: anim=%v ghosts=%d", in.Animating(), in.stack.GhostCount())
	}
}

// TestNotificationHostFadeMotion pins the same fade state machine for cards.
func TestNotificationHostFadeMotion(t *testing.T) {
	ctx := DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true})
	in := BuildNotificationHost(ctx, DefaultNoticeQueueProps())
	closable := true
	in.OpenCard(NotificationProps{Title: "T", Closable: closable, ClosableSet: true})
	if !in.Animating() {
		t.Fatal("new card must start the enter fade")
	}
	in.advanceAnim(0.3)
	if in.Animating() {
		t.Fatal("card fade must settle")
	}
	id := in.stack.Order()[0]
	if !in.core.ClickNotificationClose(id) {
		t.Fatal("close must succeed")
	}
	in.refresh()
	if !in.Animating() || in.stack.GhostCount() != 1 {
		t.Fatalf("leave must create a ghost: anim=%v ghosts=%d", in.Animating(), in.stack.GhostCount())
	}
	in.advanceAnim(0.3)
	if in.Animating() || in.stack.GhostCount() != 0 {
		t.Fatalf("ghost must clear: anim=%v ghosts=%d", in.Animating(), in.stack.GhostCount())
	}
	// 减少动效：直接吸附。
	rm := DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true, ReducedMotion: true})
	in2 := BuildNotificationHost(rm, DefaultNoticeQueueProps())
	in2.OpenCard(NotificationProps{Title: "T"})
	if in2.Animating() {
		t.Fatal("reduced-motion must not animate")
	}
}

func TestMessageHostClickHit(t *testing.T) {
	in := BuildMessageHost(DefaultScopeCtx(), DefaultNoticeQueueProps())
	clicks := 0
	in.OpenToast(MessageProps{Content: "x", Duration: 0, DurationSet: true, OnClick: func() { clicks++ }})
	if in.Count() != 1 {
		t.Fatalf("count = %d, want 1", in.Count())
	}
	in.onTapAt(10, 10)
	if clicks != 1 {
		t.Fatalf("clicks = %d, want 1", clicks)
	}
}
