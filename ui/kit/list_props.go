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

// list_props.go — List 配置面（官方 ListProps + List.Item）。

// ListItem is one list row (official List.Item: title/description/avatar/extra/actions).
type ListItem struct {
	Title       string
	Description string
	Avatar      bool // desktop: reserve avatar band
	Extra       string
	Actions     []string
}

// ListProps configures one List (official ListProps).
type ListProps struct {
	Items      []ListItem
	Header     string
	Footer     string
	Bordered   bool
	BorderedSet bool
	Split      bool
	SplitSet   bool
	Size       string // default | large | small
	ItemLayout string // horizontal | vertical
	Loading    bool
	LoadMore   string
	EmptyText  string
	GridColumn int // grid column count (0 = no grid)
	GridGutter float64
	Width      float64
	TrackID    string
}

// DefaultListProps returns antd 6.5.1 aligned defaults (split=true).
func DefaultListProps() ListProps {
	return ListProps{Size: "default", Width: 400}
}

// ListSplit reports whether the split line shows (default true).
func ListSplit(p ListProps) bool {
	if p.SplitSet {
		return p.Split
	}
	return true
}

// ListEmptyText resolves the empty text: explicit EmptyText wins, else the
// locale table (Empty.description) for the given language tag.
func ListEmptyText(p ListProps, lang string) string {
	if p.EmptyText != "" {
		return p.EmptyText
	}
	return LocaleText(lang, "Empty.description")
}
