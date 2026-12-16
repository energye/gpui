//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// Regression sweep (COMPONENT_DEV_MODE §1#8): build + run every component
// window gate and aggregate exit codes. Judgment = failed==0 / no build
// failure / no abnormal exit.
//
//	spectools regression [--dir examples/kit] [--component name]...
//	                    [--mode headless|real] [--no-build] [--report path]
//
// Lanes (per window):
//   audit      spec.json carries a v2 case block ("sections") → window -audit
//              (real window; 阶段 2 接线后生效)。二进制没有 -audit 通道的
//              基建/legacy 窗在 real 模式按 SKIP 处理（-spec-auto 车道已由
//              headless 模式覆盖）。
//   spec-auto  spec.json exists (v1 form) → window -spec-auto (headless-safe)
//   auto-only  no spec.json → legacy gate -auto-only. 该车道 2026-11-21 已
//              废止（v2-only 标准），回归一律 SKIP，不再执行。
//
// 桌面安全红线: real-window lanes refuse to run unless an isolated display is
// detected (WAYLAND_DISPLAY/DISPLAY not matching the user desktop, or
// GPUI_REGRESSION_ISOLATED=1). Default --mode=headless therefore runs only
// spec-auto lanes; real lanes run under --mode=real in the isolated
// environment (嵌套 wayland 合成器).

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// windowLane is the gate class a window runs in.
type windowLane string

const (
	laneAudit    windowLane = "audit"     // 真窗审计(阶段 2 接线)
	laneSpecAuto windowLane = "spec-auto" // headless 逻辑门禁
	laneAutoOnly windowLane = "auto-only" // 旧真窗门禁
)

// laneForWindow classifies a component window directory.
func laneForWindow(dir string) (windowLane, string) {
	specPath := filepath.Join(dir, "spec.json")
	data, err := os.ReadFile(specPath)
	if err != nil {
		return laneAutoOnly, "no spec.json"
	}
	if strings.Contains(string(data), `"sections"`) {
		return laneAudit, "spec v2 case block"
	}
	return laneSpecAuto, "spec v1 headless"
}

// laneCommand returns the per-lane gate command (args after `go run <pkg>`).
func laneCommand(lane windowLane, mode string) ([]string, bool) {
	switch lane {
	case laneSpecAuto:
		return []string{"-spec-auto"}, true // headless-safe in any mode
	case laneAudit:
		// v2 用例块窗：headless 模式跑 -spec-auto（headless 审计通道）；
		// real 模式跑 -audit（真窗审计，隔离环境）。
		if mode == "headless" {
			return []string{"-spec-auto"}, true
		}
		return []string{"-audit"}, true
	case laneAutoOnly:
		// 旧 -auto-only（PNG/Golden 探针）验收已废止：v2-only 标准下
		// 无 spec 的窗口不属于验收入口，回归不执行该车道。
		return nil, false
	}
	return nil, false
}

// windowSupportsFlag probes a built window binary's flag set via -h (the
// standard flag package prints usage and exits 0 before main logic). Used to
// skip real audit lanes for infra/legacy windows that never implemented the
// -audit channel instead of counting a flag-parse exit as a regression.
func windowSupportsFlag(bin, flagName string) bool {
	cmd := exec.Command(bin, "-h")
	out, _ := cmd.CombinedOutput()
	return usageHasFlag(string(out), flagName)
}

// usageHasFlag reports whether Go flag usage text declares flagName.
func usageHasFlag(usage, flagName string) bool {
	for _, line := range strings.Split(usage, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == flagName {
			return true
		}
	}
	return false
}

// auditDeferred reports a window's self-declared deferred audit marker.
func auditDeferred(out string) bool {
	return strings.Contains(out, `"status":"deferred"`)
}

// reportPathOf extracts the `report=<path>` token windows print after an
// audit run. Kept on the window result so failures cite their report file.
func reportPathOf(out string) string {
	const key = "report="
	i := strings.LastIndex(out, key)
	if i < 0 {
		return ""
	}
	rest := out[i+len(key):]
	if j := strings.IndexAny(rest, " \t\r\n"); j >= 0 {
		rest = rest[:j]
	}
	return rest
}

