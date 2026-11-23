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
	Key         string
	Label       string
	Children    string
	Disabled    bool
	Icon        bool
	Closable    bool
	ForceRender bool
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
	OnChange         func(key string)
	OnTabClick       func(key string)
	OnEdit           func(key string, action string)
	Width            float64
	ContentHeight    float64
	TrackID          string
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
