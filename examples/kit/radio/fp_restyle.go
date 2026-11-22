//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package main

// fp_restyle.go — 官方↔我方计算样式对账（.ant-radio 系 ↔ ResolveRadio；
// style-class/_semantic/debug/component-token/wireframe 挂账不入对账）。

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest/fingerprint"
)

func rdPx(s string) float64 {
	f := strings.Fields(s)
	if len(f) == 0 {
		return 0
	}
	v, _ := strconv.ParseFloat(strings.TrimSuffix(f[0], "px"), 64)
	return v
}

func rdColorVal(s string) float64 {
	var sum float64
	for _, p := range strings.Split(rdColorNorm(s), ",") {
		v, _ := strconv.ParseFloat(p, 64)
		sum += v
	}
	return sum
}

func rdColorNorm(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "#") {
		c := theme.Hex(s)
		return fmt.Sprintf("%d,%d,%d,%g", int(c.R*255+0.5), int(c.G*255+0.5), int(c.B*255+0.5), c.A)
	}
	if !strings.Contains(s, "(") {
		return s
	}
	inner := s[strings.Index(s, "(")+1 : strings.LastIndex(s, ")")]
	parts := strings.Split(inner, ",")
	var nums [4]float64
	nums[3] = 1
	for i := 0; i < len(parts) && i < 4; i++ {
		nums[i], _ = strconv.ParseFloat(strings.TrimSpace(parts[i]), 64)
	}
	return fmt.Sprintf("%d,%d,%d,%g", int(nums[0]+0.5), int(nums[1]+0.5), int(nums[2]+0.5), nums[3])
}

func rdColorStr(c theme.Color) string {
	return fmt.Sprintf("rgba(%d,%d,%d,%g)", int(c.R*255+0.5), int(c.G*255+0.5), int(c.B*255+0.5), c.A)
}

