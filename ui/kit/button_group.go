//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

// ButtonGroup is official Button.Group (deprecated upstream to Space.Compact):
// children compose edge-to-edge and the group size cascades as
// ConfigProvider size (large/small; middle uses the global/component default).
func ButtonGroup(props ButtonGroupProps) Widget {
	child := SpaceCompact(props.Children...)
	switch props.Size {
	case ButtonSizeLarge:
		return ConfigProvider(ConfigProviderProps{Child: child, Size: ScopeSizeLarge, SizeSet: true})
	case ButtonSizeSmall:
		return ConfigProvider(ConfigProviderProps{Child: child, Size: ScopeSizeSmall, SizeSet: true})
	}
	return child
}
