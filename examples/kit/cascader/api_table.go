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

// cascaderAPITable 桌面等价功能行（官方 57 去重逐名镜像）。
func cascaderAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "allowClear", Type: "boolean | { clearIcon?: ReactNode }", Default: "true", Desc: "支持清除"},
		{Name: "autoClearSearchValue", Type: "boolean", Default: "true", Desc: "是否在选中项后清空搜索框，只在 `multiple` 为 `true` 时有效"},
		{Name: "bordered", Type: "boolean", Default: "true", Desc: "是否带边框，请使用 `variant` 替代"},
		{Name: "changeOnSelect", Type: "boolean", Default: "false", Desc: "单选时生效（multiple 下始终都可以选择），点选每级菜单选项值都会发生变化。"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (in", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "defaultOpen", Type: "boolean", Default: "-", Desc: "是否默认展示浮层"},
		{Name: "defaultValue", Type: "string\\[] | number\\[]", Default: "\\[]", Desc: "默认的选中项"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "禁用"},
		{Name: "displayRender", Type: "(label, selectedOptions) => ReactNode", Default: "label => label.join(/)", Desc: "选择后展示的渲染函数"},
		{Name: "tagRender", Type: "({ label: string, onClose: function, value: string", Default: "-", Desc: "自定义 tag 内容 render，仅在多选时生效"},
		{Name: "popupClassName", Type: "string", Default: "-", Desc: "自定义浮层类名，使用 `classNames.popup.root` 替换"},
		{Name: "dropdownClassName", Type: "string", Default: "-", Desc: "自定义浮层类名，请使用 `classNames.popup.root` 替代"},
		{Name: "dropdownRender", Type: "(menus: ReactNode) => ReactNode", Default: "-", Desc: "自定义下拉框内容，请使用 `popupRender` 替换"},
		{Name: "popupRender", Type: "(menus: ReactNode) => ReactNode", Default: "-", Desc: "自定义下拉框内容"},
		{Name: "dropdownStyle", Type: "CSSProperties", Default: "-", Desc: "下拉菜单的 style 属性，使用 `styles.popup.root` 替换"},
		{Name: "expandIcon", Type: "ReactNode", Default: "-", Desc: "自定义次级菜单展开图标"},
		{Name: "expandTrigger", Type: "string", Default: "click", Desc: "次级菜单的展开方式，可选 'click' 和 'hover'"},
		{Name: "fieldNames", Type: "object", Default: "{ label: label, value: value, children: children }", Desc: "自定义 options 中 label value children 的字段"},
		{Name: "getPopupContainer", Type: "function(triggerNode)", Default: "() => document.body", Desc: "菜单渲染父节点。默认渲染到 body 上，如果你遇到菜单滚动定位问题，试试修改为滚动的区"},
		{Name: "loadData", Type: "(selectedOptions) => void", Default: "-", Desc: "用于动态加载选项，无法与 `showSearch` 一起使用"},
		{Name: "loadingIcon", Type: "ReactNode", Default: "-", Desc: "自定义的加载图标"},
		{Name: "maxTagCount", Type: "number | responsive", Default: "-", Desc: "最多显示多少个 tag，响应式模式会对性能产生损耗"},
		{Name: "maxTagPlaceholder", Type: "ReactNode | function(omittedValues)", Default: "-", Desc: "隐藏 tag 时显示的内容"},
		{Name: "maxTagTextLength", Type: "number", Default: "-", Desc: "最大显示的 tag 文本长度"},
		{Name: "notFoundContent", Type: "ReactNode", Default: "Not Found", Desc: "当下拉列表为空时显示的内容"},
		{Name: "open", Type: "boolean", Default: "-", Desc: "控制浮层显隐"},
		{Name: "options", Type: "[Option](#option)\\[]", Default: "-", Desc: "可选项数据源"},
		{Name: "placeholder", Type: "string", Default: "-", Desc: "输入框占位文本"},
		{Name: "placement", Type: "bottomLeft bottomRight topLeft topRight", Default: "bottomLeft", Desc: "浮层预设位置"},
		{Name: "prefix", Type: "ReactNode", Default: "-", Desc: "自定义前缀"},
		{Name: "showArrow", Type: "boolean", Default: "true", Desc: "是否显示箭头图标，请使用 `suffixIcon={null}` 替代"},
		{Name: "showSearch", Type: "boolean | [Object](#showsearch)", Default: "false", Desc: "在选择框中显示搜索框"},
		{Name: "size", Type: "large | medium | small", Default: "medium", Desc: "输入框大小"},
		{Name: "status", Type: "'error' | 'warning'", Default: "-", Desc: "设置校验状态"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "suffixIcon", Type: "ReactNode", Default: "-", Desc: "自定义的选择框后缀图标"},
		{Name: "value", Type: "string\\[] | number\\[]", Default: "-", Desc: "指定选中项"},
		{Name: "variant", Type: "outlined | borderless | filled | underlined", Default: "outlined", Desc: "形态变体"},
		{Name: "onChange", Type: "(value, selectedOptions) => void", Default: "-", Desc: "选择完成后的回调"},
		{Name: "onClear", Type: "() => void", Default: "-", Desc: "清除内容时回调"},
		{Name: "onDropdownVisibleChange", Type: "(value) => void", Default: "-", Desc: "显示/隐藏浮层的回调，请使用 `onOpenChange` 替换"},
		{Name: "onOpenChange", Type: "(value) => void", Default: "-", Desc: "显示/隐藏浮层的回调"},
		{Name: "onPopupVisibleChange", Type: "(value) => void", Default: "-", Desc: "显示或隐藏浮层的回调，请使用 `onOpenChange` 替代"},
		{Name: "multiple", Type: "boolean", Default: "-", Desc: "支持多选节点"},
		{Name: "removeIcon", Type: "ReactNode", Default: "-", Desc: "自定义的多选框清除图标"},
		{Name: "showCheckedStrategy", Type: "Cascader.SHOW_PARENT | Cascader.SHOW_CHILD", Default: "Cascader.SHOW_PARENT", Desc: "定义选中项回填的方式（仅在 `multiple` 为 `true` 时生效）。`Casc"},
		{Name: "searchValue", Type: "string", Default: "-", Desc: "设置搜索的值，需要与 `showSearch` 配合使用"},
		{Name: "onSearch", Type: "(search: string) => void", Default: "-", Desc: "监听搜索，返回输入的值"},
		{Name: "dropdownMenuColumnStyle", Type: "CSSProperties", Default: "-", Desc: "下拉菜单列的样式，请使用 `styles.popup.listItem` 替换"},
		{Name: "popupMenuColumnStyle", Type: "CSSProperties", Default: "-", Desc: "下拉菜单列的样式，请使用 `styles.popup.listItem` 替换"},
		{Name: "optionRender", Type: "(option: Option) => React.ReactNode", Default: "-", Desc: "自定义渲染下拉选项"},
		{Name: "filter", Type: "function(inputValue, path): boolean", Default: "-", Desc: "接收 `inputValue` `path` 两个参数，当 `path` 符合筛选条件时"},
		{Name: "limit", Type: "number | false", Default: "50", Desc: "搜索结果展示数量"},
		{Name: "matchInputWidth", Type: "boolean", Default: "true", Desc: "搜索结果列表是否与输入框同宽（[效果](https://github.com/ant-d"},
		{Name: "render", Type: "function(inputValue, path): ReactNode", Default: "-", Desc: "用于渲染 filter 后的选项"},
		{Name: "sort", Type: "function(a, b, inputValue)", Default: "-", Desc: "用于排序 filter 后的选项"},
		{Name: "searchIcon", Type: "ReactNode", Default: "-", Desc: "自定义的搜索图标"},
	}
}
