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

// TestMessageHostClickHit pins toast click dispatch through Core.ClickMessage.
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
