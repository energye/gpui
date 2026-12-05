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

// Switch sizes.
const (
	SwitchSizeSmall  = "small"
	SwitchSizeMedium = "medium" // 默认档（官方 legacy 'default' 别名同 medium）
)

// SwitchProps configures one antd Switch（官方 API 13 行基础面；checked|value 与
// defaultChecked|defaultValue 为官方 5.12 别名对，桌面按受控/非受控各一组合并；
// wave 点击动效挂账 DIFF-001；autoFocus 挂账 DIFF-004；RTL 挂账）.
type SwitchProps struct {
	// Checked 三态受控值（官方 checked|value 别名合并）.
	Checked    bool
	CheckedSet bool
	// DefaultChecked 三态非受控初值（官方 defaultChecked|defaultValue 别名合并）.
	DefaultChecked    bool
	DefaultCheckedSet bool
	// CheckedChildren 打开态文案（官方 ReactNode → 桌面文本等价；图标/组合
	// face 挂账 DIFF-002）.
	CheckedChildren string
	// UncheckedChildren 关闭态文案.
	UncheckedChildren string
	// CheckedIcon/UncheckedIcon are the desktop equivalents of an icon (or
	// icon+text) children block（官方 text demo 的 CheckOutlined / Smile+Happy
	// 组合）：antd 图标名，图标在文案前、间距 4（官方 Flex gap={4}）.
	CheckedIcon   string
	UncheckedIcon string
	// Disabled blocks toggle and paints the muted face.
	Disabled bool
	// AutoFocus requests keyboard focus when mounted (official autoFocus).
	AutoFocus bool
	// Loading shows the spinner in handle and blocks toggle（官方
	// mergedDisabled=disabled||loading；spin 旋转动效挂账 DIFF-003——
	// 静态油漆同 Skeleton active DIFF-005 口径）.
	Loading bool
	// Size: medium (default) | small（官方 legacy 'default' 同 medium）.
	Size string
	// OnChange fires on toggle（官方 onChange(checked, event)）.
	OnChange func(checked bool)
	// OnClick fires on tap（官方 onClick(checked, event)）.
	OnClick func(checked bool)
	Styles  SwitchStyles
	TrackID string
}

// SwitchStyles typed semantic overrides（C11 styles 类型化最小面；官方
// root/content/indicator 三节点——content/indicator 随油漆面挂账 C11）.
type SwitchStyles struct {
	// TrackBg overrides the root track color（官方 styles.root.background）.
	TrackBg *theme.Color
}

// DefaultSwitchProps returns official defaults (medium size).
func DefaultSwitchProps() SwitchProps { return SwitchProps{Size: SwitchSizeMedium} }
