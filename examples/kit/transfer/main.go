//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Transfer 示例窗：doc 标准窗 + 10 官方 demo 卡（tree-transfer 挂 DIFF）+ 审计接线。
//
//	go run ./examples/kit/transfer [-spec-auto|--audit|-fp baseline|check] [-theme ...]

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/energye/gpui/examples/internal/doc"
	_ "github.com/energye/gpui/render/gpu"
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
	"github.com/energye/gpui/uitest/fingerprint"
)

const windowW, windowH = 1200, 800

const (
	trBasic      = "基本"
	trSearch     = "搜索"
	trActions    = "自定义操作"
	trCustomItem = "自定义渲染"
	trAllLabels  = "自定义全选文案"
	trOneWay     = "单向"
	trStatus     = "校验状态"
	trAdvanced   = "高级"
	trLarge      = "大数据"
	trTree       = "树穿梭"
	trTable      = "表格穿梭"
)

var (
	trCtl          = map[string]*kit.TransferController{}
	trScrollDir    string
	trScrollOffset float64
)

func trProps(id string) kit.TransferProps {
	p := kit.DefaultTransferProps()
	p.TrackID = "tr-" + id
	c := &kit.TransferController{}
	trCtl[id] = c
	p.Controller = c
	return p
}

func trData(n int) []kit.TransferItem {
	out := make([]kit.TransferItem, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, kit.TransferItem{Key: fmt.Sprint(i + 1), Title: fmt.Sprintf("content%d", i+1), Description: fmt.Sprintf("description of content %d", i+1)})
	}
	return out
}

func trTargetsOver10() []string {
	var out []string
	for i := 11; i <= 20; i++ {
		out = append(out, fmt.Sprint(i))
	}
	return out
}

type trDemoDef struct {
	ID, Title, Note string
	Build           func(ctx kit.BuildContext) kit.Widget
}

