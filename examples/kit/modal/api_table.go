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

// modalAPITable 桌面等价功能行（官方 65 逐名镜像）。
func modalAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "afterClose", Type: "function", Default: "-", Desc: "Modal 完全关闭后的回调"},
		{Name: "cancelButtonProps", Type: "[ButtonProps](/components/button-cn#api)", Default: "-", Desc: "cancel 按钮 props"},
		{Name: "cancelText", Type: "ReactNode", Default: "`取消`", Desc: "取消按钮文字"},
		{Name: "centered", Type: "boolean", Default: "false", Desc: "垂直居中展示 Modal"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string>", Default: "-", Desc: "用于自定义 Modal 组件内部各语义化结构的 clas"},
		{Name: "closable", Type: "boolean | [ClosableType](#closabletype)", Default: "true", Desc: "是否显示右上角的关闭按钮"},
		{Name: "closeIcon", Type: "ReactNode", Default: "&lt;CloseOutli", Desc: "自定义关闭图标。5.7.0：设置为 `null` 或 `"},
		{Name: "confirmLoading", Type: "boolean", Default: "false", Desc: "确定按钮 loading"},
		{Name: "destroyOnClose", Type: "boolean", Default: "false", Desc: "关闭时销毁 Modal 里的子元素"},
		{Name: "destroyOnHidden", Type: "boolean", Default: "false", Desc: "关闭时销毁 Modal 里的子元素"},
		{Name: "focusTriggerAfterClose", Type: "boolean", Default: "true", Desc: "对话框关闭后是否需要聚焦触发元素。请使用 `focusa"},
		{Name: "footer", Type: "ReactNode | (originNode: ReactNode, extra: {", Default: "(确定取消按钮)", Desc: "底部内容，当不需要默认底部按钮时，可以设为 `foote"},
		{Name: "forceRender", Type: "boolean", Default: "false", Desc: "强制渲染 Modal"},
		{Name: "focusable", Type: "`{ trap?: boolean, focusTriggerAfterClose?: ", Default: "-", Desc: "对话框内焦点管理的配置"},
		{Name: "getContainer", Type: "HTMLElement | () => HTMLElement | Selectors ", Default: "document.body", Desc: "指定 Modal 挂载的节点，但依旧为全屏展示，`fal"},
		{Name: "keyboard", Type: "boolean", Default: "true", Desc: "是否支持键盘 esc 关闭"},
		{Name: "mask", Type: "boolean | `{enabled: boolean, blur: boolean,", Default: "true", Desc: "遮罩效果"},
		{Name: "maskClosable", Type: "boolean", Default: "true", Desc: "点击蒙层是否允许关闭。请使用 `mask.closabl"},
		{Name: "modalRender", Type: "(node: ReactNode) => ReactNode", Default: "-", Desc: "自定义渲染对话框"},
		{Name: "okButtonProps", Type: "[ButtonProps](/components/button-cn#api)", Default: "-", Desc: "ok 按钮 props"},
		{Name: "okText", Type: "ReactNode", Default: "`确定`", Desc: "确认按钮文字"},
		{Name: "okType", Type: "string", Default: "`primary`", Desc: "确认按钮类型"},
		{Name: "style", Type: "CSSProperties", Default: "-", Desc: "可用于设置浮层的样式，调整浮层位置等"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProp", Default: "-", Desc: "用于自定义 Modal 组件内部各语义化结构的行内 st"},
		{Name: "loading", Type: "boolean", Default: "-", Desc: "显示骨架屏"},
		{Name: "scrollLock", Type: "boolean", Default: "true", Desc: "弹窗打开时是否锁定body滚动"},
		{Name: "title", Type: "ReactNode", Default: "-", Desc: "标题"},
		{Name: "open", Type: "boolean", Default: "-", Desc: "对话框是否可见"},
		{Name: "width", Type: "string | number | [Breakpoint](/components/g", Default: "520", Desc: "宽度"},
		{Name: "wrapClassName", Type: "string", Default: "-", Desc: "对话框外层容器的类名"},
		{Name: "zIndex", Type: "number", Default: "1000", Desc: "设置 Modal 的 `z-index`"},
		{Name: "onCancel", Type: "function(e)", Default: "-", Desc: "点击遮罩层或右上角叉或取消按钮的回调"},
		{Name: "onOk", Type: "function(e)", Default: "-", Desc: "点击确定回调"},
		{Name: "afterOpenChange", Type: "(open: boolean) => void", Default: "-", Desc: "打开和关闭 Modal 时动画结束后的回调"},
		{Name: "Modal.method():afterClose", Type: "function", Default: "-", Desc: "Modal 完全关闭后的回调"},
		{Name: "Modal.method():autoFocusButton", Type: "null | `ok` | `cancel`", Default: "`ok`", Desc: "指定自动获得焦点的按钮。请使用 `focusable.a"},
		{Name: "Modal.method():cancelButtonProps", Type: "[ButtonProps](/components/button-cn#api)", Default: "-", Desc: "cancel 按钮 props"},
		{Name: "Modal.method():cancelText", Type: "string", Default: "`取消`", Desc: "设置 Modal.confirm 取消按钮文字"},
		{Name: "Modal.method():centered", Type: "boolean", Default: "false", Desc: "垂直居中展示 Modal"},
		{Name: "Modal.method():className", Type: "string", Default: "-", Desc: "容器类名"},
		{Name: "Modal.method():closable", Type: "boolean | [ClosableType](#closabletype)", Default: "false", Desc: "是否显示右上角的关闭按钮"},
		{Name: "Modal.method():closeIcon", Type: "ReactNode", Default: "undefined", Desc: "自定义关闭图标"},
		{Name: "Modal.method():content", Type: "ReactNode", Default: "-", Desc: "内容"},
		{Name: "Modal.method():focusable.autoFocusButton", Type: "null | `ok` | `cancel`", Default: "`ok`", Desc: "指定自动获得焦点的按钮"},
		{Name: "Modal.method():footer", Type: "ReactNode | (originNode: ReactNode, extra: {", Default: "-", Desc: "底部内容，当不需要默认底部按钮时，可以设为 `foote"},
		{Name: "Modal.method():getContainer", Type: "HTMLElement | () => HTMLElement | Selectors ", Default: "document.body", Desc: "指定 Modal 挂载的 HTML 节点，false 为"},
		{Name: "Modal.method():icon", Type: "ReactNode", Default: "&lt;Exclamatio", Desc: "自定义图标"},
		{Name: "Modal.method():keyboard", Type: "boolean", Default: "true", Desc: "是否支持键盘 esc 关闭"},
		{Name: "Modal.method():mask", Type: "boolean | `{enabled?: boolean, blur?: boolea", Default: "true", Desc: "遮罩效果"},
		{Name: "Modal.method():maskClosable", Type: "boolean", Default: "false", Desc: "点击蒙层是否允许关闭。请使用 `mask.closabl"},
		{Name: "Modal.method():scrollLock", Type: "boolean", Default: "true", Desc: "弹窗打开时是否锁定body滚动"},
		{Name: "Modal.method():okButtonProps", Type: "[ButtonProps](/components/button-cn#api)", Default: "-", Desc: "ok 按钮 props"},
		{Name: "Modal.method():okText", Type: "string", Default: "`确定`", Desc: "确认按钮文字"},
		{Name: "Modal.method():okType", Type: "string", Default: "`primary`", Desc: "确认按钮类型"},
		{Name: "Modal.method():style", Type: "CSSProperties", Default: "-", Desc: "可用于设置浮层的样式，调整浮层位置等"},
		{Name: "Modal.method():title", Type: "ReactNode", Default: "-", Desc: "标题"},
		{Name: "Modal.method():width", Type: "string | number", Default: "416", Desc: "宽度"},
		{Name: "Modal.method():wrapClassName", Type: "string", Default: "-", Desc: "对话框外层容器的类名"},
		{Name: "Modal.method():zIndex", Type: "number", Default: "1000", Desc: "设置 Modal 的 `z-index`"},
		{Name: "Modal.method():onCancel", Type: "function(close)", Default: "-", Desc: "点击取消回调，参数为关闭函数，若返回 promise 时"},
		{Name: "Modal.method():onOk", Type: "function(close)", Default: "-", Desc: "点击确定回调，参数为关闭函数，若返回 promise 时"},
		{Name: "ClosableType:afterClose", Type: "function", Default: "-", Desc: "Modal 完全关闭后的回调"},
		{Name: "ClosableType:closeIcon", Type: "ReactNode", Default: "undefined", Desc: "自定义关闭图标"},
		{Name: "ClosableType:disabled", Type: "boolean", Default: "false", Desc: "关闭图标是否禁用"},
		{Name: "ClosableType:onClose", Type: "Function", Default: "undefined", Desc: "弹窗关闭即时调用"},
	}
}
