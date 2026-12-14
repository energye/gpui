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

// float_button_props.go — FloatButton 配置面（官方 FloatButton/Group/BackTop）。

// FloatButtonType selects default/primary.
type FloatButtonType string

const (
	FloatButtonTypeDefault FloatButtonType = "default"
	FloatButtonTypePrimary FloatButtonType = "primary"
)

// FloatButtonShape selects circle/square.
type FloatButtonShape string

const (
	FloatButtonShapeCircle FloatButtonShape = "circle"
	FloatButtonShapeSquare FloatButtonShape = "square"
)

// FloatButtonGroupTrigger selects the group menu trigger (empty = plain group).
type FloatButtonGroupTrigger string

const (
	FloatButtonTriggerClick FloatButtonGroupTrigger = "click"
	FloatButtonTriggerHover FloatButtonGroupTrigger = "hover"
)

// FloatButtonGroupPlacement selects the menu popup side.
type FloatButtonGroupPlacement string

const (
	FloatButtonPlaceTop    FloatButtonGroupPlacement = "top"
	FloatButtonPlaceBottom FloatButtonGroupPlacement = "bottom"
	FloatButtonPlaceLeft   FloatButtonGroupPlacement = "left"
	FloatButtonPlaceRight  FloatButtonGroupPlacement = "right"
)

// FloatButtonBadge configures the corner badge (official BadgeProps subset).
type FloatButtonBadge struct {
	Count         int
	Dot           bool
	Color         string
	OverflowCount int // 0 → default 99
}

// FloatButtonProps configures one FloatButton.
type FloatButtonProps struct {
	Type     FloatButtonType
	Shape    FloatButtonShape
	Icon     string // 图标名（禁图资产：图标名等价面）
	Content  string // 文字内容（shape=square 时显示）
	Disabled bool
	// Tooltip shows a hover tooltip with this text (official tooltip; composited
	// via the Tooltip component).
	Tooltip string
	Badge   *FloatButtonBadge
	// Href/Target mirror official anchor props; desktop fires OnLinkClick.
	Href        string
	Target      string
	OnLinkClick func(url, target string)
	OnClick     func()
	AriaLabel   string
	TrackID     string
}

// DefaultFloatButtonProps returns antd 6.5.1 defaults.
func DefaultFloatButtonProps() FloatButtonProps {
	return FloatButtonProps{Type: FloatButtonTypeDefault, Shape: FloatButtonShapeCircle}
}

// FloatButtonGroupProps configures one FloatButton.Group.
type FloatButtonGroupProps struct {
	Shape        FloatButtonShape
	Type         FloatButtonType
	Icon         string                  // 菜单模式触发器图标（官方 group icon）
	Trigger      FloatButtonGroupTrigger // 空=普通组；click/hover=菜单模式
	Open         bool
	OpenSet      bool
	Placement    FloatButtonGroupPlacement
	CloseIcon    string
	Disabled     bool
	Children     []Widget
	OnOpenChange func(bool)
	TrackID      string
}

// DefaultFloatButtonGroupProps returns antd 6.5.1 defaults.
func DefaultFloatButtonGroupProps() FloatButtonGroupProps {
	return FloatButtonGroupProps{
		Shape:     FloatButtonShapeCircle,
		Type:      FloatButtonTypeDefault,
		Placement: FloatButtonPlaceTop,
	}
}

// FloatButtonBackTopProps configures one FloatButton.BackTop.
type FloatButtonBackTopProps struct {
	VisibilityHeight int // 默认 400
	Duration         int // 默认 450
	// Target selects a custom scroll container（官方 target 的 typed 宿主接口）.
	Target  ScrollTarget
	OnClick func()
	TrackID string
}

// DefaultFloatButtonBackTopProps returns antd 6.5.1 defaults.
func DefaultFloatButtonBackTopProps() FloatButtonBackTopProps {
	return FloatButtonBackTopProps{VisibilityHeight: 400, Duration: 450}
}

// FloatButtonIsMenuMode reports whether the group is in menu mode.
func FloatButtonIsMenuMode(g FloatButtonGroupProps) bool {
	return g.Trigger == FloatButtonTriggerClick || g.Trigger == FloatButtonTriggerHover
}
