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

func tagNear(a, b float64) bool { return a-b < 1e-6 && b-a < 1e-6 }

// 默认 filled：defaultBg=colorFillTertiary 混合容器色，无边框，几何真值。
func TestResolveTag_DefaultFilled(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveTag(seed, DefaultTagProps())
	if r.Variant != TagFilled || r.ColorKind != "default" || r.ShowBorder {
		t.Fatalf("variant/kind/border = %v/%v/%v", r.Variant, r.ColorKind, r.ShowBorder)
	}
	wantBg := theme.OnBackground(seed.ColorFillTertiary, seed.ColorBgContainer)
	if r.Bg != wantBg {
		t.Fatalf("bg = %+v want %+v (#fafafa)", r.Bg, wantBg)
	}
	if colorString(r.Bg) != "#f5f5f5" {
		t.Fatalf("defaultBg = %s want #f5f5f5 (官方 onBackground 0.04 over white)", colorString(r.Bg))
	}
	if r.TextColor != seed.ColorText {
		t.Fatalf("text = %+v", r.TextColor)
	}
	if !tagNear(r.FontSize, 12) || !tagNear(r.LineHeightPx, 20) || !tagNear(r.PaddingInline, 7) ||
		!tagNear(r.IconSize, 10) || !tagNear(r.Radius, 4) || !tagNear(r.CloseMargin, 3) {
		t.Fatalf("geometry = %+v", r)
	}
}

// outlined 有边框；solid 默认黑底白字（solidTextColor）。
func TestResolveTag_Variants(t *testing.T) {
	seed := theme.DefaultTokens()
	o := ResolveTag(seed, TagProps{Variant: TagOutlined})
	if !o.ShowBorder || o.BorderColor != seed.ColorBorder {
		t.Fatalf("outlined border = %+v/%v", o.BorderColor, o.ShowBorder)
	}
	s := ResolveTag(seed, TagProps{Variant: TagSolid})
	if s.Bg != seed.ColorBgSolid || colorString(s.TextColor) != "#ffffff" || s.ShowBorder {
		t.Fatalf("solid = %+v/%s", s.Bg, colorString(s.TextColor))
	}
	// bordered=false legacy → filled
	bf := false
	l := ResolveTag(seed, TagProps{Bordered: &bf})
	if l.Variant != TagFilled {
		t.Fatalf("bordered=false → %v", l.Variant)
	}
	// inverse legacy → solid + preset
	inv := ResolveTag(seed, TagProps{Color: "blue-inverse"})
	if inv.Variant != TagSolid || inv.ColorKind != "preset" {
		t.Fatalf("inverse = %v/%v", inv.Variant, inv.ColorKind)
	}
}

// 预设色三变体（genPresetColor四元组：pal[0]/pal[2]/pal[5]/pal[6]）。
func TestResolveTag_Preset(t *testing.T) {
	seed := theme.DefaultTokens()
	pal := theme.GeneratePalette(theme.Hex("#1677FF"), false)
	f := ResolveTag(seed, TagProps{Color: "blue"})
	if f.Bg != pal[0] || f.TextColor != pal[6] || f.ShowBorder {
		t.Fatalf("filled preset = %+v/%+v", f.Bg, f.TextColor)
	}
	if colorString(f.Bg) != "#e6f4ff" || colorString(f.TextColor) != "#0958d9" {
		t.Fatalf("blue filled = %s/%s want #e6f4ff/#0958d9", colorString(f.Bg), colorString(f.TextColor))
	}
	o := ResolveTag(seed, TagProps{Color: "blue", Variant: TagOutlined})
	if o.BorderColor != pal[2] || colorString(o.BorderColor) != "#91caff" {
		t.Fatalf("outlined preset border = %s", colorString(o.BorderColor))
	}
	s := ResolveTag(seed, TagProps{Color: "blue", Variant: TagSolid})
	if s.Bg != pal[5] || colorString(s.TextColor) != "#ffffff" {
		t.Fatalf("solid preset = %s/%s", colorString(s.Bg), colorString(s.TextColor))
	}
}

// 状态色（statusCmp：processing→Info）。
func TestResolveTag_Status(t *testing.T) {
	seed := theme.DefaultTokens()
	s := ResolveTag(seed, TagProps{Color: "success"})
	if s.Bg != seed.ColorSuccessBg || s.TextColor != seed.ColorSuccess {
		t.Fatalf("success = %+v/%+v", s.Bg, s.TextColor)
	}
	p := ResolveTag(seed, TagProps{Color: "processing"})
	if p.Bg != seed.ColorInfoBg || p.TextColor != seed.ColorInfo {
		t.Fatalf("processing→Info = %+v/%+v", p.Bg, p.TextColor)
	}
	e := ResolveTag(seed, TagProps{Color: "error", Variant: TagSolid})
	if e.Bg != seed.ColorError || e.BorderColor != seed.ColorError {
		t.Fatalf("error solid = %+v", e.Bg)
	}
}

// 自定义色（useColor：hsl.l=0.95 底 + 原色字；outlined 加原色框；solid 原色底）。
func TestResolveTag_Custom(t *testing.T) {
	seed := theme.DefaultTokens()
	c := theme.Hex("#f50")
	f := ResolveTag(seed, TagProps{Color: "#f50"})
	if f.ColorKind != "custom" || f.TextColor != c || f.Bg != theme.WithLightness(c, 0.95) {
		t.Fatalf("custom filled = %+v/%+v", f.Bg, f.TextColor)
	}
	o := ResolveTag(seed, TagProps{Color: "#f50", Variant: TagOutlined})
	if o.BorderColor != c {
		t.Fatalf("custom outlined border = %+v", o.BorderColor)
	}
	s := ResolveTag(seed, TagProps{Color: "#f50", Variant: TagSolid})
	if s.Bg != c || colorString(s.TextColor) != "#ffffff" {
		t.Fatalf("custom solid = %+v", s.Bg)
	}
}

