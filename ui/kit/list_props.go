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
	Items       []ListItem
	Header      string
	Footer      string
	Bordered    bool
	BorderedSet bool
	Split       bool
	SplitSet    bool
	Size        string // default | large | small
	ItemLayout  string // horizontal | vertical
	Loading     bool
	LoadMore    string
	EmptyText   string
	GridColumn  int // grid column count (0 = no grid)
	// GridColumnMap responsive grid columns (official List grid column breakpoints).
	GridColumnMap map[string]int
	// Screens viewport breakpoints for GridColumnMap.
	Screens ScreenMap
	// Explicit responsive grid columns (official grid xs..xxxl keys).
	XS, SM, MD, LG, XL, XXL, XXXL int
	GridGutter                    float64
	// RenderItem renders one row as a Widget (official renderItem).
	RenderItem func(item ListItem, index int) Widget
	// RowKey resolves a row key for renderItem anchors (official rowKey).
	RowKey func(item ListItem, index int) string
	// Pagination composes a Pagination footer (official pagination).
	Pagination *ListPagination
	// Virtual enables the custom-paint virtual window (plain vertical list;
	// requires Height>0; default-row path only).
	Virtual bool
	// Height is the virtual viewport height.
	Height     float64
	Width      float64
	Controller *ListController
	TrackID    string
}

// ListController exposes live list state (pagination/virtual scroll) for hosts
// and window facts.
type ListController struct{ state *listState }

// ListPagination configures the composed footer pagination.
type ListPagination struct {
	Current         int
	PageSize        int
	ShowTotal       bool
	ShowSizeChanger bool
	// Position top | bottom (default bottom).
	Position string
	// Align start | center | end (default start).
	Align    string
	OnChange func(page, pageSize int)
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

// ListGridColumn resolves the grid columns: explicit GridColumn > responsive map.
func ListGridColumn(p ListProps) int {
	if p.GridColumn > 0 {
		return p.GridColumn
	}
	if n, ok := MatchScreenInt(p.Screens, p.GridColumnMap); ok && n > 0 {
		return n
	}
	explicit := map[string]int{"xs": p.XS, "sm": p.SM, "md": p.MD, "lg": p.LG, "xl": p.XL, "xxl": p.XXL, "xxxl": p.XXXL}
	if n, ok := MatchScreenInt(p.Screens, explicit); ok && n > 0 {
		return n
	}
	return 1
}

// ListEmptyText resolves the empty text: explicit EmptyText wins, else the
// locale table (Empty.description) for the given language tag.
func ListEmptyText(p ListProps, lang string) string {
	if p.EmptyText != "" {
		return p.EmptyText
	}
	return LocaleText(lang, "Empty.description")
}
