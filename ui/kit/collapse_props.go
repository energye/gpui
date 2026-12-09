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

// collapse_props.go — Collapse 配置面（官方 CollapseProps + ItemType）。

// CollapseItem is one panel (official ItemType: key/label/children/extra/showArrow/forceRender).
type CollapseItem struct {
	Key      string
	Label    string
	Children string
	Extra    string
	// ExtraWidget renders a rich header extra (official extra ReactNode; wins over Extra).
	ExtraWidget  Widget
	ShowArrow    bool
	ShowArrowSet bool
	ForceRender  bool
	Collapsible  string // header | icon | disabled
}

// CollapseProps configures one Collapse (official CollapseProps).
type CollapseProps struct {
	Items               []CollapseItem
	ActiveKey           []string
	ActiveKeySet        bool
	DefaultActiveKey    []string
	Accordion           bool
	Bordered            bool
	BorderedSet         bool
	Collapsible         string // header | icon | disabled
	Ghost               bool
	Size                string // large | medium | small
	ExpandIconPlacement string // start | end
	// ExpandIcon renders a custom expand/collapse icon (official expandIcon;
	// active reflects the panel state). nil = built-in chevron.
	ExpandIcon           func(active bool) Widget
	DestroyOnHidden      bool
	DestroyInactivePanel bool // deprecated alias for DestroyOnHidden
	OnChange             func(keys []string)
	Width                float64
	TrackID              string
}

// DefaultCollapseProps returns antd 6.5.1 aligned defaults (bordered=true).
func DefaultCollapseProps() CollapseProps {
	return CollapseProps{
		Bordered:            true,
		Size:                "medium",
		ExpandIconPlacement: "start",
	}
}

// CollapseBordered reports whether bordered (default true).
func CollapseBordered(p CollapseProps) bool {
	if p.BorderedSet {
		return p.Bordered
	}
	return true
}

// CollapseHasKey reports whether key is active.
func CollapseHasKey(keys []string, key string) bool {
	for _, k := range keys {
		if k == key {
			return true
		}
	}
	return false
}

// CollapseToggleKey toggles key in keys (accordion collapses others).
func CollapseToggleKey(keys []string, key string, accordion bool) []string {
	if CollapseHasKey(keys, key) {
		out := make([]string, 0, len(keys))
		for _, k := range keys {
			if k != key {
				out = append(out, k)
			}
		}
		return out
	}
	if accordion {
		return []string{key}
	}
	return append(append([]string(nil), keys...), key)
}