// 禁用（genBaseStyle -disabled）。
func TestResolveTag_Disabled(t *testing.T) {
	seed := theme.DefaultTokens()
	d := ResolveTag(seed, TagProps{Disabled: true})
	if d.TextColor != seed.ColorTextDisabled || d.Bg != seed.ColorBgContainerDisabled {
		t.Fatalf("disabled = %+v/%+v", d.TextColor, d.Bg)
	}
	do := ResolveTag(seed, TagProps{Disabled: true, Variant: TagOutlined})
	if do.BorderColor != seed.ColorBorderDisabled {
		t.Fatalf("disabled outlined border = %+v", do.BorderColor)
	}
	// 禁用跳过色规则
	dc := ResolveTag(seed, TagProps{Disabled: true, Color: "blue"})
	if dc.ColorKind != "default" {
		t.Fatalf("disabled color kind = %v", dc.ColorKind)
	}
}

// Styles 类型化覆盖（C11 styles 等价）。
func TestResolveTag_Styles(t *testing.T) {
	seed := theme.DefaultTokens()
	bg := theme.Hex("#f9f0ff")
	tc := theme.Hex("#4b34d3")
	r := ResolveTag(seed, TagProps{Styles: TagStyles{RootBg: &bg, ContentColor: &tc}})
	if r.Bg != bg || r.TextColor != tc {
		t.Fatalf("styles = %+v/%+v", r.Bg, r.TextColor)
	}
}

// CheckableTag 状态矩阵（genBaseStyle -checkable）。
func TestResolveCheckableTag_States(t *testing.T) {
	seed := theme.DefaultTokens()
	idle := ResolveCheckableTag(seed, CheckableTagProps{}, false, false)
	if idle.Bg.A != 0 || idle.TextColor != seed.ColorText {
		t.Fatalf("idle = %+v/%+v", idle.Bg, idle.TextColor)
	}
	hov := ResolveCheckableTag(seed, CheckableTagProps{}, true, false)
	if hov.Bg != seed.ColorFillSecondary || hov.TextColor != seed.ColorPrimary {
		t.Fatalf("hover = %+v/%+v", hov.Bg, hov.TextColor)
	}
	chk := ResolveCheckableTag(seed, CheckableTagProps{Checked: true}, false, false)
	if chk.Bg != seed.ColorPrimary || colorString(chk.TextColor) != "#ffffff" {
		t.Fatalf("checked = %+v/%s", chk.Bg, colorString(chk.TextColor))
	}
	chkHov := ResolveCheckableTag(seed, CheckableTagProps{Checked: true}, true, false)
	if chkHov.Bg != seed.ColorPrimaryHover {
		t.Fatalf("checked hover = %+v", chkHov.Bg)
	}
	chkPress := ResolveCheckableTag(seed, CheckableTagProps{Checked: true}, false, true)
	if chkPress.Bg != seed.ColorPrimaryActive {
		t.Fatalf("checked active = %+v", chkPress.Bg)
	}
	dis := ResolveCheckableTag(seed, CheckableTagProps{Checked: true, Disabled: true}, true, true)
	if dis.Bg != seed.ColorBgContainerDisabled || dis.TextColor != seed.ColorTextDisabled {
		t.Fatalf("disabled checked = %+v/%+v", dis.Bg, dis.TextColor)
	}
}

// Group 切换语义（单选可取消 / 多选 toggle）。
func TestGroupToggle(t *testing.T) {
	single := GroupToggle(nil, false, "Books", true)
	if len(single) != 1 || single[0] != "Books" {
		t.Fatalf("single select = %v", single)
	}
	if got := GroupToggle(single, false, "Books", false); got != nil {
		t.Fatalf("single deselect = %v want nil", got)
	}
	multi := GroupToggle([]string{"Movies"}, true, "Music", true)
	if len(multi) != 2 || multi[1] != "Music" {
		t.Fatalf("multi add = %v", multi)
	}
	multi = GroupToggle(multi, true, "Movies", false)
	if len(multi) != 1 || multi[0] != "Music" {
		t.Fatalf("multi remove = %v", multi)
	}
	// 重复添加幂等
	multi = GroupToggle(multi, true, "Music", true)
	if len(multi) != 1 {
		t.Fatalf("multi dup = %v", multi)
	}
	if !GroupChecked(multi, "Music") || GroupChecked(multi, "Movies") {
		t.Fatalf("GroupChecked wrong")
	}
}

func TestTagInlineLayoutRTL(t *testing.T) {
	ltr := resolveTagInlineLayout(false, 100, 8, 16, 4, 40, 12, 4, true, true)
	if ltr.icon != 8 || ltr.label != 28 || ltr.close != 80 {
		t.Fatalf("ltr layout = %+v", ltr)
	}
	rtl := resolveTagInlineLayout(true, 100, 8, 16, 4, 40, 12, 4, true, true)
	if rtl.close != 8 || rtl.label != 24 || rtl.icon != 68 {
		t.Fatalf("rtl layout = %+v", rtl)
	}
}
