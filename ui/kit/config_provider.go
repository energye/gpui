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

// config_provider.go — ConfigProvider 全局化配置（provider：为子树注入
// theme/componentSize/direction/locale/componentDisabled/variant/浮层容器等；
// 自身无外观，只透传 children）。覆写经 element 子树 ctx 继承（scopeProvider）。

import (
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/theme"
)

// ConfigProviderProps configures the subtree scope (official ConfigProvider
// 的 Ctx 项；prefixCls / ConfigProvider.config 静态方法按 C11/依赖挂账).
type ConfigProviderProps struct {
	Child Widget

	// Theme 覆盖子树主题（theme.Tokens；官方 theme={token,components,algorithm}
	// 在 gpui 用已派生 Tokens 直供，暗色/紧凑/品牌由调用方派生）.
	Theme *theme.Tokens

	// ComponentSize 全局控件尺寸档.
	Size    SizeType
	SizeSet bool

	// Direction 文本/布局方向（ltr/rtl）.
	Direction    Direction
	DirectionSet bool

	// Locale 语言（如 zh-CN / en-US；空=不改）.
	Locale    string
	LocaleSet bool

	// ComponentDisabled 整子树禁用（覆盖 OR 各组件自身 disabled）.
	ComponentDisabled *bool

	// Variant 全局输入外观（outlined/filled/borderless）.
	Variant    ScopeVariantType
	VariantSet bool

	// PopupContainer / TargetContainer 浮层/滚动监听挂载点.
	PopupContainer  *ScopeTargetRef
	TargetContainer *ScopeTargetRef

	// PopupMatchWidth 浮层匹配触发宽度.
	PopupMatchWidth *bool

	// PopupOverflow 浮层溢出策略（viewport/scroll）.
	PopupOverflow    ScopeOverflowMode
	PopupOverflowSet bool

	// RenderEmpty 空态渲染；HolderRender 静态方法承载（message/modal）。
	RenderEmpty  ScopeEmptyFn
	HolderRender ScopeHolderFn

	TrackID string
}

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
	if p.RenderEmpty != nil {
		parent.RenderEmpty = p.RenderEmpty
	}
	if p.HolderRender != nil {
		parent.HolderRender = p.HolderRender
	}
	return parent
}