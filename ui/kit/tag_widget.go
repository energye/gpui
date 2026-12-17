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

// 实现模式：INSTANCE（State 持 *Instance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// Tag builds one antd Tag (variant × color × closable × disabled). Close
// animation + icon spin are owned by the component state (W3).
func Tag(props TagProps) Widget { return tagWidget{props: props} }

type tagWidget struct{ props TagProps }

func (w tagWidget) CreateState() State {
	return &tagState{props: w.props, visible: true}
}

// CheckableTag builds Tag.CheckableTag（完全受控：checked 必传，点击回调
// OnChange(!checked)，宿主翻指针）.
func CheckableTag(props CheckableTagProps) Widget { return checkableTagWidget{props: props} }

type checkableTagWidget struct{ props CheckableTagProps }

func (w checkableTagWidget) CreateState() State { return &checkableTagState{props: w.props} }

// CheckableTagGroup builds Tag.CheckableTagGroup（单选/多选 × 受控/非受控）.
func CheckableTagGroup(props CheckableTagGroupProps) Widget { return groupWidget{props: props} }

type groupWidget struct{ props CheckableTagGroupProps }

func (w groupWidget) CreateState() State { return &groupState{props: w.props} }
