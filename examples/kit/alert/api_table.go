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

// alertAPITable 桌面等价功能行（官方 17 逐名镜像 + 扩展）。
func alertAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "type", Type: "string", Default: "info（banner 下 warning）", Desc: "[Alert] 类型"},
		{Name: "title", Type: "ReactNode", Default: "-", Desc: "[Alert] 主文案（官方 message/title）"},
		{Name: "description", Type: "ReactNode", Default: "-", Desc: "[Alert] 描述（with-description 双段面）"},
		{Name: "showIcon", Type: "boolean", Default: "false（banner true）", Desc: "[Alert] 显示图标"},
		{Name: "icon", Type: "ReactNode", Default: "-", Desc: "[Alert] 自定义图标（桌面类型化：图标名 filled）"},
		{Name: "successIcon", Type: "ReactNode", Default: "CheckCircleFilled", Desc: "[Alert] success 默认图标"},
		{Name: "infoIcon", Type: "ReactNode", Default: "InfoCircleFilled", Desc: "[Alert] info 默认图标"},
		{Name: "warningIcon", Type: "ReactNode", Default: "ExclamationCircleFilled", Desc: "[Alert] warning 默认图标"},
		{Name: "errorIcon", Type: "ReactNode", Default: "CloseCircleFilled", Desc: "[Alert] error 默认图标"},
		{Name: "closable", Type: "boolean | ClosableType", Default: "false", Desc: "[Alert] 可关闭"},
		{Name: "closeIcon", Type: "ReactNode", Default: "-", Desc: "[Alert] 关闭图标（CloseOutlined 默认）"},
		{Name: "closeText", Type: "ReactNode", Default: "-", Desc: "[Alert] 关闭文本"},
		{Name: "onClose", Type: "(e)=>void", Default: "-", Desc: "[Alert] 关闭回调"},
		{Name: "afterClose", Type: "()=>void", Default: "-", Desc: "[Alert] 关闭动画完成回调（动效挂账 DIFF-007）"},
		{Name: "variant", Type: "outlined | filled", Default: "outlined", Desc: "[Alert] 变体（filled 边框透明）"},
		{Name: "action", Type: "ReactNode", Default: "-", Desc: "[Alert] 操作区（marginInlineStart marginXS）"},
		{Name: "banner", Type: "boolean", Default: "false", Desc: "[Alert] 顶部横幅模式（DIFF-005 挂账）"},
		{Name: "classNames", Type: "Record<SemanticDOM,string>", Default: "-", Desc: "[Alert] 语义类名（DIFF-002 C11）"},
		{Name: "styles", Type: "Record<SemanticDOM,CSSProperties>", Default: "-", Desc: "[Alert] 语义样式（类型化 Bg/IconColor）"},
	}
}
