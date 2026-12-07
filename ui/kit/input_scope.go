//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// input_scope.go — single source of the「显式 props > ConfigProvider ctx > 组件默认」
// resolution for the input/picker family. Input/Select/InputNumber/AutoComplete/
// Mentions/Cascader/TreeSelect/DatePicker/TimePicker/ColorPicker all carry the same
// InputSize/InputVariant/Disabled triple and funnel through ResolveInput, so the
// precedence logic lives here once instead of being copied into each component.

// inputScope applies ConfigProvider ctx fallbacks to a control's size/variant/
// disabled. A zero-size ("" ) or unset variant defers to ctx; explicit props win.
// ctx zero values (medium / outlined / not-disabled) equal the component defaults,
// so an absent Provider is a strict no-op.
func inputScope(ctx BuildContext, size InputSize, variant InputVariant, variantSet, disabled bool) (InputSize, InputVariant, bool, bool) {
	if size == "" {
		size = InputSize(string(ctx.Size()))
	}
	if !variantSet {
		if cv := string(ctx.ScopeCtx().Variant); cv != "" {
			variant = InputVariant(cv)
		}
	}
	if ctx.Disabled() {
		disabled = true
	}
	return size, variant, variantSet, disabled
}

// scopeSize resolves a control's size tier with「显式 > ctx > 默认」semantics for
// callers whose size values align with SizeType (small/medium/large): an empty
// explicit defers to ctx. ctx medium equals the common component default (and
// Button/Switch resolves treat only small/large specially), so an absent Provider
// is a strict no-op.
func scopeSize(ctx BuildContext, explicit string) string {
	if explicit != "" {
		return explicit
	}
	return string(ctx.Size())
}

// scopeInputProps applies ConfigProvider size/variant/disabled cascade onto
// one component props set（Input/Select/日期类共用的同一入口）.
func scopeInputProps(ctx BuildContext, size *InputSize, variant *InputVariant, variantSet, disabled *bool) {
	*size, *variant, *variantSet, *disabled = inputScope(ctx, *size, *variant, *variantSet, *disabled)
}
