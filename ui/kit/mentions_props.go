//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// mentions_props.go — Mentions 配置面（官方 MentionsProps：多行输入 + @ 建议）。

// MentionsProps configures one Mentions.
type MentionsProps struct {
	Options       []SelectOption
	Value         string
	ValueSet      bool
	DefaultValue  string
	Placeholder   string
	Size          InputSize
	Variant       InputVariant
	VariantSet    bool
	Status        InputStatus
	Disabled      bool
	// ReadOnly 只读：可聚焦/选中，但不可编辑、不出 @ 建议（官方 readonly）。
	ReadOnly      bool
	AllowClear    bool
	Prefix        string // 触发关键字，默认 @
	Split         string // 选中前后分隔符，默认空格
	// Placement 弹层方向（官方 placement）：bottom(默认)/top/bottomLeft/topLeft/
	// bottomRight/topRight/left/right；空=bottom。
	Placement     string
	Rows          int
	Width         float64
	OnChange      func(string)
	OnSearch      func(string, string)
	OnSelect      func(SelectOption, string)
	OnClear       func()
	OnOpenChange  func(bool)
	TrackID       string
}

// DefaultMentionsProps returns antd 6.5.1 aligned defaults.
func DefaultMentionsProps() MentionsProps {
	return MentionsProps{
		Size:    InputSizeMedium,
		Variant: InputVariantOutlined,
		Prefix:  "@",
		Split:   " ",
		Rows:    3,
		Width:   240,
	}
}

// MentionsPrefix returns the effective trigger prefix.
func MentionsPrefix(p MentionsProps) string {
	if p.Prefix != "" {
		return p.Prefix
	}
	return "@"
}

// MentionsSplit returns the effective split separator.
func MentionsSplit(p MentionsProps) string {
	if p.Split != "" {
		return p.Split
	}
	return " "
}
