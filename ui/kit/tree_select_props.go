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
// {value, title, children, disabled, isLeaf, disableCheckbox, selectable}).
type TreeSelectNode struct {
	Value string
	Title string
	// Icon is a literal/antd icon name shown before the title when TreeIcon.
	Icon            string
	Children        []TreeSelectNode
	Disabled        bool
	IsLeaf          bool // 叶子节点（loadData 节点未加载前 isLeaf=false 显示可展开）
	DisableCheckbox bool
	Selectable      bool
	SelectableSet   bool
}

// TreeSelectProps configures one TreeSelect (official TreeSelectProps).
type TreeSelectProps struct {
	TreeData                []TreeSelectNode
	Value                   []string
	ValueSet                bool
	DefaultValue            []string
	Placeholder             string
	Size                    InputSize
	Variant                 InputVariant
	VariantSet              bool
	Status                  InputStatus
	Disabled                bool
	AllowClear              bool
	AllowClearSet           bool
	Multiple                bool
	TreeCheckable           bool
	TreeCheckStrictly       bool
	TreeDefaultExpandAll    bool
	TreeDefaultExpandedKeys []string
	TreeExpandedKeys        []string
	TreeExpandedKeysSet     bool
	ShowSearch              bool
	ShowSearchSet           bool
	SearchValue             string
	SearchValueSet          bool
	TreeNodeFilterProp      string // value（默认）| title
	Filter                  func(input string, node TreeSelectNode) bool
	OnSearch                func(text string)
	LoadData                func(node TreeSelectNode)
	NotFoundContent         string
	NotFoundContentSet      bool
	ShowCheckedStrategy     string // SHOW_ALL | SHOW_PARENT | SHOW_CHILD
	ListHeight              float64
	// Virtual 虚拟滚动开关（默认 true；false 时全量绘制）.
	Virtual    bool
	VirtualSet bool
	// OnPopupScroll 滚动回调（官方 onPopupScroll；逻辑像素 offset）.
	OnPopupScroll func(offset float64)
	// NodeRender renders one dropdown node title as a Widget（官方 treeTitleRender）.
	NodeRender func(node TreeSelectNode) Widget
	// TreeIcon shows node.Icon before the title（官方 treeIcon）.
	TreeIcon bool
	// TreeLine draws connector guides（官方 treeLine）.
	TreeLine bool
	// TreeExpandAction: false(default) | click | doubleClick（title 点击展开）.
	TreeExpandAction string
	// TreeNodeLabelProp selects the trigger label source（title(default) | value | icon）.
	TreeNodeLabelProp string
	// TagRender customizes each selected-value tag（官方 tagRender Widget 等价）.
	TagRender func(value, label string) Widget
	// SwitcherIcon replaces the expand arrow with literal text（官方 switcherIcon
	// 的桌面文本等价）.
	SwitcherIcon string
	// ShowArrow hides the trigger arrow（官方 showArrow；nil=默认显示）.
	ShowArrow *bool
	// SuffixIcon replaces the trigger arrow icon（官方 suffixIcon 图标名等价）.
	SuffixIcon string
	// LoadedKeys 受控已加载节点（官方 loadedKeys）.
	LoadedKeys    []string
	LoadedKeysSet bool
	// OnLoad 节点加载完成回调（官方 onLoad；keys 为加载完成后的集合）.
	OnLoad                  func(keys []string)
	MaxCount                int    // 最多可选数量（multiple 生效）
	MaxTagCount             int
	MaxTagTextLength        int    // 单个 tag 文本最大字符数（超出截断加 "..."）
	MaxTagPlaceholder       string // 溢出 tag 占位文案（空="+N"）
	AutoClearSearchValue    bool
	AutoClearSearchValueSet bool
	Open                    bool
	OpenSet                 bool
	DefaultOpen             bool
	Prefix                  string
	Width                   float64
	OnChange                func(value []string)
	OnOpenChange            func(open bool)
	OnClear                 func()
	TrackID                 string
}

// DefaultTreeSelectProps returns antd 6.5.1 aligned defaults.
func DefaultTreeSelectProps() TreeSelectProps {
	return TreeSelectProps{
		Size:                    InputSizeMedium,
		Variant:                 InputVariantOutlined,
		ShowCheckedStrategy:     "SHOW_CHILD",
		TreeNodeFilterProp:      "value",
		AutoClearSearchValue:    true,
		AutoClearSearchValueSet: true,
		ListHeight:              256,
		Width:                   184,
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

// TreeSelectShowSearch reports whether the trigger hosts a search input
// (official default: multiple/checkable → true, single → false).
func TreeSelectShowSearch(p TreeSelectProps) bool {
	if p.ShowSearchSet {
		return p.ShowSearch
	}
	return TreeSelectIsMultiple(p)
}

// TreeSelectAutoClearSearch reports whether selecting clears the search box
// (official default true).
func TreeSelectAutoClearSearch(p TreeSelectProps) bool {
	if p.AutoClearSearchValueSet {
		return p.AutoClearSearchValue
	}
	return true
}

// TreeSelectNotFound returns the empty-panel text (official locale "No data").
func TreeSelectNotFound(p TreeSelectProps) string {
	if p.NotFoundContentSet {
		return p.NotFoundContent
	}
	return "No data"
}

// TreeSelectMaxCountActive reports whether maxCount applies: multiple,
// not SHOW_PARENT, and not (SHOW_ALL without treeCheckStrictly).
func TreeSelectMaxCountActive(p TreeSelectProps) bool {
	if p.MaxCount <= 0 || !TreeSelectIsMultiple(p) {
		return false
	}
	if p.ShowCheckedStrategy == "SHOW_PARENT" {
		return false
	}
	if p.ShowCheckedStrategy == "SHOW_ALL" && !p.TreeCheckStrictly {
		return false
	}
	return true
}

// TreeSelectShowArrow resolves the trigger arrow visibility (default true).
func TreeSelectShowArrow(p TreeSelectProps) bool {
	return p.ShowArrow == nil || *p.ShowArrow
}
