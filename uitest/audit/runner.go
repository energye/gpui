//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package audit

// Runner: executes a CaseFile against a Driver and produces the JSON report
// whose failure count IS the process exit code (DEV_MODE §9). Stability ops
// (close overlays / move-out / settle) are executor-builtin around every
// case; evidence frames land automatically on failure.

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"strings"
	"time"

	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/uitest/specprobe"
)

// Report is the audit JSON verdict.
type Report struct {
	Component string       `json:"component"`
	Mode      string       `json:"mode"` // real-window | fake (tests)
	StartedAt string       `json:"started_at"`
	Cases     []CaseReport `json:"cases"`
	Failed    int          `json:"failed"` // 用例失败数(退出码)
	Skipped   int          `json:"skipped"`
	Warn      int          `json:"warn"` // 豁免命中/启发式
	Pass      bool         `json:"pass"` // Failed == 0
	// Lint 视觉不变式扫描（真窗帧；headless=nil）。v0 报告面：默认不参与
	// Pass 判定，GPUI_LINT_STRICT=1 时 findings 计入失败（见正确性机器门）。
	Lint *LintReport `json:"lint,omitempty"`
	// Rects 真窗 TrackedRect 读数（页面坐标 + 节点文本），供
	// spectools officialrect 做官方 DOM 尺寸/位置自动对账。
	Rects map[string]RectsDump `json:"rects,omitempty"`
}

// CaseReport is one case's verdict.
type CaseReport struct {
	Section  string   `json:"section"`
	Name     string   `json:"name"`
	Status   string   `json:"status"` // pass | fail | skip | warn
	Failures []string `json:"failures,omitempty"`
	Skips    []string `json:"skips,omitempty"`
	// Diag is a compact state snapshot captured only on failure: scroll,
	// popup-anchor rects and the failing assertion's anchor/ref rect. A
	// silently missed synthetic click otherwise leaves just an empty fact
	// (K29 select SEL-liv1) with nothing to diagnose after the batch.
	Diag map[string]any `json:"diag,omitempty"`
	// Assertions 逐断言求值证据（V2 报告明细必查：pass 用例也落值，
	// 证明断言真求值而非静默空过；DEV_MODE §9 每 case pass/fail/evidence）。
	Assertions []AssertionEvidence `json:"assertions,omitempty"`
	Evidence   []string            `json:"evidence,omitempty"`
}

// Runner executes a case file.
type Runner struct {
	Component     string
	File          *CaseFile
	Driver        Driver
	Evidence      string // evidence dir ("" = no evidence capture)
	Mode          string
	Theme         string   // 车道主题（""=default；case.Theme 门控）
	StaleSections []string // L1: demo 卡与用例分区不同源的分区名
}

// Run executes all sections/cases; the returned Report.Failed is the exit code.
func (r *Runner) Run() *Report {
	rep := &Report{Component: r.Component, Mode: r.Mode, StartedAt: time.Now().Format(time.RFC3339)}
	// L1 structure gate first (stale case file = one failure, not per-case noise).
	if errs := r.File.Validate(); len(errs) > 0 {
		for _, e := range errs {
			rep.Cases = append(rep.Cases, CaseReport{Section: "structure", Name: "L1 同源校验", Status: "fail", Failures: []string{e}})
		}
		r.tally(rep)
		return rep
	}
	for _, sec := range r.File.Sections {
		if r.isStale(sec.Name) {
			rep.Cases = append(rep.Cases, CaseReport{Section: sec.Name, Name: "(分区)", Status: "fail",
				Failures: []string{fmt.Sprintf("分区 %q 与 demo 卡标题不同源 (stale)", sec.Name)}})
			continue
		}
		for _, c := range sec.Cases {
			cr := r.runCase(sec.Name, c)
			rep.Cases = append(rep.Cases, cr)
		}
	}
	r.tally(rep)
	return rep
}

func (r *Runner) isStale(section string) bool {
	for _, s := range r.StaleSections {
		if s == section {
			return true
		}
	}
	return false
}

func (r *Runner) tally(rep *Report) {
	for _, c := range rep.Cases {
		switch c.Status {
		case "fail":
			rep.Failed++
		case "skip":
			rep.Skipped++
		case "warn":
			rep.Warn++
		}
	}
	rep.Pass = rep.Failed == 0
}

// AssertionEvidence is one evaluated assertion's audit trail (V2 明细).
type AssertionEvidence struct {
	Label string `json:"label"`
	Kind  string `json:"kind"`
	Value any    `json:"value,omitempty"`
	OK    bool   `json:"ok"`
	Skip  string `json:"skip,omitempty"`
}

