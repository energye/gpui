//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Tree 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 拖拽/虚拟滚动(DIFF-001)/异步 loadData(DIFF-002)/classNames(DIFF-003)/动效(DIFF-004) 挂账。
//
//	go run ./examples/kit/tree [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	trBasic = "基本"
	trCtrl  = "受控"
	trBlock = "块级节点"
	trLine  = "连接线"
	trDrag  = "拖拽/自定义图标"
)

var (
	trSelectLast  string
	trSelectCount int
	trExpandLast  string
	trExpandCount int
	trCheckCount  int
	trDropLive    string
)

type treeFixture struct {
	ID    string
	Demo  string
	Props kit.TreeProps
}

func treeData() []kit.TreeNode {
	return []kit.TreeNode{
		{Key: "0-0", Title: "parent 1", Children: []kit.TreeNode{
			{Key: "0-0-0", Title: "parent 1-0", Disabled: true, Children: []kit.TreeNode{
				{Key: "0-0-0-0", Title: "leaf", DisableCheckbox: true},
				{Key: "0-0-0-1", Title: "leaf"},
			}},
			{Key: "0-0-1", Title: "parent 1-1", Children: []kit.TreeNode{
				{Key: "0-0-1-0", Title: "leaf"},
			}},
		}},
	}
}

func treeFixtures() []treeFixture {
	def := kit.DefaultTreeProps()

	f0 := def
	f0.TrackID = "tr#0"
	f0.Checkable = true
	f0.DefaultExpandedKeys = []string{"0-0-0", "0-0-1"}
	f0.DefaultSelectedKeys = []string{"0-0-1"}
	f0.DefaultCheckedKeys = []string{"0-0-0", "0-0-1"}
	f0.TreeData = treeData()
	f0.OnSelect = func(keys []string) { trSelectCount++; trSelectLast = joinTreeKeys(keys) }
	f0.OnExpand = func(keys []string) { trExpandCount++; trExpandLast = joinTreeKeys(keys) }
	f0.OnCheck = func(keys []string) { trCheckCount++ }

	f1 := def
	f1.TrackID = "tr#1"
	f1.Checkable = true
	f1.ExpandedKeysSet = true
	f1.ExpandedKeys = []string{"0-0"}
	f1.SelectedKeysSet = true
	f1.SelectedKeys = []string{"0-0-0-1"}
	f1.TreeData = treeData()

	f2 := def
	f2.TrackID = "tr#2"
	f2.BlockNode = true
	f2.Checkable = true
	f2.DefaultExpandAll = true
	f2.TreeData = treeData()

	f3 := def
	f3.TrackID = "tr#3"
	f3.ShowLine = true
	f3.DefaultExpandAll = true
	f3.TreeData = treeData()

	f4 := def
	f4.TrackID = "tr#4"
	f4.Draggable = true
	f4.SwitcherIcon = "plus-square"
	f4.DefaultExpandAll = true
	f4.TreeData = treeData()
	f4.OnDrop = func(from, to string, pos int) { trDropLive = from + ">" + to }

	return []treeFixture{
		{ID: "tr#0", Demo: trBasic, Props: f0},
		{ID: "tr#1", Demo: trCtrl, Props: f1},
		{ID: "tr#2", Demo: trBlock, Props: f2},
		{ID: "tr#3", Demo: trLine, Props: f3},
		{ID: "tr#4", Demo: trDrag, Props: f4},
	}
}

