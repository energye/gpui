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

// select_props.go — Select 配置面（官方 SelectProps）。

// SelectMode selects single/multiple/tags.
type SelectMode string

const (
	SelectModeSingle   SelectMode = ""
	SelectModeMultiple SelectMode = "multiple"
	SelectModeTags     SelectMode = "tags"
)

// SelectPlacement is the dropdown position (official placement:
// bottomLeft/bottomRight/topLeft/topRight; default bottomLeft).
type SelectPlacement string

const (
	SelectPlacementBottomLeft  SelectPlacement = "bottomLeft"
	SelectPlacementBottomRight SelectPlacement = "bottomRight"
	SelectPlacementTopLeft     SelectPlacement = "topLeft"
	SelectPlacementTopRight    SelectPlacement = "topRight"
)

// SelectLabeledValue is {value,label} produced when LabelInValue is on
// (official labelInValue value shape).
type SelectLabeledValue struct {
	Value string
	Label string
}

// SelectOption is one option (官方 {label,value}).
//
// Options non-empty marks a one-level group: Label is the group title and
// Options are its children (official options[] nested group, e.g.
// certain-category). Extra is right-aligned supplementary text on a row
// (official category demo counts). Both are zero-value safe: flat options
// (Options==nil, Extra=="") render exactly as a plain row.
type SelectOption struct {
	Label    string
	Value    string
	Disabled bool
	Extra    string
	Options  []SelectOption
}

// SelectProps configures one Select.
type SelectProps struct {
	Options      []SelectOption
	Value        []string // 选中值列表（单选=1，多选=多）
	ValueSet     bool
	DefaultValue []string
	DefaultSet   bool
	Mode         SelectMode
	Placeholder  string
	Size         InputSize
	Variant      InputVariant
	VariantSet   bool
	Status       InputStatus
	Disabled     bool
	AllowClear   bool
	ShowSearch   bool
	// SuffixIcon replaces the default arrow icon (official suffixIcon).
	SuffixIcon string
	// Loading shows a loading icon in the suffix and blocks opening (official loading).
	Loading bool
	// LoadingIcon replaces the default loading icon name (official loadingIcon).
	LoadingIcon string
	// MenuItemSelectedIcon shows an icon on selected dropdown rows (official
	// menuItemSelectedIcon; icon name).
	MenuItemSelectedIcon string
	// OnSearch fires with the live search text (official onSearch).
	OnSearch func(string)
	// NotFoundContent overrides the empty dropdown content (official
	// ReactNode; desktop text equivalent). NotFoundContentSet distinguishes
	// an explicit empty string from "unset → locale default".
	NotFoundContent    string
	NotFoundContentSet bool
	Open               bool
	OpenSet            bool
	MaxCount           int
	MaxTagCount        int
	Prefix             string
	ListHeight         int // 下拉高度（默认 256）
	Width              float64
	// FilterOption overrides the default label substring filter (official
	// filterOption function form). When nil the default contains-fold applies.
	FilterOption func(input string, option SelectOption) bool
	// TokenSeparators splits typed tags input into values (official
	// tokenSeparators; only tags mode).
	TokenSeparators []string
	// LabelInValue delivers {value,label} via OnChangeLabeled (official
	// labelInValue).
	LabelInValue    bool
	OnChangeLabeled func([]SelectLabeledValue)
	// Placement selects the dropdown corner (official placement).
	Placement SelectPlacement
	// OnPopupScroll fires when the dropdown is scrolled (official onPopupScroll).
	OnPopupScroll func()
	// OptionRender renders one dropdown option row as a Widget (official
	// optionRender; the row text/icon come from the caller, hit routing still
	// goes to the option list).
	OptionRender func(option SelectOption, index int) Widget
	// Virtual disables windowed rendering when VirtualSet && !Virtual
	// (official virtual; default true).
	Virtual      bool
	VirtualSet   bool
	OnChange     func([]string)
	OnSelect     func(string)
	OnDeselect   func(string)
	OnClear      func()
	OnOpenChange func(bool)
	TrackID      string
}

// DefaultSelectProps returns antd 6.5.1 aligned defaults.
func DefaultSelectProps() SelectProps {
	return SelectProps{
		Size:       InputSizeMedium,
		Variant:    InputVariantOutlined,
		ListHeight: 256,
		Width:      200,
		Placement:  SelectPlacementBottomLeft,
	}
}

// SelectIsMultiple reports whether the mode allows multiple values.
func SelectIsMultiple(p SelectProps) bool {
	return p.Mode == SelectModeMultiple || p.Mode == SelectModeTags
}

// SelectHas reports whether value v is in the selected list.
func SelectHas(values []string, v string) bool {
	for _, x := range values {
		if x == v {
			return true
		}
	}
	return false
}

// SelectResolveValue returns the current selected values (controlled wins).
func SelectResolveValue(p SelectProps, live []string) []string {
	if p.ValueSet {
		return p.Value
	}
	return live
}

// selectNotFoundText resolves the empty dropdown copy: explicit notFoundContent
// wins, otherwise the official renderEmpty('Select') equivalent = Empty
// description from the locale table.
func selectNotFoundText(p SelectProps, lang string) string {
	if p.NotFoundContentSet {
		return p.NotFoundContent
	}
	return LocaleText(lang, "Empty.description")
}
