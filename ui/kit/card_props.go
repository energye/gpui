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

// CardProps configures one antd Card. tabs/loading 依赖 Tabs/Skeleton（F5）
// C12 挂账；cover 图像禁图资产挂账；Meta avatar 组合窗另案。
type CardProps struct {
	Title        string
	Extra        string // 右上角文本/链接
	ExtraHref    string
	OnExtraClick func()
	Actions      []string // 底部操作图标名列表
	Bordered     *bool    // legacy（false → borderless）
	Variant      string   // outlined (default) | borderless
	Hoverable    bool
	Size         string // medium (default) | small
	Type         string // "" | inner
	Loading      bool   // 待 F5 Skeleton（C12）
	Children     string // body 文本
	Body         Widget // body 自定义内容（优先于 Children）
	Meta         *CardMetaProps
	// TabList renders the official Card tabs header（Tabs thin adapter）.
	TabList []CardTabItem
	// TabProps passes through Tabs options for the header tabs.
	TabProps *TabsProps
	// ActiveTabKey/DefaultActiveTabKey/OnTabChange mirror official Card tabs.
	ActiveTabKey        string
	ActiveTabKeySet     bool
	DefaultActiveTabKey string
	OnTabChange         func(key string)
	// TabBarExtraContent is the official tabBarExtraContent ReactNode（Widget 桌面等价）.
	TabBarExtraContent Widget
	Styles             CardStyles
	// W/H 卡盒显式尺寸（官方包裹自动撑满；桌面显式尺寸类型化等价）。
	W       float64
	H       float64
	TrackID string
	// bodyW/bodyH are measured by cardState for the Widget Body/loading slot.
	bodyW, bodyH float64
	// headTabsW/H are measured by cardState for the Card tabs header.
	headTabsW, headTabsH float64
}

// CardTabItem is one official Card tabList row (TabItemType + tab).
type CardTabItem struct {
	Key      string
	Tab      string
	Disabled bool
}

// CardMetaProps configures Card.Meta（avatar 组合窗另案）.
type CardMetaProps struct {
	Title       string
	Description string
}

// CardStyles typed semantic overrides（C11 styles 等价）.
type CardStyles struct {
	HeaderBg    *theme.Color
	BodyBg      *theme.Color
	BorderColor *theme.Color
}

// DefaultCardProps returns official defaults (outlined, medium, bordered).
func DefaultCardProps() CardProps { return CardProps{} }

// CardGridProps configures Card.Grid（33.33% 网格单元）.
type CardGridProps struct {
	Children  string
	Hoverable bool
	TrackID   string
}

// DefaultCardGridProps returns official defaults.
func DefaultCardGridProps() CardGridProps { return CardGridProps{} }
