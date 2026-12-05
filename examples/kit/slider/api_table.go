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

// sliderAPITable 桌面等价功能行（官方逐名镜像+挂账）。
func sliderAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "min/max", Type: "number", Default: "0/100", Desc: "[Slider] 取值范围"},
		{Name: "step", Type: "number", Default: "1", Desc: "[Slider] 步进吸附"},
		{Name: "value/defaultValue", Type: "number", Default: "-", Desc: "[Slider] 受控/非受控单值"},
		{Name: "dots", Type: "boolean", Default: "false", Desc: "[Slider] 步进刻度点"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "[Slider] 失效（handle 灰实色/track containerDisabled）"},
		{Name: "onChange", Type: "(value)=>void", Default: "-", Desc: "[Slider] 拖动/点击回调"},
		{Name: "onChangeComplete/onAfterChange", Type: "(value)=>void", Default: "-", Desc: "[Slider] 拖动收尾回调（OnDragEnd 通道）"},
		{Name: "range", Type: "boolean | range", Default: "false", Desc: "[Slider] 双值/多 handle（range 对象：draggableTrack/editable/minCount/maxCount）"},
		{Name: "vertical/orientation", Type: "boolean", Default: "false", Desc: "[Slider] 纵向（orientation 优先）"},
		{Name: "marks", Type: "Record<number, ReactNode>", Default: "-", Desc: "[Slider] 刻度标签（step=null 吸附到 marks 键）"},
		{Name: "included", Type: "boolean", Default: "true", Desc: "[Slider] marks 场景是否绘制填充段"},
		{Name: "tooltip", Type: "{open, placement, formatter, ...}", Default: "-", Desc: "[Slider] 值气泡（F4 PopupHost；悬停/聚焦/拖动显示）"},
		{Name: "reverse/draggableTrack/editable/minCount/maxCount", Type: "boolean", Default: "false", Desc: "[Slider] 反向/整段拖拽/双击增减节点（minCount/maxCount 限幅）"},
		{Name: "styles/classNames", Type: "Record<SemanticDOM, ...>", Default: "-", Desc: "[Slider] 语义样式（类型化 TrackColor/HandleColor；剩余挂账 DIFF-007）"},
		{Name: "keyboard/autoFocus", Type: "boolean", Default: "-", Desc: "[Slider] 键盘步进（箭头/Page/Home/End）+点击聚焦"},
		{Name: "icon-slider/input-number 联动", Type: "demo 组合", Default: "-", Desc: "[Slider] 跨组件组合（组合验证窗另案）"},
	}
}
