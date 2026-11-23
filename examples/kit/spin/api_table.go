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

// spinAPITable 桌面等价功能行（官方 11 去重逐名镜像）。
func spinAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (in", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "delay", Type: "number (毫秒)", Default: "-", Desc: "延迟显示加载效果的时间（防止闪烁）"},
		{Name: "description", Type: "ReactNode", Default: "-", Desc: "可以自定义描述文案"},
		{Name: "fullscreen", Type: "boolean", Default: "false", Desc: "显示带有 `Spin` 组件的背景"},
		{Name: "indicator", Type: "ReactNode", Default: "-", Desc: "加载指示符"},
		{Name: "percent", Type: "number | 'auto'", Default: "-", Desc: "展示进度，当设置 `percent=\"auto\"` 时会预估一个永远不会停止的进度"},
		{Name: "size", Type: "string", Default: "medium", Desc: "组件大小，可选值为 `small` `medium` `large`"},
		{Name: "spinning", Type: "boolean", Default: "true", Desc: "是否为加载中状态"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "tip", Type: "ReactNode", Default: "-", Desc: "当作为包裹元素时，可以自定义描述文案。已废弃，请使用 `description`"},
		{Name: "wrapperClassName", Type: "string", Default: "-", Desc: "包装器的类属性。已废弃，请使用 `classNames.root`"},
	}
}
