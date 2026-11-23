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
type TreeNode struct {
	Key             string
	Title           string
	Children        []TreeNode
	Disabled        bool
	DisableCheckbox bool
	Selectable      bool
	SelectableSet   bool
	Icon            bool // desktop: reserve icon band
}

// TreeProps configures one Tree (official TreeProps).
type TreeProps struct {
	TreeData            []TreeNode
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
	OnSelect            func(selectedKeys []string)
	OnCheck             func(checkedKeys []string)
	OnExpand            func(expandedKeys []string)
	TrackID             string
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
