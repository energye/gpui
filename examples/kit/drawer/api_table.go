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

// drawerAPITable 桌面等价功能行（官方 40 逐名镜像）。
func drawerAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "afterOpenChange", Type: "function(open)", Default: "-", Desc: "切换抽屉时动画结束后的回调"},
		{Name: "bodyStyle", Type: "CSSProperties", Default: "-", Desc: "抽屉内容区域样式，请使用 `styles.body` 替"},
		{Name: "className", Type: "string", Default: "-", Desc: "Drawer 容器外层 className 设置，如果需"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string>", Default: "-", Desc: "用于自定义 Drawer 组件内部各语义化结构的 cla"},
		{Name: "closable", Type: "boolean | { closeIcon?: React.ReactNode; dis", Default: "true", Desc: "是否显示关闭按钮。可通过 `placement` 配置其"},
		{Name: "contentWrapperStyle", Type: "CSSProperties", Default: "-", Desc: "抽屉包裹层样式，请使用 `styles.wrapper`"},
		{Name: "destroyOnClose", Type: "boolean", Default: "false", Desc: "关闭时销毁 Drawer 里的子元素"},
		{Name: "destroyInactivePanel", Type: "boolean", Default: "false", Desc: "关闭时销毁 Drawer 里的子元素，请使用 `dest"},
		{Name: "destroyOnHidden", Type: "boolean", Default: "false", Desc: "关闭时销毁 Drawer 里的子元素"},
		{Name: "drawerStyle", Type: "CSSProperties", Default: "-", Desc: "抽屉面板样式，请使用 `styles.section` "},
		{Name: "extra", Type: "ReactNode", Default: "-", Desc: "抽屉右上角的操作区域"},
		{Name: "footer", Type: "ReactNode", Default: "-", Desc: "抽屉的页脚"},
		{Name: "footerStyle", Type: "CSSProperties", Default: "-", Desc: "抽屉底部样式，请使用 `styles.footer` 替"},
		{Name: "forceRender", Type: "boolean", Default: "false", Desc: "预渲染 Drawer 内元素"},
		{Name: "focusable", Type: "`{ trap?: boolean, focusTriggerAfterClose?: ", Default: "-", Desc: "抽屉内焦点管理的配置"},
		{Name: "getContainer", Type: "HTMLElement | () => HTMLElement | Selectors ", Default: "body", Desc: "指定 Drawer 挂载的节点，**并在容器内展现**，"},
		{Name: "headerStyle", Type: "CSSProperties", Default: "-", Desc: "抽屉头部的样式，请使用 `styles.header` "},
		{Name: "height", Type: "string | number", Default: "378", Desc: "高度，在 `placement` 为 `top` 或 `"},
		{Name: "keyboard", Type: "boolean", Default: "true", Desc: "是否支持键盘 esc 关闭"},
		{Name: "loading", Type: "boolean", Default: "false", Desc: "显示骨架屏"},
		{Name: "mask", Type: "boolean | `{ enabled?: boolean, blur?: boole", Default: "true", Desc: "遮罩效果"},
		{Name: "maskClosable", Type: "boolean", Default: "true", Desc: "点击蒙层是否允许关闭"},
		{Name: "maskStyle", Type: "CSSProperties", Default: "-", Desc: "抽屉遮罩样式，请使用 `styles.mask` 替代"},
		{Name: "maxSize", Type: "number", Default: "-", Desc: "可拖拽的最大尺寸（宽度或高度，取决于 `placemen"},
		{Name: "open", Type: "boolean", Default: "false", Desc: "Drawer 是否可见"},
		{Name: "placement", Type: "`top` | `right` | `bottom` | `left`", Default: "`right`", Desc: "抽屉的方向"},
		{Name: "push", Type: "boolean | { distance: string | number }", Default: "{ distance: 18", Desc: "用于设置多层 Drawer 的推动行为"},
		{Name: "resizable", Type: "boolean | [ResizableConfig](#resizableconfig", Default: "-", Desc: "是否启用拖拽改变尺寸"},
		{Name: "rootStyle", Type: "CSSProperties", Default: "-", Desc: "可用于设置 Drawer 最外层容器的样式，和 `sty"},
		{Name: "size", Type: "'default' | 'large' | number | string", Default: "'default'", Desc: "预设抽屉宽度（或高度），default `378px` "},
		{Name: "style", Type: "CSSProperties", Default: "-", Desc: "Drawer 面板的样式，如需仅配置 body 部分，请"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProp", Default: "-", Desc: "用于自定义 Drawer 组件内部各语义化结构的行内 s"},
		{Name: "title", Type: "ReactNode", Default: "-", Desc: "标题"},
		{Name: "width", Type: "string | number", Default: "378", Desc: "宽度，请使用 `size` 替换"},
		{Name: "zIndex", Type: "number", Default: "1000", Desc: "设置 Drawer 的 `z-index`"},
		{Name: "onClose", Type: "function(e)", Default: "-", Desc: "点击遮罩层或左上角叉或取消按钮的回调"},
		{Name: "drawerRender", Type: "(node: ReactNode) => ReactNode", Default: "-", Desc: "自定义渲染抽屉"},
		{Name: "ResizableConfig:onResizeStart", Type: "() => void", Default: "-", Desc: "开始拖拽调整大小时的回调"},
		{Name: "ResizableConfig:onResize", Type: "(size: number) => void", Default: "-", Desc: "拖拽调整大小时的回调"},
		{Name: "ResizableConfig:onResizeEnd", Type: "() => void", Default: "-", Desc: "结束拖拽调整大小时的回调"},
	}
}
