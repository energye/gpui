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

func TestSpinFullscreenPopup(t *testing.T) {
	in := BuildSpin(DefaultScopeCtx(), SpinProps{Fullscreen: true, TrackID: "spin-fs"})
	in.viewportW, in.viewportH = 800, 600
	in.refresh()
	if w, h := in.Size(); w != 800 || h != 600 {
		t.Fatalf("fullscreen size = %vx%v", w, h)
	}
	in.popups = NewPopupRegistry()
	in.SyncPopup()
	if len(in.popups.Entries()) != 1 {
		t.Fatalf("fullscreen popup entries = %d", len(in.popups.Entries()))
	}
	in.props.Fullscreen = false
	in.SyncPopup()
	if len(in.popups.Entries()) != 0 {
		t.Fatalf("fullscreen popup not cleared")
	}
}