func trDemos() []trDemoDef {
	return []trDemoDef{
		{ID: "basic", Title: trBasic, Note: "官方 basic：20 项，右栏默认 11-20。", Build: func(ctx kit.BuildContext) kit.Widget {
			p := trProps("basic")
			p.DataSource = trData(20)
			p.DefaultTargetKeys = trTargetsOver10()
			p.Titles = [2]string{"Source", "Target"}
			return kit.TrackedRect("tr-basic", kit.Transfer(p))
		}},
		{ID: "search", Title: trSearch, Note: "官方 search：两侧搜索按 description 过滤。", Build: func(ctx kit.BuildContext) kit.Widget {
			p := trProps("search")
			p.DataSource = trData(20)
			p.DefaultTargetKeys = trTargetsOver10()
			p.ShowSearch = true
			p.FilterOption = func(q string, it kit.TransferItem, dir string) bool {
				return it.Description != "" && len(q) > 0 && (len(it.Description) >= len(q)) && (indexOfFold(it.Description, q) >= 0)
			}
			return kit.TrackedRect("tr-search", kit.Transfer(p))
		}},
		{ID: "actions", Title: trActions, Note: "官方 actions：自定义操作按钮文案。", Build: func(ctx kit.BuildContext) kit.Widget {
			p := trProps("actions")
			p.DataSource = trData(10)
			p.DefaultTargetKeys = []string{"8", "9", "10"}
			p.Actions = []string{"to right", "to left"}
			return kit.TrackedRect("tr-actions", kit.Transfer(p))
		}},
		{ID: "custom-item", Title: trCustomItem, Note: "官方 custom-item：标题+描述两行渲染。", Build: func(ctx kit.BuildContext) kit.Widget {
			p := trProps("custom-item")
			p.DataSource = trData(10)
			p.DefaultTargetKeys = []string{"8", "9", "10"}
			seed := ctx.Theme()
			p.Render = func(it kit.TransferItem) kit.Widget {
				return kit.ColumnMin(
					kit.Text(it.Title, kit.TextSize(seed.FontSize), kit.TextColor(seed.ColorText)),
					kit.Text(it.Description, kit.TextSize(seed.FontSizeSM), kit.TextColor(seed.ColorTextDescription)))
			}
			return kit.TrackedRect("tr-custom-item", kit.Transfer(p))
		}},
		{ID: "custom-select-all-labels", Title: trAllLabels, Note: "官方 custom-select-all-labels：全选文案自定义。", Build: func(ctx kit.BuildContext) kit.Widget {
			p := trProps("custom-select-all-labels")
			p.DataSource = trData(10)
			p.DefaultTargetKeys = []string{"8", "9", "10"}
			p.SelectAllLabels = [2]string{"全选左侧", "全选右侧"}
			p.SelectionsIcon = kit.TrackedRect("tr-custom-select-all-labels.icon", kit.Text("v", kit.TextSize(14)))
			return kit.TrackedRect("tr-custom-select-all-labels", kit.Transfer(p))
		}},
		{ID: "oneWay", Title: trOneWay, Note: "官方 oneWay：仅左→右，无回退按钮。", Build: func(ctx kit.BuildContext) kit.Widget {
			p := trProps("oneWay")
			p.DataSource = trData(10)
			p.DefaultTargetKeys = []string{"8", "9", "10"}
			p.OneWay = true
			return kit.TrackedRect("tr-oneWay", kit.Transfer(p))
		}},
		{ID: "status", Title: trStatus, Note: "官方 status：error / warning 面板边框。", Build: func(ctx kit.BuildContext) kit.Widget {
			errP := trProps("status-error")
			errP.DataSource = trData(6)
			errP.Status = "error"
			warnP := trProps("status-warning")
			warnP.DataSource = trData(6)
			warnP.Status = "warning"
			warnP.ShowSearch = true
			return kit.TrackedRect("tr-status", kit.ColumnSpacing(16,
				kit.Transfer(errP), kit.Transfer(warnP)))
		}},
		{ID: "advanced", Title: trAdvanced, Note: "官方 advanced：分页 + 底部自定义刷新。", Build: func(ctx kit.BuildContext) kit.Widget {
			p := trProps("advanced")
			p.DataSource = trData(20)
			p.DefaultTargetKeys = trTargetsOver10()
			p.ShowSearch = true
			p.Pagination = true
			p.PageSize = 10
			p.Titles = [2]string{"Source", "Target"}
			p.Footer = func(dir string) kit.Widget {
				if dir == "left" {
					return kit.Padding(kit.EdgeInsetsAll(8), kit.Button(kit.ButtonProps{Title: "Reload left", Size: kit.ButtonSizeSmall, Variant: kit.ButtonVariantOutlined}))
				}
				return kit.Padding(kit.EdgeInsetsAll(8), kit.Button(kit.ButtonProps{Title: "Reload right", Size: kit.ButtonSizeSmall, Variant: kit.ButtonVariantOutlined}))
			}
			return kit.TrackedRect("tr-advanced", kit.Transfer(p))
		}},
		{ID: "large-data", Title: trLarge, Note: "官方 large-data：1000 项虚拟滚动。", Build: func(ctx kit.BuildContext) kit.Widget {
			p := trProps("large-data")
			p.DataSource = trData(1000)
			p.DefaultTargetKeys = trTargetsOver10()
			p.Titles = [2]string{"Source", "Target"}
			p.OnScroll = func(dir string, offset float64) { trScrollDir, trScrollOffset = dir, offset }
			return kit.TrackedRect("tr-large-data", kit.Transfer(p))
		}},
		{ID: "tree-transfer", Title: trTree, Note: "官方 tree-transfer：PanelRender 左侧复用 Tree，树形勾选映射。", Build: func(ctx kit.BuildContext) kit.Widget {
			p := trProps("tree-transfer")
			p.DataSource = trTreeItems()
			p.Width = 900
			p.ShowSelectAll = boolFalse()
			p.Titles = [2]string{"Tree Source", "Target"}
			p.PanelRender = func(ps kit.TransferPanelState) kit.Widget {
				if ps.Direction == "left" {
					target := map[string]bool{}
					if c := trCtl["tree-transfer"]; c != nil {
						for _, k := range c.TargetKeys() {
							target[k] = true
						}
					}
					nodes := trTreeNodes(target)
					checked := append([]string{}, ps.Selected...)
					for k := range target {
						checked = append(checked, k)
					}
					tp := kit.DefaultTreeProps()
					tp.TreeData = nodes
					tp.Width = 390
					tp.Checkable = true
					tp.CheckStrictly = true
					tp.DefaultExpandAll = true
					tp.CheckedKeysSet = true
					tp.CheckedKeys = checked
					tp.OnCheck = func(keys []string) {
						prev := map[string]bool{}
						for _, k := range ps.Selected {
							prev[k] = true
						}
						next := map[string]bool{}
						for _, k := range keys {
							next[k] = true
						}
						for k := range prev {
							if !next[k] {
								ps.OnItemSelect(k, false)
							}
						}
						for k := range next {
							if !prev[k] {
								ps.OnItemSelect(k, true)
							}
						}
					}
					return kit.Tree(tp)
				}
				var rows []kit.Widget
				for _, it := range ps.Items {
					it := it
					checked := trContains(ps.Selected, it.Key)
					rows = append(rows, kit.GestureBox(kit.RowMin(
						kit.Checkbox(kit.CheckboxProps{Checked: checked, CheckedSet: true, OnChange: func(v bool) { ps.OnItemSelect(it.Key, v) }}),
						kit.SizedBox(8, 0, nil),
						kit.Text(it.Title, kit.TextSize(14)),
					), kit.GestureProps{OnTap: func() { ps.OnItemSelect(it.Key, !checked) }}))
				}
				return kit.ColumnSpacing(4, rows...)
			}
			return kit.TrackedRect("tr-tree-transfer", kit.Transfer(p))
		}},
		{ID: "table-transfer", Title: trTable, Note: "官方 table-transfer：PanelRender 复用 Table。", Build: func(ctx kit.BuildContext) kit.Widget {
			p := trProps("table-transfer")
			p.DataSource = trData(20)
			p.DefaultTargetKeys = trTargetsOver10()
			p.Width = 900
			p.PanelRender = func(ps kit.TransferPanelState) kit.Widget {
				tp := kit.DefaultTableProps()
				nameTitle := "Name"
				if ps.Direction == "right" {
					nameTitle = "Name (target)"
				}
				tp.Width = 400
				tp.Size = "middle"
				tp.Scroll.Y = 140
				tp.Columns = []kit.TableColumn{
					{Key: "title", Title: nameTitle, DataIndex: "title", Width: 180},
					{Key: "tag", Title: "Tag", DataIndex: "tag", Width: 100, Align: "center"},
				}
				var rows []map[string]any
				for _, it := range ps.Items {
					rows = append(rows, map[string]any{"key": it.Key, "title": it.Title, "tag": trTagOf(it.Key)})
				}
				tp.Rows = rows
				tp.OnRow = func(row map[string]any, _ int) kit.TableRowHandlers {
					key := fmt.Sprint(row["key"])
					return kit.TableRowHandlers{OnClick: func() {
						selected := false
						for _, k := range ps.Selected {
							if k == key {
								selected = true
							}
						}
						ps.OnItemSelect(key, !selected)
					}}
				}
				tp.RowSelection = &kit.TableRowSelection{
					Type: "checkbox", SelectedRowKeysSet: true, SelectedRowKeys: ps.Selected,
					OnChange: func(keys []string, _ []map[string]any) { ps.OnItemSelectAll(keys, true) },
				}
				return kit.Table(tp)
			}
			return kit.TrackedRect("tr-table-transfer", kit.Transfer(p))
		}},
	}
}

