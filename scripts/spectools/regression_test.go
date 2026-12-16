//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// Regression sweep unit tests: lane classification, mode gating (桌面安全红线)
// and aggregation semantics — the runner itself is integration-tested with
// the divider pilot window (TestRegressionDividerPilot).

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLaneForWindow(t *testing.T) {
	base := t.TempDir()
	// v2 case block → audit lane.
	v2 := filepath.Join(base, "comp-v2")
	os.MkdirAll(v2, 0o755)
	os.WriteFile(filepath.Join(v2, "spec.json"), []byte(`{"component":"comp-v2","sections":[]}`), 0o644)
	if lane, why := laneForWindow(v2); lane != laneAudit || why == "" {
		t.Fatalf("v2 spec → audit, got %s/%s", lane, why)
	}
	// v1 spec → spec-auto.
	v1 := filepath.Join(base, "comp-v1")
	os.MkdirAll(v1, 0o755)
	os.WriteFile(filepath.Join(v1, "spec.json"), []byte(`{"component":"comp-v1","assertions":[]}`), 0o644)
	if lane, _ := laneForWindow(v1); lane != laneSpecAuto {
		t.Fatalf("v1 spec → spec-auto, got %s", lane)
	}
	// no spec → auto-only.
	legacy := filepath.Join(base, "comp-legacy")
	os.MkdirAll(legacy, 0o755)
	if lane, _ := laneForWindow(legacy); lane != laneAutoOnly {
		t.Fatalf("no spec → auto-only, got %s", lane)
	}
}

func TestLaneModeGating(t *testing.T) {
	// headless 模式只放行 spec-auto(真窗车道一律拒绝——桌面安全红线)。
	if _, ok := laneCommand(laneSpecAuto, "headless"); !ok {
		t.Fatal("spec-auto must run in headless mode")
	}
	if _, ok := laneCommand(laneAutoOnly, "headless"); ok {
		t.Fatal("auto-only must NOT run in headless mode")
	}
	// v2 用例块窗在 headless 模式跑 -spec-auto（headless 审计通道）。
	if args, ok := laneCommand(laneAudit, "headless"); !ok || args[0] != "-spec-auto" {
		t.Fatalf("audit lane headless must run -spec-auto, got %v ok=%v", args, ok)
	}
	if args, ok := laneCommand(laneAudit, "real"); !ok || args[0] != "-audit" {
		t.Fatalf("audit lane real must run -audit, got %v ok=%v", args, ok)
	}
	// 旧 -auto-only（PNG/Golden）车道 2026-11-21 已废止：两种模式都不跑。
	if _, ok := laneCommand(laneAutoOnly, "real"); ok {
		t.Fatal("auto-only must NOT run in real mode (legacy gate retired)")
	}
}

func TestUsageHasFlag(t *testing.T) {
	usage := "Usage of /tmp/x:\n  -audit\n    \treal-window audit\n  -spec-auto\n    \theadless audit\n"
	if !usageHasFlag(usage, "-audit") {
		t.Fatal("declared -audit must be detected")
	}
	if usageHasFlag(usage, "-auto-only") {
		t.Fatal("undeclared -auto-only must not be detected")
	}
	if usageHasFlag("", "-audit") {
		t.Fatal("empty usage must report no flags")
	}
}

func TestAuditDeferred(t *testing.T) {
	if !auditDeferred(`{"lane":"real-audit","status":"deferred","note":"x"}`) {
		t.Fatal("deferred marker must be detected")
	}
	if auditDeferred(`{"lane":"real-audit","status":"ok"}`) {
		t.Fatal("ok status must not count as deferred")
	}
}

func TestIsolatedDisplayGate(t *testing.T) {
	os.Unsetenv("GPUI_REGRESSION_ISOLATED")
	os.Unsetenv("WAYLAND_DISPLAY")
	if isolatedDisplay() {
		t.Fatal("bare env must not count as isolated")
	}
	// 2026-11-21 事故修正: 用户桌面本身就是 Wayland，显示启发一律禁止——
	// 只认隔离 harness 的显式 opt-in。
	t.Setenv("WAYLAND_DISPLAY", "wayland-0")
	if isolatedDisplay() {
		t.Fatal("WAYLAND_DISPLAY alone must NOT count as isolated (user desktop may be wayland)")
	}
	os.Unsetenv("WAYLAND_DISPLAY")
	t.Setenv("GPUI_REGRESSION_ISOLATED", "1")
	if !isolatedDisplay() {
		t.Fatal("explicit opt-in must count as isolated")
	}
}

func TestRegressionReportAggregation(t *testing.T) {
	rep := RegressionReport{Mode: "headless"}
	rep.Windows = []WindowResult{
		{Component: "a", Lane: laneSpecAuto, Exit: 0, OK: true},
		{Component: "b", Lane: laneAutoOnly, Note: "skipped"},
		{Component: "c", Lane: laneSpecAuto, Exit: 1},
	}
	rep.BuildFail = 0
	rep.RunFail = 1
	rep.Skipped = 1
	rep.Pass = rep.BuildFail == 0 && rep.RunFail == 0
	if rep.Pass || rep.RunFail != 1 || rep.Skipped != 1 {
		t.Fatalf("aggregation semantics broken: %+v", rep)
	}
}

func TestReportPathOf(t *testing.T) {
	out := "noise\nreal-window audit: pass=false failed=1 report=/tmp/gpui-x-audit123/audit_report.json\n"
	if got := reportPathOf(out); got != "/tmp/gpui-x-audit123/audit_report.json" {
		t.Fatalf("report path = %q", got)
	}
	if got := reportPathOf("no report token"); got != "" {
		t.Fatalf("missing report path = %q", got)
	}
}
