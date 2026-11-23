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
	OnChange         func(link string)
	OnClick          func(href string)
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

// AnchorActiveKey resolves the active link (受控 CurrentAnchor 优先，否则首个一级项)。
func AnchorActiveKey(p AnchorProps) string {
	if p.CurrentAnchor != "" {
		return p.CurrentAnchor
	}
	if len(p.Items) > 0 {
		return p.Items[0].Href
	}
	return ""
}
