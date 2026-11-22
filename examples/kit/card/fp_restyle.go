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

// fp_restyle.go — 官方↔我方计算样式对账（.ant-card ↔ ResolveCard，按卡序
// 匹配 basic/border-less/simple/inner/meta 五卡；loading/tabs 待 F5 不入对账）。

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

type officialElement struct {
	Tag   string            `json:"tag"`
	Cls   string            `json:"cls"`
	Style map[string]string `json:"style"`
}
type officialCard struct {
	Card     string            `json:"card"`
	Elements []officialElement `json:"elements"`
}
type officialDoc struct {
	Cards []officialCard `json:"cards"`
}

func px1(s string) float64 {
	f := strings.Fields(s)
	if len(f) == 0 {
		return 0
	}
	v, _ := strconv.ParseFloat(strings.TrimSuffix(f[0], "px"), 64)
	return v
}
func colorNorm(s string) string {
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
func colorVal(s string) float64 {
	var sum float64
	for _, p := range strings.Split(colorNorm(s), ",") {
		v, _ := strconv.ParseFloat(p, 64)
		sum += v
	}
	return sum
}
func factColorStr(c theme.Color) string {
	return fmt.Sprintf("rgba(%d,%d,%d,%g)", int(c.R*255+0.5), int(c.G*255+0.5), int(c.B*255+0.5), c.A)
}

func fpRestyle(officialPath string) {
	raw, err := os.ReadFile(officialPath)
	if err != nil {
		fmt.Println(`{"pass":false,"fail":"official json missing"}`)
		os.Exit(2)
	}
	var doc officialDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		fmt.Println(`{"pass":false,"fail":"official json parse"}`)
		os.Exit(2)
	}
	seed := theme.DefaultTokens()
	byCard := map[string][]cardFixture{}
	for _, f := range cardFixtures() {
		byCard[f.Card] = append(byCard[f.Card], f)
	}
	// fixtureSig/officialSig：按 variant×type 签名对齐（inner demo 官方外层
	// 包裹卡在前、内部 inner 卡在后，按序配对会错配；borderless 根卡无
	// ant-card-bordered 类，contains 判定静默漏对）。
	fixtureSig := func(p kit.CardProps) string {
		variant := p.Variant
		if variant == "" {
			if p.Bordered != nil && !*p.Bordered {
				variant = "borderless"
			} else {
				variant = "outlined"
			}
		}
		return variant + "|" + p.Type
	}
	officialSig := func(e officialElement) string {
		cls := e.Cls
		if strings.Contains(cls, "ant-card-type-inner") {
			return "outlined|inner"
		}
		if !strings.Contains(cls, "ant-card-bordered") {
			return "borderless|"
		}
		return "outlined|"
	}
	var rows []fingerprint.StyleRow
	unmatched := 0
	for _, card := range doc.Cards {
		fx := byCard[card.Card]
		used := make([]bool, len(fx))
		for _, e := range card.Elements {
			cls := e.Cls
			// 根卡元素：首 class token 恰为 "ant-card"（ant-card-head/body/
			// wrapper/meta 等嵌套件首 token 非 ant-card，不入）
			first := cls
			if i := strings.IndexByte(cls, ' '); i >= 0 {
				first = cls[:i]
			}
			if first != "ant-card" {
				continue
			}
			sig := officialSig(e)
			k := -1
			for i, f := range fx {
				if !used[i] && fixtureSig(f.Props) == sig {
					k = i
					break
				}
			}
			if k < 0 {
				unmatched++
				continue
			}
			used[k] = true
			oe, f := e, fx[k]
			r := kit.ResolveCard(seed, f.Props)
			id := f.ID
			addN := func(prop, official string, mine float64) {
				rows = append(rows, fingerprint.StyleRow{
					Prop: id + " " + prop, Kind: "value",
					Official: official, OfficialN: px1(official),
					Mine: fmt.Sprintf("%v", mine), MineN: mine,
				})
			}
			addC := func(prop, official, mine string) {
				rows = append(rows, fingerprint.StyleRow{
					Prop: id + " " + prop, Kind: "color",
					Official: official, OfficialN: colorVal(official),
					Mine: mine, MineN: colorVal(mine),
				})
			}
			if f.Props.Type == "inner" {
				// 官方 inner 卡宽随容器（外层 body 1086），fixture 显式 300 宽
				// 是类型化等价（props W/H API），width 面不可比，跳过。
			} else {
				addN("width", oe.Style["width"], 300) // 窗 fixture 固定 300 宽
			}
			addN("borderRadius", oe.Style["borderTopLeftRadius"], r.Radius)
			addC("backgroundColor", oe.Style["backgroundColor"], factColorStr(r.Bg))
			if r.ShowBorder {
				// borderless 卡无描边：官方 borderTopColor 回退继承 color（非
				// 边框真值），不比 border 面。
				addC("borderColor", oe.Style["borderTopColor"], factColorStr(r.BorderColor))
			}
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
