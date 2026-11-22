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
	// Preview 面挂账（官方 preview bool 默认 true：点击浮层预览待 F4）.
	Preview bool
	Styles  ImageStyles
	TrackID string
}

// ImageStyles typed semantic overrides（C11 styles 类型化最小面）.
type ImageStyles struct {
	Radius *float64
}

// DefaultImageProps returns official defaults (preview on).
func DefaultImageProps() ImageProps { return ImageProps{Preview: true} }
