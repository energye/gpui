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

// drawer_props.go — Drawer 配置面（官方 DrawerProps）。

// DrawerPlacement selects the drawer side.
type DrawerPlacement string

const (
	DrawerRight  DrawerPlacement = "right"
	DrawerLeft   DrawerPlacement = "left"
	DrawerTop    DrawerPlacement = "top"
	DrawerBottom DrawerPlacement = "bottom"
)

// DrawerProps configures one Drawer.
type DrawerProps struct {
	Open        bool
	OpenSet     bool
	Title       string
	Content     string
	Footer      string
	Extra       string
	Placement   DrawerPlacement
	Size        float64 // 宽度/高度（默认 378）
	SizeSet     bool
	Closable    bool
	ClosableSet bool
	Mask        bool
	MaskSet     bool
	MaskClosable *bool
	Keyboard    bool
	KeyboardSet bool
	ViewportW   float64
	ViewportH   float64
	OnClose     func()
	AfterOpenChange func(bool)
	TrackID     string
}

// DefaultDrawerProps returns antd 6.5.1 aligned defaults.
func DefaultDrawerProps() DrawerProps {
	return DrawerProps{
		Placement: DrawerRight,
		Size:      378,
		Closable:  true,
		Mask:      true,
		Keyboard:  true,
		ViewportW: 1200,
		ViewportH: 800,
	}
}

// DrawerSize resolves the drawer edge length.
func DrawerSize(p DrawerProps) float64 {
	if p.SizeSet && p.Size > 0 {
		return p.Size
	}
	if p.Size > 0 {
		return p.Size
	}
	return 378
}