func boolFalse() *bool { v := false; return &v }

func trContains(keys []string, key string) bool {
	for _, k := range keys {
		if k == key {
			return true
		}
	}
	return false
}

func trTreeNodes(target map[string]bool) []kit.TreeNode {
	nodes := []kit.TreeNode{
		{Key: "0-0", Title: "0-0"},
		{Key: "0-1", Title: "0-1", Children: []kit.TreeNode{{Key: "0-1-0", Title: "0-1-0"}, {Key: "0-1-1", Title: "0-1-1"}}},
		{Key: "0-2", Title: "0-2"},
		{Key: "0-3", Title: "0-3"},
		{Key: "0-4", Title: "0-4"},
	}
	var mark func([]kit.TreeNode) []kit.TreeNode
	mark = func(in []kit.TreeNode) []kit.TreeNode {
		out := make([]kit.TreeNode, len(in))
		for i, n := range in {
			n.Disabled = target[n.Key]
			n.Children = mark(n.Children)
			out[i] = n
		}
		return out
	}
	return mark(nodes)
}

func trTreeItems() []kit.TransferItem {
	var out []kit.TransferItem
	var walk func(nodes []kit.TreeNode)
	walk = func(nodes []kit.TreeNode) {
		for _, n := range nodes {
			out = append(out, kit.TransferItem{Key: n.Key, Title: n.Title})
			walk(n.Children)
		}
	}
	walk(trTreeNodes(nil))
	return out
}

func trTagOf(key string) string {
	n := 0
	for _, r := range key {
		n += int(r)
	}
	return []string{"cat", "dog", "bird"}[n%3]
}

