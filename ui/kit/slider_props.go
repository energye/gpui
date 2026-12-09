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

// SliderProps configures one antd Slider（官方 API：单值/range（可多 handle）、
// horizontal/vertical、marks 刻度、tooltip 值气泡、dots、reverse、
// draggableTrack/editable/minCount/maxCount；multiple 渐变/icon-slider/
// input-number 联动挂账；官方 width 100% → 桌面显式 Width 数值等价）.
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
	// Range 范围模式（官方 range:true 或 range 对象）.
	Range bool
	// RangeValue 三态受控范围值（range 模式，升序 N 元；乱序自动排序、钳制）.
	RangeValue    []float64
	RangeValueSet bool
	// DefaultRangeValue 非受控范围初值（缺省 [min,max]；editable 可 N 元）.
	DefaultRangeValue []float64
	// Reverse 反向坐标轴（官方 reverse：max 在起始端）.
	Reverse bool
	// RangeOpts range 对象子项（官方 range={{...}}；仅 range 模式生效）.
	RangeOpts RangeOptions
	// Dots 显示步进刻度点.
	Dots bool
	// Disabled 整组失效（官方 disabled）。
	Disabled bool
	// DisabledHandles 逐 handle 失效（官方 disabled=boolean[]，range 模式
	// 按索引对齐；任一 handle 失效则 editable 自动停用）。
	DisabledHandles []bool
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
	// AutoAdjustOverflow 自动翻转/平移气泡避免视口溢出（官方默认 true）。
	AutoAdjustOverflow    bool
	AutoAdjustOverflowSet bool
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

// RangeOptions mirrors the official range object（range={{...}} 子项）.
type RangeOptions struct {
	// DraggableTrack 是否整段拖拽（官方 draggableTrack；仅 range 模式）。
	DraggableTrack bool
	// Editable 动态增减节点（官方 editable；与 DraggableTrack 互斥）。
	Editable bool
	// MinCount 最小节点数（官方 minCount，editable 下限；默认 0）。
	MinCount int
	// MaxCount 最大节点数（官方 maxCount，editable 上限；<=0=不限）。
	MaxCount int
}

// DraggableTrack reports whether the range track segment is draggable.
func (p SliderProps) DraggableTrack() bool { return p.Range && p.RangeOpts.DraggableTrack }

// EditableEnabled reports whether handle add/remove via double-click is on
// （官方 editable；draggableTrack 或任一 handle 失效时自动停用）.
func (p SliderProps) EditableEnabled() bool {
	if !p.Range || !p.RangeOpts.Editable || p.Disabled {
		return false
	}
	if p.RangeOpts.DraggableTrack {
		return false // 官方：editable 不能与 draggableTrack 同用
	}
	for _, d := range p.DisabledHandles {
		if d {
			return false // 任一 handle 失效 → editable 自动停用
		}
	}
	return true
}

// DisabledAt reports whether handle i is disabled（整体或逐 handle 数组）.
func (p SliderProps) DisabledAt(i int) bool {
	if p.Disabled {
		return true
	}
	if len(p.DisabledHandles) > i && p.DisabledHandles[i] {
		return true
	}
	return false
}

// MinCount returns the editable minimum handle count（默认 0）.
func (p SliderProps) MinCount() int {
	if p.RangeOpts.MinCount > 0 {
		return p.RangeOpts.MinCount
	}
	return 0
}

// MaxCount returns the editable maximum handle count（<=0 表示不限）.
func (p SliderProps) MaxCount() int { return p.RangeOpts.MaxCount }

// SliderTooltipAutoAdjust reports the official autoAdjustOverflow default-true
// semantics（Set 区分未设置与显式 false）.
func SliderTooltipAutoAdjust(t SliderTooltipProps) bool {
	if t.AutoAdjustOverflowSet {
		return t.AutoAdjustOverflow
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
