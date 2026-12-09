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

// dropdown_props.go — Dropdown 配置面（官方 DropdownProps + Menu items 子集）。

// DropdownMenuItem is one menu entry (官方 MenuProps['items'] 子集).
type DropdownMenuItem struct {
	Key      string
	Label    string
	Icon     string
	Disabled bool
	Danger   bool // 危险项（colorError 文字）
	Divider  bool // 分隔线
	// Children makes this item a submenu（官方 Menu SubMenu 嵌套）.
	Children []DropdownMenuItem
	// Extra is the right-aligned extra node text（官方 item.extra 的文本等价）.
	Extra string
}

// DropdownProps configures one Dropdown.
type DropdownProps struct {
	Items           []DropdownMenuItem
	Arrow           bool
	ArrowSet        bool
	Disabled        bool
	Placement       TooltipPlacement
	Trigger         string // click | hover | contextMenu（默认 hover）
	Open            bool
	OpenSet         bool
	Child           Widget
	OnClick         func(DropdownMenuItem)
	OnOpenChange    func(bool)
	MouseEnterDelay float64
	MouseLeaveDelay float64
	TrackID         string
}

// DefaultDropdownProps returns antd 6.5.1 aligned defaults.
func DefaultDropdownProps() DropdownProps {
	return DropdownProps{
		Placement:       TooltipBottomLeft,
		Trigger:         "hover",
		MouseEnterDelay: 0.15, // 官方 rc-trigger 默认
		MouseLeaveDelay: 0.1,
	}
}
