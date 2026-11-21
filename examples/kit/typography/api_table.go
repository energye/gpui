//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

import "github.com/energye/gpui/examples/internal/doc"

// typographyAPITable mirrors antd 6.5.1 官方 API 全表逐行（75 行 =
// official.json api 数，机器提取于 components/typography/index.zh-CN.md，
// audit L1 apiRows 断言数据源；[前缀] 标注所属分节（官方子表）。
func typographyAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "actions", Type: "actions", Default: "-", Desc: "[Text] 配置操作栏"},
		{Name: "classNames", Type: "Record | (info: { props })=> Record", Default: "-", Desc: "[Text] 用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "code", Type: "boolean", Default: "false", Desc: "[Text] 添加代码样式"},
		{Name: "copyable", Type: "boolean | copyable", Default: "false", Desc: "[Text] 是否可拷贝，为对象时可进行各种自定义"},
		{Name: "delete", Type: "boolean", Default: "false", Desc: "[Text] 添加删除线样式"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "[Text] 禁用文本"},
		{Name: "editable", Type: "boolean | editable", Default: "false", Desc: "[Text] 是否可编辑，为对象时可对编辑进行控制"},
		{Name: "ellipsis", Type: "boolean | Omit", Default: "false", Desc: "[Text] 自动溢出省略，为对象时不能设置省略行数、是否可展开、onExpand 展开事件。不同于 Typography.Paragraph，Text 组件自身不带 100% 宽度样式，因而默认情况下初次缩略后宽度便不再变化。如果需要自适应宽度，请手动配置宽度样式"},
		{Name: "italic", Type: "boolean", Default: "false", Desc: "[Text] 是否斜体"},
		{Name: "keyboard", Type: "boolean", Default: "false", Desc: "[Text] 添加键盘样式"},
		{Name: "mark", Type: "boolean", Default: "false", Desc: "[Text] 添加标记样式"},
		{Name: "strong", Type: "boolean", Default: "false", Desc: "[Text] 是否加粗"},
		{Name: "styles", Type: "Record | (info: { props })=> Record", Default: "-", Desc: "[Text] 用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "type", Type: "`secondary` | `success` | `warning` | `danger`", Default: "-", Desc: "[Text] 文本类型"},
		{Name: "underline", Type: "boolean", Default: "false", Desc: "[Text] 添加下划线样式"},
		{Name: "onClick", Type: "(event) => void", Default: "-", Desc: "[Text] 点击 Text 时的回调"},
		{Name: "actions", Type: "actions", Default: "-", Desc: "[Title] 配置操作栏"},
		{Name: "classNames", Type: "Record | (info: { props })=> Record", Default: "-", Desc: "[Title] 用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "code", Type: "boolean", Default: "false", Desc: "[Title] 添加代码样式"},
		{Name: "copyable", Type: "boolean | copyable", Default: "false", Desc: "[Title] 是否可拷贝，为对象时可进行各种自定义"},
		{Name: "delete", Type: "boolean", Default: "false", Desc: "[Title] 添加删除线样式"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "[Title] 禁用文本"},
		{Name: "editable", Type: "boolean | editable", Default: "false", Desc: "[Title] 是否可编辑，为对象时可对编辑进行控制"},
		{Name: "ellipsis", Type: "boolean | ellipsis", Default: "false", Desc: "[Title] 自动溢出省略，为对象时可设置省略行数、是否可展开、添加后缀等"},
		{Name: "italic", Type: "boolean", Default: "false", Desc: "[Title] 是否斜体"},
		{Name: "level", Type: "number: 1, 2, 3, 4, 5", Default: "1", Desc: "[Title] 重要程度，相当于 `h1`、`h2`、`h3`、`h4`、`h5`"},
		{Name: "mark", Type: "boolean", Default: "false", Desc: "[Title] 添加标记样式"},
		{Name: "styles", Type: "Record | (info: { props })=> Record", Default: "-", Desc: "[Title] 用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "type", Type: "`secondary` | `success` | `warning` | `danger`", Default: "-", Desc: "[Title] 文本类型"},
		{Name: "underline", Type: "boolean", Default: "false", Desc: "[Title] 添加下划线样式"},
		{Name: "onClick", Type: "(event) => void", Default: "-", Desc: "[Title] 点击 Title 时的回调"},
		{Name: "actions", Type: "actions", Default: "-", Desc: "[Paragraph] 配置操作栏"},
		{Name: "classNames", Type: "Record | (info: { props })=> Record", Default: "-", Desc: "[Paragraph] 用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "code", Type: "boolean", Default: "false", Desc: "[Paragraph] 添加代码样式"},
		{Name: "copyable", Type: "boolean | copyable", Default: "false", Desc: "[Paragraph] 是否可拷贝，为对象时可进行各种自定义"},
		{Name: "delete", Type: "boolean", Default: "false", Desc: "[Paragraph] 添加删除线样式"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "[Paragraph] 禁用文本"},
		{Name: "editable", Type: "boolean | editable", Default: "false", Desc: "[Paragraph] 是否可编辑，为对象时可对编辑进行控制"},
		{Name: "ellipsis", Type: "boolean | ellipsis", Default: "false", Desc: "[Paragraph] 自动溢出省略，为对象时可设置省略行数、是否可展开、添加后缀等"},
		{Name: "italic", Type: "boolean", Default: "false", Desc: "[Paragraph] 是否斜体"},
		{Name: "mark", Type: "boolean", Default: "false", Desc: "[Paragraph] 添加标记样式"},
		{Name: "strong", Type: "boolean", Default: "false", Desc: "[Paragraph] 是否加粗"},
		{Name: "styles", Type: "Record | (info: { props })=> Record", Default: "-", Desc: "[Paragraph] 用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "type", Type: "`secondary` | `success` | `warning` | `danger`", Default: "-", Desc: "[Paragraph] 文本类型"},
		{Name: "underline", Type: "boolean", Default: "false", Desc: "[Paragraph] 添加下划线样式"},
		{Name: "onClick", Type: "(event) => void", Default: "-", Desc: "[Paragraph] 点击 Paragraph 时的回调"},
		{Name: "placement", Type: "`start` | `end`", Default: "`end`", Desc: "[actions 配置] 设置操作栏相对于文本的位置"},
		{Name: "format", Type: "'text/plain' | 'text/html'", Default: "-", Desc: "[copyable 配置] 剪切板数据的 Mime Type"},
		{Name: "icon", Type: "\\[ReactNode, ReactNode]", Default: "-", Desc: "[copyable 配置] 自定义拷贝图标：\\[默认图标, 拷贝后的图标]"},
		{Name: "tabIndex", Type: "number", Default: "0", Desc: "[copyable 配置] 自定义复制按钮的 tabIndex"},
		{Name: "text", Type: "string", Default: "-", Desc: "[copyable 配置] 拷贝到剪切板里的文本"},
		{Name: "tooltips", Type: "\\[ReactNode, ReactNode]", Default: "\\[`复制`, `复制成功`]", Desc: "[copyable 配置] 自定义提示文案，为 false 时隐藏文案"},
		{Name: "onCopy", Type: "function", Default: "-", Desc: "[copyable 配置] 拷贝成功的回调函数"},
		{Name: "autoSize", Type: "boolean | { minRows: number, maxRows: number }", Default: "-", Desc: "[editable 配置] 自动 resize 文本域"},
		{Name: "editing", Type: "boolean", Default: "false", Desc: "[editable 配置] 控制是否是编辑中状态"},
		{Name: "enterIcon", Type: "ReactNode", Default: "``", Desc: "[editable 配置] 在编辑段中自定义'enter'图标（传递'null'将删除图标）"},
		{Name: "icon", Type: "ReactNode", Default: "&lt;EditOutlined />", Desc: "[editable 配置] 自定义编辑图标"},
		{Name: "maxLength", Type: "number", Default: "-", Desc: "[editable 配置] 编辑中文本域最大长度"},
		{Name: "tabIndex", Type: "number", Default: "0", Desc: "[editable 配置] 自定义编辑按钮的 tabIndex"},
		{Name: "text", Type: "string", Default: "-", Desc: "[editable 配置] 显式地指定编辑文案，为空时将隐式地使用 children"},
		{Name: "tooltip", Type: "ReactNode", Default: "`编辑`", Desc: "[editable 配置] 自定义提示文本，为 false 时关闭"},
		{Name: "triggerType", Type: "Array&lt;`icon`|`text`>", Default: "\\[`icon`]", Desc: "[editable 配置] 编辑模式触发器类型，图标、文本或者两者都设置（不设置图标作为触发器时它会隐藏）"},
		{Name: "onCancel", Type: "function", Default: "-", Desc: "[editable 配置] 按 ESC 退出编辑状态时触发"},
		{Name: "onChange", Type: "function(value: string)", Default: "-", Desc: "[editable 配置] 文本域编辑时触发"},
		{Name: "onEnd", Type: "function", Default: "-", Desc: "[editable 配置] 按 ENTER 结束编辑状态时触发"},
		{Name: "onStart", Type: "function", Default: "-", Desc: "[editable 配置] 进入编辑中状态时触发"},
		{Name: "defaultExpanded", Type: "boolean", Default: "", Desc: "[ellipsis 配置] 默认展开或收起"},
		{Name: "expandable", Type: "boolean | 'collapsible'", Default: "-", Desc: "[ellipsis 配置] 是否可展开"},
		{Name: "expanded", Type: "boolean", Default: "", Desc: "[ellipsis 配置] 展开或收起"},
		{Name: "rows", Type: "number", Default: "-", Desc: "[ellipsis 配置] 最多显示的行数"},
		{Name: "suffix", Type: "string", Default: "-", Desc: "[ellipsis 配置] 自定义省略内容后缀"},
		{Name: "symbol", Type: "ReactNode | ((expanded: boolean) => ReactNode)", Default: "`展开` `收起`", Desc: "[ellipsis 配置] 自定义展开描述文案"},
		{Name: "tooltip", Type: "ReactNode | TooltipProps", Default: "-", Desc: "[ellipsis 配置] 省略时，展示提示信息"},
		{Name: "onEllipsis", Type: "function(ellipsis)", Default: "-", Desc: "[ellipsis 配置] 触发省略时的回调"},
		{Name: "onExpand", Type: "function(event, { expanded: boolean })", Default: "-", Desc: "[ellipsis 配置] 点击展开或收起时的回调"},
	}
}
