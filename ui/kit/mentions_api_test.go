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

	"github.com/energye/gpui/ui/input"
)

// TestMentionsFilterOption 锁死官方 filterOption：默认按 value 包含过滤；自定义
// 函数接管；返回恒 true 等价官方 false（不过滤）。
func TestMentionsFilterOption(t *testing.T) {
	p := DefaultMentionsProps()
	p.TrackID = "f"
	p.Options = []SelectOption{
		{Label: "Alpha", Value: "a1"},
		{Label: "Beta", Value: "b1"},
	}
	in := BuildMentions(DefaultScopeCtx(), p)
	in.open = true
	in.search = "@a"
	if got := in.filteredOptions(); len(got) != 1 || got[0].Value != "a1" {
		t.Fatalf("默认过滤（value 包含） = %+v want a1", got)
	}

	p.FilterOption = func(q string, o SelectOption) bool { return o.Value == "b1" }
	in = BuildMentions(DefaultScopeCtx(), p)
	in.open = true
	in.search = "@a"
	if got := in.filteredOptions(); len(got) != 1 || got[0].Value != "b1" {
		t.Fatalf("自定义过滤 = %+v want b1", got)
	}

	p.FilterOption = func(q string, o SelectOption) bool { return true }
	in = BuildMentions(DefaultScopeCtx(), p)
	in.search = "@zzz"
	if got := in.filteredOptions(); len(got) != 2 {
		t.Fatalf("恒 true（官方 false 等价）应保留全部，got %+v", got)
	}
}

// TestMentionsValidateSearch 锁死官方 validateSearch：默认 split 出现即结束；
// 自定义判定接管触发。
func TestMentionsValidateSearch(t *testing.T) {
	p := DefaultMentionsProps()
	p.TrackID = "v"
	p.Options = []SelectOption{{Label: "afc163", Value: "afc163"}}
	in := BuildMentions(DefaultScopeCtx(), p)

	if ok, q, _ := in.mentionQuery("@afc"); !ok || q != "afc" {
		t.Fatalf("默认 token 中 query = %v %q", ok, q)
	}
	if ok, _, _ := in.mentionQuery("@afc more"); ok {
		t.Fatal("默认 split 出现应结束 token")
	}

	p.ValidateSearch = func(text, split string) bool { return text != "stop" }
	in = BuildMentions(DefaultScopeCtx(), p)
	in.open = true
	in.search = "@stop"
	if ok, _, _ := in.mentionQuery(in.search); ok {
		t.Fatal("自定义 validateSearch 拒绝时应结束 token")
	}
	in.search = "@keep"
	if ok, q, _ := in.mentionQuery(in.search); !ok || q != "keep" {
		t.Fatalf("自定义 validateSearch 通过时应保持 token，got %v %q", ok, q)
	}
}

// TestMentionsLoadingRow 锁死官方 async loading：建议只剩一个禁用 loading 行，
// 方向键/Enter 被消费但不选中、不改高亮。
func TestMentionsLoadingRow(t *testing.T) {
	p := DefaultMentionsProps()
	p.TrackID = "l"
	p.Loading = true
	p.Options = []SelectOption{{Label: "afc163", Value: "afc163"}}
	selected := 0
	p.OnSelect = func(SelectOption, string) { selected++ }
	in := BuildMentions(DefaultScopeCtx(), p)
	in.open = true

	got := in.filteredOptions()
	if len(got) != 1 || got[0].Value != mentionsLoadingValue || !got[0].Disabled {
		t.Fatalf("loading 行 = %+v", got)
	}
	before := in.active
	if !in.onKey(input.KeyEvent{Key: input.KeyEnter, Pressed: true}) {
		t.Fatal("loading 下 Enter 应被消费")
	}
	if !in.onKey(input.KeyEvent{Key: input.KeyArrowDown, Pressed: true}) {
		t.Fatal("loading 下 ArrowDown 应被消费")
	}
	if in.active != before || selected != 0 {
		t.Fatalf("loading 下不得改高亮/选中：active %d->%d selected %d", before, in.active, selected)
	}
}

