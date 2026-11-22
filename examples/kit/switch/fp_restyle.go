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

// fp_restyle.go — 官方↔我方计算样式对账（.ant-switch 系 ↔ ResolveSwitch；
// style-class/_semantic/component-token 挂账不入对账）。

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

func px1(s string) float64 {
	f := strings.Fields(s)
	if len(f) == 0 {
		return 0
	}
	v, _ := strconv.ParseFloat(strings.TrimSuffix(f[0], "px"), 64)
	return v
}

func colorVal(s string) float64 {
	var sum float64
	for _, p := range strings.Split(colorNorm(s), ",") {
		v, _ := strconv.ParseFloat(p, 64)
		sum += v
	}
	return sum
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

func factColorStr(c theme.Color) string {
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
	byDemo := map[string][]swFixture{}
	for _, f := range swFixtures() {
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
		r := kit.ResolveSwitch(seed, f.Props)
		id := f.ID
		addN := func(prop, official string, mine float64) {
			rows = append(rows, fingerprint.StyleRow{
				Prop: id + " " + prop, Kind: "value",
				Official: official, OfficialN: px1(official),
				Mine: fmt.Sprintf("%v", mine), MineN: mine,
			})
		}
		addC := func(prop, official string, mine theme.Color) {
			rows = append(rows, fingerprint.StyleRow{
				Prop: id + " " + prop, Kind: "color",
				Official: official, OfficialN: colorVal(official),
				Mine: factColorStr(mine), MineN: colorVal(factColorStr(mine)),
			})
		}
		var root *struct {
			Tag   string            `json:"tag"`
			Cls   string            `json:"cls"`
			Rect  map[string]any    `json:"rect"`
			Style map[string]string `json:"style"`
		}
		var inner *struct {
			Tag   string            `json:"tag"`
			Cls   string            `json:"cls"`
			Rect  map[string]any    `json:"rect"`
			Style map[string]string `json:"style"`
		}
		var rowChecked *struct {
			Tag   string            `json:"tag"`
			Cls   string            `json:"cls"`
			Rect  map[string]any    `json:"rect"`
			Style map[string]string `json:"style"`
		}
		// 卡内多开关：只配对第一个 ant-switch 根（第二个根出现即停——
		// inner/row 归属同一开关；顺序无关对账）。
		for i := range card.Elements {
			e := &card.Elements[i]
			if root != nil && strings.HasPrefix(e.Cls, "ant-switch ") {
				break
			}
			switch {
			case strings.HasPrefix(e.Cls, "ant-switch "):
				root = e
			case e.Cls == "ant-switch-inner":
				inner = e
			case strings.HasPrefix(e.Cls, "ant-switch-inner-checked"):
				rowChecked = e
			}
		}
		if root == nil || inner == nil || rowChecked == nil {
			unmatched++
			continue
		}
		checkedFace := f.Props.Checked || (!f.Props.CheckedSet && f.Props.DefaultChecked)
		addC("root bg", root.Style["backgroundColor"], r.TrackBgChecked)
		addN("root height", root.Style["height"], r.Height)
		addN("root minWidth", root.Style["minWidth"], r.MinWidth)
		addN("inner padStart", inner.Style["paddingLeft"], r.MinMargin)
		addN("inner padEnd", inner.Style["paddingRight"], r.MaxMargin)
		addN("row fontSize", rowChecked.Style["fontSize"], r.TextFontSize)
		addN("row lineHeight", rowChecked.Style["lineHeight"], r.Height)
		addC("row color", rowChecked.Style["color"], r.TextColor)
		if !checkedFace {
			addC("root bg (unchecked)", root.Style["backgroundColor"], r.TrackBg)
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
