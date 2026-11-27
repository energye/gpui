//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package audit

import (
	"github.com/energye/gpui/uitest/specprobe"
)

// Driver abstracts the audit target (DEV_MODE §9): a real window (divider
// 试点接线) or a test fake. The runner only speaks this interface, so the
// whole execution/report path is unit-testable headlessly.
type Driver interface {
	// EvalContext snapshots the current frame state (laid-out tree anchors,
	// frame image, environment counters) for assertion evaluation.
	EvalContext() *specprobe.EvalContext
	// Apply performs one operation. Target resolution failures return an
	// error (the runner records it as a case failure, never a silent pass).
	Apply(op Op) error
	// SaveEvidence writes the failed case's frame as a NUMERIC fingerprint
	// JSON (dims/means/band ink counts — no image files, V1 数字证据通道,
	// 2026-11-21) and returns the path.
	SaveEvidence(dir, name string) (string, error)
}

// cleanupOps are the stability ops the runner injects around every case
// (executor-builtin: 用例不写清理步骤).
func cleanupOps() []Op {
	return []Op{
		{CloseOverlays: true},
		{MoveOut: true},
		{ScrollTop: true},
		{WaitFor: "settled"},
	}
}
