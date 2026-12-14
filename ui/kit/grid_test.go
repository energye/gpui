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

func TestGridPushPullOffset(t *testing.T) {
	if got := gridPushPullDX(100, 2, 0); got != 200 {
		t.Fatalf("push dx = %v", got)
	}
	if got := gridPushPullDX(100, 0, 1); got != -100 {
		t.Fatalf("pull dx = %v", got)
	}
	if got := gridPushPullDX(100, 1, 1); got != 0 {
		t.Fatalf("push-pull dx = %v", got)
	}
}
