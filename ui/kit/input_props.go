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

// input_props.go — Input 配置面（官方 Input / TextArea / Search / Password /
// OTP / Group 家族）。

// InputSize selects the control-size tier.
type InputSize string

const (
	InputSizeLarge  InputSize = "large"
	InputSizeMedium InputSize = "medium"
	InputSizeSmall  InputSize = "small"
)

// InputVariant selects the form variant.
type InputVariant string

const (
	InputVariantOutlined   InputVariant = "outlined"
	InputVariantBorderless InputVariant = "borderless"
	InputVariantFilled     InputVariant = "filled"
	InputVariantUnderlined InputVariant = "underlined"
)

// InputStatus selects the validation status.
type InputStatus string

const (
	InputStatusError   InputStatus = "error"
	InputStatusWarning InputStatus = "warning"
)

// InputCountConfig is the character-count config (official CountConfig).
type InputCountConfig struct {
	Max       int
	ShowCount bool
	// Strategy counts the value (official `count.strategy`): nil = count runes.
	// e.g. count by whitespace-separated words, or CJK-aware rules.
	Strategy func(value string) int
	// Formatter renders the count label (official count.formatter); nil = the
	// default "count" / "count / max" text.
	Formatter func(count, max int) string
}

// InputStyles is the typed semantic override (官方 InputSemanticType).
type InputStyles struct {
	RootBg     *string
	RootBorder *string
	InputColor *string
}

// InputProps configures one Input.
type InputProps struct {
	Value        string
	ValueSet     bool
	DefaultValue string
	Placeholder  string
	Size         InputSize
	Variant      InputVariant
	VariantSet   bool
	Status       InputStatus
	Disabled     bool
	// Bordered deprecated→variant（官方 bordered=false=borderless）。BorderedSet
	// 区分未设置与显式 false。
	Bordered    bool
	BorderedSet bool
	AllowClear  bool
	// AddonBefore/AddonAfter deprecated→Space.Compact（官方仍渲染：与输入框
	// 贴边拼、共享边框；桌面用 Space.Compact 等价复用，文本等价）。
	AddonBefore string
	AddonAfter  string
	Prefix      string // 前缀图标名（禁图资产：图标名等价）
	Suffix      string // 后缀图标名
	// Spin draws a rotating loading spinner at the suffix position (Search
	// loading); the owning state drives spinPhase via a ticker.
	Spin      bool
	ShowCount bool
	MaxLength int
	Count     *InputCountConfig
	// Multiline top-aligns affixes/clear/count for TextArea hosts (official
	// textarea affix wrapper positions controls at the top/bottom edges).
	Multiline    bool
	Width        float64 // 显式宽（0=按内容/默认 200）
	OnChange     func(string)
	OnFocus      func()
	OnBlur       func()
	OnPressEnter func()
	OnClear      func()
	OnSuffixTap  func() // 后缀图标点击（Password 显隐切换等）
	Styles       InputStyles
	TrackID      string
}

// DefaultInputProps returns antd 6.5.1 aligned defaults.
func DefaultInputProps() InputProps {
	return InputProps{
		Size:    InputSizeMedium,
		Variant: InputVariantOutlined,
		Width:   200,
	}
}

// InputResolveVariant returns the effective variant（显式 variant 优先；
// bordered=false 或带 addon（Space.Compact 拼）覆盖默认 outlined → borderless）。
func InputResolveVariant(p InputProps) InputVariant {
	if p.VariantSet && p.Variant != "" {
		return p.Variant
	}
	if p.BorderedSet && !p.Bordered {
		return InputVariantBorderless
	}
	if p.AddonBefore != "" || p.AddonAfter != "" {
		return InputVariantBorderless // 紧凑拼：边框由 Space.Compact 合并
	}
	if p.Variant != "" {
		return p.Variant
	}
	return InputVariantOutlined
}

// InputTextAreaProps configures one Input.TextArea.
type InputTextAreaProps struct {
	Value        string
	ValueSet     bool
	DefaultValue string
	Placeholder  string
	Disabled     bool
	AutoSize     bool
	MinRows      int
	MaxRows      int
	Rows         int
	Width        float64
	Height       float64
	ShowCount    bool
	MaxLength    int
	AllowClear   bool
	OnChange     func(string)
	OnClear      func()
	TrackID      string
}

// DefaultInputTextAreaProps returns antd defaults.
func DefaultInputTextAreaProps() InputTextAreaProps {
	return InputTextAreaProps{Width: 240, Rows: 3, MinRows: 2, MaxRows: 6}
}

// InputSearchProps configures one Input.Search.
type InputSearchProps struct {
	InputProps
	EnterButton    string // 空=仅图标；非空=按钮文字
	EnterButtonSet bool
	Loading        bool
	OnSearch       func(string)
}

// InputPasswordProps configures one Input.Password.
type InputPasswordProps struct {
	InputProps
	Visible          bool
	VisibleSet       bool
	VisibilityToggle bool
	OnVisibleChange  func(bool)
}

// InputOTPProps configures one Input.OTP.
type InputOTPProps struct {
	Value        string
	ValueSet     bool
	DefaultValue string
	Length       int
	Size         InputSize
	Variant      InputVariant
	Disabled     bool
	Mask         bool
	// Separator is the static text separator rendered after every cell
	// (official ReactNode string form).
	Separator string
	// SeparatorWidget is a custom static node separator（official ReactNode）.
	SeparatorWidget Widget
	// SeparatorRender builds a per-index separator（official function form）;
	// called with the index of the cell on its left. Takes precedence over
	// SeparatorWidget/Separator when non-nil.
	SeparatorRender func(index int) Widget
	// Formatter transforms each entered/initial character (official otp
	// formatter; e.g. strings.ToUpper). Empty = identity.
	Formatter func(string) string
	OnChange  func(string)
	OnInput   func([]string)
	TrackID   string
}

// DefaultInputOTPProps returns antd defaults.
func DefaultInputOTPProps() InputOTPProps {
	return InputOTPProps{Length: 6, Size: InputSizeMedium, Variant: InputVariantOutlined}
}

// InputGroupProps configures one Input.Group (legacy; Space.Compact 语义).
type InputGroupProps struct {
	Compact  bool
	Size     InputSize
	Children []Widget
	TrackID  string
}
