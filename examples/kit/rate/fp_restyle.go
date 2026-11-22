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

// fp_restyle.go — 官方↔我方计算样式对账（.ant-rate 系 ↔ ResolveRate；
// component-token/style-class/_semantic 挂账不入对账）。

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

func rtPx(s string) float64 {
	f := strings.Fields(s)
	if len(f) == 0 {
		return 0
	}
	v, _ := strconv.ParseFloat(strings.TrimSuffix(f[0], "px"), 64)
	return v
}

func rtColorVal(s string) float64 {
	var sum float64
	for _, p := range strings.Split(rtColorNorm(s), ",") {
		v, _ := strconv.ParseFloat(p, 64)
		sum += v
	}
	return sum
}

func rtColorNorm(s string) string {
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

func rtColorStr(c theme.Color) string {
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
				Tag   string            `json:"tag"`
				Cls   string            `json:"cls"`
				Rect  map[string]any    `json:"rect"`
				Style map[string]string `json:"style"`
			} `json:"elements"`
		} `json:"cards"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		fmt.Println(`{"pass":false,"fail":"official json parse"}`)
		os.Exit(2)
	}
	seed := theme.DefaultTokens()
	byDemo := map[string][]rtFixture{}
	for _, f := range rtFixtures() {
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
		var root *struct {
			Tag   string            `json:"tag"`
			Cls   string            `json:"cls"`
			Rect  map[string]any    `json:"rect"`
			Style map[string]string `json:"style"`
		}
		for i := range card.Elements {
			e := &card.Elements[i]
			cl := e.Cls
			if cl == "ant-rate" || strings.HasPrefix(cl, "ant-rate ") {
				root = e
				break
			}
		}
		if root == nil {
			unmatched++
			continue
		}
		r := kit.ResolveRate(seed, f.Props)
		id := f.ID
		addN := func(prop, official string, mine float64) {
			rows = append(rows, fingerprint.StyleRow{
				Prop: id + " " + prop, Kind: "value",
				Official: official, OfficialN: rtPx(official),
				Mine: fmt.Sprintf("%v", mine), MineN: mine,
			})
		}
		addC := func(prop, official string, mine theme.Color) {
			rows = append(rows, fingerprint.StyleRow{
				Prop: id + " " + prop, Kind: "color",
				Official: official, OfficialN: rtColorVal(official),
				Mine: rtColorStr(mine), MineN: rtColorVal(rtColorStr(mine)),
			})
		}
		rootH, _ := root.Rect["h"].(float64)
		addN("root fontSize", root.Style["fontSize"], r.StarSize)
		row := fingerprint.StyleRow{
			Prop: id + " row h", Kind: "value",
			Official: fmt.Sprintf("%vpx", rootH), OfficialN: rtPx(fmt.Sprintf("%vpx", rootH)),
			Mine: fmt.Sprintf("%v", r.Height), MineN: r.Height,
		}
		if card.Card == rtSize {
			// large 官方 25.88=anticon inline line-box（25×1.035）——glyph 桌面
			// 整高 25，行盒语义挂账 DIFF-007 豁免。
			row.Exempt = "DIFF-007"
		}
		rows = append(rows, row)
		addC("color", root.Style["color"], r.StarColor)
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
