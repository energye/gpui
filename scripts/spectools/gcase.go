//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// G-series case generator (COMPONENT_DEV_MODE §6.7): drafts the 12 generic
// cases every component window must carry, from the machine-extracted
// official form (official.json). The skeleton locks "what must be asserted";
// component-specific values backfill from the anchored source during the dev
// round (⟦源码落定⟧ convention). Output is a draft artifact — merging into
// spec.json 用例块 + anchor declaration happens in the component round.
//
//	spectools gcase --component divider [--out path]

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/energye/gpui/ui/kit/audit"
	"github.com/energye/gpui/ui/kit/specprobe"
)

func cmdGCase(args []string) int {
	var comp, out string
	i := 0
	for i < len(args) {
		switch args[i] {
		case "--component":
			comp = args[i+1]
			i += 2
		case "--out":
			out = args[i+1]
			i += 2
		default:
			fmt.Fprintf(os.Stderr, "unexpected arg %q\n", args[i])
			return 2
		}
	}
	if comp == "" {
		fmt.Fprintln(os.Stderr, "--component required")
		return 2
	}
	offPath := fmt.Sprintf("examples/kit/%s/official.json", comp)
	raw, err := os.ReadFile(offPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "official.json missing (run: spectools ingest --component %s): %v\n", comp, err)
		return 2
	}
	var off OfficialForm
	if err := json.Unmarshal(raw, &off); err != nil {
		fmt.Fprintf(os.Stderr, "official.json parse: %v\n", err)
		return 2
	}

	skel := gseriesSkeleton(&off, comp)
	data, err := json.MarshalIndent(skel, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "marshal:", err)
		return 2
	}
	if out != "" {
		if err := os.WriteFile(out, append(data, '\n'), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "write:", err)
			return 2
		}
		fmt.Printf("g-series skeleton -> %s (sections=%d apiRows=%d)\n", out, len(skel.Sections), skel.Structure.APIRows)
		return 0
	}
	fmt.Println(string(data))
	return 0
}

func fptr(v float64) *float64 { return &v }

