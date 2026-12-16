//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package audit

// Fake-driver runner tests: execution order, pass/fail/skip/warn accounting,
// exit-code semantics, template expansion through the whole pipeline, builtin
// cleanup and evidence capture.

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest/specprobe"
)

// fakeDriver records ops and serves a mutable EvalContext.
type fakeDriver struct {
	ops        []string
	root       rendering.RenderObject
	snapshot   image.Image
	overlays   map[string]int
	focused    string
	evidenceOK bool
}

func (f *fakeDriver) EvalContext() *specprobe.EvalContext {
	return &specprobe.EvalContext{
		Rects:         map[string]rendering.Rect{"t-b": {Min: rendering.Point{X: 0, Y: 0}, Max: rendering.Point{X: 20, Y: 20}}},
		Texts:         map[string]string{},
		Snapshot:      f.snapshot,
		Tokens:        theme.DefaultTokens(),
		FocusedAnchor: f.focused,
		Overlays:      f.overlays,
	}
}

func (f *fakeDriver) Apply(op Op) error {
	f.ops = append(f.ops, opLabel(op))
	return nil
}

func (f *fakeDriver) SaveEvidence(dir, name string) (string, error) {
	if !f.evidenceOK || f.snapshot == nil {
		return "", os.ErrInvalid
	}
	p := filepath.Join(dir, name+".png")
	if err := pngSave(f.snapshot, p); err != nil {
		return "", err
	}
	return p, nil
}

func opLabel(op Op) string {
	switch {
	case op.Click != nil:
		return "click:" + op.Click.Anchor
	case op.Key != "":
		return "key:" + op.Key
	case op.MoveOut:
		return "moveOut"
	case op.CloseOverlays:
		return "closeOverlays"
	case op.WaitFor != "":
		return "wait:" + op.WaitFor
	case op.Wheel != nil:
		return "wheel"
	case op.Hover != nil:
		return "hover:" + op.Hover.Anchor
	case op.TypeText != "":
		return "type:" + op.TypeText
	case op.ScrollTo != "":
		return "scrollTo:" + op.ScrollTo
	}
	return "?"
}

func fakeTree() rendering.RenderObject {
	b1 := rendering.NewRenderColorBox(20, 20, 0, 0, 0, 0)
	row := rendering.NewRenderFlex(true, 0, 0, false, []rendering.FlexItem{{Child: b1}})
	row.Layout(rendering.Constraints{MaxWidth: 100, MaxHeight: 50})
	return row
}

func redFrame() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 40, 30))
	for y := 0; y < 20; y++ {
		for x := 0; x < 20; x++ {
			img.Set(x, y, color.RGBA{R: 0xff, A: 0xff})
		}
	}
	return img
}

func sampleFile() *CaseFile {
	return &CaseFile{
		ID: "demo",
		Structure: Structure{
			Sections: []string{"基础"},
			APIRows:  3,
		},
		Sections: []Section{{
			Name: "基础",
			Cases: []Case{
				{
					Name: "存在与颜色",
					When: []Op{{Click: &TargetRef{Anchor: "t-b"}}, {Key: "Escape"}},
					Then: []Then{
						{AssertionV2: specprobe.AssertionV2{Kind: "exists", Anchor: "t-b"}},
						{AssertionV2: specprobe.AssertionV2{Kind: "color", Anchor: "t-b", Color: "#ff0000", Tolerance: 8}},
					},
				},
			},
		}},
	}
}

func TestRunnerPassAndExitCode(t *testing.T) {
	d := &fakeDriver{root: fakeTree(), snapshot: redFrame()}
	r := &Runner{Component: "demo", File: sampleFile(), Driver: d, Mode: "fake"}
	rep := r.Run()
	if !rep.Pass || rep.Failed != 0 {
		t.Fatalf("want pass, got %+v", rep.Cases)
	}
	// Executor-builtin cleanup ran before AND after the case.
	joined := strings.Join(d.ops, ",")
	if !strings.Contains(joined, "closeOverlays,moveOut,?,wait:settled,click:t-b,key:Escape") {
		t.Fatalf("ops = %v", d.ops)
	}
	if strings.Count(joined, "closeOverlays") != 2 {
		t.Fatalf("cleanup must run before and after: %v", d.ops)
	}
}

