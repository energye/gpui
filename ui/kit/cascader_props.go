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

// cascader_props.go — Cascader 配置面（官方 CascaderProps + CascaderOption）。
// 声明式入口：Cascader(CascaderProps{Options: [...]}) → 触发框 + 多列级联下拉。

// CascaderOption is one cascade option (official Option:
// {value, label, children, disabled, isLeaf}).
type CascaderOption struct {
	Value    string
	Label    string
	Children []CascaderOption
	Disabled bool
	// IsLeaf marks a genuine leaf under lazy loading (official isLeaf). When
	// LoadData is set, a childless option with IsLeaf=false is treated as
	// loadable (its children arrive asynchronously).
	IsLeaf bool
}

// CascaderProps configures one Cascader (official CascaderProps).
type CascaderProps struct {
	Options        []CascaderOption
	Value          []string
	ValueSet       bool
	DefaultValue   []string
	Placeholder    string
	Size           InputSize
	Variant        InputVariant
	VariantSet     bool
	Status         InputStatus
	Disabled       bool
	AllowClear     bool
	AllowClearSet  bool
	ChangeOnSelect bool
	Open           bool
	OpenSet        bool
	DefaultOpen    bool
	Multiple       bool
	ShowSearch     bool
	DisplayRender  func(labels []string) string
	Prefix         string
	Width          float64
	OnChange       func(value []string)
	OnOpenChange   func(open bool)
	TrackID        string

	// Multiple value model (official value: string[][] when multiple).
	MultiValue        [][]string
	MultiValueSet     bool
	DefaultMultiValue [][]string
	OnChangeMulti     func(value [][]string)
	MaxTagCount       int
	// Search (official showSearch/searchValue/filter/onSearch/notFoundContent).
	SearchValue        string
	SearchValueSet     bool
	Filter             func(inputValue string, pathOptions []CascaderOption) bool
	OnSearch           func(string)
	NotFoundContent    string
	NotFoundContentSet bool
	// OnClear fires when the clear icon empties the value (official onClear).
	OnClear func()
	// LoadData lazily fetches children for a childless option (official
	// loadData(selectedOptions)). The host updates Options asynchronously; the
	// component shows a loading spinner until children arrive.
	LoadData func(selectedOptions []CascaderOption)
}

// DefaultCascaderProps returns antd 6.5.1 aligned defaults.
func DefaultCascaderProps() CascaderProps {
	return CascaderProps{
		Size:       InputSizeMedium,
		Variant:    InputVariantOutlined,
		AllowClear: true,
		Width:      184, // controlWidth
	}
}

// CascaderAllowClear reports whether the clear icon shows (default true).
func CascaderAllowClear(p CascaderProps) bool {
	if p.AllowClearSet {
		return p.AllowClear
	}
	return true
}

// CascaderResolveDisplay renders the selected path labels joined by "/"
// (official default displayRender: label => label.join('/')).
func CascaderResolveDisplay(p CascaderProps, labels []string) string {
	if p.DisplayRender != nil {
		return p.DisplayRender(labels)
	}
	out := ""
	for i, l := range labels {
		if i > 0 {
			out += " / "
		}
		out += l
	}
	return out
}
