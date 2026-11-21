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

// fp_restyle.go — 官方↔我方样式对账（DEV_MODE §10.1 计算样式层）：
// 官方 DOM 读数 JSON（spectools styletruth --component icon 产物，generic
// profile全数字）↔ 我方 ResolveIconSpec fact 面，按卡内序逐实例匹配后
// 数值 diff。官方侧无像素（§10.1）。
//
// 对账面：fontSize↔size / 单色 span color↔color / 双色主色 path fill↔color /
// 次要色 path fill↔IconSecondaryForMain（generate(primary)[0] 调色板链）。
// iconfont/scriptUrl 卡不入对账（离线 painter 非官方 CDN 字形，DIFF-001；
// 其解析链由 spec ICON-f/s 系列 fact 断言覆盖）。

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
	Tag   string `json:"tag"`
	Cls   string `json:"cls"`
	Rect  struct{ X, Y, W, H float64 } `json:"rect"`
	Style map[string]string          `json:"style"`
}

type officialCard struct {
	Card     string            `json:"card"`
	Elements []officialElement `json:"elements"`
}

type officialDoc struct {
	Cards []officialCard `json:"cards"`
}

// px1 parses the leading px value of a computed-style length.
func px1(s string) float64 {
	f := strings.Fields(s)
	if len(f) == 0 {
		return 0
	}
	v, _ := strconv.ParseFloat(strings.TrimSuffix(f[0], "px"), 64)
	return v
}

// colorNorm 归一化 rgb()/rgba()/#hex → "r,g,b,a"（255 整数通道）。
func colorNorm(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "#") {
		c := theme.Hex(s)
		return fmt.Sprintf("%d,%d,%d,%g", int(c.R*255+0.5), int(c.G*255+0.5), int(c.B*255+0.5), c.A)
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
	// 色值行用通道和做数值判据（CompareStyles 数值差；色串差异进 lines）。
	n := colorNorm(s)
	var sum float64
	for _, p := range strings.Split(n, ",") {
		v, _ := strconv.ParseFloat(p, 64)
		sum += v
	}
	return sum
}

// fpRestyle diffs official computed styles against our Resolve surface.
func fpRestyle(officialPath string) {
	raw, err := os.ReadFile(officialPath)
	if err != nil {
		fmt.Println(`{"pass":false,"fail":"official json missing"}`)
		os.Exit(2)
	}
	var doc officialDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		fmt.Println(`{"pass":false,"fail":"official json parse: ` + err.Error() + `"}`)
		os.Exit(2)
	}

	facts := namespacedFacts(theme.DefaultTokens())
	fixtures := iconFixtures()
	// 卡 → fixture 区间（build order 同源）
	cardRange := map[string][2]int{}
	for i, f := range fixtures {
		r, ok := cardRange[f.Card]
		if !ok {
			r = [2]int{i, i}
		}
		r[1] = i
		cardRange[f.Card] = r
	}

	var rows []fingerprint.StyleRow
	unmatched := 0
	for _, card := range doc.Cards {
		rng, ok := cardRange[card.Card]
		if !ok {
			continue // iconfont/scriptUrl/目录卡不入样式对账（DIFF-001）
		}
		// 卡内 .anticon 元素序 ↔ fixture 序（Icon component=XXX 渲染双层
		// 嵌套 span，矩形相同——按矩形去重，path 归属外层图标）。
		type iconPaths struct {
			rect  struct{ X, Y, W, H float64 }
			fills []string
		}
		var icons []officialElement
		var perIcon []iconPaths
		cur := -1
		sameRect := func(a, b struct{ X, Y, W, H float64 }) bool {
			return a.X == b.X && a.Y == b.Y && a.W == b.W && a.H == b.H
		}
		for _, e := range card.Elements {
			if e.Tag == "span" && strings.Contains(e.Cls, "anticon") {
				if cur >= 0 && sameRect(e.Rect, perIcon[cur].rect) {
					continue // 嵌套 wrapper，非新图标
				}
				cur++
				icons = append(icons, e)
				perIcon = append(perIcon, iconPaths{rect: e.Rect})
			} else if e.Tag == "path" && cur >= 0 {
				perIcon[cur].fills = append(perIcon[cur].fills, e.Style["fill"])
			}
		}
		for k, oe := range icons {
			fi := rng[0] + k
			if fi > rng[1] {
				unmatched++
				continue
			}
			id := fmt.Sprintf("icon#%d", fi)
			// fontSize ↔ size
			rows = append(rows, fingerprint.StyleRow{
				Prop: fmt.Sprintf("%s size", id), Kind: "value",
				Official: oe.Style["fontSize"], OfficialN: px1(oe.Style["fontSize"]),
				Mine: fmt.Sprintf("%v", factNum(facts, id, "size")), MineN: factNum(facts, id, "size"),
			})
			twoTone, _ := facts[id+".two_tone"].(bool)
			if twoTone && k < len(perIcon) && len(perIcon[k].fills) >= 2 {
				// 双色：首 path fill = 主色 ↔ resolve color；次 path fill =
				// 次要色 ↔ generate(primary)[0]（官方 IconBase 派生链）。
				primary := perIcon[k].fills[0]
				rows = append(rows, fingerprint.StyleRow{
					Prop: fmt.Sprintf("%s twotone.primary", id), Kind: "color",
					Official: primary, OfficialN: colorVal(primary),
					Mine: factColorStr(facts, id, "color"), MineN: colorVal(factColorStr(facts, id, "color")),
				})
				main := factColor(facts, id, "color")
				sec := kit.IconSecondaryForMain(main)
				secStr := fmt.Sprintf("rgb(%d,%d,%d)", int(sec.R*255+0.5), int(sec.G*255+0.5), int(sec.B*255+0.5))
				secondary := perIcon[k].fills[1]
				rows = append(rows, fingerprint.StyleRow{
					Prop: fmt.Sprintf("%s twotone.secondary", id), Kind: "color",
					Official: secondary, OfficialN: colorVal(secondary),
					Mine: secStr, MineN: colorVal(secStr),
				})
			} else {
				// 单色：span color ↔ resolve color（显式色实例；继承色实例
				// 官方页无全局 reset，body 默认黑≠theme colorText——继承语义
				// 由 spec fact:color=token:colorText 断言覆盖，此处只对显式色）。
				colorSet := fixtures[fi].Props.ColorSet
				if colorSet {
					rows = append(rows, fingerprint.StyleRow{
						Prop: fmt.Sprintf("%s color", id), Kind: "color",
						Official: oe.Style["color"], OfficialN: colorVal(oe.Style["color"]),
						Mine: factColorStr(facts, id, "color"), MineN: colorVal(factColorStr(facts, id, "color")),
					})
				}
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

func factNum(facts map[string]any, id, key string) float64 {
	v, _ := facts[id+"."+key].(float64)
	return v
}

func factColor(facts map[string]any, id, key string) theme.Color {
	v, _ := facts[id+"."+key].(theme.Color)
	return v
}

func factColorStr(facts map[string]any, id, key string) string {
	c := factColor(facts, id, key)
	return fmt.Sprintf("rgba(%d,%d,%d,%g)", int(c.R*255+0.5), int(c.G*255+0.5), int(c.B*255+0.5), c.A)
}