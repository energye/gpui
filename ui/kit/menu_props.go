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

// menu_props.go — Menu 配置面（官方 MenuProps + ItemType 子集）。

// MenuMode selects the menu layout mode.
type MenuMode string

const (
	MenuModeVertical   MenuMode = "vertical"
	MenuModeHorizontal MenuMode = "horizontal"
	MenuModeInline     MenuMode = "inline"
)

// MenuItemKind discriminates item types.
type MenuItemKind int

const (
	MenuItemKindItem    MenuItemKind = iota // 普通菜单项
	MenuItemKindSubMenu                     // 子菜单
	MenuItemKindGroup                       // 分组
	MenuItemKindDivider                     // 分隔线
)

// MenuItem is one menu entry (官方 ItemType 子集).
type MenuItem struct {
	Kind  MenuItemKind
	Key   string
	Label string
	// LabelWidget renders a rich label node (official label ReactNode; wins
	// over Label; kept hit-transparent so menu selection still works).
	LabelWidget Widget
	// ExtraWidget renders a trailing extra node (official extra ReactNode).
	ExtraWidget Widget
	Icon        string
	// Href marks an anchor item; desktop fires MenuProps.OnLinkClick.
	Href     string
	Disabled bool
	Children []MenuItem // SubMenu/Group 子项
}

// MenuProps configures one Menu.
type MenuProps struct {
	Items               []MenuItem
	Mode                MenuMode
	Theme               string // light | dark
	Selectable          bool
	SelectableSet       bool
	Multiple            bool
	SelectedKeys        []string
	SelectedSet         bool
	DefaultSelectedKeys []string
	OpenKeys            []string
	OpenSet             bool
	DefaultOpenKeys     []string
	InlineIndent        int
	Width               float64
	Popup               bool // 子菜单浮层内的纵向菜单（浮层内距/圆角/缩进口径）
	OnClick             func(MenuItem)
	// OnLinkClick receives the href when an anchor item is selected.
	OnLinkClick  func(url string)
	OnSelect     func([]string)
	OnOpenChange func([]string)
	TrackID      string
}

// DefaultMenuProps returns antd 6.5.1 aligned defaults.
func DefaultMenuProps() MenuProps {
	return MenuProps{
		Mode:         MenuModeVertical,
		Theme:        "light",
		Selectable:   true,
		InlineIndent: 24,
		Width:        200,
	}
}

// MenuSelectable resolves whether selection is allowed.
func MenuSelectable(p MenuProps) bool {
	if p.SelectableSet {
		return p.Selectable
	}
	return true
}
