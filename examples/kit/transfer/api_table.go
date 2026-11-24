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

// transferAPITable 桌面等价功能行（官方 32 行逐名镜像：Transfer + Render Props）。
func transferAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "actions", Type: "ReactNode\\[]", Default: "\\[`>`, `<`]", Desc: "操作文案集合，顺序从上至下。当为字符串数组时使用默认的按钮，当为 ReactNode 数组时直接使用自定义元素"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (info: { props })", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "dataSource", Type: "[RecordType extends TransferItem = TransferItem](https://github.", Default: "\\[]", Desc: "数据源，其中的数据将会被渲染到左边一栏中，`targetKeys` 中指定的除外"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "是否禁用"},
		{Name: "selectionsIcon", Type: "React.ReactNode", Default: "-", Desc: "自定义下拉菜单图标"},
		{Name: "filterOption", Type: "(inputValue, option, direction: `left` | `right`): boolean", Default: "-", Desc: "根据搜索内容进行筛选，接收 `inputValue` `option` `direction` 三个参数，(`direction"},
		{Name: "footer", Type: "(props, { direction }) => ReactNode", Default: "-", Desc: "底部渲染函数"},
		{Name: "listStyle", Type: "object|({direction: `left` | `right`}) => object", Default: "-", Desc: "两个穿梭框的自定义样式，使用 `styles.section` 代替"},
		{Name: "locale", Type: "{ itemUnit: string; itemsUnit: string; searchPlaceholder: string", Default: "{ itemUnit: `项`, itemsUnit: `项`, searchPlaceholder: `请输入搜索内容` }", Desc: "各种语言"},
		{Name: "oneWay", Type: "boolean", Default: "false", Desc: "展示为单向样式"},
		{Name: "operations", Type: "string\\[]", Default: "\\[`>`, `<`]", Desc: "操作文案集合，顺序从上至下。使用 `actions` 代替"},
		{Name: "operationStyle", Type: "CSSProperties", Default: "-", Desc: "操作栏的自定义样式，使用 `styles.actions` 代替"},
		{Name: "pagination", Type: "boolean | { pageSize: number, simple: boolean, showSizeChanger?:", Default: "false", Desc: "使用分页样式，自定义渲染列表下无效"},
		{Name: "render", Type: "(record) => ReactNode", Default: "-", Desc: "每行数据渲染函数，该函数的入参为 `dataSource` 中的项，返回值为 ReactElement。或者返回一个普通对象，其"},
		{Name: "selectAllLabels", Type: "(ReactNode | (info: { selectedCount: number, totalCount: number ", Default: "-", Desc: "自定义顶部多选框标题的集合"},
		{Name: "selectedKeys", Type: "string\\[] | number\\[]", Default: "\\[]", Desc: "设置哪些项应该被选中"},
		{Name: "showSearch", Type: "boolean | { placeholder:string,defaultValue:string }", Default: "false", Desc: "是否显示搜索框，或可对两侧搜索框进行配置"},
		{Name: "showSelectAll", Type: "boolean", Default: "true", Desc: "是否展示全选勾选框"},
		{Name: "status", Type: "'error' | 'warning'", Default: "-", Desc: "设置校验状态"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties> | (info: { p", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "targetKeys", Type: "string\\[] | number\\[]", Default: "\\[]", Desc: "显示在右侧框数据的 key 集合"},
		{Name: "titles", Type: "ReactNode\\[]", Default: "-", Desc: "标题集合，顺序从左至右"},
		{Name: "onChange", Type: "(targetKeys, direction, moveKeys): void", Default: "-", Desc: "选项在两栏之间转移时的回调函数"},
		{Name: "onScroll", Type: "(direction, event): void", Default: "-", Desc: "选项列表滚动时的回调函数"},
		{Name: "onSearch", Type: "(direction: `left` | `right`, value: string): void", Default: "-", Desc: "搜索框内容时改变时的回调函数"},
		{Name: "onSelectChange", Type: "(sourceSelectedKeys, targetSelectedKeys): void", Default: "-", Desc: "选中项发生改变时的回调函数"},
		{Name: "direction", Type: "`left` | `right`", Default: "-", Desc: "渲染列表的方向"},
		{Name: "disabled", Type: "boolean", Default: "-", Desc: "是否禁用列表"},
		{Name: "filteredItems", Type: "RecordType\\[]", Default: "-", Desc: "过滤后的数据"},
		{Name: "selectedKeys", Type: "string\\[] | number\\[]", Default: "-", Desc: "选中的条目"},
		{Name: "onItemSelect", Type: "(key: string | number, selected: boolean)", Default: "-", Desc: "勾选条目"},
		{Name: "onItemSelectAll", Type: "(keys: string\\[] | number\\[], selected: boolean)", Default: "-", Desc: "勾选一组条目"},
	}
}
