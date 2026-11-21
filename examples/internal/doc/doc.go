//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2024
//
//----------------------------------------

// Package doc is the standard kit component window framework
// (COMPONENT_DEV_MODE §1#4 窗组成五件; 布局结构参照 doc.Meta 模式):
//
//	Meta{
//	  What:  []string  何时使用/说明（是什么）
//	  Demos: []Demo    官方 demo 卡（Title 卡标题 = 用例分区名 / Note 一句说明 / Build 摆盘）
//	  API:   []APIRow  功能 API 全表（Name/Type/Default/Desc，行数 ≥ official.json API 数）
//	}
//
// 窗组成五件全走 AGENTS.md 白名单件：布局容器 + 当前组件 + 滚动视口 + 说明文本 +
// 功能 API 表格（真表格：表头底色加粗 + 1px 边框网格）。分区标题打锚
// （audit 用例分区同源定位），API 表打 "api-table" 锚。
package doc

import (
	"fmt"
	"strings"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/theme"
)

// APIRow is one functional API table row.
type APIRow struct {
	Name    string
	Type    string
	Default string
	Desc    string
}

// Demo is one official-demo card (Title = 用例分区名).
type Demo struct {
	Title string
	Note  string
	Build func(ctx kit.BuildContext) kit.Widget
}

// Meta is the standard component window descriptor.
type Meta struct {
	ID    string
	Title string
	What  []string
	Demos []Demo
	API   []APIRow
}

// column widths of the API table (logical px).
const (
	apiColName    = 180.0
	apiColType    = 250.0
	apiColDefault = 140.0
	apiColDesc    = 480.0
)

// Page renders the standard window: 说明卡 → demo 卡×N → 功能 API 表（真表格），
// 整页滚动视口。全部取色走 ctx.Theme()（换肤生效）。
func Page(meta Meta) kit.Widget {
	return kit.Stateless(func(ctx kit.BuildContext) kit.Widget {
		return kit.ScrollView(
			kit.Padding(kit.EdgeInsetsAll(24),
				kit.ColumnSpacing(22,
					whatSection(ctx, meta),
					demoSections(ctx, meta),
					apiSection(ctx, meta),
				)))
	})
}

// Sections returns the window's section titles in render order (audit 同源
// 铁律的对账源：spec.case.structure.sections 必须与本表一致)。
func Sections(meta Meta) []string {
	out := []string{"说明"}
	for _, d := range meta.Demos {
		out = append(out, d.Title)
	}
	out = append(out, "功能 API 表")
	return out
}

func whatSection(ctx kit.BuildContext, meta Meta) kit.Widget {
	t := ctx.Theme()
	lines := make([]kit.Widget, 0, len(meta.What))
	for _, w := range meta.What {
		lines = append(lines, kit.Text("· "+w, kit.TextSize(11), kit.TextColor(t.ColorText)))
	}
	return sectionCard(ctx, "what", "说明", "", func(kit.BuildContext) kit.Widget {
		return kit.ColumnSpacing(4, lines...)
	})
}

func demoSections(ctx kit.BuildContext, meta Meta) kit.Widget {
	cards := make([]kit.Widget, 0, len(meta.Demos))
	for i, d := range meta.Demos {
		cards = append(cards, sectionCard(ctx, sectionKey("demo", i), d.Title, d.Note, d.Build))
	}
	return kit.ColumnSpacing(22, cards...)
}

// sectionCard: 卡标题（=用例分区名）+ 一句说明 + 内容；标题打锚。
// sectionKey: 锚名 = 前缀+序号(顺序稳定) + slug 可读段(中文折叠为空则只有序号)。
func sectionKey(prefix string, i int) string { return fmt.Sprintf("%s-%d", prefix, i) }

