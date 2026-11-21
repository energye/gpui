//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// fp_restyle.go — 官方↔我方样式对账（DEV_MODE §10.1 四层数字 diff 之
// 计算样式层/布局层）：官方 DOM 读数 JSON（read_divider.mjs 产物，全数字）
// ↔ 我方 ResolveDivider fact 面，四元组（orientation×dashed×plain×text）
// 逐实例匹配后数值 diff。官方侧无像素（§10.1）。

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

// officialDivider is one entry of read_divider.mjs output.
type officialDivider struct {
	Cls  string `json:"cls"`
	Text string `json:"text"`
	Rect struct {
		X, Y, W, H float64
	} `json:"rect"`
	Style struct {
		BorderTopWidth string `json:"borderTopWidth"`
		BorderStyle    string `json:"borderStyle"`
		BorderTopColor string `json:"borderTopColor"`
		MarginBlock    string `json:"marginBlock"`
		Orientation    string `json:"orientation"`
		Dashed         bool   `json:"dashed"`
		Plain          bool   `json:"plain"`
	} `json:"style"`
	Title *struct {
		Text       string `json:"text"`
		FontSize   string `json:"fontSize"`
		FontWeight string `json:"fontWeight"`
		Color      string `json:"color"`
	} `json:"title"`
	Pseudo struct {
		BorderTopWidth string `json:"borderTopWidth"`
		BorderStyle    string `json:"borderStyle"`
		BorderTopColor string `json:"borderTopColor"`
		Background     string `json:"background"`
		Height         string `json:"height"`
	} `json:"pseudo"`
}

type officialDoc struct {
	Dividers []officialDivider `json:"dividers"`
	Titles   []struct {
		Text  string                       `json:"text"`
		Rect  struct{ X, Y, W, H float64 } `json:"rect"`
		Style struct {
			FontSize   string `json:"fontSize"`
			FontWeight string `json:"fontWeight"`
			Color      string `json:"color"`
		} `json:"style"`
	} `json:"titles"`
	Body struct {
		Bg       string `json:"bg"`
		Color    string `json:"color"`
		FontSize string `json:"fontSize"`
	} `json:"body"`
}

// px1 parses the leading px value of a computed-style length ("16px 16px" → 16).
func px1(s string) float64 {
	f := strings.Fields(s)
	if len(f) == 0 {
		return 0
	}
	v, _ := strconv.ParseFloat(strings.TrimSuffix(f[0], "px"), 64)
	return v
}

// matchKey identifies one divider by its semantic quad (对齐键).
func matchKey(orientation string, dashed, plain bool, text string) string {
	return fmt.Sprintf("%s|%t|%t|%s", orientation, dashed, plain, strings.TrimSpace(text))
}

