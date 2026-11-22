//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package main

// specauto.go — G2 notice-queue v2 重认证车道（facts 驱动：队列语义状态机）。

import (
	"fmt"
	"io"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
)

var g2Queue *kit.NoticeQueueInstance

func g2BuildInstances(themeName string) {
	baseCtx := kit.DefaultScopeCtx().WithTheme(uitest.ThemeTokens(themeName))
	g2Queue = kit.BuildNoticeQueue(baseCtx, kit.DefaultNoticeQueueProps())
	g2Queue.MessageInfo("G2 info")
	g2Queue.MessageSuccess("G2 success")
	g2Queue.MessageWarning("G2 warning")
}

func g2Facts() map[string]any {
	out := map[string]any{}
	if g2Queue == nil {
		g2BuildInstances("default")
	}
	out["g2.depth"] = float64(len(g2Queue.Messages()))
	tops := ""
	if ms := g2Queue.Messages(); len(ms) > 0 {
		tops = ms[len(ms)-1].Content
	}
	out["g2.top"] = tops
	return out
}

type g2Controller struct{ tokens theme.Tokens }

func (c g2Controller) Facts() map[string]any { return g2Facts() }
func (c g2Controller) ScrollY() float64      { return 0 }
func (c g2Controller) InjectPointer(input.PointerEvent) {
}
func (c g2Controller) InjectKey(input.KeyEvent) {}

func runG2SpecAuto(themeName string, out io.Writer) int {
	g2BuildInstances(themeName)
	specPath := "examples/kit/notice-queue/spec.json"
	return uitest.RunHeadless(g2Controller{tokens: uitest.ThemeTokens(themeName)},
		func() (rendering.RenderObject, func()) {
			return rendering.NewAbsoluteBox(1, 1), func() {}
		}, specPath, themeName, out)
}

var _ = fmt.Sprintf
