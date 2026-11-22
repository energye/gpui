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

// switchAPITable 桌面等价功能行（官方 13 逐名镜像 + autoFocus 扩展）。
func switchAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "checked", Type: "boolean", Default: "false", Desc: "[Switch] 受控选中（checked|value 5.12 别名合并消费）"},
		{Name: "defaultChecked", Type: "boolean", Default: "false", Desc: "[Switch] 非受控初值（defaultChecked|defaultValue 别名合并）"},
		{Name: "checkedChildren", Type: "ReactNode", Default: "-", Desc: "[Switch] 打开态内容（桌面文本等价；图标/组合 face 挂账 DIFF-002）"},
		{Name: "unCheckedChildren", Type: "ReactNode", Default: "-", Desc: "[Switch] 关闭态内容（同上）"},
		{Name: "size", Type: "'medium' | 'small'", Default: "medium", Desc: "[Switch] 尺寸（legacy 'default' 同 medium）"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "[Switch] 失效（整体 opacity 0.65；mergedDisabled 同 loading）"},
		{Name: "loading", Type: "boolean", Default: "false", Desc: "[Switch] 加载中（把手 spinner+阻断；spin 旋转动效挂账 DIFF-003）"},
		{Name: "autoFocus", Type: "boolean", Default: "false", Desc: "[Switch] 自动聚焦（挂账 DIFF-004）"},
		{Name: "onChange", Type: "function(checked, event)", Default: "-", Desc: "[Switch] 变化回调"},
		{Name: "onClick", Type: "function(checked, event)", Default: "-", Desc: "[Switch] 点击回调"},
		{Name: "value", Type: "boolean", Default: "-", Desc: "[Switch] checked 别名（5.12+）"},
		{Name: "defaultValue", Type: "boolean", Default: "-", Desc: "[Switch] defaultChecked 别名"},
		{Name: "classNames", Type: "Record<SemanticDOM, string>", Default: "-", Desc: "[Switch] 语义类名（root/content/indicator，挂账 DIFF-005 C11）"},
		{Name: "styles", Type: "Record<SemanticDOM, CSSProperties>", Default: "-", Desc: "[Switch] 语义样式（类型化 TrackBg；content/indicator 挂账 C11）"},
	}
}
