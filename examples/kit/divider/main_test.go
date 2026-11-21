//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// TestDividerAuditHeadless pins the divider pilot's headless audit verdict
// (DEV_MODE Step 8): every headless-runnable case green, real-window-only
// cases explicitly skipped (case mode=real-window), fixture drift guard armed.
// 真窗车道由 -audit 承接（回归脚本双车道，隔离环境）。

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
)

func TestDividerAuditHeadless(t *testing.T) {
	var out strings.Builder
	code := uitest.RunHeadless(headlessController{tokens: theme.DefaultTokens()},
		func() (rendering.RenderObject, func()) {
			return kit.HeadlessTree(dividerPage{}, windowW, 6000)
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
	if len(full.Cases) < 22 {
		t.Fatalf("case count = %d, want >= 22 (G 系列+S 系列)", len(full.Cases))
	}
	// 真窗专用用例必须显式 skip（mode=real-window），不允许静默缺失。
	for _, c := range full.Cases {
		if c.Status == "skip" && !strings.Contains(out.String(), "case mode=real-window") &&
			!strings.Contains(out.String(), "needs snapshot") {
			t.Fatalf("unexpected skip class: %+v", c)
		}
	}
}