// gseriesSkeleton builds the 12 generic cases + per-demo stubs from the
// official form.
func gseriesSkeleton(off *OfficialForm, comp string) *audit.CaseFile {
	root := comp // 根锚约定: 组件名(kebab-case)
	gseries := []audit.Case{
		{Name: "G-01 存在+主形态几何", Then: []audit.Then{
			{AssertionV2: specprobe.AssertionV2{Kind: "exists", Anchor: root}},
			{AssertionV2: specprobe.AssertionV2{Kind: "geometry", Anchor: root, SizeMin: fptr(0), SizeMax: fptr(0), Note: "⟦源码落定⟧ 主形态宽高区间从官方样式源码回填"}},
		}},
		{Name: "G-02 默认文本渲染", Then: []audit.Then{
			{AssertionV2: specprobe.AssertionV2{Kind: "text", Anchor: root, Substr: "", Note: "⟦源码落定⟧ 组件默认文本子串;无默认文本的组件声明不适用+理由"}},
		}},
		{Name: "G-03 hover 反馈", When: []audit.Op{{Hover: &audit.TargetRef{Anchor: root}}}, Then: []audit.Then{
			{AssertionV2: specprobe.AssertionV2{Kind: "colorDelta", Anchor: root, MinDelta: fptr(0.5), Note: "⟦实测⟧ hover 必须改变画面(基线帧→hover 帧)"}},
		}},
		{Name: "G-04 按压反馈", When: []audit.Op{{Click: &audit.TargetRef{Anchor: root}}}, Then: []audit.Then{
			{AssertionV2: specprobe.AssertionV2{Kind: "colorDelta", Anchor: root, MinDelta: fptr(0.5), Note: "⟦实测⟧ 按压反馈(button-press 模板待压住帧 op 接入)"}},
		}},
		{Name: "G-05 禁用 noOp+禁用专色", Then: []audit.Then{
			{Template: "disabled-no-op", Params: map[string]string{"target": root}},
			{AssertionV2: specprobe.AssertionV2{Kind: "color", Anchor: root, Color: "token:colorTextDisabled", Tolerance: 8, Note: "⟦源码落定⟧ 禁用态专色(仅可禁用组件适用)"}},
		}},
		{Name: "G-06 键盘聚焦", When: []audit.Op{{Key: "Tab"}}, Then: []audit.Then{
			{AssertionV2: specprobe.AssertionV2{Kind: "focus", FocusName: root, Note: "⟦组件特例⟧ focusable 组件适用;不可聚焦声明不适用+理由"}},
		}},
		{Name: "G-07 尺寸三档", Then: []audit.Then{
			{AssertionV2: specprobe.AssertionV2{Kind: "geometry", Anchor: root, SizeMin: fptr(0), SizeMax: fptr(0), Note: "⟦源码落定⟧ 三档尺寸逐档断言(有 size API 的组件适用)"}},
		}},
		{Name: "G-08 暗色主题 token 跟随", Then: []audit.Then{
			{AssertionV2: specprobe.AssertionV2{Kind: "color", Anchor: root, Color: "token:colorText", Tolerance: 8, Note: "⟦待 dark/compact seed 派生落地⟧ 切暗主题后 token 跟随"}},
		}},
		{Name: "G-09 回调证据", Then: []audit.Then{
			{AssertionV2: specprobe.AssertionV2{Kind: "exists", Anchor: root, Note: "⟦组件特例⟧ 每个事件回调配一条行为证据用例(文本回显/计数/浮层)"}},
		}},
		{Name: "G-10 多实例独立性", Then: []audit.Then{
			{AssertionV2: specprobe.AssertionV2{Kind: "count", Anchor: root, Min: 3, Note: "⟦窗口摆 ≥3 实例后启用⟧ 实例互不串状态"}},
		}},
		{Name: "G-11 边界卡", Then: []audit.Then{
			{AssertionV2: specprobe.AssertionV2{Kind: "exists", Anchor: root, Note: "⟦demo 卡⟧ 长文本/溢出/空态边界卡各一条"}},
		}},
		{Name: "G-12 静止窗零逐帧差", When: []audit.Op{{WaitFor: "frames:30"}}, Then: []audit.Then{
			{AssertionV2: specprobe.AssertionV2{Kind: "colorDelta", Anchor: root, MaxDelta: fptr(0), Note: "反向断言: 静止窗无意外常驻动画"}},
		}},
	}

	// 分区 = 官方 demo 全集(形态清单=demo 卡=分区名,同源铁律)。
	var sections []audit.Section
	demos := nonSemanticDemos(off)
	for i, d := range demos {
		sec := audit.Section{Name: d.ID}
		if i == 0 {
			sec.Cases = gseries
		} else {
			sec.Cases = []audit.Case{{
				Name: d.ID + " 形态存在",
				Then: []audit.Then{
					{AssertionV2: specprobe.AssertionV2{Kind: "exists", Anchor: root, Note: "⟦源码落定⟧ 该 demo 场景专属断言按官方 demo 源码补齐"}},
				},
			}}
		}
		sections = append(sections, sec)
	}
	if len(sections) == 0 {
		sections = []audit.Section{{Name: "默认", Cases: gseries}}
	}
	var sectionNames []string
	for _, s := range sections {
		sectionNames = append(sectionNames, s.Name)
	}
	return &audit.CaseFile{
		ID: comp + "-g-series",
		Structure: audit.Structure{
			Sections:   sectionNames,
			APIRows:    off.Counts.API,
			MinElements: 3,
		},
		Sections: sections,
	}
}

// nonSemanticDemos returns the acceptance demo set (debug/semantic excluded —
// mirror officialDemoIDs semantics).
func nonSemanticDemos(off *OfficialForm) []DemoRef {
	var out []DemoRef
	for _, d := range off.Demos {
		if d.Debug || d.Semantic {
			continue
		}
		out = append(out, d)
	}
	return out
}
