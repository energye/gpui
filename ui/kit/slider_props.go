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

import (
	"math"
	"strconv"

	"github.com/energye/gpui/ui/theme"
)

// SliderProps configures one antd Slider（官方 API：单值/range 双值、
// horizontal/vertical、marks 刻度、tooltip 值气泡、dots；reverse/
// draggableTrack/editable/multiple 渐变/icon-slider/input-number 联动挂账；
// 官方 width 100% → 桌面显式 Width 数值等价）.
type SliderProps struct {
	// Min/Max 取值范围（官方默认 0/100）.
	Min float64
	Max float64
	// Step 步进吸附（官方默认 1；marks 非空且 Step<=0 时吸附到 marks 键）.
	Step float64
	// Value 三态受控值（单值模式）.
	Value    float64
	ValueSet bool
	// DefaultValue 非受控初值（单值模式）.
	DefaultValue float64
	// Range 双值模式（官方 range:true；range 对象子项 draggableTrack/
	// editable/minCount/maxCount 挂账 DIFF-006）.
	Range bool
	// RangeValue 三态受控范围值（range 模式，[v1,v2]；乱序自动排序、钳制）.
	RangeValue    []float64
	RangeValueSet bool
	// DefaultRangeValue 非受控范围初值（缺省 [min,max]）.
	DefaultRangeValue []float64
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
	// Marks 刻度标记（官方 marks：值→文案；键按升序渲染 tick+标签，落在
	// 已填充段内的标签用 colorText 高亮）.
	Marks map[float64]string
	// Included 是否绘制已填充轨道（官方 included，默认 true；仅在有 marks
	// 时生效——included=false 时不画 track 填充）.
	Included    bool
	IncludedSet bool
	// Tooltip 值气泡配置（官方 tooltip；悬停/聚焦/拖动时显示当前 handle 值）.
	Tooltip SliderTooltipProps
	// OnChange fires on drag/click（官方 onChange(value)，单值模式）.
	OnChange func(value float64)
	// OnAfterChange fires on drag end（官方 onChangeComplete，单值模式）.
	OnAfterChange func(value float64)
	// OnRangeChange fires on drag/click（range 模式，[v1,v2] 升序）.
	OnRangeChange func(values []float64)
	// OnRangeAfterChange fires on drag end（range 模式）.
	OnRangeAfterChange func(values []float64)
	Styles             SliderStyles
	TrackID            string
}

// SliderTooltipProps configures the value bubble（官方 tooltip 对象）.
type SliderTooltipProps struct {
	// Open 常显（官方 tooltip.open=true 锁定气泡）。
	Open    bool
	OpenSet bool
	// DefaultOpen 非受控常显初值（官方 tooltip.defaultOpen）。
	DefaultOpen bool
	// Placement 气泡方位（官方 tooltip.placement；缺省 horizontal=top /
	// vertical=right）。
	Placement string
	// Formatter 值文案格式化（官方 tooltip.formatter；nil=默认数值）。
	Formatter func(value float64) string
	// FormatterSet 区分"未设置"与显式 nil（官方 formatter:null 关闭气泡）。
	FormatterSet bool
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

// IncludedEnabled reports the official included default-true semantics.
func (p SliderProps) IncludedEnabled() bool {
	if p.IncludedSet {
		return p.Included
	}
	return true
}

// SliderTooltipFormatter returns the value bubble text（官方 formatter 缺省=
// 数值字面量）。
func SliderTooltipFormatter(t SliderTooltipProps, value float64) string {
	if t.Formatter != nil {
		return t.Formatter(value)
	}
	return formatSliderNumber(value)
}

// formatSliderNumber renders a value without trailing float noise.
func formatSliderNumber(v float64) string {
	if v == math.Trunc(v) {
		return strconv.FormatInt(int64(v), 10)
	}
	return strconv.FormatFloat(v, 'g', -1, 64)
}
