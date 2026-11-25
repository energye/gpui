//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package main

import "github.com/energye/gpui/examples/internal/doc"

// configProviderAPITable 桌面等价功能行（官方 config-provider api 21 行逐名镜像）。
func configProviderAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "componentDisabled", Type: "boolean", Default: "false", Desc: "设置 antd 组件禁用（子树 disabled）"},
		{Name: "componentSize", Type: "`small` \\| `medium` \\| `large`", Default: "-", Desc: "设置 antd 组件大小"},
		{Name: "csp", Type: "{ nonce: string }", Default: "-", Desc: "设置 Content Security Policy 配置"},
		{Name: "direction", Type: "`ltr` \\| `rtl`", Default: "`ltr`", Desc: "设置文本展示方向"},
		{Name: "getPopupContainer", Type: "(triggerNode) => HTMLElement", Default: "() => document.body", Desc: "浮层挂载父节点（DOM）"},
		{Name: "getTargetContainer", Type: "() => HTMLElement | Window", Default: "-", Desc: "滚动监听容器（DOM）"},
		{Name: "iconPrefixCls", Type: "string", Default: "-", Desc: "设置图标样式类名前缀"},
		{Name: "locale", Type: "object", Default: "zhCN", Desc: "设置语言包"},
		{Name: "popupMatchSelectWidth", Type: "boolean | number", Default: "true", Desc: "浮层匹配触发宽度"},
		{Name: "popupOverflow", Type: "'viewport' | 'scroll'", Default: "'viewport'", Desc: "浮层溢出策略"},
		{Name: "prefixCls", Type: "string", Default: "ant", Desc: "设置统一样式前缀"},
		{Name: "renderEmpty", Type: "(componentName) => ReactNode", Default: "-", Desc: "自定义组件空状态"},
		{Name: "theme", Type: "Theme", Default: "-", Desc: "设置主题（token/algorithm/components）"},
		{Name: "variant", Type: "`outlined` \\| `filled` \\| `borderless`", Default: "-", Desc: "设置输入框外观"},
		{Name: "virtual", Type: "boolean", Default: "-", Desc: "是否开启虚拟滚动"},
		{Name: "warning", Type: "{ strict: boolean }", Default: "-", Desc: "警告配置"},
		{Name: "autoInsertSpaceInButton", Type: "boolean", Default: "-", Desc: "按钮两汉字间插空格（使用 Button.autoInsertSpace）"},
		{Name: "dropdownMatchSelectWidth", Type: "boolean | number", Default: "-", Desc: "下拉匹配宽度（使用 popupMatchSelectWidth）"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "组件禁用（使用 componentDisabled）"},
		{Name: "showEffect", Type: "(node, info) => void", Default: "-", Desc: "自定义水波纹效果"},
		{Name: "triggerType", Type: "`click` \\| `pointerdown` \\| `pointerup`", Default: "`pointerdown`", Desc: "下拉触发时机"},
	}
}