// fpRestyle diffs official computed styles against our Resolve surface.
// 官方 JSON 由 browserbase 读数器产出；报告全数字。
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

	// 我方 fact 面（组件公开 API 读数，纯计算无需真窗）
	facts := namespacedFacts(theme.DefaultTokens())

	// 我方 fixtures 四元组索引
	type mine struct {
		id     string
		orient string
		dashed bool
		plain  bool
		text   string
	}
	var mineList []mine
	for i, f := range dividerFixtures() {
		orient := "horizontal"
		if f.Props.Vertical || f.Props.Orientation == kit.DividerVertical {
			orient = "vertical"
		}
		dashed := f.Props.Dashed || f.Props.Variant == kit.DividerDashed
		mineList = append(mineList, mine{
			id:     fmt.Sprintf("divider#%d", i),
			orient: orient,
			dashed: dashed,
			plain:  f.Props.Plain,
			text:   f.Props.Children,
		})
	}
	mineByKey := map[string][]mine{}
	for _, m := range mineList {
		k := matchKey(m.orient, m.dashed, m.plain, m.text)
		mineByKey[k] = append(mineByKey[k], m)
	}

	var rows []fingerprint.StyleRow
	unmatched := 0
	for i, od := range doc.Dividers {
		k := matchKey(od.Style.Orientation, od.Style.Dashed, od.Style.Plain, od.Text)
		list := mineByKey[k]
		if len(list) == 0 {
			unmatched++
			continue
		}
		m := list[0]
		mineByKey[k] = list[1:]
		isVertical := od.Style.Orientation == "vertical"
		hasText := od.Text != ""
		if hasText {
			// 带文本 horizontal：官方线在 rail 伪元素深层（元素与首层
			// 伪元素 computed 均读不到），线行跳过——线语义（1px/
			// colorSplit/dashed）由 spec fact 断言覆盖；待读数器迭代。
			// 标题度量并入本实例（一对一，消跨 demo 重名）。
			if t := od.Title; t != nil {
				rows = append(rows, fingerprint.StyleRow{
					Prop: fmt.Sprintf("#%d title.fontSize", i), Kind: "value",
					Official: t.FontSize, OfficialN: px1(t.FontSize),
					Mine:  fmt.Sprintf("%v", factNum(facts, m.id, "title.fontSize")),
					MineN: factNum(facts, m.id, "title.fontSize"),
				})
				rows = append(rows, fingerprint.StyleRow{
					Prop: fmt.Sprintf("#%d title.weight", i), Kind: "value",
					Official: t.FontWeight, OfficialN: px1(t.FontWeight),
					Mine:  fmt.Sprintf("%v", factNum(facts, m.id, "title.weight")),
					MineN: factNum(facts, m.id, "title.weight"),
				})
				rows = append(rows, fingerprint.StyleRow{
					Prop: fmt.Sprintf("#%d title.color", i), Kind: "color",
					Official: t.Color, OfficialN: 0,
					Mine: factRaw(facts, m.id, "title.color"), MineN: 0,
				})
			}
			rows = append(rows, fingerprint.StyleRow{
				Prop: fmt.Sprintf("#%d root.margin_block", i), Kind: "value",
				Official: od.Style.MarginBlock, OfficialN: px1(od.Style.MarginBlock),
				Mine:  fmt.Sprintf("%v", factNum(facts, m.id, "root.margin_block")),
				MineN: factNum(facts, m.id, "root.margin_block"),
			})
			continue
		}
		if isVertical {
			// 垂直线=伪元素 background（元素 border/bg 均空）——对账伪元素
			// 高度 ↔ vertical.height（官方 0.9em=12.59px@14；Styles 覆盖=60px）
			rows = append(rows, fingerprint.StyleRow{
				Prop: fmt.Sprintf("#%d vertical.height", i), Kind: "value",
				Official: od.Pseudo.Height, OfficialN: px1(od.Pseudo.Height),
				Mine:  fmt.Sprintf("%v", factNum(facts, m.id, "vertical.height")),
				MineN: factNum(facts, m.id, "vertical.height"),
			})
			continue
		}
		// 无文本 horizontal：线在元素 border 上（直读对账）
		rows = append(rows, fingerprint.StyleRow{
			Prop:      fmt.Sprintf("#%d line.thickness", i),
			Kind:      "value",
			Official:  od.Style.BorderTopWidth,
			OfficialN: px1(od.Style.BorderTopWidth),
			Mine:      fmt.Sprintf("%v", factNum(facts, m.id, "line.thickness")),
			MineN:     factNum(facts, m.id, "line.thickness"),
		})
		// 线色
		rows = append(rows, fingerprint.StyleRow{
			Prop:      fmt.Sprintf("#%d line.color", i),
			Kind:      "color",
			Official:  od.Style.BorderTopColor,
			OfficialN: 0,
			Mine:      factRaw(facts, m.id, "line.color"),
			MineN:     0,
		})
		// 线型
		rows = append(rows, fingerprint.StyleRow{
			Prop:      fmt.Sprintf("#%d line.pattern", i),
			Kind:      "value",
			Official:  od.Style.BorderStyle,
			OfficialN: 0,
			Mine:      factRaw(facts, m.id, "line.pattern"),
			MineN:     0,
		})
		// 间距（marginBlock 首值 ↔ margin_block）
		rows = append(rows, fingerprint.StyleRow{
			Prop:      fmt.Sprintf("#%d root.margin_block", i),
			Kind:      "value",
			Official:  od.Style.MarginBlock,
			OfficialN: px1(od.Style.MarginBlock),
			Mine:      fmt.Sprintf("%v", factNum(facts, m.id, "root.margin_block")),
			MineN:     factNum(facts, m.id, "root.margin_block"),
		})
	}

	// 已知语义差异挂账（C10：DIFF 态必须挂 DIFF-x；豁免行进报告不红）
	for i := range rows {
		r := &rows[i]
		if strings.HasPrefix(r.Prop, "#26 ") && strings.HasSuffix(r.Prop, "title.color") {
			r.Exempt = "DIFF-013"
		}
		if strings.HasSuffix(r.Prop, "root.margin_block") {
			// component-token 卡（divider#28..32）：官方 demo 经 ConfigProvider
			// token margin=24，桌面 Styles 等价映射未含 margin token——F6 接入后收口
			id := strings.TrimSuffix(strings.TrimPrefix(r.Prop, "#"), " root.margin_block")
			if n, e := strconv.Atoi(id); e == nil && n >= 28 && n <= 32 {
				r.Exempt = "DIFF-014"
			}
		}
	}
	out, red, lines := fingerprint.CompareStyles(rows)
	rawOut, _ := json.Marshal(map[string]any{
		"pass": red == 0, "red": red, "rows": out,
		"lines": lines, "official_dividers": len(doc.Dividers),
		"unmatched_official": unmatched,
	})
	fmt.Println(string(rawOut))
	if red > 0 {
		os.Exit(1)
	}
}

// factNum / factRaw pull numeric / raw values from the namespaced facts map.
func factNum(facts map[string]any, id, key string) float64 {
	v, ok := facts[id+"."+key]
	if !ok {
		return 0
	}
	switch x := v.(type) {
	case float64:
		return x
	case int:
		return float64(x)
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSuffix(x, "px"), 64)
		return f
	}
	return 0
}

func factRaw(facts map[string]any, id, key string) string {
	v, ok := facts[id+"."+key]
	if !ok {
		return ""
	}
	if c, ok := v.(theme.Color); ok {
		return fmt.Sprintf("rgba(%d, %d, %d, %g)", int(c.R*255+0.5), int(c.G*255+0.5), int(c.B*255+0.5), c.A)
	}
	return fmt.Sprintf("%v", v)
}
