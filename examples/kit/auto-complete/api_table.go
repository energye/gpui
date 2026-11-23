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

// autoCompleteAPITable 桌面等价功能行（官方 41 逐名镜像）。
func autoCompleteAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "allowClear", Type: "boolean | { clearIcon?: ReactNode }", Default: "false", Desc: "支持清除"},
		{Name: "backfill", Type: "boolean", Default: "false", Desc: "使用键盘选择选项的时候把选中项回填到输入框中"},
		{Name: "children", Type: "HTMLInputElement | HTMLTextAreaElement | React.Rea", Default: "&lt;Input />", Desc: "自定义输入框"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (in", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "dataSource", Type: "DataSourceItemType[]", Default: "-", Desc: "自动完成的数据源，请使用 `options` 替代"},
		{Name: "defaultActiveFirstOption", Type: "boolean", Default: "true", Desc: "是否默认高亮第一个选项"},
		{Name: "defaultOpen", Type: "boolean", Default: "-", Desc: "是否默认展开下拉菜单"},
		{Name: "defaultValue", Type: "string", Default: "-", Desc: "指定默认选中的条目"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "是否禁用"},
		{Name: "dropdownClassName", Type: "string", Default: "-", Desc: "下拉菜单的 className 属性，请使用 `classNames"},
		{Name: "dropdownMatchSelectWidth", Type: "boolean | number", Default: "true", Desc: "下拉菜单和输入框是否同宽，请使用 `popupMatchSelect"},
		{Name: "dropdownRender", Type: "(originNode: ReactNode) => ReactNode", Default: "-", Desc: "自定义下拉框内容，使用 `popupRender` 替换"},
		{Name: "popupRender", Type: "(originNode: ReactNode) => ReactNode", Default: "-", Desc: "自定义下拉框内容"},
		{Name: "popupClassName", Type: "string", Default: "-", Desc: "下拉菜单的 className 属性，使用 `classNames."},
		{Name: "dropdownStyle", Type: "CSSProperties", Default: "-", Desc: "下拉菜单的 style 属性，使用 `styles.popup.ro"},
		{Name: "popupMatchSelectWidth", Type: "boolean | number", Default: "true", Desc: "下拉菜单和选择器同宽。默认将设置 `min-width`，当值小于选"},
		{Name: "filterOption", Type: "boolean | function(inputValue, option)", Default: "true", Desc: "是否根据输入项进行筛选。当其为一个函数时，会接收 `inputVal"},
		{Name: "getPopupContainer", Type: "function(triggerNode)", Default: "() => document.b", Desc: "菜单渲染父节点。默认渲染到 body 上，如果你遇到菜单滚动定位问题"},
		{Name: "notFoundContent", Type: "ReactNode", Default: "-", Desc: "当下拉列表为空时显示的内容"},
		{Name: "open", Type: "boolean", Default: "-", Desc: "是否展开下拉菜单"},
		{Name: "options", Type: "{ label, value }\\[]", Default: "-", Desc: "数据化配置选项内容，相比 jsx 定义会获得更好的渲染性能"},
		{Name: "placeholder", Type: "string", Default: "-", Desc: "输入框提示"},
		{Name: "showSearch", Type: "true | [Object](#showsearch)", Default: "true", Desc: "搜索配置"},
		{Name: "status", Type: "'error' | 'warning'", Default: "-", Desc: "设置校验状态"},
		{Name: "size", Type: "`large` | `medium` | `small`", Default: "-", Desc: "控件大小"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "value", Type: "string", Default: "-", Desc: "指定当前选中的条目"},
		{Name: "variant", Type: "`outlined` | `borderless` | `filled` | `underlined", Default: "`outlined`", Desc: "形态变体"},
		{Name: "virtual", Type: "boolean", Default: "true", Desc: "设置 false 时关闭虚拟滚动"},
		{Name: "onBlur", Type: "function()", Default: "-", Desc: "失去焦点时的回调"},
		{Name: "onChange", Type: "function(value)", Default: "-", Desc: "选中 option，或 input 的 value 变化时，调用此函"},
		{Name: "onDropdownVisibleChange", Type: "(open: boolean) => void", Default: "-", Desc: "展开下拉菜单的回调，使用 `onOpenChange` 替换"},
		{Name: "onOpenChange", Type: "(open: boolean) => void", Default: "-", Desc: "展开下拉菜单的回调"},
		{Name: "onFocus", Type: "function()", Default: "-", Desc: "获得焦点时的回调"},
		{Name: "onSearch", Type: "function(value)", Default: "-", Desc: "搜索补全项的时候调用"},
		{Name: "onSelect", Type: "function(value, option)", Default: "-", Desc: "被选中时调用，参数为选中项的 value 值"},
		{Name: "onClear", Type: "function", Default: "-", Desc: "清除内容时的回调"},
		{Name: "onInputKeyDown", Type: "(event: KeyboardEvent) => void", Default: "-", Desc: "按键按下时回调"},
		{Name: "onPopupScroll", Type: "(event: UIEvent) => void", Default: "-", Desc: "下拉列表滚动时的回调"},
		{Name: "showSearch:filterOption", Type: "boolean | function(inputValue, option)", Default: "true", Desc: "是否根据输入项进行筛选。当其为一个函数时，会接收 `inputVal"},
		{Name: "showSearch:onSearch", Type: "function(value)", Default: "-", Desc: "搜索补全项的时候调用"},
	}
}
