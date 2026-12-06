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

// Empty image variants（官方 Empty.PRESENTED_IMAGE_*：内置矢量插图，非位图
// 资产）。外源 image URL（customize demo 的远程 svg）挂账 DIFF-003——禁图
// 资产纪律下窗内不入 URL 图，SrcBuf 通道随 Avatar 轮已建可后补。
const (
	// EmptyImageDefault is Empty.PRESENTED_IMAGE_DEFAULT（184×152 盒+气泡图）.
	EmptyImageDefault = ""
	// EmptyImageSimple is Empty.PRESENTED_IMAGE_SIMPLE（64×41 简化盒；
	// 官方 root 同步挂 -normal 变体：marginBlock marginXL + 图高 MD）.
	EmptyImageSimple = "simple"
)

// EmptyProps configures one antd Empty（官方 API 5 行：classNames/image/
// description/imageStyle(deprecated)/styles；image ReactNode|string 桌面
// 类型化为内置矢量枚举）.
type EmptyProps struct {
	// Image picks the built-in vector illustration: "" = default（184×152），
	// "simple" = PRESENTED_IMAGE_SIMPLE（64×41 + root -normal 变体）。
	Image string
	// SrcBuf 自定义图片（官方 image URL 的桌面等价：内存 ImageBuf，无网络
	// 拉取；非 nil 时覆盖 Image 内置矢量）。
	SrcBuf      *render.ImageBuf
	Description string
	// DescriptionSet marks the official `description={false}` face（显式无
	// 描述区）；未置位且 Description 为空走 locale 默认文案（暂无数据）。
	DescriptionSet bool
	// Footer renders the children（footer 语义，marginTop margin）。按钮类
	// 内容待 F2 Button（C12 挂账）。
	Footer  Widget
	Styles  EmptyStyles
	TrackID string
}

// EmptyStyles typed semantic overrides（C11 styles root/image/description/
// footer 类型化等价；官方 CSSProperties 任意面的剩余维度挂账 DIFF-004）.
type EmptyStyles struct {
	RootBg      *theme.Color
	RootRadius  *float64
	ImageHeight *float64 // 官方 styles.image.height（customize demo 60）
	// ImageGrayscale 官方 styles.image.filter: grayscale(0..1)（style-class
	// demo grayscale(100%)）；ImageHueRotate 为 hue-rotate 角度（180deg）。
	ImageGrayscale   *float64
	ImageHueRotate   *float64
	DescriptionColor *theme.Color
	FooterMarginTop  *float64
}

// DefaultEmptyProps returns official defaults (default image + locale 描述).
func DefaultEmptyProps() EmptyProps { return EmptyProps{} }
