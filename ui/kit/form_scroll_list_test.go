//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

import (
	"testing"

	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

func TestFormScrollToField(t *testing.T) {
	app := NewApp(testAppConfig())
	defer app.Close()
	inst := &FormInstance{}
	form := Form(FormProps{
		TrackID: "fm-scroll", Width: 300, Controller: inst, ScrollToFirstError: true,
		Children: func(f *FormInstance) []Widget {
			return []Widget{
				SizedBox(0, 800, nil),
				FormItem(FormItemProps{Form: f, Name: []string{"user"}, Label: "User",
					Rules: []FormRule{{Required: true, Message: "required"}},
					Children: func(st FormFieldState) Widget {
						return Input(InputProps{Value: st.StringValue(), ValueSet: true, Width: 200})
					}}),
			}
		},
	})
	win, err := app.NewWindow(WindowOptions{Title: "A", Width: 300, Height: 400}, ScrollView(Column(form)))
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	win.tree.RenderObject().Layout(rendering.Constraints{MaxWidth: 300, MaxHeight: 400})
	if !win.ScrollToTracked("fm-scroll#user", 8) {
		t.Fatal("ScrollToTracked must find the field anchor")
	}
	if y := win.scrollables[0].Viewport.ScrollOffset().Y; y <= 0 {
		t.Fatalf("scrollY = %v, want > 0", y)
	}
	// Submit failure arms a one-frame scroll ticker (waits for layout).
	win.scrollables[0].Viewport.SetScrollOffset(0, 0)
	posted := false
	inst.m.post = func(fn func()) {
		posted = true
		fn()
	}
	inst.Submit()
	if !posted || inst.m.scrollTicker == nil {
		t.Fatalf("submit must arm scroll: posted=%v ticker=%v", posted, inst.m.scrollTicker)
	}
	win.tree.RenderObject().Layout(rendering.Constraints{MaxWidth: 300, MaxHeight: 400})
	inst.m.scrollTicker.Tick(0)
	if y := win.scrollables[0].Viewport.ScrollOffset().Y; y <= 0 {
		t.Fatalf("submit scrollY = %v, want > 0", y)
	}
}
func TestFormListDragHandleAndMove(t *testing.T) {
	f := &FormInstance{m: newFormModel()}
	f.m.wake = func() {}
	f.m.values[formPathKey([]string{"users"})] = []any{
		map[string]any{"first": "A"}, map[string]any{"first": "B"},
	}
	s := &formListState{props: FormListProps{Form: f, Name: []string{"users"}, DragSorting: true}}
	if h := s.dragHandle(0, 2, theme.DefaultTokens()); h == nil {
		t.Fatal("drag handle must build")
	}
	s.listMove(0, 1)
	arr, _ := f.GetFieldValue([]string{"users"}).([]any)
	if len(arr) != 2 {
		t.Fatalf("list = %v", arr)
	}
	first, _ := arr[0].(map[string]any)
	if first["first"] != "B" {
		t.Fatalf("move order = %v", arr)
	}
}
