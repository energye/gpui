//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// auto_complete_props.go — AutoComplete 配置面（官方 AutoCompleteProps，
// 基于 Select 输入模式：可输入 + 建议下拉 + backfill）。

// AutoCompleteProps configures one AutoComplete.
type AutoCompleteProps struct {
	Options      []SelectOption
	Value        string
	ValueSet     bool
	DefaultValue string
	Placeholder  string
	Size         InputSize
	Variant      InputVariant
	VariantSet   bool
	Status       InputStatus
	Disabled     bool
	AllowClear   bool
	Backfill     bool
	Open         bool
	OpenSet      bool
	DefaultOpen  bool
	ListHeight   int
	Width        float64
	OnChange     func(string)
	OnSelect     func(string)
	OnOpenChange func(bool)
	TrackID      string
}

// DefaultAutoCompleteProps returns antd 6.5.1 aligned defaults.
func DefaultAutoCompleteProps() AutoCompleteProps {
	return AutoCompleteProps{
		Size:       InputSizeMedium,
		Variant:    InputVariantOutlined,
		ListHeight: 256,
		Width:      200,
	}
}
