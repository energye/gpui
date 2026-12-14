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

// rateAPITable 桌面等价功能行（官方 15 逐名镜像 + character per-index 扩展）。
func rateAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "count", Type: "number", Default: "5", Desc: "[Rate] 星星数"},
		{Name: "value", Type: "number", Default: "-", Desc: "[Rate] 受控值"},
		{Name: "defaultValue", Type: "number", Default: "0", Desc: "[Rate] 非受控初值"},
		{Name: "allowHalf", Type: "boolean", Default: "false", Desc: "[Rate] 半星（左半亮+半区命中 0.5 步进）"},
		{Name: "allowClear", Type: "boolean", Default: "true", Desc: "[Rate] 点击已选星清零"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "[Rate] 只读"},
		{Name: "character", Type: "ReactNode | (props)=>ReactNode", Default: "<StarFilled />", Desc: "[Rate] 自定义字符（桌面 icon 名/文本等价；函数形态挂账 DIFF-004）"},
		{Name: "size", Type: "'small' | 'medium' | 'large'", Default: "medium", Desc: "[Rate] 尺寸（15/20/25=controlHeight 档×0.625）"},
		{Name: "tooltips", Type: "string[]", Default: "-", Desc: "[Rate] 每星文案（浮层面挂账 DIFF-001 F4；desc 文字联动已实现）"},
		{Name: "onChange", Type: "function(value: number)", Default: "-", Desc: "[Rate] 变化回调"},
		{Name: "onHoverChange", Type: "function(value: number)", Default: "-", Desc: "[Rate] 悬停预览回调（hover 预览面挂账 DIFF-002）"},
		{Name: "keyboard/autoFocus/onFocus/onBlur/onKeyDown", Type: "boolean/function", Default: "-", Desc: "[Rate] 键盘面（Keyboard/AutoFocus + OnFocus/OnBlur/OnKeyDown）"},
		{Name: "classNames/styles", Type: "Record<SemanticDOM, ...>", Default: "-", Desc: "[Rate] 语义类名/样式（类型化 StarColor/StarBg；剩余挂账 DIFF-005）"},
		{Name: "CharacterIconsByIndex", Type: "map[int]string", Default: "-", Desc: "[扩展] per-index 图标（官方 customIcons map 桌面等价）"},
		{Name: "CharacterTextsByIndex", Type: "map[int]string", Default: "-", Desc: "[扩展] per-index 文本（官方 character 函数数字形态桌面等价）"},
	}
}
