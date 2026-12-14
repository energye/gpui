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

	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/theme"
)

func TestResolveButton_Geometry(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveButton(seed, DefaultButtonProps())
	if r.Height != seed.ControlHeight {
		t.Fatalf("height = %v", r.Height)
	}
	// paddingInline = paddingContentHorizontal-lineWidth = 16-1=15。
	if r.PadH != seed.PaddingContentHorizontal-seed.LineWidth {
		t.Fatalf("padH = %v", r.PadH)
	}
	if r.FontWeight != 400 || r.IconGap != seed.MarginXS {
		t.Fatalf("weight/gap = %v/%v", r.FontWeight, r.IconGap)
	}
	// 小号：controlHeightSM + paddingInlineSM=8-lineWidth + radiusSM。
	rs := ResolveButton(seed, ButtonProps{Size: ButtonSizeSmall})
	if rs.Height != seed.ControlHeightSM || rs.PadH != 8-seed.LineWidth || rs.Radius != seed.RadiusSM {
		t.Fatalf("small = %v/%v/%v", rs.Height, rs.PadH, rs.Radius)
	}
	// 大号。
	rl := ResolveButton(seed, ButtonProps{Size: ButtonSizeLarge})
	if rl.Height != seed.ControlHeightLG || rl.FontSize != seed.FontSizeLG {
		t.Fatalf("large = %v/%v", rl.Height, rl.FontSize)
	}
}

func TestResolveButton_PrimarySolid(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveButton(seed, ButtonProps{Color: ButtonColorPrimary, Variant: ButtonVariantSolid})
	// solid primary：bg=primary、字=白、边透明。
	if r.Face.Bg != seed.ColorPrimary {
		t.Fatalf("bg = %v", r.Face.Bg)
	}
	if r.Face.Text != seed.ColorTextLightSolid {
		t.Fatalf("text = %v", r.Face.Text)
	}
	if r.Face.Border.A != 0 {
		t.Fatalf("solid border must be transparent")
	}
	// hover：bg=primaryHover。
	if r.Face.HoverBg != seed.ColorPrimaryHover {
		t.Fatalf("hover bg = %v", r.Face.HoverBg)
	}
}

func TestResolveButton_VariantMatrix(t *testing.T) {
	seed := theme.DefaultTokens()
	// primary outlined：bg container、text=primary、border=primary。
	r := ResolveButton(seed, ButtonProps{Color: ButtonColorPrimary, Variant: ButtonVariantOutlined})
	if r.Face.Bg != seed.ColorBgContainer || r.Face.Text != seed.ColorPrimary || r.Face.Border != seed.ColorPrimary {
		t.Fatalf("primary outlined face = %v/%v/%v", r.Face.Bg, r.Face.Text, r.Face.Border)
	}
	// primary filled：bg=colorPrimaryBg、text=primary。
	r = ResolveButton(seed, ButtonProps{Color: ButtonColorPrimary, Variant: ButtonVariantFilled})
	if r.Face.Bg != seed.ColorPrimaryBg || r.Face.Text != seed.ColorPrimary {
		t.Fatalf("primary filled face = %v/%v", r.Face.Bg, r.Face.Text)
	}
	// primary text：hover bg=colorPrimaryBg（color-light）。
	r = ResolveButton(seed, ButtonProps{Color: ButtonColorPrimary, Variant: ButtonVariantText})
	if r.Face.HoverBg != seed.ColorPrimaryBg {
		t.Fatalf("primary text hoverBg = %v", r.Face.HoverBg)
	}
	// link：text 走 colorLink 系。
	r = ResolveButton(seed, ButtonProps{Color: ButtonColorPrimary, Variant: ButtonVariantLink})
	if r.Face.Text != seed.ColorLink || r.Face.HoverText != seed.ColorLinkHover {
		t.Fatalf("link face = %v/%v", r.Face.Text, r.Face.HoverText)
	}
	// default outlined：bg container、text=colorText、border=colorBorder、
	// hover text/border=colorPrimaryHover（官方 default 面）。
	rd := ResolveButton(seed, ButtonProps{Color: ButtonColorDefault, Variant: ButtonVariantOutlined})
	if rd.Face.Text != seed.ColorText || rd.Face.Border != seed.ColorBorder {
		t.Fatalf("default outlined face = %v/%v", rd.Face.Text, rd.Face.Border)
	}
	if rd.Face.HoverText != seed.ColorPrimaryHover || rd.Face.HoverBorder != seed.ColorPrimaryHover {
		t.Fatalf("default hover = %v/%v", rd.Face.HoverText, rd.Face.HoverBorder)
	}
	// default text：hover bg=fillTertiary、text 恒 colorText。
	rdt := ResolveButton(seed, ButtonProps{Color: ButtonColorDefault, Variant: ButtonVariantText})
	if rdt.Face.HoverBg != seed.ColorFillTertiary || rdt.Face.Text != seed.ColorText {
		t.Fatalf("default text face = %v/%v", rdt.Face.HoverBg, rdt.Face.Text)
	}
	// danger solid：bg=colorError、字白。
	rdg := ResolveButton(seed, ButtonProps{Color: ButtonColorDanger, Variant: ButtonVariantSolid})
	if rdg.Face.Bg != seed.ColorError || rdg.Face.Text != seed.ColorTextLightSolid {
		t.Fatalf("danger solid = %v/%v", rdg.Face.Bg, rdg.Face.Text)
	}
	// filled danger：bg=colorErrorBg。
	rdgf := ResolveButton(seed, ButtonProps{Color: ButtonColorDanger, Variant: ButtonVariantFilled})
	if rdgf.Face.Bg != seed.ColorErrorBg {
		t.Fatalf("danger filled bg = %v", rdgf.Face.Bg)
	}
}

