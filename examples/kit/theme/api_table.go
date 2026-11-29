//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package main

import "github.com/energye/gpui/examples/internal/doc"

// themeAPITable 桌面等价功能行（antd theme 算法/Seed/useToken 基座面）。
func themeAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "defaultAlgorithm", Type: "(seed) => Tokens", Default: "-", Desc: "默认主题算法：Seed → 全量 Token 派生"},
		{Name: "darkAlgorithm", Type: "(seed, base) => Tokens", Default: "-", Desc: "暗色算法：在默认派生上叠加暗色覆盖"},
		{Name: "compactAlgorithm", Type: "(seed, base) => Tokens", Default: "-", Desc: "紧凑算法：叠加紧凑尺寸覆盖"},
		{Name: "useToken", Type: "() => Tokens", Default: "-", Desc: "读取当前 Token 集（等价的 ctx.Theme()）"},
		{Name: "Seed", Type: "struct", Default: "-", Desc: "设计变量（ColorPrimary/BorderRadius/FontSize/SizeUnit 等，可自定义换肤）"},
	}
}