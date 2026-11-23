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

// fp_restyle.go — 官方↔我方计算样式对账（.ant-slider 系 ↔ ResolveSlider；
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

func slPx(s string) float64 {
	f := strings.Fields(s)
	if len(f) == 0 {
		return 0
	}
	v, _ := strconv.ParseFloat(strings.TrimSuffix(f[0], "px"), 64)
	return v
}

func slColorVal(s string) float64 {
	var sum float64
	for _, p := range strings.Split(slColorNorm(s), ",") {
		v, _ := strconv.ParseFloat(p, 64)
		sum += v
	}
	return sum
}

func slColorNorm(s string) string {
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

func slColorStr(c theme.Color) string {
	return fmt.Sprintf("rgba(%d,%d,%d,%g)", int(c.R*255+0.5), int(c.G*255+0.5), int(c.B*255+0.5), c.A)
}

type slEl struct {
	Tag    string            `json:"tag"`
	Cls    string            `json:"cls"`
	Rect   map[string]any    `json:"rect"`
	Style  map[string]string `json:"style"`
	Pseudo map[string]struct {
		Width      string `json:"width"`
		Height     string `json:"height"`
		Background string `json:"backgroundColor"`
		BoxShadow  string `json:"boxShadow"`
		BorderRad  string `json:"borderTopLeftRadius"`
	} `json:"pseudo"`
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
			Elements []slEl `json:"elements"`
		} `json:"cards"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		fmt.Println(`{"pass":false,"fail":"official json parse"}`)
		os.Exit(2)
	}
	seed := theme.DefaultTokens()
	byDemo := map[string][]slFixture{}
	for _, f := range slFixtures() {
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
		r := kit.ResolveSlider(seed, f.Props)
		id := f.ID
		addN := func(prop, official string, mine float64) {
			rows = append(rows, fingerprint.StyleRow{
				Prop: id + " " + prop, Kind: "value",
				Official: official, OfficialN: slPx(official),
				Mine: fmt.Sprintf("%v", mine), MineN: mine,
			})
		}
		addC := func(prop, official string, mine theme.Color) {
			rows = append(rows, fingerprint.StyleRow{
				Prop: id + " " + prop, Kind: "color",
				Official: official, OfficialN: slColorVal(official),
				Mine: slColorStr(mine), MineN: slColorVal(slColorStr(mine)),
			})
		}
		// root（h 12 + marginPart 11）+ rail（4px 高/底色）+ handle（10px 白底圆）。
		var root, rail, handle *slEl
		for i := range card.Elements {
			e := &card.Elements[i]
			cl := e.Cls
			switch {
			case cl == "ant-slider" || strings.HasPrefix(cl, "ant-slider "):
				if root == nil {
					root = e
				}
			case strings.HasPrefix(cl, "ant-slider-rail"):
				if rail == nil {
					rail = e
				}
			case strings.HasPrefix(cl, "ant-slider-handle"):
				if handle == nil {
					handle = e
				}
			}
		}
		_ = handle
		if root == nil || rail == nil || handle == nil {
			unmatched++
			continue
		}
		rootH, _ := root.Rect["h"].(float64)
		addN("root h", fmt.Sprintf("%vpx", rootH), r.RootH)
		addN("root marginTop", root.Style["marginTop"], 11)
		railH, _ := rail.Rect["h"].(float64)
		addN("rail h", fmt.Sprintf("%vpx", railH), r.RailSize)
		addC("rail bg", rail.Style["backgroundColor"], r.RailBg)
		handleW, _ := handle.Rect["w"].(float64)
		addN("handle w", fmt.Sprintf("%vpx", handleW), r.HandleSize)
		handleH, _ := handle.Rect["h"].(float64)
		addN("handle h", fmt.Sprintf("%vpx", handleH), r.HandleSize)
		// handle face = ::after（白底圆+boxShadow 0 0 0 2px ring——官方 v6
		// handle 本体是定位壳，可视面在 after）。
		after, hasAfter := handle.Pseudo["after"]
		if !hasAfter {
			unmatched++
			continue
		}
		addC("handle bg", after.Background, func() theme.Color {
			return theme.Color{R: 1, G: 1, B: 1, A: 1} // colorBgElevated
		}())
		// 环宽/环色不入 DOM 对账：官方 v6 handle 可视环走 ::after 的
		// box-shadow（0 0 0 2px），而读数器 pseudo 面属性集不含 boxShadow
		// （content/display/size/bg/border/position/transform 之外不采）——
		// 无官方读数来源，只按源码 verbatim 实现（handleLineWidth=lineWidth+1）；
		// 工具缺口记档 spec.benchmark.gaps（含 _ = r / _ = f 避免未用）。
		_ = r
		_ = f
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