func TestResolveButton_Disabled(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveButton(seed, ButtonProps{Color: ButtonColorPrimary, Variant: ButtonVariantSolid, Disabled: true})
	if r.Face.DisabledBg != seed.ColorBgContainerDisabled || r.Face.DisabledText != seed.ColorTextDisabled {
		t.Fatalf("disabled face = %v/%v", r.Face.DisabledBg, r.Face.DisabledText)
	}
	// text/link disabled：bg/border 透明。
	rt := ResolveButton(seed, ButtonProps{Color: ButtonColorPrimary, Variant: ButtonVariantText, Disabled: true})
	if rt.Face.DisabledBg.A != 0 || rt.Face.DisabledBorder.A != 0 {
		t.Fatalf("text disabled face = %v/%v", rt.Face.DisabledBg, rt.Face.DisabledBorder)
	}
}

func TestResolveButton_PresetColors(t *testing.T) {
	seed := theme.DefaultTokens()
	if !IsButtonPresetColor("gold") || IsButtonPresetColor("nope") {
		t.Fatalf("preset membership broken")
	}
	// gold solid：bg=colorGold6（pal[5]=base）、字白、边透明。
	r := ResolveButton(seed, ButtonProps{Color: "gold", Variant: ButtonVariantSolid})
	pal := theme.GeneratePalette(theme.Hex(theme.PresetBaseColors["gold"]), false)
	if r.Face.Bg != pal[5] {
		t.Fatalf("gold solid bg = %v want pal[5] %v", r.Face.Bg, pal[5])
	}
	if r.Face.Text != seed.ColorTextLightSolid {
		t.Fatalf("gold solid text = %v", r.Face.Text)
	}
	// gold outlined：text/border=base、hover=pal[4]（colorKeyHover）。
	ro := ResolveButton(seed, ButtonProps{Color: "gold", Variant: ButtonVariantOutlined})
	if ro.Face.Text != pal[5] || ro.Face.Border != pal[5] {
		t.Fatalf("gold outlined = %v/%v", ro.Face.Text, ro.Face.Border)
	}
	if ro.Face.HoverText != pal[4] {
		t.Fatalf("gold hover = %v want pal[4]", ro.Face.HoverText)
	}
	// gold filled：bg=pal[0]（colorKey1）。
	rf := ResolveButton(seed, ButtonProps{Color: "gold", Variant: ButtonVariantFilled})
	if rf.Face.Bg != pal[0] || rf.Face.Text != pal[5] {
		t.Fatalf("gold filled = %v/%v", rf.Face.Bg, rf.Face.Text)
	}
	// gold text：hover bg=color-light=pal[0]（官方 variant-text bg-hover=color-light）。
	rt := ResolveButton(seed, ButtonProps{Color: "gold", Variant: ButtonVariantText})
	if rt.Face.HoverBg != pal[0] {
		t.Fatalf("gold text hoverBg = %v want pal[0]", rt.Face.HoverBg)
	}
	// 全 13 preset solid 面可达（色阶生成不死）。
	for _, c := range []string{"blue", "purple", "cyan", "green", "magenta", "pink", "red",
		"orange", "yellow", "volcano", "geekblue", "lime", "gold"} {
		pr := ResolveButton(seed, ButtonProps{Color: c, Variant: ButtonVariantSolid})
		if pr.Face.Bg.A == 0 {
			t.Fatalf("preset %s solid bg empty", c)
		}
	}
}

