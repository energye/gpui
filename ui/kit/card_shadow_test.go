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

func TestCardShadowLayers(t *testing.T) {
	if len(cardShadowLayers) != 3 {
		t.Fatalf("layers = %d", len(cardShadowLayers))
	}
	want := [3][4]float64{{1, 2, -2, 0.16}, {3, 6, 0, 0.12}, {5, 12, 4, 0.09}}
	for i, l := range cardShadowLayers {
		if l.offsetY != want[i][0] || l.blur != want[i][1] || l.spread != want[i][2] || l.alpha != want[i][3] {
			t.Fatalf("layer %d = %+v", i, l)
		}
	}
}
