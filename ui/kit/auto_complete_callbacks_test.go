//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

import (
	"testing"

	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/input"
)

// TestAutoCompleteInputKeyDown 锁死 onInputKeyDown 通道：焦点层事件映射回输入层
// （可打印字符 + 编辑键），并转发给宿主回调；组件自身导航不受回调影响。
func TestAutoCompleteInputKeyDown(t *testing.T) {
	p := DefaultAutoCompleteProps()
	p.TrackID = "cb-key"
	p.OpenSet, p.Open = true, true
	p.Options = []SelectOption{{Label: "a", Value: "a"}, {Label: "b", Value: "b"}}
	var seen []input.KeyEvent
	p.OnInputKeyDown = func(ev input.KeyEvent) { seen = append(seen, ev) }
	in := BuildAutoComplete(DefaultScopeCtx(), p)

	// 焦点层 → 输入层映射（可打印字符保留 rune，编辑键回 Key）。
	in.NotifyInputKey(inputKeyFromFocus(focus.KeyEvent{KeyCode: int('a'), Rune: 'a', Pressed: true}))
	in.NotifyInputKey(inputKeyFromFocus(focus.KeyEvent{KeyCode: 0xff54, Pressed: true}))
	if len(seen) != 2 || seen[0].Rune != 'a' || seen[1].Key != input.KeyArrowDown {
		t.Fatalf("onInputKeyDown 回调 = %+v", seen)
	}

	// 组件导航照旧（回调不吞键盘语义）。
	before := in.active
	if !in.onKey(input.KeyEvent{Key: input.KeyArrowDown, Pressed: true}) {
		t.Fatal("ArrowDown 应被组件消费")
	}
	if in.active == before {
		t.Fatal("导航仍应生效（高亮前移）")
	}
}

// TestAutoCompletePopupScroll 锁死 onPopupScroll：滚动回调带钳制后的偏移，
// 与 ScrollY() 一致；边界零位移不回调。
func TestAutoCompletePopupScroll(t *testing.T) {
	p := DefaultAutoCompleteProps()
	p.TrackID = "cb-scroll"
	p.OpenSet, p.Open = true, true
	p.ListHeight = 256
	opts := make([]SelectOption, 100)
	for i := range opts {
		opts[i] = SelectOption{Label: "item", Value: "v"}
	}
	p.Options = opts
	var got []float64
	p.OnPopupScroll = func(offset float64) { got = append(got, offset) }
	in := BuildAutoComplete(DefaultScopeCtx(), p)
	max := float64(len(in.rows()))*in.r.OptionHeight - 256
	if !in.onListWheel(input.PointerEvent{Kind: input.PointerScroll, ScrollY: 999999}) {
		t.Fatal("大列表应消费滚轮")
	}
	if len(got) != 1 || got[0] != max || in.ScrollY() != max {
		t.Fatalf("onPopupScroll = %v ScrollY=%v want %v", got, in.ScrollY(), max)
	}
}

type acMarkerWidget struct{}

// TestAutoCompletePopupRender 锁死 popupRender：宿主返回的自定义内容成为弹层
// 实际登记内容（Widget 插槽，C11-A）。
func TestAutoCompletePopupRender(t *testing.T) {
	p := DefaultAutoCompleteProps()
	p.TrackID = "cb-render"
	p.OpenSet, p.Open = true, true
	p.Options = []SelectOption{{Label: "a", Value: "a"}}
	var gotDefault bool
	p.PopupRender = func(defaultContent Widget) Widget {
		gotDefault = defaultContent != nil
		return acMarkerWidget{}
	}
	in := BuildAutoComplete(DefaultScopeCtx(), p)
	in.popups = NewPopupRegistry()
	in.refresh()
	in.syncPopup()
	es := in.popups.Entries()
	if len(es) != 1 {
		t.Fatalf("弹层登记 = %d want 1", len(es))
	}
	if _, ok := es[0].Content.(acMarkerWidget); !ok {
		t.Fatalf("弹层内容 = %T want acMarkerWidget", es[0].Content)
	}
	if !gotDefault {
		t.Fatal("popupRender 应收到默认内容（建议列表）")
	}
}