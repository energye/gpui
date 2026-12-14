package kit

import "testing"

func TestSpaceDirectionAliases(t *testing.T) {
	if !SpaceIsVertical(SpaceProps{Direction: "vertical"}) {
		t.Fatalf("Space direction alias")
	}
	if SpaceIsVertical(SpaceProps{Vertical: true, Direction: "horizontal"}) {
		t.Fatalf("Space direction should override vertical")
	}
	if !SpaceCompactIsVertical(SpaceCompactProps{Direction: "vertical"}) {
		t.Fatalf("Compact direction alias")
	}
	if SpaceCompactIsVertical(DefaultSpaceCompactProps()) {
		t.Fatalf("Compact default horizontal")
	}
}
