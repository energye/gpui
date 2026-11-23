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

// inputAPITable 桌面等价功能行（官方 53 逐名镜像：Input21+TextArea2+Search6+Password4+OTP15+VisibilityToggle3+方法2）。
func inputAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "addonAfter", Type: "ReactNode", Default: "-", Desc: "带标签的 input，设置后置标签，请使用 Space.Compact 替换"},
		{Name: "addonBefore", Type: "ReactNode", Default: "-", Desc: "带标签的 input，设置前置标签，请使用 Space.Compact 替换"},
		{Name: "allowClear", Type: "boolean | { clearIcon: ReactNode, disabled?: boolean }", Default: "-", Desc: "可以点击清除图标删除内容"},
		{Name: "bordered", Type: "boolean", Default: "true", Desc: "是否有边框, 请使用 `variant` 替换"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-input), string> | (info: { pr", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "count", Type: "[CountConfig](#countconfig)", Default: "-", Desc: "字符计数配置"},
		{Name: "defaultValue", Type: "string", Default: "-", Desc: "输入框默认内容"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "是否禁用状态，默认为 false"},
		{Name: "id", Type: "string", Default: "-", Desc: "输入框的 id"},
		{Name: "maxLength", Type: "number", Default: "-", Desc: "最大长度"},
		{Name: "prefix", Type: "ReactNode", Default: "-", Desc: "带有前缀图标的 input"},
		{Name: "showCount", Type: "boolean | { formatter: (info: { value: string, count: number", Default: "false", Desc: "是否展示字数"},
		{Name: "status", Type: "'error' | 'warning'", Default: "-", Desc: "设置校验状态"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-input), CSSProperties> | (inf", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "size", Type: "`large` | `medium` | `small`", Default: "-", Desc: "控件大小。注：标准表单内的输入框大小限制为 `medium`"},
		{Name: "suffix", Type: "ReactNode", Default: "-", Desc: "带有后缀图标的 input"},
		{Name: "type", Type: "string", Default: "`text`", Desc: "声明 input 类型，同原生 input 标签的 type 属性，见：[MDN"},
		{Name: "value", Type: "string", Default: "-", Desc: "输入框内容"},
		{Name: "variant", Type: "`outlined` | `borderless` | `filled` | `underlined`", Default: "`outlined`", Desc: "形态变体"},
		{Name: "onChange", Type: "function(e)", Default: "-", Desc: "输入框内容变化时的回调"},
		{Name: "onPressEnter", Type: "function(e)", Default: "-", Desc: "按下回车的回调"},
		{Name: "onClear", Type: "() => void", Default: "-", Desc: "按下清除按钮的回调"},
		{Name: "Input.TextArea:autoSize", Type: "boolean | object", Default: "false", Desc: "自适应内容高度，可设置为 true | false 或对象：{ minRows:"},
		{Name: "Input.TextArea:classNames", Type: "Record<[SemanticDOM](#semantic-textarea), string> | (info: {", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "Input.TextArea:styles", Type: "Record<[SemanticDOM](#semantic-textarea) , CSSProperties> | ", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "Input.Search:classNames", Type: "Record<[SemanticDOM](#semantic-search), string> | (info: { p", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "Input.Search:enterButton", Type: "ReactNode", Default: "false", Desc: "是否有确认按钮，可设为按钮文字。该属性会与 `addonAfter` 冲突。"},
		{Name: "Input.Search:loading", Type: "boolean", Default: "false", Desc: "搜索 loading"},
		{Name: "Input.Search:onSearch", Type: "function(value, event, { source: \"input\" | \"clear\" })", Default: "-", Desc: "点击搜索图标、清除图标，或按下回车键时的回调"},
		{Name: "Input.Search:styles", Type: "Record<[SemanticDOM](#semantic-search) , CSSProperties> | (i", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "Input.Search:searchIcon", Type: "ReactNode", Default: "-", Desc: "自定义搜索图标"},
		{Name: "Input.Password:classNames", Type: "Record<[SemanticDOM](#semantic-password), string>", Default: "-", Desc: "语义化结构 class"},
		{Name: "Input.Password:iconRender", Type: "(visible) => ReactNode", Default: "(visible) => (visibl", Desc: "自定义切换按钮"},
		{Name: "Input.Password:styles", Type: "Record<[SemanticDOM](#semantic-password), CSSProperties>", Default: "-", Desc: "语义化结构 style"},
		{Name: "Input.Password:visibilityToggle", Type: "boolean | [VisibilityToggle](#visibilitytoggle)", Default: "true", Desc: "是否显示切换按钮或者控制密码显隐"},
		{Name: "Input.OTP:autoComplete", Type: "string", Default: "-", Desc: "输入元素的 autocomplete 属性，例如 `one-time-code`"},
		{Name: "Input.OTP:classNames", Type: "Record<[SemanticDOM](#semantic-otp), string> | (info: { prop", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "Input.OTP:defaultValue", Type: "string", Default: "-", Desc: "默认值"},
		{Name: "Input.OTP:disabled", Type: "boolean", Default: "false", Desc: "是否禁用"},
		{Name: "Input.OTP:formatter", Type: "(value: string) => string", Default: "-", Desc: "格式化展示，留空字段会被 ` ` 填充"},
		{Name: "Input.OTP:separator", Type: "ReactNode |((i: number) => ReactNode)", Default: "-", Desc: "分隔符，在指定索引的输入框后渲染分隔符"},
		{Name: "Input.OTP:mask", Type: "boolean | string", Default: "`false`", Desc: "自定义展示，和 `formatter` 的区别是不会修改原始值"},
		{Name: "Input.OTP:length", Type: "number", Default: "6", Desc: "输入元素数量"},
		{Name: "Input.OTP:status", Type: "'error' | 'warning'", Default: "-", Desc: "设置校验状态"},
		{Name: "Input.OTP:styles", Type: "Record<[SemanticDOM](#semantic-otp) , CSSProperties> | (info", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "Input.OTP:size", Type: "`small` | `medium` | `large`", Default: "`medium`", Desc: "输入框大小"},
		{Name: "Input.OTP:variant", Type: "`outlined` | `borderless` | `filled` | `underlined`", Default: "`outlined`", Desc: "形态变体"},
		{Name: "Input.OTP:value", Type: "string", Default: "-", Desc: "输入框内容"},
		{Name: "Input.OTP:onChange", Type: "(value: string) => void", Default: "-", Desc: "当输入框内容全部填充时触发回调"},
		{Name: "Input.OTP:onInput", Type: "(value: string[]) => void", Default: "-", Desc: "输入值变化时触发的回调"},
		{Name: "VisibilityToggle:tabIndex", Type: "number", Default: "0", Desc: "设置切换按钮的 `tabIndex`"},
		{Name: "VisibilityToggle:visible", Type: "boolean", Default: "false", Desc: "用于手动控制密码显隐"},
		{Name: "VisibilityToggle:onVisibleChange", Type: "(visible) => void", Default: "-", Desc: "显隐密码的回调"},
	}
}
