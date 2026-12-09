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

import "strings"

// mentions_props.go — Mentions 配置面（官方 MentionsProps：多行输入 + @ 建议）。

// MentionsProps configures one Mentions.
type MentionsProps struct {
	Options      []SelectOption
	Value        string
	ValueSet     bool
	DefaultValue string
	Placeholder  string
	Size         InputSize
	Variant      InputVariant
	VariantSet   bool
	Status       InputStatus
	Disabled     bool
	// ReadOnly 只读：可聚焦/选中，但不可编辑、不出 @ 建议（官方 readonly）。
	ReadOnly   bool
	AllowClear bool
	// Prefix 单触发关键字（官方 prefix string 形态；默认 @）。
	Prefix string
	// Prefixes 多个触发关键字（官方 prefix string[] 形态）；非空时覆盖 Prefix。
	Prefixes []string
	Split    string // 选中前后分隔符，默认空格
	// Placement 弹层方向（官方 placement）：bottom(默认)/top/bottomLeft/topLeft/
	// bottomRight/topRight/left/right；空=bottom。
	Placement string
	Rows      int
	// AutoSize enables content-height growth (official autoSize true/object);
	// MinRows/MaxRows clamp the measured line count (0 = defaults 2/6).
	AutoSize bool
	MinRows  int
	MaxRows  int
	Width    float64
	// Loading shows the async-loading row instead of suggestions (official
	// async demo `loading`; rc-mentions silent: Enter does not select).
	Loading bool
	// FilterOption customizes suggestion filtering (official filterOption:
	// false | (input, option) => boolean). nil = official default (option
	// value contains input, case-insensitive); a function returning true for
	// every option is the official `false` equivalent.
	FilterOption func(query string, option SelectOption) bool
	// NotFoundContent overrides the empty-suggestions row (official
	// notFoundContent). NotFoundContentSet distinguishes an explicit empty
	// string from "unset → default empty panel".
	NotFoundContent    string
	NotFoundContentSet bool
	// ValidateSearch decides whether typed text starts a mention search
	// (official validateSearch; default = text does not contain split).
	ValidateSearch func(text, split string) bool
	OnChange       func(string)
	OnSearch       func(string, string)
	OnSelect       func(SelectOption, string)
	OnClear        func()
	OnOpenChange   func(bool)
	OnFocus        func()
	OnBlur         func()
	OnPopupScroll  func(offset float64)
	TrackID        string
}

// DefaultMentionsProps returns antd 6.5.1 aligned defaults.
func DefaultMentionsProps() MentionsProps {
	return MentionsProps{
		Size:    InputSizeMedium,
		Variant: InputVariantOutlined,
		Prefix:  "@",
		Split:   " ",
		Rows:    3,
		MinRows: 2,
		MaxRows: 6,
		Width:   240,
	}
}

// MentionsPrefixes returns the effective trigger prefix list (official
// prefix string | string[]): Prefixes wins, then Prefix, then "@".
func MentionsPrefixes(p MentionsProps) []string {
	if len(p.Prefixes) > 0 {
		out := make([]string, 0, len(p.Prefixes))
		for _, prefix := range p.Prefixes {
			if prefix != "" {
				out = append(out, prefix)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	if p.Prefix != "" {
		return []string{p.Prefix}
	}
	return []string{"@"}
}

// MentionsPrefix returns the first effective trigger prefix（单前缀兼容口）.
func MentionsPrefix(p MentionsProps) string { return MentionsPrefixes(p)[0] }

// MentionsSplit returns the effective split separator.
func MentionsSplit(p MentionsProps) string {
	if p.Split != "" {
		return p.Split
	}
	return " "
}

// MentionsEntity is one mention token found by MentionsGetMentions.
type MentionsEntity struct {
	Prefix string
	Value  string
}

// MentionsGetMentions extracts mention tokens from a value (official static
// Mentions.getMentions): split the text and keep tokens whose head is one of
// the prefixes.
func MentionsGetMentions(value string, prefixes []string, split string) []MentionsEntity {
	if split == "" {
		split = " "
	}
	if len(prefixes) == 0 {
		prefixes = []string{"@"}
	}
	var out []MentionsEntity
	for _, str := range strings.Split(value, split) {
		for _, p := range prefixes {
			if p != "" && strings.HasPrefix(str, p) {
				v := str[len(p):]
				if v != "" {
					out = append(out, MentionsEntity{Prefix: p, Value: v})
				}
				break
			}
		}
	}
	return out
}
