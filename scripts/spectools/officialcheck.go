//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package main

// officialcheck — 官方读数对账（CAPABILITY P1 机器门 v0，rect 尺寸层）。
//
// 用途：把 styletruth 生成的官方 DOM 读数（testdata/official_dom_<theme>.json，
// 浏览器 getBoundingClientRect 真值）与"我方声明值"逐条对账，输出 0 红/0 unmatched
// 判定。token 层由 `styletruth --tokens` + ui/theme 黄金值测试覆盖；本工具补
// **rect 尺寸层**（坐标跨引擎不可比，尺寸可比）。
//
// 映射：每组件一份 testdata/officialcheck_<theme>.json，逐条声明
//   {name, card(卡名子串,空=任意), cls_contains, dim(w|h), expect, tol}
// officialcheck 在官方读数里按 card+cls 找到元素、取其 rect 的 w/h，与我方 expect
// 比对；找不到元素=unmatched，超容差=red。expect 即我方断言/Resolve 值（已由组件
// facts/gates 自证）——本工具校验"官方真值 == 我方声明值"。
//
//	go run ./scripts/spectools officialcheck --component auto-complete --theme default

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type ocRect struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

type ocElem struct {
	Tag   string            `json:"tag"`
	Cls   string            `json:"cls"`
	Text  string            `json:"text"`
	Rect  *ocRect           `json:"rect"`
	Style map[string]string `json:"style"`
}

type ocCard struct {
	Card     string   `json:"card"`
	Elements []ocElem `json:"elements"`
}

type ocOfficial struct {
	Component string   `json:"component"`
	Theme     string   `json:"theme"`
	Cards     []ocCard `json:"cards"`
}

type ocCheck struct {
	Name        string  `json:"name"`
	Card        string  `json:"card"`
	ClsContains string  `json:"cls_contains"`
	Dim         string  `json:"dim"`
	// Expect 为既有"声明值"模式（官方==我方声明）；Anchor 模式缺省用它。
	Expect float64 `json:"expect"`
	Tol    float64 `json:"tol,omitempty"`
	// Anchor 模式：直接比"官方 vs 我方真窗 rect 读数"（--ours 文件）。
	// dim: w|h|dx|dy；dx/dy 需要 RefAnchor+RefClsContains（同卡）算间距。
	Anchor         string `json:"anchor,omitempty"`
	RefAnchor      string `json:"ref_anchor,omitempty"`
	RefClsContains string `json:"ref_cls_contains,omitempty"`
	// Text 精确锁定官方元素（同 cls 多实例时必需）；RefText 同理锁参考元素。
	Text    string `json:"text,omitempty"`
	RefText string `json:"ref_text,omitempty"`
	// Tag 按元素标签名精确锁定（同 cls 跨标签复用且 text 也撞时必需，如 carousel
	// 的 slick-active 同时出现在 slide(div) 与 dot(li) 上）。
	Tag string `json:"tag,omitempty"`
	// Prop 走 computed-style 层（如 paddingTop/borderRadius/backgroundColor），
	// 此时 Dim 忽略；ExpectText 非空时按字符串精确比对（颜色等），否则按 px 数值。
	Prop       string `json:"prop,omitempty"`
	ExpectText string `json:"expect_text,omitempty"`
}

type ocMap struct {
	Checks []ocCheck `json:"checks"`
}

func ocPx(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, "px")
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil
}

