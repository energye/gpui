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

import "github.com/energye/gpui/ui/input"

// auto_complete_props.go — AutoComplete 配置面（官方 AutoCompleteProps，
// 基于 Select 输入模式：可输入 + 建议下拉 + backfill）。

// AutoCompleteProps configures one AutoComplete.
type AutoCompleteProps struct {
	Options      []SelectOption
	Value        string
	ValueSet     bool
	DefaultValue string
	Placeholder  string
	Size         InputSize
	Variant      InputVariant
	VariantSet   bool
	Status       InputStatus
	Disabled     bool
	AllowClear   bool
	Backfill     bool
	Open         bool
	OpenSet      bool
	DefaultOpen  bool
	ListHeight   int
	Width        float64
	// PopupWidth is popupMatchSelectWidth as a fixed width: when >0 the popup
	// renders at max(triggerWidth, PopupWidth); 0 = trigger width.
	PopupWidth float64
	// MultiLine renders a TextArea-style multi-line trigger (official children
	// = <TextArea> in the custom demo). Enter inserts a newline instead of
	// committing the highlighted option; selection is by click.
	MultiLine bool
	// TriggerHeight sets the trigger height in MultiLine mode (official
	// TextArea style height; 0 → controlHeight).
	TriggerHeight float64
	// OnSearch fires with the live input text on every edit (official
	// showSearch.onSearch; not fired on option pick).
	OnSearch func(string)
	// NotFoundContent overrides the empty-suggestions row (official
	// notFoundContent). NotFoundContentSet distinguishes an explicit empty
	// string from "unset → no empty dropdown" (FAQ: empty options hide popup).
	NotFoundContent    string
	NotFoundContentSet bool
	// FilterOption controls client-side filtering of options by input text
	// (official filterOption, default true). When false the host supplies the
	// already-filtered options (e.g. via OnSearch).
	FilterOption    bool
	FilterOptionSet bool
	// DefaultActiveFirstOption highlights the first option when the popup
	// opens (official defaultActiveFirstOption, default true).
	DefaultActiveFirstOption    bool
	DefaultActiveFirstOptionSet bool
	OnChange                    func(string)
	OnSelect                    func(string)
	OnClear                     func()
	OnOpenChange                func(bool)
	// OnFocus/OnBlur fire on trigger focus changes (official onFocus/onBlur;
	// the DOM event objects have no desktop counterpart — C11-A).
	OnFocus func()
	OnBlur  func()
	// OnInputKeyDown fires for every key pressed while the trigger is focused
	// (official onInputKeyDown; the DOM KeyboardEvent becomes input.KeyEvent
	// — C11-A). Printable runes are inserted by the shared input router before
	// Box.OnKey runs, so this is delivered from the focus-node hook.
	OnInputKeyDown func(input.KeyEvent)
	// OnPopupScroll fires with the clamped virtual-scroll offset whenever the
	// suggestion list scrolls (official onPopupScroll; the UIEvent becomes the
	// logical-pixel offset — C11-A).
	OnPopupScroll func(offset float64)
	// PopupRender optionally wraps/replaces the popup content (official
	// popupRender/dropdownRender: (originNode) => ReactNode → Widget slot,
	// C11-A). Receives the default content (suggestion list) and returns the
	// content mounted by the window popup host.
	PopupRender func(defaultContent Widget) Widget
	// OptionRender renders one option row as a Widget（官方 optionRender;
	// 行内文字/图标由调用方提供，命中仍路由到建议列表）.
	OptionRender func(option SelectOption, index int) Widget
	TrackID      string
}

// DefaultAutoCompleteProps returns antd 6.5.1 aligned defaults.
func DefaultAutoCompleteProps() AutoCompleteProps {
	return AutoCompleteProps{
		Size:                     InputSizeMedium,
		Variant:                  InputVariantOutlined,
		ListHeight:               256,
		Width:                    200,
		FilterOption:             true,
		DefaultActiveFirstOption: true,
	}
}
