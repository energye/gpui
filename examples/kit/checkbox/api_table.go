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

// checkboxAPITable 桌面等价功能行（官方 Checkbox 9+Group 9=18 逐名镜像）。
func checkboxAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "checked", Type: "boolean", Default: "false", Desc: "[Checkbox] 受控选中"},
		{Name: "defaultChecked", Type: "boolean", Default: "false", Desc: "[Checkbox] 非受控初值"},
		{Name: "indeterminate", Type: "boolean", Default: "false", Desc: "[Checkbox] 半选（primary 方块 fontSizeLG/2）"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "[Checkbox] 失效（containerDisabled 底/textDisabled 文案）"},
		{Name: "onChange", Type: "(e: CheckboxChangeEvent) => void", Default: "-", Desc: "[Checkbox] 变化回调（桌面等价 checked）"},
		{Name: "onBlur/onFocus", Type: "function()", Default: "-", Desc: "[Checkbox] 焦点回调（挂账 DIFF-007）"},
		{Name: "classNames", Type: "Record<SemanticDOM, string>", Default: "-", Desc: "[Checkbox] 语义类名（root/icon/label，挂账 DIFF-005）"},
		{Name: "styles", Type: "Record<SemanticDOM, CSSProperties>", Default: "-", Desc: "[Checkbox] 语义样式（类型化 BoxBg/BoxBorderColor/LabelColor）"},
		{Name: "autoFocus", Type: "boolean", Default: "false", Desc: "[Checkbox] 自动聚焦（挂账 DIFF-004）"},
		{Name: "options", Type: "string[] | number[] | Option[]", Default: "[]", Desc: "[Group] 选项（桌面结构体 Label/Value/Disabled）"},
		{Name: "value", Type: "(string | number | boolean)[]", Default: "[]", Desc: "[Group] 受控值列表"},
		{Name: "defaultValue", Type: "(string | number)[]", Default: "[]", Desc: "[Group] 非受控初值列表"},
		{Name: "onChange (Group)", Type: "(checkedValue: T[]) => void", Default: "-", Desc: "[Group] 值列表变化回调"},
		{Name: "disabled (Group)", Type: "boolean", Default: "false", Desc: "[Group] 整组失效"},
		{Name: "name (Group)", Type: "string", Default: "-", Desc: "[Group] 原生 name（挂账 DIFF-008）"},
		{Name: "title/className/style", Type: "string | CSSProperties", Default: "-", Desc: "[Group] web DOM 面（挂账 DIFF-005）"},
		{Name: "Group children 内嵌", Type: "ReactNode", Default: "-", Desc: "[Group] 内嵌 Checkbox+Grid 布局（span 面挂账 DIFF-010，窗内基础 Row 等价）"},
		{Name: "blur()/focus()/nativeElement", Type: "ref 方法", Default: "-", Desc: "[ref] 焦点方法（挂账 DIFF-007）/DOM 节点（web 专属）"},
	}
}
