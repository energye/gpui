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

// TagProps configures one antd Tag (6.5.1: variant filled/solid/outlined ×
// color default/preset/status/custom). Value semantics (W1): create, pass
// to Tag, mutate via Update with a copy.
type TagProps struct {
	Children string
	// Icon is an antd icon name (e.g. "twitter"/"check-circle"); empty = none.
	Icon string
	// IconSpin drives the icon ticker (status processing = SyncOutlined spin).
	IconSpin bool
	// Color: preset name (magenta/red/...), status (success/processing/error/
	// warning), custom hex, "" = default. "xxx-inverse" legacy → solid.
	Color string
	// Variant "" resolves: explicit > inverse→solid > bordered=false→filled >
	// filled (official useColor precedence).
	Variant TagVariant
	// Bordered is the legacy deprecated prop (bordered=false → filled).
	Bordered *bool
	Closable bool
	// CloseIcon: "" = default CloseOutlined; an antd icon name; or literal
	// text (official closeIcon="Close" demo).
	CloseIcon string
	// OnClose fires before closing; return true = preventDefault (stay open).
	OnClose  func() (prevent bool)
	Disabled bool
	// Href marks a link tag (official <a>); desktop equivalent fires
	// OnLinkClick instead of navigation (DIFF:桌面无导航语义).
	Href        string
	OnLinkClick func()
	// Styles typed semantic overrides (C11: styles object 桌面等价).
	Styles TagStyles
	// AriaLabel overrides the semantic label.
	AriaLabel string
	// TrackID registers the close hot zone anchor in the measurement
	// registry（审计定位关闭热区；空=不注册；仅 closable 生效）.
	TrackID string
	// MotionEntrance plays the official add animation (scale 0.8→1,
	// opacity 0→1, motionDurationFast) on mount — animation demo 控制动词.
	MotionEntrance bool
}

// TagVariant mirrors the official variant union.
type TagVariant string

const (
	TagFilled   TagVariant = "filled"
	TagSolid    TagVariant = "solid"
	TagOutlined TagVariant = "outlined"
)

// TagStyles carries typed semantic style overrides (official styles
// {root/icon/content/close} 的桌面类型化等价，C11).
type TagStyles struct {
	RootBg          *theme.Color
	RootBorderColor *theme.Color
	RootRadius      *float64
	IconColor       *theme.Color
	ContentColor    *theme.Color
	CloseColor      *theme.Color
}

// DefaultTagProps returns official defaults: variant filled, bordered true,
// closable false, disabled false.
func DefaultTagProps() TagProps { return TagProps{} }

// CheckableTagProps configures Tag.CheckableTag —完全受控（官方声明：
// 不支持非受控用法）：checked 必传，点击 → OnChange(!checked)，宿主翻指针。
type CheckableTagProps struct {
	Checked   bool
	Children  string
	Icon      string
	OnChange  func(checked bool)
	Disabled  bool
	AriaLabel string
}

// CheckableTagOption is one group option (official {value,label,disabled}).
type CheckableTagOption struct {
	Value    string
	Label    string
	Disabled bool
}

// CheckableTagGroupProps configures Tag.CheckableTagGroup: single/multiple
// selection, controlled (ValueSet) or uncontrolled (DefaultValue + state).
type CheckableTagGroupProps struct {
	Options      []CheckableTagOption
	Multiple     bool
	Value        []string
	ValueSet     bool
	DefaultValue []string
	OnChange     func(value []string)
	Disabled     bool
	// Wrap enables flex-wrap rows; MaxWidth is the wrap width (official
	// CheckableTagGroup flex wrap via Flex.Wrap).
	Wrap     bool
	MaxWidth float64
	// TrackID registers option anchors "<TrackID>#<i>" in the measurement
	// registry (审计定位/滚动可见共用；空=不注册).
	TrackID string
}

// DefaultCheckableTagGroupProps returns official defaults (single, uncontrolled).
func DefaultCheckableTagGroupProps() CheckableTagGroupProps {
	return CheckableTagGroupProps{}
}