func indexOfFold(s, sub string) int {
	ls, lq := []rune(s), []rune(sub)
	for i := 0; i+len(lq) <= len(ls); i++ {
		ok := true
		for j := range lq {
			a, b := ls[i+j], lq[j]
			if a >= 'A' && a <= 'Z' {
				a += 'a' - 'A'
			}
			if b >= 'A' && b <= 'Z' {
				b += 'a' - 'A'
			}
			if a != b {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for id, c := range trCtl {
		out["tr."+id+".left"] = c.LeftCount()
		out["tr."+id+".right"] = c.RightCount()
		out["tr."+id+".selected"] = len(c.SelectedKeys())
		out["tr."+id+".moved"] = c.MoveCount()
		out["tr."+id+".mounted"] = c.MountedRows("left")
	}
	out["tr.scroll_dir"] = trScrollDir
	out["tr.scroll_offset"] = trScrollOffset
	out["tr.scroll_moved"] = trScrollOffset != 0
	return out
}

type headlessController struct{ tokens theme.Tokens }

func (c headlessController) Facts() map[string]any            { return namespacedFacts(c.tokens) }
func (c headlessController) ScrollY() float64                 { return 0 }
func (c headlessController) InjectPointer(input.PointerEvent) {}
func (c headlessController) InjectKey(input.KeyEvent)         {}

type realController struct {
	win    *kit.Window
	tokens theme.Tokens
}

func (c realController) Facts() map[string]any               { return namespacedFacts(c.tokens) }
func (c realController) ScrollY() float64                    { return c.win.PageScrollY() }
func (c realController) InjectPointer(ev input.PointerEvent) { c.win.InjectPointer(ev) }
func (c realController) InjectKey(ev input.KeyEvent)         { c.win.InjectKey(ev) }

type trPage struct{}

func (trPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(trPageMeta(ctx)) }

func trPageMeta(ctx kit.BuildContext) doc.Meta {
	var cards []doc.Demo
	for _, d := range trDemos() {
		dd := d
		cards = append(cards, doc.Demo{Title: dd.Title, Note: dd.Note, Build: func(ctx kit.BuildContext) kit.Widget { return dd.Build(ctx) }})
	}
	return doc.Meta{
		ID: "transfer", Title: "Transfer 穿梭框",
		What: []string{
			"穿梭框（对齐 antd Transfer 6.5.1：双栏 + 全选/搜索 + targetKeys 受控 + actions + oneWay + status + 分页 + PanelRender）",
			"几何官方 prepareComponentToken verbatim（listWidth=180/listHeight=200/listWidthLG=250/headerHeight=controlHeightLG/itemHeight=controlHeight）",
			"列表项复用 Checkbox；PanelRender 复用 Table（表格穿梭卡）；虚拟窗口支持 1000 项",
			"未实现：tree-transfer 树形穿梭（节点级禁用/勾选映射挂 DIFF-003）/component-token(F6)/style-class(C11)",
		},
		Demos: cards,
		API:   transferAPITable(),
	}
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "transfer", "spec.json")
	if *fpMode != "" {
		fpPath := "examples/kit/transfer/testdata/spec_golden/transfer_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/transfer/testdata/spec_golden/transfer_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunTransfer(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}
	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(trPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}
	cfg := kit.AppConfig{Name: "kit-transfer", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit transfer — 10 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, trPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "transfer: window:", err)
		os.Exit(1)
	}
	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-tr-audit"); err == nil {
			reportPath = filepath.Join(d, "audit_report.json")
		} else {
			reportPath = filepath.Join(os.TempDir(), "audit_report.json")
		}
		go func() {
			for i := 0; i < 100; i++ {
				if win.RootNode() != nil && win.FrameStats().Frames >= 1 {
					break
				}
				time.Sleep(100 * time.Millisecond)
			}
			rep, err := uitest.RunReal(win, realController{win: win, tokens: uitest.ThemeTokens(*themeName)}, specPath, reportPath, *themeName)
			if err != nil {
				fmt.Fprintln(os.Stderr, "audit:", err)
				os.Exit(2)
			}
			fmt.Printf("real-window audit: pass=%v failed=%d skipped=%d warn=%d report=%s\n",
				rep.Pass, rep.Failed, rep.Skipped, rep.Warn, reportPath)
			app.Quit()
		}()
	}
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "transfer: run:", err)
		os.Exit(1)
	}
	if *auditReal {
		raw, err := os.ReadFile(reportPath)
		if err != nil {
			os.Exit(2)
		}
		fmt.Println(string(raw))
		var rep struct {
			Pass   bool `json:"pass"`
			Failed int  `json:"failed"`
		}
		if json.Unmarshal(raw, &rep) != nil || !rep.Pass {
			os.Exit(1)
		}
		return
	}
	raw, _ := json.Marshal(map[string]any{"ability": "F5-transfer", "ok": true, "demos": len(trDemos()), "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunTransfer(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-transfer-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit transfer — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, trPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "transfer fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "transfer fp: run:", err)
		os.Exit(1)
	}
}
