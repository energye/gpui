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

// 实现模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）。

// config_provider.go — ConfigProvider 全局化配置（provider：为子树注入
// theme/componentSize/direction/locale/componentDisabled/variant/浮层容器等；
// 自身无外观，只透传 children）。覆写经 element 子树 ctx 继承（scopeProvider）。
// 配置面见 config_provider_props.go。

import (
	"github.com/energye/gpui/ui/kit/internal/scope"
)

// ConfigProvider builds one antd ConfigProvider（无外观的 provider）.
func ConfigProvider(props ConfigProviderProps) Widget { return configProviderWidget{props: props} }

type configProviderWidget struct{ props ConfigProviderProps }

// Build pass-through：ConfigProvider 自身不产视觉，渲染其 children。
func (w configProviderWidget) Build(ctx BuildContext) Widget { return w.props.Child }

// ProvideScope derives the subtree ctx from parent + set props（scopeProvider）.
func (w configProviderWidget) ProvideScope(parent scope.Ctx) scope.Ctx {
	p := w.props
	if p.Theme != nil {
		parent.Theme = *p.Theme
	}
	if len(p.Components) > 0 {
		parent.Theme = parent.Theme.WithComponentTokens(p.Components)
	}
	if p.SizeSet {
		parent.Size = p.Size
	}
	if p.DirectionSet {
		parent.Dir = p.Direction
	}
	if p.LocaleSet {
		parent.Locale = p.Locale
	}
	if p.ComponentDisabled != nil {
		parent.Disabled = *p.ComponentDisabled
	}
	if p.VariantSet {
		parent.Variant = p.Variant
	}
	if p.AutoInsertSpaceInButton != nil {
		parent.AutoInsertSpaceInButton = p.AutoInsertSpaceInButton
	}
	if p.PopupContainer != nil {
		parent.PopupContainer = *p.PopupContainer
	}
	if p.TargetContainer != nil {
		parent.TargetContainer = *p.TargetContainer
	}
	if p.PopupMatchWidth != nil {
		parent.PopupMatchWidth = p.PopupMatchWidth
	}
	if p.PopupOverflowSet {
		parent.PopupOverflow = p.PopupOverflow
	}
	if p.Virtual != nil {
		parent.Virtual = *p.Virtual
	}
	if p.RenderEmpty != nil {
		parent.RenderEmpty = p.RenderEmpty
		parent.RenderEmptySet = true
	}
	if p.HolderRender != nil {
		parent.HolderRender = p.HolderRender
	}
	return parent.Normalize()
}
