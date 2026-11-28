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

	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

func TestTooltipGeometryThemes(t *testing.T) {
	cases := []struct {
		name    string
		tokens  theme.Tokens
		padV    float64
		minH    float64
		font    float64
		bubbleH float64
	}{
		{"default", theme.DefaultTokens(), 6, 32, 14, 34},
		{"dark", theme.DarkTokens(), 6, 32, 14, 34},
		{"compact", theme.CompactTokens(), 4, 28, 12, 28},
		{"dark-compact", theme.DarkCompactTokens(), 4, 28, 12, 28},
	}
	for _, c := range cases {
		in := BuildTooltip(DefaultScopeCtx().WithTheme(c.tokens), TooltipProps{Title: "prompt text", TrackID: "tt#t"})
		if in.r.PadV != c.padV || in.r.MinHeight != c.minH || in.r.FontSize != c.font {
			t.Fatalf("%s geometry padV=%v minH=%v font=%v want %v/%v/%v", c.name, in.r.PadV, in.r.MinHeight, in.r.FontSize, c.padV, c.minH, c.font)
		}
		if in.r.ArrowSize != 16 {
			t.Fatalf("%s arrow box = %v want 16", c.name, in.r.ArrowSize)
		}
		if _, h := in.BubbleSize(); h != c.bubbleH {
			t.Fatalf("%s bubble h = %v want %v", c.name, h, c.bubbleH)
		}
	}
}

func TestTooltipPlacementMapping(t *testing.T) {
	pairs := map[TooltipPlacement]overlay.Placement{
		TooltipTop: overlay.Top, TooltipTopLeft: overlay.TopLeft, TooltipTopRight: overlay.TopRight,
		TooltipBottom: overlay.Bottom, TooltipBottomLeft: overlay.BottomLeft, TooltipBottomRight: overlay.BottomRight,
		TooltipLeft: overlay.Left, TooltipLeftTop: overlay.LeftTop, TooltipLeftBottom: overlay.LeftBottom,
		TooltipRight: overlay.Right, TooltipRightTop: overlay.RightTop, TooltipRightBottom: overlay.RightBottom,
	}
	if len(pairs) != 12 {
		t.Fatalf("placement pairs = %d want 12", len(pairs))
	}
	for in, want := range pairs {
		if got := tooltipOverlayPlacement(in); got != want {
			t.Fatalf("placement %q → %q want %q", in, got, want)
		}
	}
}

func TestTooltipArrowBoxEdges(t *testing.T) {
	mk := func(actual overlay.Placement) *TooltipInstance {
		return &TooltipInstance{
			r: TooltipResolved{ArrowSize: 16}, bubbleW: 100, bubbleH: 34,
			actual: actual, originX: 200, originY: 200, anchorCx: 250, anchorCy: 217,
		}
	}
	check := func(name string, in *TooltipInstance, wx, wy float64) {
		x, y := PopupArrowBox(in.actual, in.bubbleW, in.bubbleH, in.anchorCx, in.anchorCy, in.originX, in.originY, in.r.ArrowSize)
		if x != wx || y != wy {
			t.Fatalf("%s arrow box = (%v,%v) want (%v,%v)", name, x, y, wx, wy)
		}
	}
	check("top", mk(overlay.Top), 42, 34)          // 居中：cx 50 - 8
	check("topLeft", mk(overlay.TopLeft), 12, 34)  // 角位水平 12
	check("topRight", mk(overlay.TopRight), 72, 34)
	check("bottom", mk(overlay.Bottom), 42, -16)   // 凸出到气泡上方
	check("left", mk(overlay.Left), 100, 9)        // cy 17 - 8
	check("leftTop", mk(overlay.LeftTop), 100, 8)  // 角位垂直 8
	check("leftBottom", mk(overlay.LeftBottom), 100, 10)
	check("right", mk(overlay.Right), -16, 9)
	check("rightTop", mk(overlay.RightTop), -16, 8)
	check("rightBottom", mk(overlay.RightBottom), -16, 10)
}

func TestTooltipFlipAbove(t *testing.T) {
	anchor := rendering.NewRect(100, 760, 80, 32) // 贴视口底
	res := ResolvePopupPlacement(anchor, 100, 34, 1200, 800, overlay.Bottom)
	if !res.Flipped || res.Actual != overlay.Top {
		t.Fatalf("bottom near viewport edge should flip above: flipped=%v actual=%q", res.Flipped, res.Actual)
	}
	if res.Y+34 > anchor.Min.Y-11.5 {
		t.Fatalf("flipped bubble y=%v should sit above anchor at %v with gap 12", res.Y, anchor.Min.Y)
	}
}

func TestTooltipColorTextLuminance(t *testing.T) {
	seed := theme.DefaultTokens()
	if got := ResolveTooltip(seed, TooltipProps{Color: "#fadb14"}).Fg; got.R != 0 || got.G != 0 || got.B != 0 {
		t.Fatalf("light color text should be black, got %+v", got)
	}
	if got := ResolveTooltip(seed, TooltipProps{Color: "#eb2f96"}).Fg; got.R != 1 || got.G != 1 || got.B != 1 {
		t.Fatalf("dark color text should be white, got %+v", got)
	}
}
