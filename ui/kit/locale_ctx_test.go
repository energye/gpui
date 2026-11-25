//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

import "testing"

// TestLocaleCtxListEmpty proves List 空态文案随 ctx 语言（LocaleText 表），显式 EmptyText 优先。
func TestLocaleCtxListEmpty(t *testing.T) {
	cases := []struct{ lang, want string }{
		{"zh-CN", "暂无数据"},
		{"en-US", "No data"},
		{"", "暂无数据"}, // 空语言回退 zh-CN
	}
	for _, c := range cases {
		if got := ListEmptyText(ListProps{}, c.lang); got != c.want {
			t.Errorf("ListEmptyText(lang=%q) = %q want %q", c.lang, got, c.want)
		}
	}
	if got := ListEmptyText(ListProps{EmptyText: "自定义空态"}, "en-US"); got != "自定义空态" {
		t.Errorf("显式 EmptyText 应优先，got %q", got)
	}
}

// TestLocaleCtxTransfer proves Transfer 的单位/占位/空态文案随 ctx 语言，显式 Locale 优先。
func TestLocaleCtxTransfer(t *testing.T) {
	z := TransferLocaleResolved(TransferProps{}, "zh-CN")
	if z.NotFoundContent != "暂无数据" || z.SearchPlaceholder != "请输入搜索内容" || z.ItemUnit != "项" || z.ItemsUnit != "项" {
		t.Errorf("zh 默认文案 = %+v", z)
	}
	e := TransferLocaleResolved(TransferProps{}, "en-US")
	if e.NotFoundContent != "No data" || e.SearchPlaceholder != "Please enter search content" || e.ItemUnit != "item" || e.ItemsUnit != "items" {
		t.Errorf("en 默认文案 = %+v", e)
	}
	c := TransferLocaleResolved(TransferProps{Locale: TransferLocale{NotFoundContent: "空"}}, "en-US")
	if c.NotFoundContent != "空" {
		t.Errorf("显式 NotFoundContent 应优先，got %q", c.NotFoundContent)
	}
}
