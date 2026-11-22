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

// skeletonAPITable 桌面等价功能行（官方 9 镜像 + 扩展；子组件面挂账 DIFF-003）。
func skeletonAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "loading", Type: "boolean", Default: "-", Desc: "[Skeleton] 加载态（false 直出 children）"},
		{Name: "active", Type: "boolean", Default: "false", Desc: "[Skeleton] 脉冲动画（ticker 推进）"},
		{Name: "avatar", Type: "boolean | SkeletonAvatarProps", Default: "false", Desc: "[Skeleton] avatar 圆"},
		{Name: "title", Type: "boolean | SkeletonTitleProps", Default: "true", Desc: "[Skeleton] title 条（width 百分比面）"},
		{Name: "paragraph", Type: "boolean | SkeletonParagraphProps", Default: "true", Desc: "[Skeleton] paragraph 行（rows/width 数组面）"},
		{Name: "round", Type: "boolean", Default: "false", Desc: "[Skeleton] 圆角"},
		{Name: "title.width", Type: "number | string", Default: "-", Desc: "[SkeletonTitle] 宽（百分比面已建）"},
		{Name: "paragraph.rows", Type: "number", Default: "2/3", Desc: "[SkeletonParagraph] 行数"},
		{Name: "paragraph.width", Type: "number | string | Array", Default: "-", Desc: "[SkeletonParagraph] 行宽数组（DIFF-006）"},
		{Name: "Avatar/Button/Input/Image/Element", Type: "子组件", Default: "-", Desc: "[Skeleton] 独立骨架子组件（DIFF-003 挂账）"},
		{Name: "children 混合", Type: "ReactNode", Default: "-", Desc: "[Skeleton] loading=false 直出 children（已建 Widget face）"},
	}
}