// runCase executes one case with executor-builtin cleanup around it.
func (r *Runner) runCase(section string, c Case) CaseReport {
	rep := CaseReport{Section: section, Name: c.Name}
	if c.Theme != "" && c.Theme != r.Theme {
		rep.Status = "skip"
		lane := r.Theme
		if lane == "" {
			lane = "default"
		}
		rep.Skips = append(rep.Skips, fmt.Sprintf("case theme=%s (lane=%s)", c.Theme, lane))
		return rep
	}
	// Dir 车道：GPUI_AUDIT_DIR 为空=LTR 车道（跳过 rtl 用例）；为 rtl 时只跑 rtl 用例。
	laneDir := os.Getenv("GPUI_AUDIT_DIR")
	if c.Dir != laneDir {
		rep.Status = "skip"
		rep.Skips = append(rep.Skips, fmt.Sprintf("case dir=%s (lane=%s)", c.Dir, laneDir))
		return rep
	}
	if c.Mode == "real-window" && r.Mode != "real-window" {
		rep.Status = "skip"
		rep.Skips = append(rep.Skips, "case mode=real-window (headless lane)")
		return rep
	}
	fail := func(msg string) {
		rep.Status = "fail"
		rep.Failures = append(rep.Failures, msg)
	}
	// Cleanup before (executor-builtin).
	for _, op := range cleanupOps() {
		if err := r.Driver.Apply(op); err != nil {
			fail(fmt.Sprintf("cleanup: %v", err))
			return rep
		}
	}
	steps, err := linearize(c)
	if err != nil {
		fail(err.Error())
		return rep
	}
	// given 前置（scrollTo 等）先执行，再取 colorDelta 基线帧——基线必须
	// 是"前置后、交互前"帧；given 前取基线会与滚动帧竞态（icon 主题车道
	// hover 恢复 delta 8.8 根因，2026-11-22 探针定位）。
	gi := 0
	for gi < len(steps) && strings.HasPrefix(steps[gi].label, "given:") {
		if err := r.Driver.Apply(*steps[gi].op); err != nil {
			fail(fmt.Sprintf("%s: %v", steps[gi].label, err))
			return rep
		}
		gi++
	}
	baseline := r.Driver.EvalContext()
	for _, st := range steps[gi:] {
		switch {
		case st.op != nil:
			if err := r.Driver.Apply(*st.op); err != nil {
				fail(fmt.Sprintf("%s: %v", st.label, err))
				rep.Diag = failureDiag(r.Driver.EvalContext(), nil)
				r.captureEvidence(&rep, c.Name)
				return rep
			}
		case st.assertion != nil:
			ctx := r.Driver.EvalContext()
			if st.assertion.Kind == "colorDelta" && baseline != nil {
				ctx.Baseline = baseline.Snapshot
			}
			res := specprobe.EvalV2(st.assertion, ctx)
			rep.Assertions = append(rep.Assertions, AssertionEvidence{
				Label: st.label, Kind: st.assertion.Kind,
				Value: res.Value, OK: res.OK, Skip: res.Skip,
			})
			if res.Skip != "" {
				rep.Skips = append(rep.Skips, fmt.Sprintf("%s: %s", st.label, res.Skip))
				continue
			}
			if !res.OK {
				fail(fmt.Sprintf("%s: got %v", st.label, res.Value))
				if rep.Diag == nil {
					rep.Diag = failureDiag(ctx, st.assertion)
				}
				if st.assertion.Kind == "colorDelta" {
					if rep.Diag == nil {
						rep.Diag = map[string]any{}
					}
					rep.Diag["frame_equal_baseline"] = framesEqual(ctx.Snapshot, ctx.Baseline)
					if r, ok := specprobe.ResolveRect(ctx.Rects, st.assertion.Anchor, st.assertion.Index); ok {
						rep.Diag["anchor_pixel_diff"] = regionPixelDiff(ctx.Snapshot, ctx.Baseline, r)
						rep.Diag["anchor_rect_assert"] = []float64{r.Min.X, r.Min.Y, r.Max.X - r.Min.X, r.Max.Y - r.Min.Y}
						if baseline != nil {
							if br, bok := specprobe.ResolveRect(baseline.Rects, st.assertion.Anchor, st.assertion.Index); bok {
								rep.Diag["anchor_rect_baseline"] = []float64{br.Min.X, br.Min.Y, br.Max.X - br.Min.X, br.Max.Y - br.Min.Y}
							}
						}
					}
				}
				continue
			}
		}
	}
	// Cleanup after (executor-builtin).
	for _, op := range cleanupOps() {
		_ = r.Driver.Apply(op)
	}
	switch {
	case len(rep.Failures) > 0:
		// 豁免命中 → warn(不计入退出码); 组件缺陷禁止入豁免 (豁免判定在 spec 侧).
		if _, ok := r.File.Exempted(c.Name); ok {
			rep.Status = "warn"
		} else {
			rep.Status = "fail"
			r.captureEvidence(&rep, c.Name)
		}
	case len(rep.Skips) > 0:
		rep.Status = "skip"
	default:
		rep.Status = "pass"
	}
	return rep
}

