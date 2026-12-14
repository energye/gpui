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

import "github.com/energye/gpui/render"

// ImageProps configures one antd Image（官方 API 9 行基础面；preview 全家桶
// 依赖 F4 Modal/浮层整面挂账 DIFF-003；src URL 走 SrcBuf 内存缓冲等价）.
type ImageProps struct {
	// SrcBuf is the decoded image（官方 src 的桌面等价：内存缓冲，禁图资产
	// 纪律下窗内用程序生成缓冲演示；nil → error → fallback）。
	SrcBuf *render.ImageBuf
	// FallbackBuf shows when src fails（官方 fallback 的缓冲等价）.
	FallbackBuf *render.ImageBuf
	// Width/Height 显式尺寸（官方 string|number 桌面数值等价；0 = 缓冲原始尺寸）.
	Width  float64
	Height float64
	// Alt semantics（无障碍名；桌面语义标注）.
	Alt string
	// Placeholder renders under the image while not ready（官方 placeholder）.
	Placeholder Widget
	// PlaceholderProgress renders the official watercolor-ink progress
	// placeholder（官方 placeholder={{progress:true|{percent,render}}}）.
	PlaceholderProgress *ImageProgressConfig
	// Preview 预览开关（官方 preview；默认 true，点击图片打开浮层预览）.
	Preview bool
	// PreviewCfg 预览浮层配置（官方 preview 对象）。
	PreviewCfg ImagePreviewConfig
	// OnError 图片加载失败回调（官方 onError）。
	OnError func(err error)
	// PreviewItems 预览组（官方 PreviewGroup items；非空时预览多图，带前后
	// 切换与计数）。
	PreviewItems []*render.ImageBuf
	// PreviewCurrent 预览当前索引（受控/初值）。
	PreviewCurrent    int
	PreviewCurrentSet bool
	Styles            ImageStyles
	TrackID           string
}

// ImageProgressConfig configures the official watercolor ink placeholder.
// PercentSet shows the progress rail + N%; Text replaces the indicator text
// (typed equivalent of the official render function).
type ImageProgressConfig struct {
	Percent    float64
	PercentSet bool
	Text       string
}

// ImagePreviewConfig configures the preview overlay（官方 preview 对象）.
type ImagePreviewConfig struct {
	// Open 受控打开（官方 preview.open）。
	Open    bool
	OpenSet bool
	// ScaleStep 缩放步长（默认 0.5）。
	ScaleStep float64
	// MinScale/MaxScale 缩放范围（默认 1/50）。
	MinScale float64
	MaxScale float64
	// Movable 可拖动（官方 movable，默认 true）。
	Movable    bool
	MovableSet bool
	// Mask 蒙层（默认 true）。
	Mask    bool
	MaskSet bool
	// OnOpenChange 打开/关���回调。
	OnOpenChange func(open bool)
	// OnTransform 缩放/旋转/拖动回调（官方 onTransform）。
	OnTransform func(ImageTransform)
	// Cover replaces the preview mask（官方 cover ReactNode）.
	Cover Widget
	// Actions replaces the preview toolbar（官方 actionsRender/toolbarRender）.
	Actions Widget
	// CloseIcon replaces the close toolbar button（官方 closeIcon）.
	CloseIcon Widget
	// ImageRender wraps the preview image node（官方 imageRender）.
	ImageRender func(original Widget, info ImageRenderInfo) Widget
}

// ImageRenderInfo is the typed imageRender info snapshot.
type ImageRenderInfo struct {
	Scale   float64
	Rotate  int
	Current int
	Total   int
}

// ImageTransform is one preview transform snapshot（官方 onTransform）.
type ImageTransform struct {
	X, Y   float64
	Scale  float64
	Rotate float64
}

// ImageStyles typed semantic overrides（C11 styles 类型化最小面）.
type ImageStyles struct {
	Radius *float64
}

// DefaultImageProps returns official defaults (preview on).
func DefaultImageProps() ImageProps { return ImageProps{Preview: true} }
