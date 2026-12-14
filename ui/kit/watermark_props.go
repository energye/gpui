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
	"github.com/energye/gpui/render"
	"github.com/energye/gpui/ui/theme"
)

// watermark_props.go — Watermark 配置面（官方 WatermarkProps + WatermarkText
// + Font）。印层为装饰层：叠在 children 之上、不吃命中（HitTransparent）。

// WatermarkFont carries one text style（官方 Font：watermark 全局 font 与
// WatermarkText 单行 font 共用同一类型）.
type WatermarkFont struct {
	// Color 字色；nil → seed.ColorFill（官方默认 rgba(0,0,0,.15)）.
	Color *theme.Color
	// FontSize 字号；0 → seed.FontSizeLG（官方 16）.
	FontSize float64
	// FontWeight 官方 normal | lighter | bold | bolder（相对父级，取标准映射）.
	FontWeight string
	// FontWeightNum 官方 font: number 的数值权重（100..900）；>0 时优先.
	FontWeightNum int
	// FontFamily 字族名；"" → 默认 sans-serif（seed 字族）.
	FontFamily string
	// FontStyle 官方 none | normal | italic | oblique（italic/oblique 走合成斜体）.
	FontStyle string
	// TextAlign 官方 center（默认）| left | right | start | end；
	// 锚点为印自身中线，与 canvas fillText(contentWidth/2, top) 同义.
	TextAlign string
}

// WatermarkText is one content line with optional per-line font（官方
// WatermarkText）.
type WatermarkText struct {
	Text string
	Font WatermarkFont
}

// WatermarkProps configures one antd Watermark（官方 Watermark API 全文）.
type WatermarkProps struct {
	// Width/Height 单枚印的宽高（官方 width/height，默认 120/64 仅图片；
	// 文本未设时按 content 度量）.
	Width  float64
	Height float64
	// Rotate 印旋转角（度）；RotateSet=false → -22.
	Rotate    float64
	RotateSet bool
	// Gap 印间距 [x,y]（官方 gap，默认 [100,100]）；GapSet=false → 100/100.
	Gap    [2]float64
	GapSet bool
	// Offset 距容器左上偏移（官方 offset，默认 gap/2）；OffsetSet=false → gap/2.
	Offset    [2]float64
	OffsetSet bool
	// Content 单行文本；ContentLines 多行（官方 content: string | 数组；
	// 两者都设时逐行渲染 ContentLines，Content 追加为末行）.
	Content      string
	ContentLines []WatermarkText
	// Image 图片印（官方 image 的桌面等价：解码后内存缓冲，禁图资产纪律，
	// 优先级高于文字内容）.
	Image *render.ImageBuf
	// Font 全局文字样式（每行 font 覆盖其上）.
	Font WatermarkFont
	// ZIndex mirrors official zIndex (default zIndexPopupBase-1). Desktop
	// equivalent: negative values seat the mark layer beneath children;
	// positive/zero keeps the default above-content layer.
	ZIndex    float64
	ZIndexSet bool
	// Child 被覆盖的内容区.
	Child Widget
	// ChildW/ChildH 容器显式尺寸（官方 div 包裹自动撑满；桌面显式尺寸
	// 类型化等价，同 Card W/H；0 → 400/200）.
	ChildW, ChildH float64
	// OnRemove fires once when the watermark is removed from the tree
	// （官方 onRemove 生命周期；桌面等价=组件卸载）.
	OnRemove func()
	TrackID  string
}

// DefaultWatermarkProps returns antd 6.5.1 aligned defaults.
func DefaultWatermarkProps() WatermarkProps { return WatermarkProps{} }

// WatermarkRotate resolves the rotation angle in degrees (default -22).
func WatermarkRotate(p WatermarkProps) float64 {
	if p.RotateSet {
		return p.Rotate
	}
	return -22
}

// WatermarkGap resolves the mark gap (default [100, 100]).
func WatermarkGap(p WatermarkProps) [2]float64 {
	if p.GapSet {
		return p.Gap
	}
	return [2]float64{100, 100}
}

// WatermarkOffset resolves the container offset (default gap/2).
func WatermarkOffset(p WatermarkProps) [2]float64 {
	if p.OffsetSet {
		return p.Offset
	}
	g := WatermarkGap(p)
	return [2]float64{g[0] / 2, g[1] / 2}
}

// WatermarkZIndex resolves the official zIndex default (zIndexPopupBase-1).
func WatermarkZIndex(p WatermarkProps, seed theme.Tokens) float64 {
	if p.ZIndexSet {
		return p.ZIndex
	}
	return seed.ZIndexPopupBase - 1
}

// WatermarkBox resolves the explicit container box (default 400×200).
func WatermarkBox(p WatermarkProps) (float64, float64) {
	w, h := p.ChildW, p.ChildH
	if w <= 0 {
		w = 400
	}
	if h <= 0 {
		h = 200
	}
	return w, h
}
