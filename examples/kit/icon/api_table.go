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

import "github.com/energye/gpui/examples/internal/doc"

// iconAPITable 渲染 antd 6.5.1 官方 API 的**桌面等价形态**功能行
// （官方 11 行镜像在 spec.api 保留对账；web 浏览器专属行 className/
// extraCommonProps 保留行位但标注 DIFF-005/006=C11 无对应物；文档扩展行
// createFromIconfontCN/getTwoToneColor/setTwoToneColor/type/fill 来自
// icon.md 正文 API 面）。[前缀] 标注所属分节（官方子表）。
// 行数 13 ≥ official.json api 数 11，audit L1 apiRows 断言数据源。
func iconAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "className", Type: "string", Default: "-", Desc: "[通用图标] 设置图标样式名（DIFF-005：C11 web CSS 钩子，桌面经 Size/Color 类型化直出）"},
		{Name: "rotate", Type: "number", Default: "-", Desc: "[通用图标] 图标旋转角度（静态 transform）"},
		{Name: "spin", Type: "boolean", Default: "false", Desc: "[通用图标] 是否有旋转动画（1s/圈 linear）"},
		{Name: "style", Type: "CSSProperties(fontSize/color)", Default: "-", Desc: "[通用图标] 设置图标样式（桌面 Size/Color 类型化等价）"},
		{Name: "twoToneColor", Type: "string | [string, string]", Default: "-", Desc: "[通用图标] 双色图标主色，或主色+次要色"},
		{Name: "component", Type: "ComponentType<CustomIconComponentProps>", Default: "-", Desc: "[自定义 Icon] 控制如何渲染图标（桌面离线 SVG 注册 CustomPainter）"},
		{Name: "extraCommonProps", Type: "Record<string, any>", Default: "{}", Desc: "[createFromIconfontCN] DOM 属性透传（DIFF-006：C11 桌面无对应物）"},
		{Name: "scriptUrl", Type: "string | string[]", Default: "-", Desc: "[createFromIconfontCN] iconfont 资源地址（桌面离线 Sources 多源，DIFF-001）"},
		{Name: "createFromIconfontCN", Type: "(options) => IconFont", Default: "-", Desc: "[文档扩展] 创建 iconfont 离线族（多源覆盖序）"},
		{Name: "getTwoToneColor", Type: "() => string | [string, string]", Default: "-", Desc: "[文档扩展] 全局双色主色查询"},
		{Name: "setTwoToneColor", Type: "(color) => void", Default: "-", Desc: "[文档扩展] 全局双色主色设置（次要色 generate(primary)[0] 派生）"},
		{Name: "type", Type: "string", Default: "-", Desc: "[文档扩展] iconfont 字形类型名（经离线 source 解析为 painter）"},
		{Name: "fill", Type: "currentColor", Default: "currentColor", Desc: "[svg 属性] 单色继承宿主文字色；双色=主/次要色路径分派"},
	}
}
