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

import "github.com/energye/gpui/ui/theme"

// Rate sizes.
const (
	RateSizeSmall  = "small"
	RateSizeMedium = "medium"
	RateSizeLarge  = "large"
)

// RateProps configures one antd Rate（官方 API；tooltips 浮层与 keyboard/
// autoFocus/onFocus/onBlur/onKeyDown 已接；character ReactNode 函数形态
// 挂账——桌面 icon 名/文本/per-index 三态）.
type RateProps struct {
	// Value 三态受控值（0..Count，AllowHalf 时含 0.5 步进）.
	Value    float64
	ValueSet bool
	// DefaultValue 非受控初值（官方默认 0）.
	DefaultValue float64
	// Count 星星数（官方默认 5）.
	Count int
	// AllowHalf 半星（显示左半亮 + 半区命中 0.5 步进）.
	AllowHalf bool
	// AllowClear 点击已选星清零（官方默认 true）.
	AllowClear    bool
	AllowClearSet bool
	// Disabled blocks interaction.
	Disabled bool
	// AutoFocus requests keyboard focus when mounted (official autoFocus).
	AutoFocus bool
	// Keyboard enables arrow/Home/End stepping (official keyboard; default true).
	Keyboard    bool
	KeyboardSet bool
	// CharacterIcon 自定义图标名（官方 character ReactNode → 图标名等价）.
	CharacterIcon string
	// CharacterText 自定义文本（官方 character="A"/"好" 等价）.
	CharacterText string
	// CharacterIconsByIndex per-index 图标名（官方 customIcons map 等价）.
	CharacterIconsByIndex map[int]string
	// CharacterTextsByIndex per-index 文本（官方 character 函数数字形态等价）.
	CharacterTextsByIndex map[int]string
	// Size: medium (default) | small | large.
	Size string
	// Tooltips per-star text（官方 tooltips string[]；空项不弹）.
	Tooltips []string
	// OnChange fires with the new value（官方 onChange(value)）.
	OnChange func(value float64)
	// OnHoverChange fires with the hover preview value（官方 onHoverChange；离开=0）.
	OnHoverChange func(value float64)
	// OnFocus/OnBlur fire on focus changes（官方 onFocus/onBlur）.
	OnFocus func()
	OnBlur  func()
	// OnKeyDown fires before the keyboard value handling（官方 onKeyDown）.
	OnKeyDown func(RateKeyEvent)
	Styles        RateStyles
	TrackID       string
}

// RateKeyEvent is the desktop equivalent of React.KeyboardEvent for Rate.
type RateKeyEvent struct {
	KeyCode int
	Rune    rune
	Shift   bool
}

// RateStyles typed semantic overrides（C11 最小面；剩余面挂账 C11）.
type RateStyles struct {
	// StarColor overrides the active star color（官方 styles.icon）.
	StarColor *theme.Color
	// StarBg overrides the empty star color.
	StarBg *theme.Color
}

// RateKeyboardEnabled reports the official keyboard default-true semantics.
func RateKeyboardEnabled(p RateProps) bool {
	if p.KeyboardSet {
		return p.Keyboard
	}
	return true
}

// DefaultRateProps returns official defaults（count 5、allowClear true）.
func DefaultRateProps() RateProps {
	return RateProps{Count: 5, AllowClear: true, AllowClearSet: true, Size: RateSizeMedium}
}
