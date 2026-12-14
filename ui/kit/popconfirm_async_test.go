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

func TestPopconfirmAsyncConfirm(t *testing.T) {
	ch := make(chan struct{})
	in := BuildPopconfirm(DefaultScopeCtx(), PopconfirmProps{
		DefaultOpen:   true,
		OnConfirmAsync: func() <-chan struct{} { return ch },
	})
	in.onTapAt((in.okRect.Min.X+in.okRect.Max.X)/2, (in.okRect.Min.Y+in.okRect.Max.Y)/2)
	if !in.asyncLoading || in.asyncPending == nil {
		t.Fatalf("async loading not armed")
	}
	if !in.IsOpen() {
		t.Fatalf("bubble closed before promise resolved")
	}
	close(ch)
	in.advanceMotion(0.016)
	if in.asyncLoading || in.asyncPending != nil {
		t.Fatalf("async state not cleared")
	}
	if in.IsOpen() {
		t.Fatalf("bubble should close after promise resolve")
	}
}
