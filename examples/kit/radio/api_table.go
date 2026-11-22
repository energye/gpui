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

// radioAPITable 桌面等价功能行（官方 Radio/Radio.Button+Group+OptionType 三表逐名镜像）。
func radioAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "checked", Type: "boolean", Default: "false", Desc: "[Radio] 受控选中"},
		{Name: "defaultChecked", Type: "boolean", Default: "false", Desc: "[Radio] 非受控初值"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "[Radio] 失效（containerDisabled 底/textDisabled 圆点）"},
		{Name: "value", Type: "any", Default: "-", Desc: "[Radio] 该 radio 的值（Group 单值比较键）"},
		{Name: "onChange", Type: "function(e)", Default: "-", Desc: "[Radio] 选中回调（桌面等价 checked）"},
		{Name: "autoFocus", Type: "boolean", Default: "false", Desc: "[Radio] 自动聚焦（挂账 DIFF-004）"},
		{Name: "classNames/styles", Type: "Record<SemanticDOM, ...>", Default: "-", Desc: "[Radio] 语义类名/样式（类型化 DotColor/LabelColor；剩余挂账 DIFF-005）"},
		{Name: "options", Type: "string[] | number[] | Option[]", Default: "-", Desc: "[Group] 选项（桌面结构体 Label/Value/Disabled）"},
		{Name: "value/defaultValue (Group)", Type: "any", Default: "-", Desc: "[Group] 受控/非受控单值"},
		{Name: "onChange (Group)", Type: "function(e)", Default: "-", Desc: "[Group] 单值变化回调"},
		{Name: "disabled (Group)", Type: "boolean", Default: "false", Desc: "[Group] 整组失效"},
		{Name: "optionType", Type: "'default' | 'button'", Default: "default", Desc: "[Group] options 直出形态（button=Radio.Button 面）"},
		{Name: "buttonStyle", Type: "'outline' | 'solid'", Default: "outline", Desc: "[Group] 按钮面选中消费（outline=container 底/primary 字；solid=primary 底/白字）"},
		{Name: "size", Type: "'large' | 'medium' | 'small'", Default: "medium", Desc: "[Group] 按钮面档（40/32/24 + radiusLG/Radius/RadiusSM）"},
		{Name: "name", Type: "string", Default: "-", Desc: "[Group] 原生 name（挂账 DIFF-008）"},
		{Name: "orientation/vertical", Type: "'horizontal' | 'vertical' / boolean", Default: "horizontal", Desc: "[Group] 纵向布局面（挂账 DIFF-009）"},
		{Name: "block", Type: "boolean", Default: "false", Desc: "[Group] flex 铺满面（挂账 DIFF-011）"},
		{Name: "OptionType 选项字段", Type: "label/value/disabled/className/style/title/id/onChange/required", Default: "-", Desc: "[CheckboxOptionType] 选项字段（桌面 Label/Value/Disabled；web 面挂账 DIFF-005）"},
		{Name: "blur()/focus()/nativeElement", Type: "ref 方法", Default: "-", Desc: "[ref] 焦点方法（挂账 DIFF-007）/DOM 节点（web 专属）"},
	}
}
