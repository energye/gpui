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

// breadcrumb_props.go — Breadcrumb 配置面（官方 BreadcrumbProps + ItemType）。
// 声明式：Breadcrumb(BreadcrumbProps{Items: [...]})。

// BreadcrumbMenu is the official menu prop（{ items: MenuItem[] }, typed）.
type BreadcrumbMenu struct {
	Items   []MenuItem
	OnClick func(MenuItem)
}

// BreadcrumbItem is one crumb (official ItemType: title/href/path/menu/onClick).
type BreadcrumbItem struct {
	Title       string
	Href        string
	Path        string
	OnClick     func()
	Menu        *BreadcrumbMenu // 有下拉菜单（显示下拉图标）
	IsSeparator bool            // type=separator 自定义分隔符项
}

// BreadcrumbProps configures one Breadcrumb (official BreadcrumbProps).
type BreadcrumbProps struct {
	Items        []BreadcrumbItem
	Separator    string
	SeparatorSet bool
	DropdownIcon bool // 是否显示下拉图标（有 menu 的项）
	ItemRender   func(item BreadcrumbItem) string
	// ItemRenderWidget is the official itemRender ReactNode slot（优先于
	// ItemRender 文本；桌面 Widget 等价）.
	ItemRenderWidget func(item BreadcrumbItem, index int) Widget
	TrackID          string
}

// DefaultBreadcrumbProps returns antd 6.5.1 aligned defaults (separator "/").
func DefaultBreadcrumbProps() BreadcrumbProps {
	return BreadcrumbProps{Separator: "/"}
}

// BreadcrumbSeparator resolves the separator (default "/").
func BreadcrumbSeparator(p BreadcrumbProps) string {
	if p.SeparatorSet || p.Separator != "" {
		return p.Separator
	}
	return "/"
}
