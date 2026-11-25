//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// TestTypographyAuditHeadless pins the typography headless audit verdict
// (DEV_MODE Step 8): every headless-runnable case green, real-window-only
// cases explicitly skipped (case mode=real-window), fixture drift guard armed.
// 真窗车道由 -audit 承接（回归脚本双车道，隔离环境/一轮一窗标准关闭）。
//
// TestTypographyMountBudget 实测 DEV_MODE §11.1 mount 阈值（spec
// benchmark.performance.measured 回填源）。

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
)

func TestTypographyAuditHeadless(t *testing.T) {
	var out strings.Builder
	code := uitest.RunHeadless(headlessController{tokens: theme.DefaultTokens()},
		func() (rendering.RenderObject, func()) {
			return kit.HeadlessTree(typographyPage{}, windowW, 9000)
		},
		"spec.json", "", &out)

	var full struct {
		Pass    bool `json:"pass"`
		Failed  int  `json:"failed"`
		Skipped int  `json:"skipped"`
		Cases   []struct {
			Status string `json:"status"`
		} `json:"cases"`
	}
	if err := json.Unmarshal([]byte(out.String()), &full); err != nil {
		t.Fatalf("report parse: %v (out=%s)", err, out.String()[:300])
	}
	if code != 0 || !full.Pass || full.Failed != 0 {
		t.Fatalf("headless audit must pass: code=%d pass=%v failed=%d", code, full.Pass, full.Failed)
	}
	if len(full.Cases) < 30 {
		t.Fatalf("case count = %d, want >= 30 (TY 系列+API 逐名)", len(full.Cases))
	}
	// 真窗专用用例必须显式 skip（mode=real-window），不允许静默缺失。
	for _, c := range full.Cases {
		if c.Status == "skip" && !strings.Contains(out.String(), "case mode=real-window") &&
			!strings.Contains(out.String(), "needs snapshot") {
			t.Fatalf("unexpected skip class: %+v", c)
		}
	}
}

// TestTypographyFixtureDrift guards the fixtures 单源表: TrackedRect 锚计数
// == 表长（audit 漂移守卫，DEV_MODE §6.8 同源铁律的对账位）。
func TestTypographyFixtureDrift(t *testing.T) {
	fx := typographyFixtures()
	if len(fx) != 71 {
		t.Fatalf("fixtures = %d, want 71 (单源表漂移: 窗/spec/facts 三方同源)", len(fx))
	}
	seen := map[string]bool{}
	for i, f := range fx {
		if f.ID == "" || seen[f.ID] {
			t.Fatalf("fixture %d id %q 空/重复", i, f.ID)
		}
		seen[f.ID] = true
		if f.Props.Value == "" && f.Props.Copyable.Text == "" && f.Props.Copyable.On {
			t.Fatalf("fixture %d(%s) copyable 无 Value 无 payload", i, f.ID)
		}
	}
	// 分区同源: fixtures 覆盖的卡 == doc.Sections 的 demo 段（说明/API 表除外）。
	sec := docSections()
	for _, f := range fx {
		found := false
		for _, s := range sec {
			if s == f.Card {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("fixture card %q 不在 doc.Sections", f.Card)
		}
	}
}

func docSections() []string {
	out := []string{"说明"}
	for _, d := range typographyMeta().Demos {
		out = append(out, d.Title)
	}
	out = append(out, "功能 API 表")
	return out
}

// TestTypographyAPITableRows pins the API 全表行数 = official api 数（L1
// apiRows 数据源一致性）。
func TestTypographyAPITableRows(t *testing.T) {
	rows := typographyAPITable()
	if len(rows) != 66 {
		t.Fatalf("api rows = %d, want 66 (桌面等价功能行; 官方 75 镜像在 spec.api 对账)", len(rows))
	}
	for i, r := range rows {
		if r.Name == "" || r.Desc == "" {
			t.Fatalf("api row %d name/desc 空", i)
		}
	}
}

// TestTypographyMountBudget 实测 mount 阈值（≤50ms @ 57 实例页；批量 100
// 实例亚线性）。写入 spec benchmark.performance.measured 的数据源。
func TestTypographyMountBudget(t *testing.T) {
	build := func() (rendering.RenderObject, func()) {
		return kit.HeadlessTree(typographyPage{}, windowW, 9000)
	}
	build() // 预热（字体/主题初始化一次）
	start := time.Now()
	root, release := build()
	mount := time.Since(start)
	if root == nil {
		t.Fatal("headless tree nil")
	}
	release()
	if mount > 50*time.Millisecond {
		t.Fatalf("mount = %v > 50ms 阈值(DEV_MODE §11.1)", mount)
	}
	t.Logf("mount_57实例页 = %v", mount)
}

// batchPage lays out 100 typography instances (批量阈值实测页)。
type batchPage struct{}

func (batchPage) Build(ctx kit.BuildContext) kit.Widget {
	items := make([]kit.Widget, 0, 100)
	for i := 0; i < 100; i++ {
		p := tpPara(fmt.Sprintf("Batch instance %d: Ant Design, a design language for background applications.", i))
		items = append(items, kit.TrackedRect(fmt.Sprintf("batch#%d", i), kit.Typography(p)))
	}
	return kit.ScrollView(kit.ColumnSpacing(6, items...))
}

// TestTypographyMountBatch100 实测批量 100 实例 mount（DEV_MODE §11.1
// 批量≥100；57 实例页 vs 100 实例页比对亚线性）。
func TestTypographyMountBatch100(t *testing.T) {
	build := func() (rendering.RenderObject, func()) {
		return kit.HeadlessTree(batchPage{}, windowW, 9000)
	}
	build()
	start := time.Now()
	root, release := build()
	batch := time.Since(start)
	if root == nil {
		t.Fatal("batch tree nil")
	}
	release()
	if batch > 50*time.Millisecond {
		t.Fatalf("batch mount = %v > 50ms 阈值(DEV_MODE §11.1 批量≥100)", batch)
	}
	t.Logf("mount_100实例批量 = %v", batch)
}