func TestRunnerFailCountsAsExitCode(t *testing.T) {
	d := &fakeDriver{root: fakeTree(), snapshot: redFrame()}
	f := sampleFile()
	f.Sections[0].Cases[0].Then = append(f.Sections[0].Cases[0].Then,
		Then{AssertionV2: specprobe.AssertionV2{Kind: "color", Anchor: "t-b", Color: "#00ff00", Tolerance: 8}})
	r := &Runner{Component: "demo", File: f, Driver: d, Mode: "fake"}
	rep := r.Run()
	if rep.Failed != 1 || rep.Pass {
		t.Fatalf("want 1 failure, got %+v", rep)
	}
	// 退出码 = 用例失败数 (报告失败数即进程退出码)。
	if rep.Cases[0].Status != "fail" || len(rep.Cases[0].Failures) != 1 {
		t.Fatalf("case report = %+v", rep.Cases[0])
	}
}

func TestRunnerEvidenceOnFailure(t *testing.T) {
	dir := t.TempDir()
	d := &fakeDriver{root: fakeTree(), snapshot: redFrame(), evidenceOK: true}
	f := sampleFile()
	f.Sections[0].Cases[0].Then = []Then{
		{AssertionV2: specprobe.AssertionV2{Kind: "color", Anchor: "t-b", Color: "#00ff00", Tolerance: 8}},
	}
	r := &Runner{Component: "demo", File: f, Driver: d, Evidence: dir, Mode: "fake"}
	rep := r.Run()
	if len(rep.Cases[0].Evidence) == 0 {
		t.Fatalf("failure must capture evidence: %+v", rep.Cases[0])
	}
	if _, err := os.Stat(rep.Cases[0].Evidence[0]); err != nil {
		t.Fatalf("evidence file missing: %v", err)
	}
}

func TestRunnerSkipNotFail(t *testing.T) {
	// Pixel assertion without snapshot → Skip (不假绿也不误红).
	d := &fakeDriver{root: fakeTree()}
	f := sampleFile()
	f.Sections[0].Cases[0].Then = []Then{
		{AssertionV2: specprobe.AssertionV2{Kind: "color", Anchor: "t-b", Color: "#ff0000"}},
	}
	r := &Runner{Component: "demo", File: f, Driver: d, Mode: "fake"}
	rep := r.Run()
	if rep.Failed != 0 || rep.Skipped != 1 || rep.Cases[0].Status != "skip" {
		t.Fatalf("want skip accounting: %+v", rep)
	}
}

func TestRunnerExemptionWarns(t *testing.T) {
	d := &fakeDriver{root: fakeTree(), snapshot: redFrame()}
	f := sampleFile()
	f.Sections[0].Cases[0].Then = []Then{
		{AssertionV2: specprobe.AssertionV2{Kind: "color", Anchor: "t-b", Color: "#00ff00", Tolerance: 8}},
	}
	f.Exemptions = []Exemption{{Case: "存在与颜色", Reason: "基准语义下无变化"}}
	r := &Runner{Component: "demo", File: f, Driver: d, Mode: "fake"}
	rep := r.Run()
	if rep.Failed != 0 || rep.Warn != 1 || rep.Cases[0].Status != "warn" {
		t.Fatalf("exemption must downgrade to warn: %+v", rep)
	}
}

func TestRunnerStaleSections(t *testing.T) {
	d := &fakeDriver{root: fakeTree()}
	f := sampleFile()
	f.Structure.Sections = []string{"基础", "多出来的分区"}
	r := &Runner{Component: "demo", File: f, Driver: d, Mode: "fake"}
	rep := r.Run()
	if rep.Failed != 1 || !strings.Contains(rep.Cases[0].Failures[0], "stale") {
		t.Fatalf("stale case file must fail L1: %+v", rep.Cases[0])
	}
}

