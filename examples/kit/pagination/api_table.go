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

// paginationAPITable 桌面等价功能行（官方 23 去重逐名镜像）。
func paginationAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "align", Type: "start | center | end", Default: "-", Desc: "对齐方式"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (in", Default: "-", Desc: "自定义组件内部各语义化结构的类名。支持对象或函数"},
		{Name: "current", Type: "number", Default: "-", Desc: "当前页数"},
		{Name: "defaultCurrent", Type: "number", Default: "1", Desc: "默认的当前页数"},
		{Name: "defaultPageSize", Type: "number", Default: "10", Desc: "默认的每页条数"},
		{Name: "disabled", Type: "boolean", Default: "-", Desc: "禁用分页"},
		{Name: "hideOnSinglePage", Type: "boolean", Default: "false", Desc: "只有一页时是否隐藏分页器"},
		{Name: "itemRender", Type: "(page, type: 'page' | 'prev' | 'next', originalEle", Default: "-", Desc: "用于自定义页码的结构，可用于优化 SEO"},
		{Name: "pageSize", Type: "number", Default: "-", Desc: "每页条数"},
		{Name: "pageSizeOptions", Type: "number\\[]", Default: "\\[10, 20, 50, 100]", Desc: "指定每页可以显示多少条"},
		{Name: "responsive", Type: "boolean", Default: "-", Desc: "当 size 未指定时，根据屏幕宽度自动调整尺寸"},
		{Name: "showLessItems", Type: "boolean", Default: "false", Desc: "是否显示较少页面内容"},
		{Name: "showQuickJumper", Type: "boolean | { goButton: ReactNode }", Default: "false", Desc: "是否可以快速跳转至某页"},
		{Name: "showSizeChanger", Type: "boolean | [SelectProps](/components/select-cn#api)", Default: "-", Desc: "是否展示 `pageSize` 切换器"},
		{Name: "showTitle", Type: "boolean", Default: "true", Desc: "是否显示原生 tooltip 页码提示"},
		{Name: "showTotal", Type: "function(total, range)", Default: "-", Desc: "用于显示数据总量和当前数据顺序"},
		{Name: "simple", Type: "boolean | { readOnly?: boolean }", Default: "-", Desc: "当添加该属性时，显示为简单分页"},
		{Name: "size", Type: "large | medium | small", Default: "medium", Desc: "组件尺寸"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties", Default: "-", Desc: "自定义组件内部各语义化结构的内联样式。支持对象或函数"},
		{Name: "total", Type: "number", Default: "0", Desc: "数据总数"},
		{Name: "totalBoundaryShowSizeChanger", Type: "number", Default: "50", Desc: "当 `total` 大于该值时，`showSizeChanger` 默认为 true"},
		{Name: "onChange", Type: "function(page, pageSize)", Default: "-", Desc: "页码或 `pageSize` 改变的回调，参数是改变后的页码及每页条数"},
		{Name: "onShowSizeChange", Type: "function(current, size)", Default: "-", Desc: "pageSize 变化的回调"},
	}
}