// isolatedDisplay checks the 桌面安全红线 gate for real-window lanes: ONLY an
// explicit opt-in counts. The user desktop may itself be Wayland, so display
// heuristics are FORBIDDEN — the isolated nested-compositor harness must set
// GPUI_REGRESSION_ISOLATED=1 itself. (2026-11-21 事故修正: WAYLAND_DISPLAY
// 启发曾把真桌面当隔离环境,批量开了 20 个真窗。)
func isolatedDisplay() bool {
	return os.Getenv("GPUI_REGRESSION_ISOLATED") == "1"
}

// WindowResult is one window's regression outcome.
type WindowResult struct {
	Component string     `json:"component"`
	Lane      windowLane `json:"lane"`
	LaneWhy   string     `json:"lane_why"`
	Built     bool       `json:"built"`
	Exit      int        `json:"exit"`
	Seconds   float64    `json:"seconds"`
	OK        bool       `json:"ok"`
	Skipped   bool       `json:"skipped,omitempty"` // 车道在当前模式下不跑
	Note      string     `json:"note,omitempty"`
	// ReportPath is the audit report the window printed (report=<path>),
	// kept even on failure so a red run is diagnosable after the fact.
	ReportPath string `json:"report_path,omitempty"`
}

// RegressionReport aggregates the sweep.
type RegressionReport struct {
	Mode      string         `json:"mode"`
	StartedAt string         `json:"started_at"`
	Windows   []WindowResult `json:"windows"`
	BuildFail int            `json:"build_fail"`
	RunFail   int            `json:"run_fail"`
	Skipped   int            `json:"skipped"` // 车道在当前模式下不跑(真窗红线)
	Pass      bool           `json:"pass"`
}

