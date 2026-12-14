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

// config_provider_props.go — ConfigProvider 配置面（官方 ConfigProvider 的
// Ctx 项；prefixCls/ConfigProvider.config 静态方法按 C11/依赖挂账）。

import "github.com/energye/gpui/ui/theme"

// ConfigProviderProps configures the subtree scope.
type ConfigProviderProps struct {
	Child Widget

	// Theme 覆盖子树主题（theme.Tokens；官方 theme={token,components,algorithm}
	// 在 gpui 用已派生 Tokens 直供，暗色/紧凑/品牌由调用方派生）.
	Theme *theme.Tokens

	// Components 组件级 token 覆盖（官方 theme.components:
	// map[组件名]map[token名]字符串值，数字/颜色/字符串由组件 Resolve 解析）.
	Components map[string]map[string]string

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
	// AutoInsertSpaceInButton 全局按钮相邻 CJK 自动空格（官方
	// autoInsertSpaceInButton；nil=不改）.
	AutoInsertSpaceInButton *bool

	// PopupContainer / TargetContainer 浮层/滚动监听挂载点.
	PopupContainer  *ScopeTargetRef
	TargetContainer *ScopeTargetRef

	// PopupMatchWidth 浮层匹配触发宽度.
	PopupMatchWidth *bool

	// PopupOverflow 浮层溢出策略（viewport/scroll）.
	PopupOverflow    ScopeOverflowMode
	PopupOverflowSet bool

	// Virtual 列表虚拟滚动全局开关（官方 virtual；nil=不改，默认 true）.
	Virtual *bool

	// RenderEmpty 空态渲染；HolderRender 静态方法承载（message/modal）。
	RenderEmpty  ScopeEmptyFn
	HolderRender ScopeHolderFn

	TrackID string
}