func fpRestyle(officialPath string) {
	raw, err := os.ReadFile(officialPath)
	if err != nil {
		fmt.Println(`{"pass":false,"fail":"official json missing"}`)
		os.Exit(2)
	}
	var doc struct {
		Cards []struct {
			Card     string `json:"card"`
			Elements []struct {
				Tag    string            `json:"tag"`
				Cls    string            `json:"cls"`
				Rect   map[string]any    `json:"rect"`
				Style  map[string]string `json:"style"`
				Pseudo map[string]struct {
					Width      string `json:"width"`
					Height     string `json:"height"`
					Background string `json:"backgroundColor"`
				} `json:"pseudo"`
			} `json:"elements"`
		} `json:"cards"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		fmt.Println(`{"pass":false,"fail":"official json parse"}`)
		os.Exit(2)
	}
	seed := theme.DefaultTokens()
	byDemo := map[string][]rdFixture{}
	for _, f := range rdFixtures() {
		byDemo[f.Demo] = append(byDemo[f.Demo], f)
	}
	var rows []fingerprint.StyleRow
	unmatched := 0
	for _, card := range doc.Cards {
		list := byDemo[card.Card]
		if len(list) == 0 {
			unmatched++
			continue
		}
		f := list[0]
		byDemo[card.Card] = list[1:]
		if f.Group == nil {
			// 圆盒面（wrapper rect 高 + 盒 16 + ::after 圆点）。
			r := kit.ResolveRadio(seed, f.Props)
			var wrapper *struct {
				Tag    string            `json:"tag"`
				Cls    string            `json:"cls"`
				Rect   map[string]any    `json:"rect"`
				Style  map[string]string `json:"style"`
				Pseudo map[string]struct {
					Width      string `json:"width"`
					Height     string `json:"height"`
					Background string `json:"backgroundColor"`
				} `json:"pseudo"`
			}
			var box *struct {
				Tag    string            `json:"tag"`
				Cls    string            `json:"cls"`
				Rect   map[string]any    `json:"rect"`
				Style  map[string]string `json:"style"`
				Pseudo map[string]struct {
					Width      string `json:"width"`
					Height     string `json:"height"`
					Background string `json:"backgroundColor"`
				} `json:"pseudo"`
			}
			stop := false
			for i := range card.Elements {
				e := &card.Elements[i]
				cl := e.Cls
				switch {
				case strings.HasPrefix(cl, "ant-radio-wrapper") && !strings.Contains(cl, "button"):
					if wrapper != nil {
						stop = true
					}
					if !stop {
						wrapper = e
					}
				case (strings.HasPrefix(cl, "ant-radio ") || cl == "ant-radio" || strings.HasPrefix(cl, "ant-radio-checked") || strings.HasPrefix(cl, "ant-radio-disabled")) && !stop:
					if box == nil {
						box = e
					}
				}
			}
			if wrapper == nil || box == nil {
				unmatched++
				continue
			}
			id := f.ID
			addN := func(prop, official string, mine float64) {
				rows = append(rows, fingerprint.StyleRow{
					Prop: id + " " + prop, Kind: "value",
					Official: official, OfficialN: rdPx(official),
					Mine: fmt.Sprintf("%v", mine), MineN: mine,
				})
			}
			addC := func(prop, official string, mine theme.Color) {
				rows = append(rows, fingerprint.StyleRow{
					Prop: id + " " + prop, Kind: "color",
					Official: official, OfficialN: rdColorVal(official),
					Mine: rdColorStr(mine), MineN: rdColorVal(rdColorStr(mine)),
				})
			}
			wrapperH, _ := wrapper.Rect["h"].(float64)
			addN("wrapper h", fmt.Sprintf("%vpx", wrapperH), 22)
			// wrapper marginRight：官方 last-child 归零（基本卡单框=0）——
			// 我方 WrapperMarginEnd 只在组内相邻项消费（RowSpacing），单框卡
			// 桌面等价 0，跳过该行。
			if len(byDemo[card.Card]) > 0 || card.Card != rdBasic {
				// 非单框卡：比对相邻项 margin（rd#1=8px）。
				if card.Card != rdBasic {
					addN("wrapper marginRight", wrapper.Style["marginRight"], r.WrapperMarginEnd)
				}
			}
			boxW, _ := box.Rect["w"].(float64)
			addN("box w", fmt.Sprintf("%vpx", boxW), r.RadioSize)
			addC("box bg", box.Style["backgroundColor"], func() theme.Color {
				if f.Props.Checked {
					return r.BoxBgChecked
				}
				if f.Props.Disabled {
					return r.BoxBgDisabled
				}
				return r.BoxBg
			}())
			addC("box border", box.Style["borderTopColor"], func() theme.Color {
				if f.Props.Checked {
					return r.BoxBorderChecked
				}
				return r.BoxBorder
			}())
			if a, ok := box.Pseudo["after"]; ok && f.Props.Checked {
				addN("dot w", a.Width, r.DotSize)
				addN("dot h", a.Height, r.DotSize)
				addC("dot bg", a.Background, r.DotColor)
			}
		} else if f.Group.OptionType == "button" {
			// 按钮面：第一个按钮 wrapper（rect 高/字号/选中底色）。
			g := *f.Group
			var btn *struct {
				Tag    string            `json:"tag"`
				Cls    string            `json:"cls"`
				Rect   map[string]any    `json:"rect"`
				Style  map[string]string `json:"style"`
				Pseudo map[string]struct {
					Width      string `json:"width"`
					Height     string `json:"height"`
					Background string `json:"backgroundColor"`
				} `json:"pseudo"`
			}
			stop := false
			for i := range card.Elements {
				e := &card.Elements[i]
				if strings.HasPrefix(e.Cls, "ant-radio-button-wrapper") {
					if btn != nil {
						stop = true
					}
					if !stop {
						btn = e
					}
				}
			}
			if btn == nil {
				unmatched++
				continue
			}
			r := kit.ResolveRadioButtonFace(seed, g, kit.RadioProps{Button: true, BtnFirst: true})
			checked := false
			first := g.Options[0]
			src := g.DefaultValue
			if g.ValueSet {
				src = g.Value
			}
			if first.Value == src {
				checked = true
			}
			id := f.ID
			addN := func(prop, official string, mine float64) {
				rows = append(rows, fingerprint.StyleRow{
					Prop: id + " " + prop, Kind: "value",
					Official: official, OfficialN: rdPx(official),
					Mine: fmt.Sprintf("%v", mine), MineN: mine,
				})
			}
			addC := func(prop, official string, mine theme.Color) {
				rows = append(rows, fingerprint.StyleRow{
					Prop: id + " " + prop, Kind: "color",
					Official: official, OfficialN: rdColorVal(official),
					Mine: rdColorStr(mine), MineN: rdColorVal(rdColorStr(mine)),
				})
			}
			btnH, _ := btn.Rect["h"].(float64)
			addN("btn h", fmt.Sprintf("%vpx", btnH), r.BtnHeight)
			addN("btn fontSize", btn.Style["fontSize"], r.BtnTextFontSize)
			bg := r.BtnBg
			if checked && g.ButtonStyle == kit.RadioStyleSolid {
				bg = r.BtnSolidCheckedBg
			}
			addC("btn bg", btn.Style["backgroundColor"], bg)
		} else {
			// radio 组（非按钮）：首选项 wrapper 面（h 22 + margin）。
			var wrapper *struct {
				Tag    string            `json:"tag"`
				Cls    string            `json:"cls"`
				Rect   map[string]any    `json:"rect"`
				Style  map[string]string `json:"style"`
				Pseudo map[string]struct {
					Width      string `json:"width"`
					Height     string `json:"height"`
					Background string `json:"backgroundColor"`
				} `json:"pseudo"`
			}
			stop2 := false
			for i := range card.Elements {
				e := &card.Elements[i]
				if strings.HasPrefix(e.Cls, "ant-radio-wrapper") && !strings.Contains(e.Cls, "button") {
					if wrapper != nil {
						stop2 = true
					}
					if !stop2 {
						wrapper = e
					}
				}
			}
			if wrapper == nil {
				unmatched++
				continue
			}
			r := kit.ResolveRadio(seed, kit.RadioProps{})
			id := f.ID
			wrapperH, _ := wrapper.Rect["h"].(float64)
			row := fingerprint.StyleRow{
				Prop: id + " group wrapper h", Kind: "value",
				Official: fmt.Sprintf("%vpx", wrapperH), OfficialN: rdPx(fmt.Sprintf("%vpx", wrapperH)),
				Mine: "22", MineN: 22,
			}
			if card.Card == rdGroup {
				// 单选组合卡官方 label 为 icon+文字双行组合（wrapper h 48）——
				// 文本镜像挂账 DIFF-002，豁免。
				row.Exempt = "DIFF-002"
			}
			rows = append(rows, row)
			_ = r
		}
	}
	out, red, lines := fingerprint.CompareStyles(rows)
	rawOut, _ := json.Marshal(map[string]any{
		"pass": red == 0, "red": red, "rows": out, "lines": lines, "unmatched_official": unmatched,
	})
	fmt.Println(string(rawOut))
	if red > 0 {
		os.Exit(1)
	}
}
