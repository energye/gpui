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

// tree_select_props.go — TreeSelect 配置面（官方 TreeSelectProps + 树数据）。
// 声明式入口：TreeSelect(TreeSelectProps{TreeData: [...]}) → 触发框 + 树下拉。

// TreeSelectNode is one tree-select data node (official treeData:
// {value, title, children, disabled, disableCheckbox, selectable}).
type TreeSelectNode struct {
	Value           string
	Title           string
	Children        []TreeSelectNode
	Disabled        bool
	DisableCheckbox bool
	Selectable      bool
	SelectableSet   bool
}

// TreeSelectProps configures one TreeSelect (official TreeSelectProps).
type TreeSelectProps struct {
	TreeData            []TreeSelectNode
	Value               []string
	ValueSet            bool
	DefaultValue        []string
	Placeholder         string
	Size                InputSize
	Variant             InputVariant
	VariantSet          bool
	Status              InputStatus
	Disabled            bool
	AllowClear          bool
	AllowClearSet       bool
	Multiple            bool
	TreeCheckable       bool
	TreeCheckStrictly   bool
	TreeDefaultExpandAll    bool
	TreeDefaultExpandedKeys []string
	TreeExpandedKeys        []string
	TreeExpandedKeysSet     bool
	ShowSearch          bool
	ShowCheckedStrategy string // SHOW_ALL | SHOW_PARENT | SHOW_CHILD
	ListHeight          float64
	Open                bool
	OpenSet             bool
	DefaultOpen         bool
	Prefix              string
	Width               float64
	OnChange            func(value []string)
	OnOpenChange        func(open bool)
	TrackID             string
}

// DefaultTreeSelectProps returns antd 6.5.1 aligned defaults.
func DefaultTreeSelectProps() TreeSelectProps {
	return TreeSelectProps{
		Size:                InputSizeMedium,
		Variant:             InputVariantOutlined,
		ShowCheckedStrategy: "SHOW_CHILD",
		ListHeight:          256,
		Width:               184,
	}
}

// TreeSelectAllowClear reports whether clear shows (default false).
func TreeSelectAllowClear(p TreeSelectProps) bool {
	if p.AllowClearSet {
		return p.AllowClear
	}
	return false
}

// TreeSelectIsMultiple reports multi-selection (multiple or checkable).
func TreeSelectIsMultiple(p TreeSelectProps) bool {
	return p.Multiple || p.TreeCheckable
}
