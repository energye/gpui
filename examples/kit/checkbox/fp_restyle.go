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

// fp_restyle.go — 官方↔我方计算样式对账（.ant-checkbox 系 ↔ ResolveCheckbox；
// style-class/_semantic/debug/custom-line-width 挂账不入对账）。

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

func px1c(s string) float64 {
	f := strings.Fields(s)
	if len(f) == 0 {
		return 0
	}
	v, _ := strconv.ParseFloat(strings.TrimSuffix(f[0], "px"), 64)
	return v
}

func colorValc(s string) float64 {
	var sum float64
	for _, p := range strings.Split(colorNormc(s), ",") {
		v, _ := strconv.ParseFloat(p, 64)
		sum += v
	}
	return sum
}

func colorNormc(s string) string {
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

func factColorStrc(c theme.Color) string {
	return fmt.Sprintf("rgba(%d,%d,%d,%g)", int(c.R*255+0.5), int(c.G*255+0.5), int(c.B*255+0.5), c.A)
}

type cbElement struct {
	Tag    string            `json:"tag"`
	Cls    string            `json:"cls"`
	Rect   map[string]any    `json:"rect"`
	Style  map[string]string `json:"style"`
	Pseudo map[string]struct {
		Width       string `json:"width"`
		Height      string `json:"height"`
		BorderTopW  string `json:"borderTopWidth"`
		BorderBotW  string `json:"borderBottomWidth"`
		BorderLeftW string `json:"borderLeftWidth"`
		Background  string `json:"backgroundColor"`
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
			Card     string      `json:"card"`
			Elements []cbElement `json:"elements"`
		} `json:"cards"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		fmt.Println(`{"pass":false,"fail":"official json parse"}`)
		os.Exit(2)
	}
	seed := theme.DefaultTokens()
	byDemo := map[string][]cbFixture{}
	for _, f := range cbFixtures() {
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
		// 组卡取组内第一选项的盒面；单框卡直接用 props。
		p := f.Props
		if f.Group != nil && len(f.Group.Options) > 0 {
			o := f.Group.Options[0]
			if o.Label == "" {
				o.Label = o.Value
			}
			checkedIn := false
			def := f.Group.DefaultCheckedValues
			vals := f.Group.Value
			src := def
			if f.Group.ValueSet {
				src = vals
			}
			for _, v := range src {
				if v == o.Value {
					checkedIn = true
				}
			}
			p = kit.CheckboxProps{Label: o.Label, Checked: checkedIn, CheckedSet: true,
				Disabled: f.Group.Disabled}
		}
		r := kit.ResolveCheckbox(seed, p)
		id := f.ID
		addN := func(prop, official string, mine float64) {
			rows = append(rows, fingerprint.StyleRow{
				Prop: id + " " + prop, Kind: "value",
				Official: official, OfficialN: px1c(official),
				Mine: fmt.Sprintf("%v", mine), MineN: mine,
			})
		}
		addC := func(prop, official string, mine theme.Color) {
			rows = append(rows, fingerprint.StyleRow{
				Prop: id + " " + prop, Kind: "color",
				Official: official, OfficialN: colorValc(official),
				Mine: factColorStrc(mine), MineN: colorValc(factColorStrc(mine)),
			})
		}
		var box *cbElement
		// 卡内多框：只配对第一个 ant-checkbox 盒（第二个根出现即停）。
		for i := range card.Elements {
			e := &card.Elements[i]
			cl := e.Cls
			if strings.HasPrefix(cl, "ant-checkbox ") || cl == "ant-checkbox" ||
				strings.HasPrefix(cl, "ant-checkbox-checked") || strings.HasPrefix(cl, "ant-checkbox-indeterminate") ||
				strings.HasPrefix(cl, "ant-checkbox-disabled") {
				box = e
				break
			}
		}
		if box == nil {
			unmatched++
			continue
		}
		rectW, _ := box.Rect["w"].(float64)
		rectH, _ := box.Rect["h"].(float64)
		addN("box w", fmt.Sprintf("%vpx", rectW), r.Size)
		addN("box h", fmt.Sprintf("%vpx", rectH), r.Size)
		addN("radius", box.Style["borderTopLeftRadius"], r.Radius)
		borderCol := r.BoxBorder
		if p.Checked && !p.Indeterminate {
			// 已选盒边框=primary（官方 -checked border colorPrimary）。
			borderCol = r.BoxBgChecked
		}
		addC("border", box.Style["borderTopColor"], borderCol)
		addN("border width", box.Style["borderTopWidth"], r.LineWidth)
		bg := r.BoxBg
		if p.Checked {
			bg = r.BoxBgChecked
		} else if p.Disabled {
			bg = r.BoxBgDisabled
		}
		addC("bg", box.Style["backgroundColor"], bg)
		if a, ok := box.Pseudo["after"]; ok {
			if p.Indeterminate {
				addN("ind square w", a.Width, r.IndeterminateSize)
				addN("ind square h", a.Height, r.IndeterminateSize)
			} else if p.Checked {
				addN("check w", a.Width, float64(5)/14*r.Size)
				addN("check h", a.Height, float64(8)/14*r.Size)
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
