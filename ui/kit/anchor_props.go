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

// anchor_props.go — Anchor 配置面（官方 AnchorProps + AnchorItem）。

// AnchorItem is one anchor link (official AnchorItem: key/href/title/children).
type AnchorItem struct {
	Key      string
	Href     string
	Title    string
	// TargetID is the tracked-rect id to scroll to（空=href 去 # 前缀）.
	TargetID string
	// Target mirrors HTML target（desktop passes it to OnNavigate）.
	Target string
	// Replace selects replace semantics for this link（overrides AnchorProps）.
	Replace bool
	Children []AnchorItem
}

// AnchorProps configures one Anchor (official AnchorProps).
type AnchorProps struct {
	Items            []AnchorItem
	Direction        string // vertical | horizontal
	Affix            bool
	AffixSet         bool
	OffsetTop        float64
	Bounds           float64
	TargetOffset     float64
	TargetOffsetSet  bool
	CurrentAnchor    string // 当前高亮（受控 / 给定）
	ShowInkInFixed   bool
	Replace          bool // 替换语义（桌面无浏览器历史，交给 OnNavigate）
	Target           string
	OnChange         func(link string)
	OnClick          func(href string)
	OnNavigate       func(href, target string, replace bool)
	Width            float64
	TrackID          string
}

// DefaultAnchorProps returns antd 6.5.1 aligned defaults (affix=true, bounds=5).
func DefaultAnchorProps() AnchorProps {
	return AnchorProps{Direction: "vertical", Affix: true, Bounds: 5, Width: 200}
}

// AnchorAffix reports whether affix (default true).
func AnchorAffix(p AnchorProps) bool {
	if p.AffixSet {
		return p.Affix
	}
	return true
}

// AnchorTargetOffset resolves the target offset (default = offsetTop).
func AnchorTargetOffset(p AnchorProps) float64 {
	if p.TargetOffsetSet {
		return p.TargetOffset
	}
	return p.OffsetTop
}

// AnchorActiveKey resolves the active link: 受控 CurrentAnchor，否则为空
// （官方初始无高亮，滚动进入区域后才设置）。
func AnchorActiveKey(p AnchorProps) string {
	return p.CurrentAnchor
}

// AnchorScrollTarget pairs one link href with its page Y.
type AnchorScrollTarget struct {
	Href string
	Y    float64
}

// AnchorScrollActive picks the last target above scroll+offset+bounds.
func AnchorScrollActive(scrollY, offset, bounds float64, targets []AnchorScrollTarget) string {
	next := ""
	for _, t := range targets {
		if t.Y-offset <= scrollY+bounds {
			next = t.Href
		}
	}
	return next
}

// AnchorTargetID resolves one item's scroll target id.
func AnchorTargetID(it AnchorItem) string {
	if it.TargetID != "" {
		return it.TargetID
	}
	href := it.Href
	if len(href) > 0 && href[0] == '#' {
		href = href[1:]
	}
	if href != "" {
		return href
	}
	return it.Key
}
