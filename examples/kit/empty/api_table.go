//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package main

import "github.com/energye/gpui/examples/internal/doc"

// emptyAPITable 桌面等价功能行（官方 5 镜像 + 扩展面；web 专属标注 DIFF；
// 外源 image URL/footer Button/ConfigProvider 挂账）。行数 ≥ 官方 5。
func emptyAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "image", Type: "ReactNode | string", Default: "PRESENTED_IMAGE_DEFAULT", Desc: "[Empty] 插图（桌面类型化：内置矢量 default/simple 枚举；外源 URL 挂账 DIFF-003）"},
		{Name: "description", Type: "ReactNode", Default: "-", Desc: "[Empty] 描述内容（空+未置位走 locale「暂无数据」；{false} 显式无描述区）"},
		{Name: "children", Type: "ReactNode", Default: "-", Desc: "[Empty] footer 区（marginTop margin 16；Button 形态待 F2）"},
		{Name: "classNames", Type: "Record<SemanticDOM,string>", Default: "-", Desc: "[Empty] 语义类名（DIFF-002 C11 不入面）"},
		{Name: "styles", Type: "Record<SemanticDOM,CSSProperties>", Default: "-", Desc: "[Empty] 语义样式（桌面类型化：root bg/radius、image height、description color、footer marginTop）"},
		{Name: "imageStyle", Type: "CSSProperties", Default: "-", Desc: "[Empty] 图片样式（官方 deprecated→styles.image；DIFF-004 类型化 ImageHeight）"},
		{Name: "Empty.PRESENTED_IMAGE_DEFAULT", Type: "ReactNode", Default: "-", Desc: "[Empty] 默认插图（184×152 矢量直绘）"},
		{Name: "Empty.PRESENTED_IMAGE_SIMPLE", Type: "ReactNode", Default: "-", Desc: "[Empty] 简化插图（64×41 矢量直绘，root -normal 变体）"},
	}
}