func cmdOfficialCheck(args []string) int {
	fs := flag.NewFlagSet("officialcheck", flag.ContinueOnError)
	component := fs.String("component", "", "component name (e.g. auto-complete)")
	theme := fs.String("theme", "default", "theme lane")
	dir := fs.String("dir", "examples/kit", "examples dir")
	oursPath := fs.String("ours", "", "我方 rect 读数文件（officialrect --dump-rects 产物）；Anchor 模式必需")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *component == "" {
		fmt.Fprintln(os.Stderr, "officialcheck: want --component <name>")
		return 2
	}
	ocDir := filepath.Join(*dir, *component, "testdata")
	offPath := filepath.Join(ocDir, "official_dom_"+*theme+".json")
	mapPath := filepath.Join(ocDir, "officialcheck_"+*theme+".json")

	raw, err := os.ReadFile(offPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "officialcheck: 官方读数缺失 %s（先 styletruth --component %s）\n", offPath, *component)
		return 1
	}
	var off ocOfficial
	if err := json.Unmarshal(raw, &off); err != nil {
		fmt.Fprintf(os.Stderr, "officialcheck: 解析官方读数失败: %v\n", err)
		return 1
	}
	mraw, err := os.ReadFile(mapPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "officialcheck: 映射缺失 %s（需为本组件声明 officialcheck checks）\n", mapPath)
		return 1
	}
	var m ocMap
	if err := json.Unmarshal(mraw, &m); err != nil {
		fmt.Fprintf(os.Stderr, "officialcheck: 解析映射失败: %v\n", err)
		return 1
	}

	ours := map[string]ocRect{}
	if *oursPath != "" {
		if raw, err := os.ReadFile(*oursPath); err == nil {
			var m map[string]ocRect
			if json.Unmarshal(raw, &m) == nil {
				ours = m
			}
		}
	}
	type row struct {
		Name         string  `json:"name"`
		Official     float64 `json:"official,omitempty"`
		OfficialText string  `json:"official_text,omitempty"`
		Expect       float64 `json:"expect,omitempty"`
		OK           bool    `json:"ok"`
		Unmatched    bool    `json:"unmatched,omitempty"`
	}
	var rows []row
	matched, unmatched, red := 0, 0, 0
	for _, c := range m.Checks {
		tol := c.Tol
		if tol <= 0 {
			tol = 0.5
		}
		found := false
		var val float64
		var foundText string
		for _, card := range off.Cards {
			if c.Card != "" && !strings.Contains(card.Card, c.Card) {
				continue
			}
			for _, e := range card.Elements {
				if e.Rect == nil || !strings.Contains(e.Cls, c.ClsContains) {
					continue
				}
				if c.Tag != "" && e.Tag != c.Tag {
					continue
				}
				if c.Text != "" && strings.TrimSpace(e.Text) != c.Text {
					continue
				}
				if c.Prop != "" {
					raw, ok := e.Style[c.Prop]
					if !ok {
						continue
					}
					if c.ExpectText != "" {
						if !strings.EqualFold(strings.TrimSpace(raw), c.ExpectText) {
							continue
						}
						foundText = raw
						found = true
						break
					}
					v, ok2 := ocPx(raw)
					if !ok2 {
						continue
					}
					val = v
					found = true
					break
				}
				switch c.Dim {
				case "w":
					val = e.Rect.W
				case "h":
					val = e.Rect.H
				case "dx", "dy":
					// 需要同卡参考元素。
					var ref *ocRect
					for _, re := range card.Elements {
						if re.Rect == nil || re.Cls != c.RefClsContains {
							continue
						}
						if c.RefText != "" && strings.TrimSpace(re.Text) != c.RefText {
							continue
						}
						ref = re.Rect
						break
					}
					if ref == nil {
						continue
					}
					if c.Dim == "dx" {
						val = e.Rect.X - ref.X
					} else {
						val = e.Rect.Y - ref.Y
					}
				default:
					continue
				}
				found = true
				break
			}
			if found {
				break
			}
		}
		if !found {
			unmatched++
			rows = append(rows, row{Name: c.Name, Unmatched: true})
			continue
		}
		if foundText != "" {
			matched++
			rows = append(rows, row{Name: c.Name, OfficialText: foundText, OK: true})
			continue
		}
		want := c.Expect
		if c.Anchor != "" {
			// Anchor 模式：期望值取我方真窗读数（官方 vs 我方直比）。
			a, ok2 := ours[c.Anchor]
			if !ok2 {
				unmatched++
				rows = append(rows, row{Name: c.Name, Unmatched: true})
				continue
			}
			switch c.Dim {
			case "w":
				want = a.W
			case "h":
				want = a.H
			case "dx", "dy":
				r, ok3 := ours[c.RefAnchor]
				if !ok3 {
					unmatched++
					rows = append(rows, row{Name: c.Name, Unmatched: true})
					continue
				}
				if c.Dim == "dx" {
					want = a.X - r.X
				} else {
					want = a.Y - r.Y
				}
			}
		}
		ok := math.Abs(val-want) <= tol
		if ok {
			matched++
		} else {
			red++
		}
		rows = append(rows, row{Name: c.Name, Official: val, Expect: want, OK: ok})
	}
	out := map[string]any{
		"component": off.Component,
		"theme":     off.Theme,
		"checked":   len(m.Checks),
		"matched":   matched,
		"unmatched": unmatched,
		"red":       red,
		"ok":        red == 0 && unmatched == 0,
		"rows":      rows,
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(b))
	if red != 0 || unmatched != 0 {
		return 1
	}
	return 0
}