func joinTreeKeys(keys []string) string {
	out := ""
	for i, k := range keys {
		if i > 0 {
			out += ","
		}
		out += k
	}
	return out
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	out["tr.drop"] = trDropLive
	for i, f := range treeFixtures() {
		id := fmt.Sprintf("tr#%d.", i)
		out[id+"checkable"] = f.Props.Checkable
		out[id+"block_node"] = f.Props.BlockNode
		out[id+"row_h"] = 24.0
		inst := kit.BuildTree(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		out[id+"expanded"] = len(inst.ExpandedKeys())
		out[id+"selected"] = len(inst.SelectedKeys())
		out[id+"checked"] = len(inst.CheckedKeys())
		w, h := inst.Size()
		out[id+"width"] = w
		out[id+"height"] = h
	}
	r := kit.ResolveTree(tokens)
	out["tr.geo.row_h"] = r.TitleHeight
	out["tr.geo.row_full"] = r.TitleHeight + r.RowGap
	out["tr.geo.indent"] = r.IndentSize
	out["tr.geo.switcher"] = r.SwitcherSize
	out["tr.geo.switcher_gap"] = r.SwitcherGap
	out["tr.geo.checkbox"] = r.CheckboxSize
	out["tr.geo.pad"] = r.NodePadInline
	out["tr.geo.radius"] = r.Radius
	out["tr.geo.select_bg"] = r.NodeSelectBg
	out["tr.select_last"] = trSelectLast
	out["tr.select_count"] = float64(trSelectCount)
	out["tr.expand_last"] = trExpandLast
	out["tr.expand_count"] = float64(trExpandCount)
	out["tr.check_count"] = float64(trCheckCount)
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

func (trPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(trPageMeta()) }

func trPageMeta() doc.Meta {
	return doc.Meta{
		ID: "tree", Title: "Tree 树形控件",
		What: []string{
			"树形控件（对齐 antd Tree 6.5.1：展开/选中/勾选 + 父子联动 + 块级节点 + 连接线）",
			"几何官方 initComponentToken verbatim（titleHeight/switcherSize/indentSize=controlHeightSM=24、node-content paddingInline=paddingXS=8、radius=borderRadius=6、行间距 paddingXS/2=4）",
			"实例模式：展平可见行 + 缩进缩排；switcher 展开/checkbox 勾选（父子联动，checkStrictly 关）/节点选中三通道命中",
			"已实现：拖拽(draggable/allowDrop/onDrop)/switcherIcon；未实现：虚拟滚动(DIFF-001)/异步 loadData·titleRender·fieldNames(DIFF-002)/classNames(DIFF-003)/动效(DIFF-004)",
		},
		Demos: []doc.Demo{
			{Title: trBasic, Note: "官方 basic：checkable + 默认展开/选中/勾选。", Build: func(ctx kit.BuildContext) kit.Widget { return trRow(trBasic) }},
			{Title: trCtrl, Note: "官方 basic-controlled：受控展开/选中。", Build: func(ctx kit.BuildContext) kit.Widget { return trRow(trCtrl) }},
			{Title: trBlock, Note: "官方 block-node：块级节点 + 全展开。", Build: func(ctx kit.BuildContext) kit.Widget { return trRow(trBlock) }},
			{Title: trLine, Note: "官方 line：连接线 + 全展开。", Build: func(ctx kit.BuildContext) kit.Widget { return trRow(trLine) }},
			{Title: trDrag, Note: "官方 draggable/switcherIcon：节点拖拽重排（allowDrop/onDrop）+ 自定义展开图标。", Build: func(ctx kit.BuildContext) kit.Widget { return trRow(trDrag) }},
		},
		API: treeAPITable(),
	}
}

func trRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range treeFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Tree(f.Props)))
	}
	if len(items) == 0 {
		return kit.SizedBox(0, 0, nil)
	}
	return kit.ColumnSpacing(12, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "tree", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/tree/testdata/spec_golden/tree_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/tree/testdata/spec_golden/tree_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunTree(*fpMode, fpPath, *themeName)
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

	cfg := kit.AppConfig{Name: "kit-tree", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit tree — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, trPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "tree: window:", err)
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
		fmt.Fprintln(os.Stderr, "tree: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-tree", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunTree(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-tree-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit tree — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, trPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "tree fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "tree fp: run:", err)
		os.Exit(1)
	}
}