func TestRunnerToggleTemplate(t *testing.T) {
	d := &fakeDriver{root: fakeTree(), snapshot: redFrame()}
	f := &CaseFile{
		Structure: Structure{Sections: []string{"开关"}},
		Sections: []Section{{
			Name: "开关",
			Cases: []Case{{
				Name: "toggle 往返",
				Then: []Then{{Template: "toggle", Params: map[string]string{
					"target": "t-b", "indicator": "t-b", "color_on": "#ff0000", "color_off": "#ff0000",
				}}},
			}},
		}},
	}
	r := &Runner{Component: "demo", File: f, Driver: d, Mode: "fake"}
	rep := r.Run()
	if !rep.Pass {
		t.Fatalf("toggle template must pass (red==red): %+v", rep.Cases)
	}
	// Expansion order: click, assert(on), click, assert(off).
	clicks := 0
	for _, op := range d.ops {
		if op == "click:t-b" {
			clicks++
		}
	}
	if clicks != 2 {
		t.Fatalf("toggle must click twice, ops=%v", d.ops)
	}
}

func TestRunnerOverlayDismissTemplate(t *testing.T) {
	d := &fakeDriver{root: fakeTree(), overlays: map[string]int{"popup": 0}}
	f := &CaseFile{
		Structure: Structure{Sections: []string{"浮层"}},
		Sections: []Section{{
			Name: "浮层",
			Cases: []Case{{
				Name: "dismiss",
				Then: []Then{{Template: "overlay-dismiss", Params: map[string]string{"band": "popup"}}},
			}},
		}},
	}
	// overlays 归零 → 出现断言(count=1)失败 → 模板链路可驱动失败路径。
	r := &Runner{Component: "demo", File: f, Driver: d, Mode: "fake"}
	rep := r.Run()
	if rep.Failed != 1 {
		t.Fatalf("overlay count 1 must fail on closed state: %+v", rep.Cases)
	}
	if !strings.Contains(strings.Join(d.ops, ","), "key:Escape") {
		t.Fatalf("template must inject Escape: %v", d.ops)
	}
}

func TestFramesEqual(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 32, 32))
	b := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for i := range a.Pix {
		a.Pix[i] = 7
		b.Pix[i] = 7
	}
	if !framesEqual(a, b) {
		t.Fatal("identical frames must compare equal")
	}
	b.Set(8, 8, color.RGBA{9, 9, 9, 9})
	if framesEqual(a, b) {
		t.Fatal("different pixel must compare unequal")
	}
	if framesEqual(a, nil) {
		t.Fatal("nil frame must compare unequal")
	}
}

// K31: colorDelta failure diagnostics report which pixels inside the anchor
// rect changed between baseline and assertion frame (stale frame vs real no-op).
func TestRegionPixelDiff(t *testing.T) {
	base := image.NewRGBA(image.Rect(0, 0, 20, 10))
	cur := image.NewRGBA(image.Rect(0, 0, 20, 10))
	for y := 0; y < 10; y++ {
		for x := 0; x < 20; x++ {
			base.Set(x, y, color.RGBA{R: 250, G: 250, B: 250, A: 255})
			cur.Set(x, y, color.RGBA{R: 250, G: 250, B: 250, A: 255})
		}
	}
	for x := 0; x < 4; x++ {
		cur.Set(x, 0, color.RGBA{R: 100, G: 100, B: 100, A: 255})
	}
	diff := regionPixelDiff(cur, base, rendering.Rect{Min: rendering.Point{X: 0, Y: 0}, Max: rendering.Point{X: 20, Y: 10}})
	if diff == nil {
		t.Fatal("regionPixelDiff returned nil")
	}
	if got := diff["changed"].(int); got != 4 {
		t.Fatalf("changed=%d, want 4", got)
	}
	if got := diff["total"].(int); got != 200 {
		t.Fatalf("total=%d, want 200", got)
	}
	samples, _ := diff["samples"].([][2]int)
	if len(samples) != 4 {
		t.Fatalf("samples=%d, want 4", len(samples))
	}
	// Same frame → zero changed (genuine no-op).
	same := regionPixelDiff(base, base, rendering.Rect{Min: rendering.Point{X: 0, Y: 0}, Max: rendering.Point{X: 20, Y: 10}})
	if same == nil || same["changed"].(int) != 0 {
		t.Fatalf("identical frames changed=%v, want 0", same)
	}
	if regionPixelDiff(nil, base, rendering.Rect{}) != nil {
		t.Fatal("nil frame must return nil")
	}
}
