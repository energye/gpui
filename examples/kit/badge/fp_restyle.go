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

// fp_restyle.go — 官方↔我方计算样式对账：官方指示器元素（.ant-badge-count/
// .ant-badge-dot .ant-badge-status-dot）↔ ResolveBadge fact 面，按卡内序匹配。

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

func isIndicator(cls string) bool {
	return strings.Contains(cls, "ant-badge-count") ||
		strings.Contains(cls, "ant-badge-dot") ||
		strings.Contains(cls, "ant-badge-status-dot")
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
	byCard := map[string][]badgeFixture{}
	for _, f := range badgeFixtures() {
		byCard[f.Card] = append(byCard[f.Card], f)
	}

	var rows []fingerprint.StyleRow
	unmatched := 0
	for _, card := range doc.Cards {
		fx := byCard[card.Card]
		var inds []officialElement
		for _, e := range card.Elements {
			if isIndicator(e.Cls) {
				inds = append(inds, e)
			}
		}
		for k, oe := range inds {
			if k >= len(fx) {
				unmatched++
				continue
			}
			r := kit.ResolveBadge(seed, fx[k].Props)
			id := fx[k].ID
			add := func(prop, official, mine string) {
				rows = append(rows, fingerprint.StyleRow{
					Prop: id + " " + prop, Kind: "color",
					Official: official, OfficialN: colorVal(official),
					Mine: mine, MineN: colorVal(mine),
				})
			}
			addN := func(prop, official string, mine float64) {
				rows = append(rows, fingerprint.StyleRow{
					Prop: id + " " + prop, Kind: "value",
					Official: official, OfficialN: px1(official),
					Mine: fmt.Sprintf("%v", mine), MineN: mine,
				})
			}
			add("backgroundColor", oe.Style["backgroundColor"], factColorStr(r.Bg))
			switch {
			case strings.Contains(oe.Cls, "ant-badge-status-dot"):
				addN("statusSize", oe.Style["width"], r.StatusSize)
				add("backgroundColor", oe.Style["backgroundColor"], factColorStr(r.Bg))
			case strings.Contains(oe.Cls, "ant-badge-dot"):
				addN("dotSize", oe.Style["width"], r.DotSize)
			default:
				add("color", oe.Style["color"], factColorStr(r.TextColor))
				addN("fontSize", oe.Style["fontSize"], r.FontSize)
				addN("height", oe.Style["height"], r.IndicatorHeight)
				addN("borderRadius", oe.Style["borderTopLeftRadius"], r.Radius)
			}
		}
	}

	out, red, lines := fingerprint.CompareStyles(rows)
	rawOut, _ := json.Marshal(map[string]any{
		"pass": red == 0, "red": red, "rows": out,
		"lines": lines, "unmatched_official": unmatched,
	})
	fmt.Println(string(rawOut))
	if red > 0 {
		os.Exit(1)
	}
}
