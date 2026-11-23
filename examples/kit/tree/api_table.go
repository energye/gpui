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

// treeAPITable 桌面等价功能行（官方 51 去重逐名镜像）。
func treeAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "allowDrop", Type: "({ dropNode, dropPosition }) => boolean", Default: "-", Desc: "是否允许拖拽时放置在该节点"},
		{Name: "autoExpandParent", Type: "boolean", Default: "false", Desc: "是否自动展开父节点"},
		{Name: "blockNode", Type: "boolean", Default: "false", Desc: "是否节点占据一行"},
		{Name: "checkable", Type: "boolean", Default: "false", Desc: "节点前添加 Checkbox 复选框"},
		{Name: "checkedKeys", Type: "string\\[] | {checked: string\\[], halfChecked: stri", Default: "\\[]", Desc: "（受控）选中复选框的树节点（注意：父子节点有关联，如果传入父节点 key，则子节点自动选"},
		{Name: "checkStrictly", Type: "boolean", Default: "false", Desc: "checkable 状态下节点选择完全受控（父子节点选中状态不再关联）"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (in", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "defaultCheckedKeys", Type: "string\\[]", Default: "\\[]", Desc: "默认选中复选框的树节点"},
		{Name: "defaultExpandAll", Type: "boolean", Default: "false", Desc: "默认展开所有树节点"},
		{Name: "defaultExpandedKeys", Type: "string\\[]", Default: "\\[]", Desc: "默认展开指定的树节点"},
		{Name: "defaultExpandParent", Type: "boolean", Default: "true", Desc: "默认展开父节点"},
		{Name: "defaultSelectedKeys", Type: "string\\[]", Default: "\\[]", Desc: "默认选中的树节点"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "将树禁用"},
		{Name: "draggable", Type: "boolean | ((node: DataNode) => boolean) | { icon?:", Default: "false", Desc: "设置节点可拖拽，可以通过 `icon: false` 关闭拖拽提示图标"},
		{Name: "expandedKeys", Type: "string\\[]", Default: "\\[]", Desc: "（受控）展开指定的树节点"},
		{Name: "fieldNames", Type: "object", Default: "{ title: title, key: key, children: children }", Desc: "自定义节点 title、key、children 的字段"},
		{Name: "filterTreeNode", Type: "function(node)", Default: "-", Desc: "按需筛选树节点（高亮），返回 true"},
		{Name: "height", Type: "number", Default: "-", Desc: "设置虚拟滚动容器高度，设置后内部节点不再支持横向滚动"},
		{Name: "icon", Type: "ReactNode | (props) => ReactNode", Default: "-", Desc: "在标题之前插入自定义图标。需要设置 `showIcon` 为 true"},
		{Name: "loadData", Type: "function(node)", Default: "-", Desc: "异步加载数据"},
		{Name: "loadedKeys", Type: "string\\[]", Default: "\\[]", Desc: "（受控）已经加载的节点，需要配合 `loadData` 使用"},
		{Name: "motion", Type: "CSSMotionProps", Default: "-", Desc: "自定义树的动画配置"},
		{Name: "multiple", Type: "boolean", Default: "false", Desc: "支持点选多个节点（节点本身）"},
		{Name: "rootStyle", Type: "CSSProperties", Default: "-", Desc: "Tree 最外层样式，请使用 `styles.root` 替代"},
		{Name: "selectable", Type: "boolean", Default: "true", Desc: "是否可选中"},
		{Name: "selectedKeys", Type: "string\\[]", Default: "-", Desc: "（受控）设置选中的树节点，多选需设置 `multiple` 为 true"},
		{Name: "showIcon", Type: "boolean", Default: "false", Desc: "控制是否展示 `icon` 节点，没有默认样式"},
		{Name: "showLine", Type: "boolean | { showLeafIcon: ReactNode | ((props: Ant", Default: "false", Desc: "是否展示连接线"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "switcherIcon", Type: "ReactNode | ((props: AntTreeNodeProps) => ReactNod", Default: "-", Desc: "自定义树节点的展开/折叠图标（`showLine` 下不会自动 rotate）"},
		{Name: "switcherLoadingIcon", Type: "ReactNode", Default: "-", Desc: "自定义树节点的加载图标"},
		{Name: "titleRender", Type: "(nodeData) => ReactNode", Default: "-", Desc: "自定义渲染节点"},
		{Name: "treeData", Type: "array&lt;{key, title, children, \\[disabled, select", Default: "-", Desc: "treeNodes 数据，如果设置则不需要手动构造 TreeNode 节点（key 在整"},
		{Name: "virtual", Type: "boolean", Default: "true", Desc: "设置 false 时关闭虚拟滚动"},
		{Name: "onCheck", Type: "function(checkedKeys, e:{checked: boolean, checked", Default: "-", Desc: "点击复选框触发"},
		{Name: "onDoubleClick", Type: "function(event, node)", Default: "-", Desc: "双击树节点触发"},
		{Name: "onDragEnd", Type: "function({event, node})", Default: "-", Desc: "dragend 触发时调用"},
		{Name: "onDragEnter", Type: "function({event, node, expandedKeys})", Default: "-", Desc: "dragenter 触发时调用"},
		{Name: "onDragLeave", Type: "function({event, node})", Default: "-", Desc: "dragleave 触发时调用"},
		{Name: "onDragOver", Type: "function({event, node})", Default: "-", Desc: "dragover 触发时调用"},
		{Name: "onDragStart", Type: "function({event, node})", Default: "-", Desc: "开始拖拽时调用"},
		{Name: "onDrop", Type: "function({event, node, dragNode, dragNodesKeys})", Default: "-", Desc: "drop 触发时调用"},
		{Name: "onExpand", Type: "function(expandedKeys, {expanded: boolean, node})", Default: "-", Desc: "展开/收起节点时触发"},
		{Name: "onLoad", Type: "function(loadedKeys, {event, node})", Default: "-", Desc: "节点加载完毕时触发"},
		{Name: "onRightClick", Type: "function({event, node})", Default: "-", Desc: "响应右键点击"},
		{Name: "onSelect", Type: "function(selectedKeys, e:{selected: boolean, selec", Default: "-", Desc: "点击树节点触发"},
		{Name: "disableCheckbox", Type: "boolean", Default: "false", Desc: "禁掉 checkbox"},
		{Name: "isLeaf", Type: "boolean", Default: "-", Desc: "设置为叶子节点 (设置了 `loadData` 时有效)。为 `false` 时会强制将"},
		{Name: "key", Type: "string", Default: "(内部计算出的节点位置)", Desc: "被树的 (default)ExpandedKeys / (default)Checked"},
		{Name: "title", Type: "ReactNode", Default: "---", Desc: "标题"},
		{Name: "expandAction", Type: "string | boolean", Default: "click", Desc: "目录展开逻辑，可选：false | `click` | `doubleClick`"},
	}
}
