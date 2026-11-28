package kit_test

import (
	"testing"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/theme"
)

func TestModalHost_PanelGeometryMatchesCases(t *testing.T) {
	cases := loadHostCases(t)
	top := cases["panel_top"].(map[string]any)
	cfg := kit.DefaultModalHostConfirmConfig()
	ch := kit.ResolveModalChrome(theme.DefaultTokens())
	measure := func(s string) float64 { return float64(len([]rune(s))) * 7 }
	lay := kit.ComputeModalPanel(1200, 800, kit.ResolveModalHostWidth(cfg), cfg.Centered, 1000,
		ch, 1, true, true, true, false, measure, "OK", "Cancel")
	if lay.W != top["want_w"].(float64) || lay.X != top["want_x"].(float64) || lay.Y != top["want_y"].(float64) {
		t.Fatalf("panel = %.1f,%.1f,%.1f want 392,100,416", lay.X, lay.Y, lay.W)
	}
	cc := cases["centered_y"].(map[string]any)
	layC := kit.ComputeModalPanel(1200, 800, kit.ResolveModalHostWidth(cfg), true, 1010,
		ch, 3, true, true, true, false, measure, "OK", "Cancel")
	if layC.Y != cc["want_y"].(float64) || layC.H != cc["panel_h"].(float64) {
		t.Fatalf("centered y/h = %.1f/%.1f want %v/%v", layC.Y, layC.H, cc["want_y"], cc["panel_h"])
	}
	if kit.ZIndexForDepth(1000, 2) != 1020 {
		t.Fatal("depth 2 must be 1020")
	}
	ok, cancel := kit.ResolveModalHostConfirmText(kit.DefaultModalHostConfirmConfig(), "zh-CN")
	dt := cases["default_text"].(map[string]any)
	if ok != dt["ok_zh"].(string) || cancel != dt["cancel_zh"].(string) {
		t.Fatalf("zh copy = %q,%q", ok, cancel)
	}
}
