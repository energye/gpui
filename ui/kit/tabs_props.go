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

// tabs_props.go — Tabs 配置面（官方 TabsProps + TabItemType）。

// TabItem is one tab (official TabItemType: key/label/children/disabled/icon/closable/forceRender).
type TabItem struct {
	Key      string
	Label    string
	Children string
	Disabled bool
	Icon     bool
	Closable bool
	// ClosableSet distinguishes explicit closable=false（官方 default true in
	// editable-card）.
	ClosableSet bool
	// CloseIcon: "" = default CloseOutlined (or TabsProps.RemoveIcon); an
	// antd icon name or literal text（官方 closeIcon）.
	CloseIcon   string
	ForceRender bool
}

// TabsAnimated mirrors official animated config: nil = {inkBar:true,tabPane:false};
// Disabled = official animated=false; per-field Set distinguishes explicit false.
type TabsAnimated struct {
	Disabled   bool
	InkBar     bool
	InkBarSet  bool
	TabPane    bool
	TabPaneSet bool
}

// TabsMore configures the overflow collapse menu（官方 more: MoreProps）.
// Icon: "" = default EllipsisOutlined; antd icon name or literal text.
// Trigger: "hover" (default, opens on pointer enter) | "click".
type TabsMore struct {
	Icon    string
	Trigger string
}

// TabsIndicator configures the ink bar（官方 indicator）.
type TabsIndicator struct {
	// Size is the indicator thickness (default 2); 0 = default.
	Size    float64
	SizeSet bool
	// Align: "" | start | center | end（默认整条=start..end）.
	Align string
}

// TabsBarExtra is the official tabBarExtraContent left/right slot（Widget 桌面等价）.
type TabsBarExtra struct {
	Left  Widget
	Right Widget
}

// TabsBarInfo is the typed equivalent of the official renderTabBar props:
// the custom bar reads the live items/active key and calls OnSelect.
type TabsBarInfo struct {
	Items     []TabItem
	ActiveKey string
	OnSelect  func(key string)
}

// TabsProps configures one Tabs (official TabsProps).
type TabsProps struct {
	Items            []TabItem
	ActiveKey        string
	ActiveKeySet     bool
	DefaultActiveKey string
	Type             string // line | card | editable-card
	Size             string // large | medium | small
	TabPlacement     string // top | bottom | start | end
	Centered         bool
	TabBarGutter     float64
	TabBarGutterSet  bool
	DestroyOnHidden  bool
	HideAdd          bool
	// AddIcon: "" = default PlusOutlined; an antd icon name or literal text
	// （官方 addIcon）.
	AddIcon string
	// RemoveIcon: "" = default CloseOutlined; an antd icon name or literal
	// text（官方 removeIcon）.
	RemoveIcon string
	OnChange   func(key string)
	OnTabClick func(key string)
	OnEdit     func(key string, action string)
	// More customizes the overflow collapse menu.
	More *TabsMore
	// Indicator customizes the ink bar thickness/alignment.
	Indicator *TabsIndicator
	// TabBarExtra renders official tabBarExtraContent left/right slots.
	TabBarExtra *TabsBarExtra
	// TabBarRender replaces the built-in bar with a typed custom bar
	// (official renderTabBar 的桌面等价).
	TabBarRender func(TabsBarInfo) Widget
	// DestroyInactiveTabPane is the deprecated alias of DestroyOnHidden.
	DestroyInactiveTabPane bool
	// OnMoreOpenChange observes the overflow collapse menu open state
	// (control verb used by windows/facts).
	OnMoreOpenChange func(open bool)
	// barOnly renders just the tab bar (Card tabs thin adapter).
	barOnly       bool
	Animated      *TabsAnimated
	Width         float64
	ContentHeight float64
	TrackID       string
}

// DefaultTabsProps returns antd 6.5.1 aligned defaults.
func DefaultTabsProps() TabsProps {
	return TabsProps{
		Type:          "line",
		Size:          "medium",
		TabPlacement:  "top",
		Width:         480,
		ContentHeight: 120,
	}
}

// TabsGutter resolves the tab gutter (horizontalItemGutter=32 default).
func TabsGutter(p TabsProps) float64 {
	if p.TabBarGutterSet {
		return p.TabBarGutter
	}
	return 32
}

// TabsInkAnimated reports official animated.inkBar (default true).
func TabsInkAnimated(p TabsProps) bool {
	if p.Animated == nil {
		return true
	}
	if p.Animated.Disabled {
		return false
	}
	if p.Animated.InkBarSet {
		return p.Animated.InkBar
	}
	return true
}

// TabsPaneAnimated reports official animated.tabPane (default false).
func TabsPaneAnimated(p TabsProps) bool {
	if p.Animated == nil || p.Animated.Disabled {
		return false
	}
	return p.Animated.TabPane
}

// TabsActiveKey resolves the active key (default first item).
func TabsActiveKey(p TabsProps) string {
	if p.ActiveKeySet {
		return p.ActiveKey
	}
	if p.DefaultActiveKey != "" {
		return p.DefaultActiveKey
	}
	if len(p.Items) > 0 {
		return p.Items[0].Key
	}
	return ""
}
