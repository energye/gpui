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

// treeSelectAPITable 桌面等价功能行（官方 71 去重逐名镜像）。
func treeSelectAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "allowClear", Type: "boolean | { clearIcon?: ReactNode }", Default: "false", Desc: "自定义清除按钮"},
		{Name: "autoClearSearchValue", Type: "boolean", Default: "true", Desc: "当多选模式下值被选择，自动清空搜索框"},
		{Name: "bordered", Type: "boolean", Default: "true", Desc: "是否带边框，请使用 `variant` 替代"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (in", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "defaultOpen", Type: "boolean", Default: "-", Desc: "是否默认展开下拉菜单"},
		{Name: "defaultValue", Type: "string | string\\[]", Default: "-", Desc: "指定默认选中的条目"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "是否禁用"},
		{Name: "dropdownClassName", Type: "string", Default: "-", Desc: "下拉菜单的 className 属性，请使用 `classNames.popup.roo"},
		{Name: "dropdownMatchSelectWidth", Type: "boolean | number", Default: "true", Desc: "下拉菜单和选择器是否同宽，请使用 `popupMatchSelectWidth` 替代"},
		{Name: "popupClassName", Type: "string", Default: "-", Desc: "下拉菜单的 className 属性，使用 `classNames.popup.root"},
		{Name: "popupMatchSelectWidth", Type: "boolean | number", Default: "true", Desc: "下拉菜单和选择器同宽。默认将设置 `min-width`，当值小于选择框宽度时会被忽略。"},
		{Name: "dropdownRender", Type: "(originNode: ReactNode, props) => ReactNode", Default: "-", Desc: "自定义下拉框内容，使用 `popupRender` 替换"},
		{Name: "popupRender", Type: "(originNode: ReactNode, props) => ReactNode", Default: "-", Desc: "自定义下拉框内容"},
		{Name: "dropdownStyle", Type: "object", Default: "-", Desc: "下拉菜单的样式，使用 `styles.popup.root` 替换"},
		{Name: "fieldNames", Type: "object", Default: "{ label: label, value: value, children: children }", Desc: "自定义节点 label、value、children 的字段"},
		{Name: "filterTreeNode", Type: "boolean | function(inputValue: string, treeNode: T", Default: "function", Desc: "是否根据输入项进行筛选，默认用 treeNodeFilterProp 的值作为要筛选的 "},
		{Name: "getPopupContainer", Type: "function(triggerNode)", Default: "() => document.body", Desc: "菜单渲染父节点。默认渲染到 body 上，如果你遇到菜单滚动定位问题，试试修改为滚动的区"},
		{Name: "labelInValue", Type: "boolean", Default: "false", Desc: "是否把每个选项的 label 包装到 value 中，会把 value 类型从 `str"},
		{Name: "listHeight", Type: "number", Default: "256", Desc: "设置弹窗滚动高度"},
		{Name: "loadData", Type: "function(node)", Default: "-", Desc: "异步加载数据。在过滤时不会调用以防止网络堵塞，可参考 FAQ 获得更多内容"},
		{Name: "maxCount", Type: "number", Default: "-", Desc: "指定可选中的最多 items 数量，仅在 `multiple=true` 时生效。如果此"},
		{Name: "maxTagCount", Type: "number | responsive", Default: "-", Desc: "最多显示多少个 tag，响应式模式会对性能产生损耗"},
		{Name: "maxTagPlaceholder", Type: "ReactNode | function(omittedValues)", Default: "-", Desc: "隐藏 tag 时显示的内容"},
		{Name: "maxTagTextLength", Type: "number", Default: "-", Desc: "最大显示的 tag 文本长度"},
		{Name: "multiple", Type: "boolean", Default: "false", Desc: "支持多选（当设置 treeCheckable 时自动变为 true）"},
		{Name: "notFoundContent", Type: "ReactNode", Default: "Not Found", Desc: "当下拉列表为空时显示的内容"},
		{Name: "open", Type: "boolean", Default: "-", Desc: "是否展开下拉菜单"},
		{Name: "placeholder", Type: "string", Default: "-", Desc: "选择框默认文字"},
		{Name: "placement", Type: "bottomLeft bottomRight topLeft topRight", Default: "bottomLeft", Desc: "选择框弹出的位置"},
		{Name: "prefix", Type: "ReactNode", Default: "-", Desc: "自定义前缀"},
		{Name: "searchValue", Type: "string", Default: "-", Desc: "搜索框的值，可以通过 `onSearch` 获取用户输入"},
		{Name: "showArrow", Type: "boolean", Default: "true", Desc: "是否显示箭头图标，请使用 `suffixIcon={null}` 替代"},
		{Name: "showCheckedStrategy", Type: "TreeSelect.SHOW_ALL | TreeSelect.SHOW_PARENT | Tre", Default: "TreeSelect.SHOW_CHILD", Desc: "配置 `treeCheckable` 时，定义选中项回填的方式。`TreeSelect."},
		{Name: "showSearch", Type: "boolean | [Object](#showsearch)", Default: "单选：false | 多选：true", Desc: "是否支持搜索框"},
		{Name: "size", Type: "large | medium | small", Default: "-", Desc: "选择框大小"},
		{Name: "status", Type: "'error' | 'warning'", Default: "-", Desc: "设置校验状态"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "suffixIcon", Type: "ReactNode", Default: "<DownOutlined />", Desc: "自定义的选择框后缀图标"},
		{Name: "switcherIcon", Type: "ReactNode | ((props: AntTreeNodeProps) => ReactNod", Default: "-", Desc: "自定义树节点的展开/折叠图标"},
		{Name: "tagRender", Type: "(props) => ReactNode", Default: "-", Desc: "自定义 tag 内容，多选时生效"},
		{Name: "treeCheckable", Type: "boolean", Default: "false", Desc: "显示 Checkbox"},
		{Name: "treeCheckStrictly", Type: "boolean", Default: "false", Desc: "`checkable` 状态下节点选择完全受控（父子节点选中状态不再关联），会使得 `l"},
		{Name: "treeData", Type: "array&lt;{value, title, children, \\[disabled, disa", Default: "\\[]", Desc: "treeNodes 数据，如果设置则不需要手动构造 TreeNode 节点（value "},
		{Name: "treeDataSimpleMode", Type: "boolean | object&lt;{ id: string, pId: string, roo", Default: "false", Desc: "使用简单格式的 treeData，具体设置参考可设置的类型 (此时 treeData 应"},
		{Name: "treeDefaultExpandAll", Type: "boolean", Default: "false", Desc: "默认展开所有树节点"},
		{Name: "treeDefaultExpandedKeys", Type: "string\\[]", Default: "-", Desc: "默认展开的树节点"},
		{Name: "treeExpandAction", Type: "string | boolean", Default: "false", Desc: "点击节点 title 时的展开逻辑，可选：false | `click` | `doub"},
		{Name: "treeExpandedKeys", Type: "string\\[]", Default: "-", Desc: "设置展开的树节点"},
		{Name: "treeIcon", Type: "boolean", Default: "false", Desc: "是否展示 TreeNode title 前的图标，没有默认样式，如设置为 true，需要"},
		{Name: "treeLine", Type: "boolean | object", Default: "false", Desc: "是否展示线条样式，请参考 [Tree - showLine](/components/t"},
		{Name: "treeLoadedKeys", Type: "string[]", Default: "[]", Desc: "（受控）已经加载的节点，需要配合 `loadData` 使用"},
		{Name: "treeNodeFilterProp", Type: "string", Default: "value", Desc: "输入项过滤对应的 treeNode 属性"},
		{Name: "treeNodeLabelProp", Type: "string", Default: "title", Desc: "作为显示的 prop 设置"},
		{Name: "treeTitleRender", Type: "(nodeData) => ReactNode", Default: "-", Desc: "自定义渲染节点"},
		{Name: "value", Type: "string | string\\[]", Default: "-", Desc: "指定当前选中的条目"},
		{Name: "variant", Type: "outlined | borderless | filled | underlined", Default: "outlined", Desc: "形态变体"},
		{Name: "virtual", Type: "boolean", Default: "true", Desc: "设置 false 时关闭虚拟滚动"},
		{Name: "onChange", Type: "function(value, label, extra)", Default: "-", Desc: "选中树节点时调用此函数"},
		{Name: "onClear", Type: "() => void", Default: "-", Desc: "清除内容时回调"},
		{Name: "onDropdownVisibleChange", Type: "(open: boolean) => void", Default: "-", Desc: "展开下拉菜单的回调，使用 `onOpenChange` 替换"},
		{Name: "onOpenChange", Type: "(open: boolean) => void", Default: "-", Desc: "展开下拉菜单的回调"},
		{Name: "onPopupScroll", Type: "(event: UIEvent) => void", Default: "-", Desc: "下拉列表滚动时的回调"},
		{Name: "onSearch", Type: "function(value: string)", Default: "-", Desc: "文本框值变化时的回调"},
		{Name: "onSelect", Type: "function(value, node, extra)", Default: "-", Desc: "被选中时调用"},
		{Name: "onTreeExpand", Type: "function(expandedKeys)", Default: "-", Desc: "展示节点时调用"},
		{Name: "checkable", Type: "boolean", Default: "-", Desc: "当树为 Checkbox 时，设置独立节点是否展示 Checkbox"},
		{Name: "disableCheckbox", Type: "boolean", Default: "false", Desc: "禁掉 Checkbox"},
		{Name: "isLeaf", Type: "boolean", Default: "false", Desc: "是否是叶子节点"},
		{Name: "key", Type: "string", Default: "-", Desc: "此项必须设置（其值在整个树范围内唯一）"},
		{Name: "selectable", Type: "boolean", Default: "true", Desc: "是否可选"},
		{Name: "title", Type: "ReactNode", Default: "---", Desc: "树节点显示的内容"},
	}
}
