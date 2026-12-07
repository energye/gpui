//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// tree_props.go — Tree 配置面（官方 TreeProps + TreeNode/DataNode）。
// 声明式入口：Tree(TreeProps{TreeData: [...]}) → 展开/选中/勾选树。

// TreeNode is one tree data node (official TreeDataNode:
// {key, title, children, disabled, disableCheckbox, selectable}).
// TreeFieldNames maps raw tree data object fields (official fieldNames).
type TreeFieldNames struct {
	Title    string
	Key      string
	Children string
	Disabled string
}

type TreeNode struct {
	Key             string
	Title           string
	Children        []TreeNode
	Disabled        bool
	DisableCheckbox bool
	Selectable      bool
	SelectableSet   bool
	Icon            bool // desktop: reserve icon band
	// IsLeaf marks a leaf for loadData（false 且 children 空 = 可异步展开）.
	IsLeaf bool
}

// TreeProps configures one Tree (official TreeProps).
type TreeProps struct {
	TreeData []TreeNode
	// TreeDataRaw 原始 map 数据（配合 FieldNames；若 TreeData 非空则优先 TreeData）.
	TreeDataRaw []map[string]any
	// FieldNames 自定义 raw 数据的 title/key/children/disabled 字段名.
	FieldNames          TreeFieldNames
	Checkable           bool
	CheckStrictly       bool
	Selectable          bool
	SelectableSet       bool
	Multiple            bool
	DefaultExpandAll    bool
	DefaultExpandParent bool
	DefaultExpandedKeys []string
	ExpandedKeys        []string
	ExpandedKeysSet     bool
	DefaultSelectedKeys []string
	SelectedKeys        []string
	SelectedKeysSet     bool
	DefaultCheckedKeys  []string
	CheckedKeys         []string
	CheckedKeysSet      bool
	BlockNode           bool
	ShowLine            bool
	ShowIcon            bool
	AutoExpandParent    bool
	Disabled            bool
	Width               float64
	// Height >0 开启视口高度（官方 height；配合 Virtual 默认 true）.
	Height float64
	// Virtual 虚拟滚动开关（默认 true，仅 Height>0 生效）.
	Virtual    bool
	VirtualSet bool
	// LoadData 异步加载子节点（官方 loadData）.
	LoadData func(node TreeNode)
	// LoadedKeys 受控已加载节点（官方 loadedKeys）.
	LoadedKeys    []string
	LoadedKeysSet bool
	// OnLoad 节点加载完成回调（官方 onLoad）.
	OnLoad   func(keys []string)
	OnSelect func(selectedKeys []string)
	OnCheck  func(checkedKeys []string)
	OnExpand func(expandedKeys []string)
	// Draggable 节点可拖拽重排（官方 draggable）。
	Draggable bool
	// AllowDrop 落点是否允许（官方 allowDrop：drag/drop 节点 + 位置 -1/0/1）。
	AllowDrop func(dragNode, dropNode TreeNode, dropPosition int) bool
	// OnDrop 落点回调（dragKey→dropKey，dropPosition -1 前 / 0 内 / 1 后）。
	OnDrop func(dragKey, dropKey string, dropPosition int)
	// OnDragStart/OnDragEnter/OnDragOver/OnDragLeave/OnDragEnd 拖拽事件（键名）。
	OnDragStart func(dragKey string)
	OnDragEnter func(dragKey, dropKey string)
	OnDragOver  func(dragKey, dropKey string)
	OnDragLeave func(dragKey, dropKey string)
	OnDragEnd   func(dragKey string)
	// SwitcherIcon 自定义展开图标名（官方 switcherIcon；空=caret）。
	SwitcherIcon string
	// SwitcherLoadingIcon 异步加载图标名（官方 switcherLoadingIcon；空=loading）.
	SwitcherLoadingIcon string
	// TitleRender 自定义节点标题文本（官方 (node)=>ReactNode 的桌面文本等价）.
	TitleRender func(node TreeNode) string
	// FilterTreeNode 高亮匹配节点（官方 filterTreeNode；colorPrimary + strong）.
	FilterTreeNode func(node TreeNode) bool
	// ExpandAction click | doubleClick；节点标题点击展开（"" = 保持 Tree
	// 默认不展开；官方 DirectoryTree 默认 click，Tree 无此 prop）.
	ExpandAction string
	// OnDoubleClick 节点双击回调（官方 onDoubleClick）.
	OnDoubleClick func(node TreeNode)
	// OnRightClick 节点右键回调（官方 onRightClick）.
	OnRightClick func(node TreeNode)
	// OnScroll 虚拟滚动回调（官方 onScroll；逻辑像素 offset）.
	OnScroll func(offset float64)
	// Motion 展开/收起过渡开关（官方 motion：nil=默认开，false=瞬现）.
	Motion  *bool
	TrackID string
}

// DefaultTreeProps returns antd 6.5.1 aligned defaults.
func DefaultTreeProps() TreeProps {
	return TreeProps{
		Selectable:          true,
		DefaultExpandParent: true,
		Width:               320,
	}
}

// TreeSelectable reports whether nodes can be selected (default true).
func TreeSelectable(p TreeProps) bool {
	if p.SelectableSet {
		return p.Selectable
	}
	return true
}