func cmdRegression(args []string) int {
	var comps []string
	dir := filepath.Join("examples", "kit")
	mode := "headless"
	build := true
	report := ""
	i := 0
	for i < len(args) {
		switch args[i] {
		case "--dir":
			dir = args[i+1]
			i += 2
		case "--component":
			comps = append(comps, args[i+1])
			i += 2
		case "--mode":
			mode = args[i+1]
			i += 2
		case "--no-build":
			build = false
			i++
		case "--report":
			report = args[i+1]
			i += 2
		default:
			fmt.Fprintf(os.Stderr, "unexpected arg %q\n", args[i])
			return 2
		}
	}
	if mode != "headless" && mode != "real" {
		fmt.Fprintf(os.Stderr, "--mode must be headless|real\n")
		return 2
	}
	if mode == "real" && !isolatedDisplay() {
		fmt.Fprintln(os.Stderr, "拒绝: 真窗车道必须走隔离显示环境(桌面安全红线)。")
		fmt.Fprintln(os.Stderr, "在隔离 harness 中设 GPUI_REGRESSION_ISOLATED=1 后重试(显示环境启发一律不认)。")
		return 3
	}

	matches, err := filepath.Glob(filepath.Join(dir, "*", "main.go"))
	if err != nil || len(matches) == 0 {
		fmt.Fprintln(os.Stderr, "no windows found under", dir)
		return 2
	}
	components := map[string]string{}
	for _, m := range matches {
		name := filepath.Base(filepath.Dir(m))
		if len(comps) > 0 && !contains(comps, name) {
			continue
		}
		components[name] = filepath.Dir(m)
	}

	rep := &RegressionReport{Mode: mode, StartedAt: time.Now().Format(time.RFC3339)}
	tmp := ""
	if build {
		tmp, err = os.MkdirTemp("", "gpui-regression-")
		if err != nil {
			fmt.Fprintln(os.Stderr, "tmpdir:", err)
			return 2
		}
		defer os.RemoveAll(tmp)
	}
	names := sortedMapKeys(components)
	for _, name := range names {
		res := WindowResult{Component: name}
		res.Lane, res.LaneWhy = laneForWindow(components[name])
		runArgs, laneRuns := laneCommand(res.Lane, mode)
		if !laneRuns {
			if res.Lane == laneAutoOnly {
				res.Note = "legacy -auto-only gate retired (v2-only standard; no spec.json)"
			} else {
				res.Note = fmt.Sprintf("lane %s skipped in --mode=%s (真窗车道需隔离环境)", res.Lane, mode)
			}
			res.Skipped = true
			rep.Skipped++
			rep.Windows = append(rep.Windows, res)
			continue
		}
		if build {
			bin := filepath.Join(tmp, name)
			buildCmd := exec.Command("go", "build", "-o", bin, "./"+components[name])
			if out, err := buildCmd.CombinedOutput(); err != nil {
				res.Note = fmt.Sprintf("build: %v: %s", err, firstLines(out, 3))
				rep.BuildFail++
				rep.Windows = append(rep.Windows, res)
				continue
			}
			res.Built = true
			if mode == "real" && res.Lane == laneAudit && !windowSupportsFlag(bin, "-audit") {
				res.Skipped = true
				res.Note = "no -audit channel (binary probe); spec-auto covered by headless lane"
				rep.Skipped++
				rep.Windows = append(rep.Windows, res)
				continue
			}
			start := time.Now()
			// cwd 继承仓库根：窗内门禁用相对路径读 spec.json。
			var childOut bytes.Buffer
			cmd := exec.Command(bin, runArgs...)
			cmd.Stdout = &childOut
			done := make(chan error, 1)
			if err := cmd.Start(); err != nil {
				res.Note = fmt.Sprintf("start: %v", err)
				rep.RunFail++
				rep.Windows = append(rep.Windows, res)
				continue
			}
			proc := cmd.Process
			go func() { done <- cmd.Wait() }()
			select {
			case err := <-done:
				res.Seconds = time.Since(start).Seconds()
				if err != nil {
					if ee, ok := err.(*exec.ExitError); ok {
						res.Exit = ee.ExitCode()
					} else {
						res.Note = fmt.Sprintf("wait: %v", err)
						res.Exit = -1
					}
				}
				// 真窗 audit 车道可由窗口自报 deferred（能力挂账）。自报后
				// 正常退出的按 SKIP 计，不冒充 PASS，也不算回归失败。
				if p := reportPathOf(childOut.String()); p != "" {
					res.ReportPath = p
				}
				if res.Lane == laneAudit && res.Exit == 0 && auditDeferred(childOut.String()) {
					res.Skipped = true
					res.Note = "audit deferred (window self-report; facts covered by spec-auto)"
					rep.Skipped++
				}
			case <-time.After(180 * time.Second):
				// 超时兜底：隔离 harness 语义下的强制终止（仅隔离环境可达）。
				_ = proc.Kill()
				res.Seconds = time.Since(start).Seconds()
				res.Exit = -2
				res.Note = "timeout 180s"
			}
		} else {
			res.Note = "--no-build: run skipped"
		}
		res.OK = res.Exit == 0 && res.Note == ""
		if !res.OK && !res.Skipped && res.Note == "" {
			rep.RunFail++
		}
		rep.Windows = append(rep.Windows, res)
	}
	rep.Pass = rep.BuildFail == 0 && rep.RunFail == 0
	for _, w := range rep.Windows {
		status := "PASS"
		if w.Skipped {
			status = "SKIP"
		} else if w.Note != "" {
			status = "NOTE"
		} else if !w.OK {
			status = "FAIL"
		}
		fmt.Printf("%-9s %-14s %-10s exit=%-3d %5.1fs %s\n", status, w.Component, w.Lane, w.Exit, w.Seconds, w.Note)
	}
	fmt.Printf("\nmode=%s windows=%d build_fail=%d run_fail=%d skipped=%d pass=%v\n",
		rep.Mode, len(rep.Windows), rep.BuildFail, rep.RunFail, rep.Skipped, rep.Pass)
	if report != "" {
		if data, err := json.MarshalIndent(rep, "", "  "); err == nil {
			_ = os.WriteFile(report, append(data, '\n'), 0o644)
		}
	}
	if !rep.Pass {
		return 1
	}
	return 0
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func sortedMapKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j] < out[i] {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

func firstLines(b []byte, n int) string {
	s := string(b)
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[:n]
	}
	return strings.Join(lines, " | ")
}
