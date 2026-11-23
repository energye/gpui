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

// selectAPITable 桌面等价功能行（官方 79 逐名镜像：Select props+ShowSearch+Option）。
func selectAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "allowClear", Type: "boolean | { clearIcon?: ReactNode }", Default: "false", Desc: "自定义清除按钮"},
		{Name: "autoClearSearchValue", Type: "boolean", Default: "true", Desc: "是否在选中项后清空搜索框，只在 `mode` 为 `multiple"},
		{Name: "bordered", Type: "boolean", Default: "true", Desc: "是否带边框，请使用 `variant` 替代"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (in", Default: "-", Desc: "用于自定义 Select 组件内部各语义化结构的 class，支持对"},
		{Name: "defaultActiveFirstOption", Type: "boolean", Default: "true", Desc: "是否默认高亮第一个选项"},
		{Name: "defaultOpen", Type: "boolean", Default: "-", Desc: "是否默认展开下拉菜单"},
		{Name: "defaultValue", Type: "string | string\\[] |<br />number | number\\[] | <", Default: "-", Desc: "指定默认选中的条目"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "是否禁用"},
		{Name: "dropdownClassName", Type: "string", Default: "-", Desc: "下拉菜单的 className 属性，请使用 `classNames"},
		{Name: "dropdownMatchSelectWidth", Type: "boolean | number", Default: "true", Desc: "下拉菜单和选择器是否同宽，请使用 `popupMatchSelect"},
		{Name: "popupClassName", Type: "string", Default: "-", Desc: "下拉菜单的 className 属性，使用 `classNames."},
		{Name: "popupMatchSelectWidth", Type: "boolean | number", Default: "true", Desc: "下拉菜单和选择器同宽。默认将设置 `min-width`，当值小于选"},
		{Name: "dropdownRender", Type: "(originNode: ReactNode) => ReactNode", Default: "-", Desc: "自定义下拉框内容，使用 `popupRender` 替换"},
		{Name: "popupRender", Type: "(originNode: ReactNode) => ReactNode", Default: "-", Desc: "自定义下拉框内容"},
		{Name: "dropdownStyle", Type: "CSSProperties", Default: "-", Desc: "下拉菜单的 style 属性，使用 `styles.popup.ro"},
		{Name: "fieldNames", Type: "object", Default: "{ label: `label`", Desc: "自定义节点 label、value、options、groupLab"},
		{Name: "filterOption", Type: "boolean | function(inputValue, option)", Default: "true", Desc: "是否根据输入项进行筛选。当其为一个函数时，会接收 `inputVal"},
		{Name: "filterSort", Type: "(optionA: Option, optionB: Option, info: { searchV", Default: "-", Desc: "搜索时对筛选结果项的排序函数, 类似[Array.sort](htt"},
		{Name: "getPopupContainer", Type: "function(triggerNode)", Default: "() => document.b", Desc: "菜单渲染父节点。默认渲染到 body 上，如果你遇到菜单滚动定位问题"},
		{Name: "labelInValue", Type: "boolean", Default: "false", Desc: "是否把每个选项的 label 包装到 value 中，会把 Sele"},
		{Name: "listHeight", Type: "number", Default: "256", Desc: "设置弹窗滚动高度"},
		{Name: "loading", Type: "boolean", Default: "false", Desc: "加载中状态"},
		{Name: "loadingIcon", Type: "ReactNode", Default: "`<LoadingOutline", Desc: "自定义的加载图标"},
		{Name: "maxCount", Type: "number", Default: "-", Desc: "指定可选中的最多 items 数量，仅在 `mode` 为 `mul"},
		{Name: "maxTagCount", Type: "number | `responsive`", Default: "-", Desc: "最多显示多少个 tag，响应式模式会对性能产生损耗"},
		{Name: "maxTagPlaceholder", Type: "ReactNode | function(omittedValues)", Default: "-", Desc: "隐藏 tag 时显示的内容"},
		{Name: "maxTagTextLength", Type: "number", Default: "-", Desc: "最大显示的 tag 文本长度"},
		{Name: "menuItemSelectedIcon", Type: "ReactNode", Default: "`<CheckOutlined ", Desc: "自定义多选时当前选中的条目图标"},
		{Name: "mode", Type: "`multiple` | `tags`", Default: "-", Desc: "设置 Select 的模式为多选或标签"},
		{Name: "notFoundContent", Type: "ReactNode", Default: "`Not Found`", Desc: "当下拉列表为空时显示的内容"},
		{Name: "open", Type: "boolean", Default: "-", Desc: "是否展开下拉菜单"},
		{Name: "optionFilterProp", Type: "-", Default: "-", Desc: "已废弃，见 `showSearch.optionFilterProp"},
		{Name: "optionLabelProp", Type: "string", Default: "`children`", Desc: "回填到选择框的 Option 的属性值，默认是 Option 的子元"},
		{Name: "options", Type: "{ label, value }\\[]", Default: "-", Desc: "数据化配置选项内容，相比 jsx 定义会获得更好的渲染性能"},
		{Name: "optionRender", Type: "(option: FlattenOptionData\\<BaseOptionType\\> , i", Default: "-", Desc: "自定义渲染下拉选项"},
		{Name: "placeholder", Type: "ReactNode", Default: "-", Desc: "选择框默认文本"},
		{Name: "placement", Type: "`bottomLeft` `bottomRight` `topLeft` `topRight`", Default: "bottomLeft", Desc: "选择框弹出的位置"},
		{Name: "prefix", Type: "ReactNode", Default: "-", Desc: "自定义前缀"},
		{Name: "removeIcon", Type: "ReactNode", Default: "`<CloseOutlined ", Desc: "自定义的多选框清除图标"},
		{Name: "searchValue", Type: "string", Default: "-", Desc: "控制搜索文本"},
		{Name: "showArrow", Type: "boolean", Default: "true", Desc: "是否显示箭头图标，请使用 `suffixIcon={null}` 替"},
		{Name: "showSearch", Type: "boolean | [Object](#showsearch)", Default: "单选为 false，多选为 tr", Desc: "配置是否可搜索"},
		{Name: "size", Type: "`large` | `medium` | `small`", Default: "`medium`", Desc: "选择框大小"},
		{Name: "status", Type: "'error' | 'warning'", Default: "-", Desc: "设置校验状态"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties", Default: "-", Desc: "用于自定义 Select 组件内部各语义化结构的行内 style，支"},
		{Name: "suffixIcon", Type: "ReactNode", Default: "`<DownOutlined /", Desc: "自定义的选择框后缀图标。以防止图标被用于其他交互，替换的图标默认不会"},
		{Name: "tagRender", Type: "(props) => ReactNode", Default: "-", Desc: "自定义 tag 内容 render，仅在 `mode` 为 `mul"},
		{Name: "labelRender", Type: "(props: LabelInValueType) => ReactNode", Default: "-", Desc: "自定义当前选中的 label 内容 render （LabelInV"},
		{Name: "tokenSeparators", Type: "string[] | ((input: string) => string[])", Default: "-", Desc: "自动分词的分隔符或自定义分词函数，仅在 `mode=\"tags\""},
		{Name: "value", Type: "string | string\\[] | <br />number | number\\[] | ", Default: "-", Desc: "指定当前选中的条目，多选时为一个数组。（value 数组引用未变化时"},
		{Name: "variant", Type: "`outlined` | `borderless` | `filled` | `underlined", Default: "`outlined`", Desc: "形态变体"},
		{Name: "virtual", Type: "boolean", Default: "true", Desc: "设置 false 时关闭虚拟滚动"},
		{Name: "onActive", Type: "function(value: string | number | LabeledValue)", Default: "-", Desc: "键盘和鼠标交互时触发"},
		{Name: "onBlur", Type: "function", Default: "-", Desc: "失去焦点时回调"},
		{Name: "onChange", Type: "function(value, option:Option | Array&lt;Option>)", Default: "-", Desc: "选中 option，或 input 的 value 变化时，调用此函"},
		{Name: "onClear", Type: "function", Default: "-", Desc: "清除内容时回调"},
		{Name: "onDeselect", Type: "function(value: string | number | LabeledValue)", Default: "-", Desc: "取消选中时调用，参数为选中项的 value (或 key) 值，仅在"},
		{Name: "onDropdownVisibleChange", Type: "(open: boolean) => void", Default: "-", Desc: "展开下拉菜单的回调，使用 `onOpenChange` 替换"},
		{Name: "onOpenChange", Type: "(open: boolean) => void", Default: "-", Desc: "展开下拉菜单的回调"},
		{Name: "onFocus", Type: "(event: FocusEvent) => void", Default: "-", Desc: "获得焦点时回调"},
		{Name: "onInputKeyDown", Type: "(event: KeyboardEvent) => void", Default: "-", Desc: "按键按下时回调"},
		{Name: "onPopupScroll", Type: "(event: UIEvent) => void", Default: "-", Desc: "下拉列表滚动时的回调"},
		{Name: "onSearch", Type: "function(value: string)", Default: "-", Desc: "文本框值变化时回调"},
		{Name: "onSelect", Type: "function(value: string | number | LabeledValue, op", Default: "-", Desc: "被选中时调用，参数为选中项的 value (或 key) 值"},
		{Name: "showSearch:autoClearSearchValue", Type: "boolean", Default: "true", Desc: "是否在选中项后清空搜索框，只在 `mode` 为 `multiple"},
		{Name: "showSearch:filterOption", Type: "boolean | function(inputValue, option)", Default: "true", Desc: "是否根据输入项进行筛选。当其为一个函数时，会接收 `inputVal"},
		{Name: "showSearch:filterSort", Type: "(optionA: Option, optionB: Option, info: { searchV", Default: "-", Desc: "搜索时对筛选结果项的排序函数, 类似[Array.sort](htt"},
		{Name: "showSearch:optionFilterProp", Type: "string | string[]", Default: "`value`", Desc: "搜索时过滤对应的 `option` 属性，如设置为 `childre"},
		{Name: "showSearch:searchValue", Type: "string", Default: "-", Desc: "控制搜索文本"},
		{Name: "showSearch:onSearch", Type: "function(value: string)", Default: "-", Desc: "文本框值变化时回调"},
		{Name: "showSearch:searchIcon", Type: "ReactNode", Default: "`<SearchOutlined", Desc: "自定义的搜索图标"},
		{Name: "Option props:className", Type: "string", Default: "-", Desc: "Option 器类名"},
		{Name: "Option props:disabled", Type: "boolean", Default: "false", Desc: "是否禁用"},
		{Name: "Option props:title", Type: "string", Default: "-", Desc: "选项上的原生 title 提示"},
		{Name: "Option props:value", Type: "string | number", Default: "-", Desc: "默认根据此属性值进行筛选"},
		{Name: "OptGroup props:key", Type: "string", Default: "-", Desc: "Key"},
		{Name: "OptGroup props:label", Type: "React.ReactNode", Default: "-", Desc: "组名"},
		{Name: "OptGroup props:className", Type: "string", Default: "-", Desc: "Option 器类名"},
		{Name: "OptGroup props:title", Type: "string", Default: "-", Desc: "选项上的原生 title 提示"},
	}
}
