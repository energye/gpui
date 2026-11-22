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

// specauto.go — G1 modal-host v2 重认证车道（facts 驱动：宿主语义状态机
// 无渲染树依赖，headless 空盒满足 runner 非 nil 契约）。

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
)

// g1Host 保存宿主实例供 Facts 读数（headless 与真窗同源）。
var g1Host *kit.ModalHostInstance

func g1BuildInstances(themeName string) {
	baseCtx := kit.DefaultScopeCtx()
	skinTokens := baseCtx.Theme
	skinTokens.ColorPrimary = theme.Hex("#722ed1")
	baseCtx = baseCtx.WithTheme(uitest.ThemeTokens(themeName))
	skinCtx := baseCtx.WithTheme(skinTokens)

	g1Host = kit.BuildModalHost(baseCtx, kit.DefaultModalHostProps())
	g1Host.Confirm(kit.DefaultModalHostConfirmConfig())
	g1Host.Info(kit.DefaultModalHostConfirmConfig())
	g1Host.Warning(kit.DefaultModalHostConfirmConfig())
	_ = kit.BuildModalHost(skinCtx, kit.DefaultModalHostProps())
}

func g1Facts() map[string]any {
	out := map[string]any{}
	if g1Host == nil {
		g1BuildInstances("default")
	}
	out["g1.depth"] = float64(g1Host.Depth())
	for i, e := range g1Host.Entries() {
		out[fmt.Sprintf("g1.entry%d.z", i)] = float64(e.ZIndex)
		out[fmt.Sprintf("g1.entry%d.open", i)] = e.Open
		out[fmt.Sprintf("g1.entry%d.kind", i)] = string(e.Kind)
	}
	return out
}

type g1Controller struct{ tokens theme.Tokens }

func (c g1Controller) Facts() map[string]any { return g1Facts() }
func (c g1Controller) ScrollY() float64      { return 0 }
func (c g1Controller) InjectPointer(input.PointerEvent) {
}
func (c g1Controller) InjectKey(input.KeyEvent) {}

// runG1SpecAuto：空盒 root + facts 驱动（栈语义断言不依赖渲染树）。
func runG1SpecAuto(themeName string, out io.Writer) int {
	g1BuildInstances(themeName)
	specPath := "examples/kit/modal-host/spec.json"
	return uitest.RunHeadless(g1Controller{tokens: uitest.ThemeTokens(themeName)},
		func() (rendering.RenderObject, func()) {
			return rendering.NewAbsoluteBox(1, 1), func() {}
		}, specPath, themeName, out)
}

var _ = json.Marshal
var _ = fmt.Sprintf
