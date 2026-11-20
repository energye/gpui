//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestDividerSpecAuto pins the headless spec matrix verdict: every light
// theme cell asserts green, dark/compact cells skip until their seed
// derivations land, and the report is machine-clean.
func TestDividerSpecAuto(t *testing.T) {
	var out strings.Builder
	code := runSpecAuto("spec.json", &out)
	rep := parseReport(t, out.String())

	if rep.CoveredCells == 0 {
		t.Fatal("no cells covered")
	}
	if rep.Assertions.Ran == 0 {
		t.Fatal("no assertions ran")
	}
	if rep.Assertions.Failed != 0 {
		t.Fatalf("spec matrix failures: %v", rep.Failures)
	}
	if !rep.Pass || code != 0 {
		t.Fatalf("spec-auto must pass: code=%d pass=%v", code, rep.Pass)
	}
	// Dark/compact derivations pending: their cells must be explicitly
	// skipped (never silently missing).
	if rep.SkippedCells == 0 {
		t.Fatal("dark/compact cells must appear as explicit skips")
	}
	if !strings.Contains(out.String(), `"pass": true`) {
		t.Fatal("verdict JSON must carry pass=true")
	}
}

func parseReport(t *testing.T, out string) *SpecAutoReport {
	t.Helper()
	var rep SpecAutoReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("parse report: %v (out=%s)", err, out[:min(len(out), 200)])
	}
	return &rep
}