func sectionCard(ctx kit.BuildContext, key, title, note string, content func(kit.BuildContext) kit.Widget) kit.Widget {
	t := ctx.Theme()
	head := []kit.Widget{kit.Text(title, kit.TextSize(13), kit.TextWeight(600), kit.TextColor(t.ColorTextHeading))}
	if note != "" {
		head = append(head, kit.Text(note, kit.TextSize(11), kit.TextColor(t.ColorTextSecondary)))
	}
	var body kit.Widget
	if content != nil {
		body = content(ctx)
	} else {
		body = kit.SizedBox(0, 0, nil)
	}
	return kit.TrackedRect("sec-"+key,
		kit.ColumnSpacing(6, append(head, body)...))
}

func apiSection(ctx kit.BuildContext, meta Meta) kit.Widget {
	t := ctx.Theme()
	return kit.TrackedRect("api-table",
		kit.ColumnSpacing(6,
			kit.Text("功能 API 表", kit.TextSize(13), kit.TextWeight(600), kit.TextColor(t.ColorTextHeading)),
			kit.Text("本组件功能 API 全表（逐行镜像 antd 6.5.1 官方 API；行数 = official.json API 数，audit L1 apiRows 断言数据源）。",
				kit.TextSize(11), kit.TextColor(t.ColorTextSecondary)),
			apiTable(ctx, meta.API),
		))
}

// apiTable renders a real table: header row (fill + bold) + bordered data
// rows — 全部白名单件（DecoratedBox 边框网格 + Row/Column + Text）。
func apiTable(ctx kit.BuildContext, rows []APIRow) kit.Widget {
	grid := make([]kit.Widget, 0, len(rows)+1)
	grid = append(grid, tableRow(ctx,
		[]string{"参数", "类型", "默认值", "说明"},
		true, false,
	))
	for i, r := range rows {
		def := r.Default
		if def == "" {
			def = "-"
		}
		grid = append(grid, tableRow(ctx,
			[]string{r.Name, r.Type, def, r.Desc},
			false, i == len(rows)-1,
		))
	}
	return kit.ColumnSpacing(0, grid...)
}

// tableRow 一行表格（border-collapse 语义：每格画 上+左，末行补下、末列补右
// ——相邻行共享一条行界线，不再叠成两条线，2026-11-21 用户报障修复）。
func tableRow(ctx kit.BuildContext, cells []string, header, lastRow bool) kit.Widget {
	t := ctx.Theme()
	widths := []float64{apiColName, apiColType, apiColDefault, apiColDesc}
	row := make([]kit.Widget, 0, len(cells))
	for i, c := range cells {
		bg := t.ColorBgContainer
		if header {
			bg = theme.Hex("#fafafa") // 表头底色(antd 表格 header 样式)
		}
		fg := t.ColorText
		if header || i == 0 {
			fg = t.ColorTextHeading
		}
		w := kit.TextWeight(400)
		if header {
			w = kit.TextWeight(600)
		}
		row = append(row, kit.SizedBox(widths[i], 0,
			kit.DecoratedBox(kit.PrimDecorSpec{
				// FixedW 钉住装饰盒宽度（否则 decor 收缩成文本宽小块，
				// 表格线只在文本周围碎裂——2026-11-21 修）
				FixedW:      widths[i],
				NoSides:     [4]bool{false, i != len(cells)-1, !lastRow, false}, // 上/右/下/左：右只有末列画
				Bg:          bg,
				Border:      t.ColorBorder,
				BorderWidth: t.LineWidth,
			}, kit.Padding(kit.EdgeInsets{Left: 8, Top: 5, Right: 8, Bottom: 5},
				kit.Text(c, kit.TextSize(11), kit.TextColor(fg), w)))))
	}
	return kit.RowSpacing(0, row...)
}

// slug kebab-cases a section title for anchor naming (兼容中英混排: 非字母数字
// 折叠为 -)。
func slug(s string) string {
	var b strings.Builder
	lastDash := true
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r + ('a' - 'A'))
			lastDash = false
		default:
			if !lastDash {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}
