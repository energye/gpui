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

// typed_input.go — 选择器触发框的"键入编辑"共享小件：持久 textinput.Box
// （chrome 由各组件触发框自绘），DatePicker/TimePicker/RangePicker 共用。

import (
	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/textinput"
	"github.com/energye/gpui/ui/theme"
)

type typedInput struct {
	box  *textinput.Box
	sync bool
}

func newTypedInput(ctx ScopeCtx, w, h, fontSize float64, textCol theme.Color, disabled bool,
	onKey func(input.KeyEvent) bool, onFocus func(bool)) *typedInput {
	t := &typedInput{}
	ed := textinput.New()
	t.box = textinput.NewInputBox(ed, w, h, fontSize)
	t.box.SetOwnChrome(false)
	t.box.SetFace(ctx.Face)
	t.box.SetTextColor(textCol.R, textCol.G, textCol.B, textCol.A)
	t.box.SetDisabled(disabled)
	if onKey != nil {
		t.box.SetKeyHook(onKey)
	}
	// 聚焦即全选：键入替换旧值（antd 输入框语义；否则聚焦后是追加）。
	t.box.SetFocusHook(func(on bool) {
		if on {
			if ed := t.box.Editor(); ed != nil {
				ed.SelectAll()
			}
		}
		if onFocus != nil {
			onFocus(on)
		}
	})
	return t
}

func (t *typedInput) Resize(w, h float64) {
	if t == nil || t.box == nil {
		return
	}
	t.box.FixedWidth, t.box.FixedHeight = w, h
}

func (t *typedInput) Text() string {
	if t == nil || t.box == nil || t.box.Editor() == nil {
		return ""
	}
	return t.box.Editor().Text()
}

func (t *typedInput) SetText(s string) {
	if t == nil || t.box == nil || t.box.Editor() == nil || t.box.Editor().Text() == s {
		return
	}
	t.sync = true
	t.box.Editor().SetTextSimple(s)
	t.sync = false
}

// SelectAll selects the whole text (click-to-edit replaces old value).
func (t *typedInput) SelectAll() {
	if t == nil || t.box == nil {
		return
	}
	if ed := t.box.Editor(); ed != nil {
		ed.SelectAll()
	}
}

func (t *typedInput) FocusNode() *focus.FocusNode {
	if t == nil || t.box == nil {
		return nil
	}
	return t.box.FocusNode()
}

func (t *typedInput) Place(canvas *rendering.AbsoluteBox, x, y float64) {
	if t == nil || t.box == nil || canvas == nil {
		return
	}
	canvas.Place(t.box, x, y)
}
