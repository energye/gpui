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

func TestMentionsLoadingSpinnerTicker(t *testing.T) {
	in := BuildMentions(DefaultScopeCtx(), MentionsProps{Loading: true, TrackID: "m"})
	in.open = true
	in.motionOn = true
	if !in.loadingRunning() {
		t.Fatal("loading spinner should run")
	}
	in.advanceLoading(0.25)
	if in.loadingPhase == 0 {
		t.Fatal("loading phase did not advance")
	}
	in.motionOn = false
	if in.loadingRunning() || in.advanceLoading(0.25) {
		t.Fatal("reduced-motion should freeze spinner")
	}
}
