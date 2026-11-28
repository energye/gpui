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

// popconfirm_theme.go — Popconfirm 几何/颜色（官方 6.5.1 style/index.ts + DOM 读数）。
//
// 官方读数（2026-11-28 styletruth 四主题）：
//   容器复用 Popover（innerPadding=12、radius=8、bg=colorBgElevated）；
//   消息区：图标块 = fontSize+marginXS 宽 / fontHeight 高（22/16、22/20），
//   图标色 colorWarning；标题 fontWeightStrong（无 description 时 normal）；
//   description marginTop=marginXXS（4）；消息区 marginBottom=marginXS（8/4）；
//   按钮高 controlHeightSM（24/21）、圆角 borderRadiusSM=4、水平内边距 7、
//   按钮间距 marginXS（8/4）；箭头 16×16、气泡距触发区 12。

import (
	"strings"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/theme"
)

// PopconfirmResolved carries geometry + colors for one Popconfirm bubble.
type PopconfirmResolved struct {
	Pad       float64 // 12（Popover innerPadding）
	Radius    float64 // 8
	FontSize  float64
	LineHeight float64
	IconW     float64 // fontSize+marginXS（22/16）
	IconH     float64 // fontHeight（22/20）
	DescGap   float64 // marginXXS=4
	MsgGap    float64 // marginXS（8/4）
	BtnGap    float64 // marginXS（8/4）
	BtnH      float64 // controlHeightSM（24/21）
	BtnRadius float64 // borderRadiusSM=4
	BtnPadX   float64 // 7
	ArrowSize float64 // 16
	Bg        theme.Color
	TitleColor theme.Color
	DescColor  theme.Color
	Border     theme.Color
	IconColor  theme.Color
	Primary    theme.Color
	OkFg       theme.Color
	CancelBg   theme.Color
}

// ResolvePopconfirm resolves geometry + colors from seed + props.
func ResolvePopconfirm(seed theme.Tokens, props PopconfirmProps) PopconfirmResolved {
	pr := ResolvePopover(seed, PopoverProps{})
	r := PopconfirmResolved{
		Pad:        pr.InnerPadding,
		Radius:     pr.Radius,
		FontSize:   seed.FontSize,
		LineHeight: seed.LineHeight,
		IconW:      seed.FontSize + seed.MarginXS,
		IconH:      seed.FontSize * seed.LineHeight,
		DescGap:    seed.MarginXXS,
		MsgGap:     seed.MarginXS,
		BtnGap:     seed.MarginXS,
		BtnH:       seed.ControlHeightSM,
		BtnRadius:  seed.RadiusSM,
		BtnPadX:    7,
		ArrowSize:  16,
		Bg:         pr.Bg,
		TitleColor: pr.TitleColor,
		DescColor:  pr.ContentColor,
		Border:     seed.ColorBorder,
		IconColor:  seed.ColorWarning,
		Primary:    seed.ColorPrimary,
		OkFg:       seed.ColorTextLightSolid,
		CancelBg:   seed.ColorBgContainer,
	}
	if props.IconColor != "" {
		if c := theme.Hex(props.IconColor); c.A > 0 {
			r.IconColor = c
		}
	}
	if props.NoIcon {
		r.IconW = 0
	}
	return r
}

// kebabIconName converts PascalCase icon names to the official kebab-case.
func kebabIconName(name string) string {
	var b strings.Builder
	for i, r := range name {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r + ('a' - 'A'))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// splitAntdIconName splits a "<Name>Filled|Outlined|TwoTone" suffix.
func splitAntdIconName(name string) (string, string, bool) {
	for _, th := range []string{"Filled", "Outlined", "TwoTone"} {
		if strings.HasSuffix(name, th) {
			base := kebabIconName(strings.TrimSuffix(name, th))
			t := strings.ToLower(th)
			return base, t, prim.LookupAntdIcon(base, t) != nil
		}
	}
	return "", "", false
}

// PopconfirmIconName resolves the glyph name/theme (default ExclamationCircleFilled).
func PopconfirmIconName(name string) (glyph, iconTheme string) {
	if name == "" {
		return "exclamation-circle", "filled"
	}
	if n, th, ok := splitAntdIconName(name); ok {
		return n, th
	}
	kebab := kebabIconName(name)
	for _, th := range []string{"outlined", "filled", "twotone"} {
		if prim.LookupAntdIcon(kebab, th) != nil {
			return kebab, th
		}
	}
	return "exclamation-circle", "filled"
}
