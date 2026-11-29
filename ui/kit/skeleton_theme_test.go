//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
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

func TestResolveSkeleton_Tokens(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveSkeleton(seed, DefaultSkeletonProps())
	if r.TitleHeight != seed.ControlHeight/2 {
		t.Fatalf("titleHeight = %v want controlHeight/2", r.TitleHeight)
	}
	if r.BlockRadius != seed.RadiusSM {
		t.Fatalf("blockRadius = %v", r.BlockRadius)
	}
	if r.ParaMarginTop != seed.MarginLG+seed.MarginXXS {
		t.Fatalf("paraMarginTop = %v", r.ParaMarginTop)
	}
	if r.ParaLiHeight != seed.ControlHeight/2 {
		t.Fatalf("paraLiHeight = %v", r.ParaLiHeight)
	}
	if r.GradientFrom != seed.ColorFillContent || r.GradientTo != seed.ColorFill {
		t.Fatalf("gradient face mismatch")
	}
	// 官方 defaults：title+paragraph 无 avatar → 38% / 3 rows / 末行 61%。
	if r.TitleWidthPct != 38 || r.ParaRows != skeletonRowsWithoutAvatar || r.ParaLastPct != 61 {
		t.Fatalf("defaults = %v/%v/%v", r.TitleWidthPct, r.ParaRows, r.ParaLastPct)
	}
}

func TestResolveSkeleton_AvatarFace(t *testing.T) {
	seed := theme.DefaultTokens()
	// avatar+paragraph → title 50% / 2 rows。
	r := ResolveSkeleton(seed, SkeletonProps{Avatar: true})
	if r.TitleWidthPct != 50 || r.ParaRows != skeletonRowsWithAvatar {
		t.Fatalf("avatar face = %v/%v/%v", r.HasAvatar, r.TitleWidthPct, r.ParaRows)
	}
	// avatar+title 无 paragraph → title 宽 0（square avatar）。
	r2 := ResolveSkeleton(seed, SkeletonProps{Avatar: true, Paragraph: true, ParagraphSet: true})
	if r2.TitleWidthPct != 50 {
		t.Fatalf("avatar+para titleWidth = %v", r2.TitleWidthPct)
	}
}

func TestResolveSkeleton_Overrides(t *testing.T) {
	seed := theme.DefaultTokens()
	// rows/width 覆盖。
	r := ResolveSkeleton(seed, SkeletonProps{ParagraphRows: 5, ParagraphRowsSet: true, TitleWidthPct: 80})
	if r.ParaRows != 5 || r.TitleWidthPct != 80 {
		t.Fatalf("overrides = %v/%v", r.ParaRows, r.TitleWidthPct)
	}
	// round → borderRadius（官方 &-round 用 borderRadius，非 borderRadiusLG）。
	rr := ResolveSkeleton(seed, SkeletonProps{Round: true})
	if rr.BlockRadius != seed.Radius {
		t.Fatalf("round radius = %v", rr.BlockRadius)
	}
	// styles.Bg 覆盖 gradientFrom。
	bg := theme.Hex("#123456")
	rb := ResolveSkeleton(seed, SkeletonProps{Styles: SkeletonStyles{Bg: &bg}})
	if rb.GradientFrom != bg {
		t.Fatalf("bg override broken")
	}
}
