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

// segmented_props.go — Segmented 配置面（官方 SegmentedProps + SegmentedItemType）。

import "strconv"

// SegmentedValue is one option value (string | number).
type SegmentedValue = any

// SegmentedSize selects the control-size tier.
type SegmentedSize string

const (
	SegmentedSizeLarge  SegmentedSize = "large"
	SegmentedSizeMedium SegmentedSize = "medium"
	SegmentedSizeSmall  SegmentedSize = "small"
)

// SegmentedShape selects the corner shape.
type SegmentedShape string

const (
	SegmentedShapeDefault SegmentedShape = "default"
	SegmentedShapeRound   SegmentedShape = "round"
)

// SegmentedOption is one data option (官方 SegmentedItemType). A bare string/
// number option is normalized into Label/Value with no Icon.
type SegmentedOption struct {
	Label    string // 显示文本（官方 ReactNode 的文本等价面）
	Value    SegmentedValue
	Icon     string // 图标名（官方 ReactNode 的图标等价面）
	Disabled bool
	Tooltip  string // 工具提示（浮层挂 F4；此处只存文案）
}

// SegmentedStyles is the typed semantic override (官方 SegmentedSemanticType).
type SegmentedStyles struct {
	RootBg      *string // root 底色（覆盖 trackBg）
	RootRadius  *float64
	ItemBg      *string // item 底（覆盖 itemSelectedBg 之外的通用面）
	IconColor   *string
	LabelColor  *string
}

// SegmentedProps configures one Segmented host.
type SegmentedProps struct {
	Options      []SegmentedOption
	Value        SegmentedValue
	ValueSet     bool
	DefaultValue SegmentedValue
	DefaultSet   bool
	Block        bool
	Disabled     bool
	Size         SegmentedSize
	Vertical     bool
	Orientation  string // "horizontal" | "vertical"；与 vertical 同时存在时优先
	Shape        SegmentedShape
	Name         string
	OnChange     func(SegmentedValue)
	Styles       SegmentedStyles
	TrackID      string
}

// DefaultSegmentedProps returns antd 6.5.1 aligned defaults.
func DefaultSegmentedProps() SegmentedProps {
	return SegmentedProps{
		Size:        SegmentedSizeMedium,
		Shape:       SegmentedShapeDefault,
		Orientation: "horizontal",
	}
}

// SegmentedIsVertical resolves vertical vs orientation (orientation wins).
func SegmentedIsVertical(props SegmentedProps) bool {
	if props.Orientation == "vertical" {
		return true
	}
	if props.Orientation == "horizontal" {
		return false
	}
	return props.Vertical
}

// SegmentedOptionValue returns an option's value (empty label falls back to
// the value itself for bare string/number options).
func SegmentedOptionValue(opt SegmentedOption) SegmentedValue {
	if opt.Value != nil {
		return opt.Value
	}
	return opt.Label
}

// SegmentedResolveInitialValue returns the selected value at mount:
// controlled Value wins; else defaultValue; else the first option's value.
func SegmentedResolveInitialValue(props SegmentedProps) SegmentedValue {
	if props.ValueSet {
		return props.Value
	}
	if props.DefaultSet {
		return props.DefaultValue
	}
	if len(props.Options) > 0 {
		return SegmentedOptionValue(props.Options[0])
	}
	return nil
}

// SegmentedValueEqual compares two option values (string|number) by identity
// of their rendered string form (segmented values are string|number only).
func SegmentedValueEqual(a, b SegmentedValue) bool {
	return segValueKey(a) == segValueKey(b)
}

func segValueKey(v SegmentedValue) string {
	switch t := v.(type) {
	case nil:
		return "\x00nil"
	case string:
		return "s:" + t
	case int:
		return "n:" + strconv.FormatInt(int64(t), 10)
	case int64:
		return "n:" + strconv.FormatInt(t, 10)
	case float64:
		return "n:" + strconv.FormatFloat(t, 'g', -1, 64)
	default:
		return "?"
	}
}