// TestMentionsNotFoundPanel 锁死 notFoundContent：无匹配时仍出弹层（Empty 面板），
// 显式文案替换默认插画面板高度。
func TestMentionsNotFoundPanel(t *testing.T) {
	p := DefaultMentionsProps()
	p.TrackID = "nf"
	p.Options = []SelectOption{{Label: "afc163", Value: "afc163"}}
	in := BuildMentions(DefaultScopeCtx(), p)
	in.open = true
	in.search = "@zzz"
	in.refresh()
	if in.list == nil {
		t.Fatal("无匹配也应构建 Empty 面板（官方 notFoundContent）")
	}
	def := in.popupHeight()

	p.NotFoundContent = "No matches"
	p.NotFoundContentSet = true
	in2 := BuildMentions(DefaultScopeCtx(), p)
	in2.open = true
	in2.search = "@zzz"
	in2.refresh()
	if in2.list == nil {
		t.Fatal("显式 notFoundContent 应构建面板")
	}
	if in2.popupHeight() >= def {
		t.Fatalf("显式文案无插画应更矮：explicit=%v default=%v", in2.popupHeight(), def)
	}
	if got := in2.mentionsNotFoundText(); got != "No matches" {
		t.Fatalf("显式 notFoundContent = %q", got)
	}
}

// TestMentionsGetMentions 锁死官方静态 getMentions：按 split 切分、前缀头部命中。
func TestMentionsGetMentions(t *testing.T) {
	got := MentionsGetMentions("@afc hello @zombieJ #v1", []string{"@", "#"}, " ")
	if len(got) != 3 {
		t.Fatalf("mentions = %+v want 3", got)
	}
	if got[0].Prefix != "@" || got[0].Value != "afc" || got[2].Prefix != "#" || got[2].Value != "v1" {
		t.Fatalf("mentions = %+v", got)
	}
	if n := len(MentionsGetMentions("@ only prefix", nil, " ")); n != 0 {
		t.Fatalf("空 value 不计数，got %d", n)
	}
}

// Prefix 数组：多个触发关键字都能打开建议；OnSearch 回传实际命中的前缀。
func TestMentionsPrefixArray(t *testing.T) {
	p := DefaultMentionsProps()
	p.TrackID = "pa"
	p.Prefixes = []string{"@", "#"}
	p.Options = []SelectOption{{Label: "v1", Value: "v1"}}
	var searched string
	p.OnSearch = func(_, prefix string) { searched = prefix }
	in := BuildMentions(DefaultScopeCtx(), p)
	if got := MentionsPrefixes(p); len(got) != 2 || got[0] != "@" || got[1] != "#" {
		t.Fatalf("prefixes = %v", got)
	}
	ok, q, prefix := in.mentionQuery("#v")
	if !ok || q != "v" || prefix != "#" {
		t.Fatalf("hash query = %v %q %q", ok, q, prefix)
	}
	in.onTextChanged("#v")
	if searched != "#" {
		t.Fatalf("onSearch prefix = %q want #", searched)
	}
}

// autoSize：默认值多行 → 高度按行数增高；maxRows 钳制且不低于 minRows。
func TestMentionsAutoSizeHeight(t *testing.T) {
	base := DefaultMentionsProps()
	base.TrackID = "as0"
	base.DefaultValue = "1\n2\n3\n4"
	in := BuildMentions(DefaultScopeCtx(), base)
	plain := in.Height()
	base.AutoSize = true
	base.MinRows, base.MaxRows = 2, 6
	in = BuildMentions(DefaultScopeCtx(), base)
	auto := in.Height()
	if auto <= plain {
		t.Fatalf("autoSize height = %v, plain = %v want higher", auto, plain)
	}
	base.DefaultValue = "1\n2\n3\n4\n5\n6\n7\n8"
	in = BuildMentions(DefaultScopeCtx(), base)
	if got := in.Height(); got != 140 {
		t.Fatalf("maxRows clamp height = %v want 140", got)
	}
}