// captureEvidence saves before/after frames on failure (自动落证据帧).
func (r *Runner) captureEvidence(rep *CaseReport, caseName string) {
	if r.Evidence == "" || r.Driver == nil {
		return
	}
	if err := os.MkdirAll(r.Evidence, 0o755); err != nil {
		return
	}
	safe := sanitizeCaseName(caseName)
	if p, err := r.Driver.SaveEvidence(r.Evidence, safe+"_after"); err == nil {
		rep.Evidence = append(rep.Evidence, p)
	}
}

func sanitizeCaseName(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' {
			out = append(out, c)
		} else {
			out = append(out, '_')
		}
	}
	return string(out)
}

// Write renders the report JSON to path.
func (rep *Report) Write(path string) error {
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// pngSave is the shared evidence writer (frame → PNG file).
func pngSave(img image.Image, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// failureDiag snapshots the failure-time state: scroll, all popup-anchor
// rects, and the failing assertion's anchor/ref rects (K29: an empty fact
// alone cannot tell whether the click target was zero-sized, moved, or
// dismissed).
func failureDiag(ctx *specprobe.EvalContext, a *specprobe.AssertionV2) map[string]any {
	if ctx == nil {
		return nil
	}
	d := map[string]any{
		"scroll_y": ctx.ScrollY,
		"overlays": len(ctx.Overlays),
	}
	rectDiag := func(r rendering.Rect) []float64 {
		return []float64{r.Min.X, r.Min.Y, r.Max.X - r.Min.X, r.Max.Y - r.Min.Y}
	}
	for id, r := range ctx.Rects {
		if strings.Contains(id, "popup") {
			d["rect."+id] = rectDiag(r)
		}
	}
	if a != nil {
		if a.Anchor != "" {
			if r, ok := specprobe.ResolveRect(ctx.Rects, a.Anchor, a.Index); ok {
				d["assert_anchor"] = rectDiag(r)
			}
		}
		if a.Ref != "" {
			if r, ok := specprobe.ResolveRect(ctx.Rects, a.Ref, -1); ok {
				d["assert_ref"] = rectDiag(r)
			}
		}
	}
	return d
}

// framesEqual compares two frames on a pixel stride — for colorDelta
// failures this tells whether the assertion frame is the stale baseline
// frame (frame-sync bug) or a genuinely unchanged repaint (K30).
func framesEqual(a, b image.Image) bool {
	if a == nil || b == nil || a.Bounds() != b.Bounds() {
		return false
	}
	ba := a.Bounds()
	for y := ba.Min.Y; y < ba.Max.Y; y += 8 {
		for x := ba.Min.X; x < ba.Max.X; x += 8 {
			ar, ag, ab, aa := a.At(x, y).RGBA()
			br, bg, bb, bbl := b.At(x, y).RGBA()
			if ar != br || ag != bg || ab != bb || aa != bbl {
				return false
			}
		}
	}
	return true
}

// regionPixelDiff summarizes what changed inside one anchor rect between the
// assertion frame and the baseline (K31 tag TAG-d2 "no change" failures need
// to show whether the tag itself, a neighbour, or a global shift changed).
func regionPixelDiff(cur, base image.Image, r rendering.Rect) map[string]any {
	if cur == nil || base == nil {
		return nil
	}
	x0, y0 := int(r.Min.X), int(r.Min.Y)
	x1, y1 := int(r.Max.X), int(r.Max.Y)
	bb := cur.Bounds()
	if x0 < bb.Min.X {
		x0 = bb.Min.X
	}
	if y0 < bb.Min.Y {
		y0 = bb.Min.Y
	}
	if x1 > bb.Max.X {
		x1 = bb.Max.X
	}
	if y1 > bb.Max.Y {
		y1 = bb.Max.Y
	}
	var changed, total int
	var meanBefore, meanAfter [3]float64
	var samples [][2]int
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			ar, ag, ab, _ := base.At(x, y).RGBA()
			br, bg, bb2, _ := cur.At(x, y).RGBA()
			meanBefore[0] += float64(ar >> 8)
			meanBefore[1] += float64(ag >> 8)
			meanBefore[2] += float64(ab >> 8)
			meanAfter[0] += float64(br >> 8)
			meanAfter[1] += float64(bg >> 8)
			meanAfter[2] += float64(bb2 >> 8)
			total++
			if ar != br || ag != bg || ab != bb2 {
				changed++
				if len(samples) < 8 {
					samples = append(samples, [2]int{x - x0, y - y0})
				}
			}
		}
	}
	if total == 0 {
		return nil
	}
	for i := 0; i < 3; i++ {
		meanBefore[i] /= float64(total)
		meanAfter[i] /= float64(total)
	}
	return map[string]any{
		"changed":     changed,
		"total":       total,
		"mean_before": meanBefore,
		"mean_after":  meanAfter,
		"samples":     samples,
	}
}
