//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

// 实现模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）。

// ButtonGroup is official Button.Group (deprecated upstream to Space.Compact):
// children compose edge-to-edge and the group size cascades as
// ConfigProvider size (large/small; middle uses the global/component default).
func ButtonGroup(props ButtonGroupProps) Widget {
	size := SpaceSize("")
	switch props.Size {
	case ButtonSizeLarge:
		size = SpaceSizeLarge
	case ButtonSizeSmall:
		size = SpaceSizeSmall
	}
	return SpaceCompact(SpaceCompactProps{Size: size}, props.Children...)
}
