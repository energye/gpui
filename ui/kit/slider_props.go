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

import "github.com/energye/gpui/ui/theme"

// SliderProps configures one antd Slider（官方 API 单轨横向基础面；range 双值/
// vertical/marks 标签/reverse/draggableTrack/editable/multiple 渐变/tooltip
// 浮层（F4）/icon-slider/input-number 联动挂账；官方 width 100% → 桌面显式
// Width 数值等价）.
type SliderProps struct {
	// Min/Max 取值范围（官方默认 0/100）.
	Min float64
	Max float64
	// Step 步进吸附（官方默认 1）.
	Step float64
	// Value 三态受控值.
	Value    float64
	ValueSet bool
	// DefaultValue 非受控初值.
	DefaultValue float64
	// Dots 显示步进刻度点.
	Dots bool
	// Disabled blocks interaction（官方 disabled-handle demo 面）.
	Disabled bool
	// AutoFocus requests keyboard focus when mounted (official autoFocus).
	AutoFocus bool
	// Keyboard enables arrow/page/home/end stepping (official keyboard;
	// default true via KeyboardSet=false).
	Keyboard    bool
	KeyboardSet bool
	// Width 显式轨道宽（官方 width 100% 桌面数值等价；vertical 时为轨道长）.
	Width float64
	// Vertical renders the track vertically（官方 vertical；orientation 优先）.
	Vertical bool
	// Orientation is "horizontal" | "vertical"（官方 orientation，优先于
	// Vertical）.
	Orientation string
	// OnChange fires on drag/click（官方 onChange(value)）.
	OnChange func(value float64)
	// OnAfterChange fires on drag end（官方 onChangeComplete/afterChange）.
	OnAfterChange func(value float64)
	Styles        SliderStyles
	TrackID       string
}

// SliderStyles typed semantic overrides（C11 最小面；剩余面挂账 C11）.
type SliderStyles struct {
	// TrackColor overrides the active track color（官方 styles.track）.
	TrackColor *theme.Color
	// HandleColor overrides the handle border color.
	HandleColor *theme.Color
}

// DefaultSliderProps returns official defaults.
func DefaultSliderProps() SliderProps { return SliderProps{Min: 0, Max: 100, Step: 1, Keyboard: true} }

// IsVertical reports the official orientation precedence（orientation 优先）.
func (p SliderProps) IsVertical() bool {
	if p.Orientation != "" {
		return p.Orientation == "vertical"
	}
	return p.Vertical
}

// KeyboardEnabled reports the official keyboard default-true semantics.
func (p SliderProps) KeyboardEnabled() bool {
	if p.KeyboardSet {
		return p.Keyboard
	}
	return true
}
