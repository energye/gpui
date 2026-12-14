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

import (
	"testing"

	"github.com/energye/gpui/ui/theme"
)

func TestBorderBeamOutsetNumberStringNegative(t *testing.T) {
	if got := borderBeamOutset(BorderBeamProps{Outset: -2}); got != -2 {
		t.Fatalf("negative outset = %v", got)
	}
	if got := borderBeamOutset(BorderBeamProps{Outset: 1, OutsetText: "-3px"}); got != -3 {
		t.Fatalf("string outset = %v", got)
	}
	r := ResolveBorderBeam(theme.DefaultTokens(), BorderBeamProps{Outset: -2})
	if r.Outset != -2 {
		t.Fatalf("resolved negative outset = %v", r.Outset)
	}
}
