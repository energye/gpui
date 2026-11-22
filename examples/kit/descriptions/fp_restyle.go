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

// fp_restyle.go — 官方↔我方计算样式对账（.ant-descriptions 系 ↔
// ResolveDescriptions；_semantic/component-token/style-class/responsive 挂账）。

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
	byDemo := map[string][]descFixture{}
	for i, f := range descFixtures() {
		byDemo[f.Demo] = append(byDemo[f.Demo], descFixture{ID: fmt.Sprintf("desc#%d", i), Demo: f.Demo, Props: f.Props})
	}
	var rows []fingerprint.StyleRow
	unmatched := 0
	for _, card := range doc.Cards {
		list := byDemo[card.Card]
		// 官方 demo 卡内多个 descriptions root 段式结算（同序配对）。
		var title, label, content *officialElement
		settle := func() {
			defer func() { title, label, content = nil, nil, nil }()
			if title == nil && label == nil && content == nil {
				return
			}
			if len(list) == 0 {
				unmatched++
				return
			}
			f := list[0]
			list = list[1:]
			r := kit.ResolveDescriptions(seed, f.Props)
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
			labelColor := r.LabelColor
			if r.Bordered {
				labelColor = r.BorderedLabelColor
			}
			if title != nil {
				addN("title fontSize", title.Style["fontSize"], r.TitleFontSize)
				addC("title color", title.Style["color"], factColorStr(r.TitleColor))
			}
			if label != nil {
				addN("label fontSize", label.Style["fontSize"], r.FontSize)
				addC("label color", label.Style["color"], factColorStr(labelColor))
			}
			if content != nil {
				addN("content fontSize", content.Style["fontSize"], r.FontSize)
				addC("content color", content.Style["color"], factColorStr(r.ContentColor))
			}
		}
		for i := range card.Elements {
			e := &card.Elements[i]
			cls := e.Cls
			first := cls
			if j := strings.IndexByte(cls, ' '); j >= 0 {
				first = cls[:j]
			}
			if first == "ant-descriptions" {
				settle()
				continue
			}
			switch {
			case strings.Contains(cls, "ant-descriptions-title"):
				title = e
			case strings.Contains(cls, "ant-descriptions-item-label"):
				label = e
			case strings.Contains(cls, "ant-descriptions-item-content"):
				content = e
			}
		}
		settle()
		byDemo[card.Card] = list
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
