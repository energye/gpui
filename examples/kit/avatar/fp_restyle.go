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

// fp_restyle.go — 官方↔我方计算样式对账（.ant-avatar ↔ ResolveAvatar，
// basic/type/dynamic/responsive 四卡按序匹配；group 重叠布局另案）。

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
	byCard := map[string][]avatarFixture{}
	for _, f := range avatarFixtures() {
		byCard[f.Card] = append(byCard[f.Card], f)
	}
	var rows []fingerprint.StyleRow
	unmatched := 0
	for _, card := range doc.Cards {
		fx := byCard[card.Card]
		var avs []officialElement
		for _, e := range card.Elements {
			if strings.Contains(e.Cls, "ant-avatar") && !strings.Contains(e.Cls, "ant-avatar-group") &&
				!strings.Contains(e.Cls, "ant-avatar-image") {
				avs = append(avs, e) // src 图像形态挂账 DIFF-006 不入对账
			}
		}
		for k, oe := range avs {
			if k >= len(fx) {
				unmatched++
				continue
			}
			r := kit.ResolveAvatar(seed, fx[k].Props)
			id := fx[k].ID
			addN := func(prop, official string, mine float64) {
				rows = append(rows, fingerprint.StyleRow{
					Prop: id + " " + prop, Kind: "value",
					Official: official, OfficialN: px1(official),
					Mine: fmt.Sprintf("%v", mine), MineN: mine,
				})
			}
			addN("size", oe.Style["width"], r.Size)
			// 官方 circle borderRadius 计算值="50%"→按宽换算 px。
			rad := oe.Style["borderTopLeftRadius"]
			radPx := px1(rad)
			if strings.HasSuffix(strings.TrimSpace(rad), "%") {
				pct, _ := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(rad), "%"), 64)
				radPx = pct / 100 * px1(oe.Style["width"])
			}
			rows = append(rows, fingerprint.StyleRow{
				Prop: id + " borderRadius", Kind: "value",
				Official: rad, OfficialN: radPx,
				Mine: fmt.Sprintf("%v", r.Radius), MineN: r.Radius,
			})
			rows = append(rows, fingerprint.StyleRow{
				Prop: id + " backgroundColor", Kind: "color",
				Official: oe.Style["backgroundColor"], OfficialN: colorVal(oe.Style["backgroundColor"]),
				Mine: factColorStr(r.Bg), MineN: colorVal(factColorStr(r.Bg)),
			})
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
