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

// grid_props.go — Grid 配置面（官方 Row/Col，24 栏栅格）。声明式：
// Row(RowProps{...}, Col(ColProps{Span:...}), ...)。

// GridColumns is the official 24-column grid.
const GridColumns = 24

// GridProps is the component-root config (antd Grid has no single Props type —
// it is Row + Col; this root carries shared defaults so the API-audit lane has
// a stable main struct, while per-row/col props live on RowProps/GridCol).
type GridProps struct {
	// GutterDefault is the row gutter used when a GridRow leaves Gutter unset.
	GutterDefault float64
	TrackID       string
}

// DefaultGridProps returns the component-root defaults.
func DefaultGridProps() GridProps { return GridProps{} }

// GridBreakpoint maps a responsive breakpoint to its min width.
type GridBreakpoint string

const (
	GridXS   GridBreakpoint = "xs"   // <576
	GridSM   GridBreakpoint = "sm"   // >=576
	GridMD   GridBreakpoint = "md"   // >=768
	GridLG   GridBreakpoint = "lg"   // >=992
	GridXL   GridBreakpoint = "xl"   // >=1200
	GridXXL  GridBreakpoint = "xxl"  // >=1600
	GridXXXL GridBreakpoint = "xxxl" // >=1920
)

// GridBreakpointWidth returns the min width for a breakpoint (official table).
func GridBreakpointWidth(b GridBreakpoint) float64 {
	switch b {
	case GridXS:
		return 480
	case GridSM:
		return 576
	case GridMD:
		return 768
	case GridLG:
		return 992
	case GridXL:
		return 1200
	case GridXXL:
		return 1600
	case GridXXXL:
		return 1920
	}
	return 0
}

// RowProps configures the grid row container (official Row).
type RowProps struct {
	Gutter    float64 // 水平间隔（简化：单值；[水平,垂直] 取水平）
	GutterV   float64 // 垂直间隔
	Justify   FlexJustify
	JustifySet bool
	Align     FlexAlign
	AlignSet  bool
	Wrap      bool
	WrapSet   bool
	Width     float64 // 宿主宽度（用于百分比换算；0=取父约束）
	TrackID   string
}

// ColProps configures one grid column (official Col).
type ColProps struct {
	Span   int
	SpanSet bool
	Offset int
	Order  int
	OrderSet bool
	Push   int
	Pull   int
	Flex   float64
	FlexSet bool
	// 响应式：按当前宽度取命中的最大断点 span。
	XS, SM, MD, LG, XL, XXL, XXXL int
	TrackID string
}

// DefaultRowProps returns antd 6.5.1 aligned defaults (wrap=true).
func DefaultRowProps() RowProps {
	return RowProps{Justify: FlexJustifyStart, Align: FlexAlignStart, Wrap: true, WrapSet: false}
}

// RowWrap reports whether the row wraps (default true).
func RowWrap(p RowProps) bool {
	if p.WrapSet {
		return p.Wrap
	}
	return true
}

// ResolveColSpan returns the effective span for a viewport width, honoring
// responsive breakpoints (largest matching breakpoint wins; falls back to Span).
func ResolveColSpan(p ColProps, width float64) int {
	span := p.Span
	// 从小到大覆盖：命中的最大断点生效。xs 是上限断点（< sm 576），
	// 其余断点为 min-width（官方 responsiveArray 语义）。
	if p.XS > 0 && width < GridBreakpointWidth(GridSM) {
		span = p.XS
	}
	if p.SM > 0 && width >= GridBreakpointWidth(GridSM) {
		span = p.SM
	}
	if p.MD > 0 && width >= GridBreakpointWidth(GridMD) {
		span = p.MD
	}
	if p.LG > 0 && width >= GridBreakpointWidth(GridLG) {
		span = p.LG
	}
	if p.XL > 0 && width >= GridBreakpointWidth(GridXL) {
		span = p.XL
	}
	if p.XXL > 0 && width >= GridBreakpointWidth(GridXXL) {
		span = p.XXL
	}
	if p.XXXL > 0 && width >= GridBreakpointWidth(GridXXXL) {
		span = p.XXXL
	}
	return span
}
