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

// StatisticProps configures one antd Statistic（官方 API 12 行；formatter
// ReactNode 面桌面类型化为数值→字符串函数；loading Skeleton 待 F5 DIFF）.
type StatisticProps struct {
	Title string
	// Value is number or string（官方 string|number；string 原样直出）.
	Value any
	// Precision 小数位（>0 时 number 值补齐；-1/未置位走默认无补齐）.
	Precision    int
	PrecisionSet bool
	// GroupSeparator 千分位（默认 ","）/ DecimalSeparator 小数点（默认 "."）.
	GroupSeparator   string
	DecimalSeparator string
	// Prefix/Suffix 自定义前后缀（官方 ReactNode → 桌面 Widget 组合）.
	Prefix Widget
	Suffix Widget
	// Formatter 自定义数值→字符串（优先于内置格式化；animated demo 的
	// 第三方 CountUp 组件窗内挂账 DIFF-004）.
	Formatter func(v any) string
	// Loading 待 F5 Skeleton（C12；结构保留不放假件）.
	Loading bool
	Styles  StatisticStyles
	TrackID string
}

// StatisticStyles typed semantic overrides（C11 valueStyle 类型化最小面）.
type StatisticStyles struct {
	ValueColor *theme.Color
	TitleColor *theme.Color
}

// StatisticTimerProps configures Statistic.Timer（官方 Timer：format/value/
// onFinish/onChange/type countdown|countup）.
type StatisticTimerProps struct {
	Title string
	// ValueMs is the timer anchor duration in ms（countdown=剩余毫秒起点，
	// countup=已过毫秒起点；展示值随帧推进）.
	ValueMs float64
	// Format date-engine tokens（默认 "HH:mm:ss"；HH/mm/ss 复用日期引擎 token）.
	Format string
	Type   string // countdown (default) | countup
	// Running pauses the wall progression（默认运行；RunningSet 显式置 false
	// 冻结——演示/审计开关）.
	Running    bool
	RunningSet bool
	Prefix     Widget
	Suffix     Widget
	// OnFinish fires once when countdown reaches 0; OnChange fires each
	// whole second（官方语义）.
	OnFinish func()
	OnChange func(ms float64)
	Styles   StatisticStyles
	TrackID  string
}

// Statistic timer types.
const (
	StatisticTypeCountdown = "countdown"
	StatisticTypeCountup   = "countup"
)

// DefaultStatisticProps returns official defaults.
func DefaultStatisticProps() StatisticProps { return StatisticProps{} }