// buttonGroupSizeProbe records the cascaded scope size inside Button.Group.
type buttonGroupSizeProbe struct{ got *SizeType }

func (p buttonGroupSizeProbe) Build(ctx BuildContext) Widget {
	*p.got = ctx.Size()
	return boxWidget{1, 1}
}

func TestButtonGroupSizeCascade(t *testing.T) {
	var got SizeType
	group := ButtonGroup(ButtonGroupProps{
		Size:     ButtonSizeLarge,
		Children: []Widget{buttonGroupSizeProbe{got: &got}},
	})
	tree := newElementTree(scope.DefaultCtx(), group)
	_ = tree.RenderObject()
	if got != ScopeSizeLarge {
		t.Fatalf("group large cascade = %q, want large", got)
	}
	// middle/default must not force a size on children.
	var mid SizeType
	midTree := newElementTree(scope.DefaultCtx(), ButtonGroup(ButtonGroupProps{
		Children: []Widget{buttonGroupSizeProbe{got: &mid}},
	}))
	_ = midTree.RenderObject()
	if mid != ScopeSizeMedium {
		t.Fatalf("group default cascade = %q, want medium", mid)
	}
}

func TestButtonLoadingDelay(t *testing.T) {
	s := &buttonState{}
	p := ButtonProps{Loading: true, LoadingDelayMS: 30}
	if s.syncLoading(p) {
		t.Fatal("delayed loading must not show before timer")
	}
	s.loadingShown = true
	if !s.syncLoading(p) {
		t.Fatal("shown loading must stay after timer")
	}
	if s.syncLoading(ButtonProps{Loading: false}) {
		t.Fatal("loading false must reset")
	}
	if s.loadingShown || s.loadingDelayStarted {
		t.Fatalf("loading state = %+v, want reset", s)
	}
}

func TestButtonInlineLayoutRTL(t *testing.T) {
	ix, tx := resolveButtonInlineLayout(false, 120, 16, 14, 4, 40, true, false, false)
	if ix != 16 || tx != 34 {
		t.Fatalf("ltr start = %v/%v", ix, tx)
	}
	ix, tx = resolveButtonInlineLayout(true, 120, 16, 14, 4, 40, true, false, false)
	if ix != 90 || tx != 46 {
		t.Fatalf("rtl start = %v/%v", ix, tx)
	}
	ix, tx = resolveButtonInlineLayout(false, 120, 16, 14, 4, 40, true, true, false)
	if ix != 90 || tx != 16 {
		t.Fatalf("ltr end = %v/%v", ix, tx)
	}
	ix, tx = resolveButtonInlineLayout(true, 120, 16, 14, 4, 40, true, true, false)
	if ix != 16 || tx != 64 {
		t.Fatalf("rtl end = %v/%v", ix, tx)
	}
	ix, tx = resolveButtonInlineLayout(true, 120, 16, 14, 4, 40, false, false, false)
	if ix != 0 || tx != 64 {
		t.Fatalf("rtl text-only = %v/%v", ix, tx)
	}
}

func TestButtonDangerLegacyAlias(t *testing.T) {
	seed := theme.DefaultTokens()
	alias := ResolveButton(seed, ButtonProps{Danger: true})
	explicit := ResolveButton(seed, ButtonProps{Color: ButtonColorDanger})
	if alias.Face.Bg != explicit.Face.Bg || alias.Face.Text != explicit.Face.Text {
		t.Fatalf("danger alias face mismatch")
	}
}
