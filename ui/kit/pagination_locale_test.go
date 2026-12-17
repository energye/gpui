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

// TestPaginationShowTotalLocale proves showTotal 文案随 ctx.Locale（LocaleText 表）解析。
func TestPaginationShowTotalLocale(t *testing.T) {
	cases := []struct{ lang, want string }{
		{"zh-CN", "共 50 条记录"},
		{"en-US", "Total 50 items"},
		{"", "共 50 条记录"}, // 空语言回退 zh-CN
	}
	for _, c := range cases {
		in := &PaginationInstance{props: PaginationProps{Total: 50}, ctx: DefaultScopeCtx().WithLocale(c.lang)}
		if got := in.showTotalText(); got != c.want {
			t.Errorf("showTotalText(lang=%q) = %q want %q", c.lang, got, c.want)
		}
	}
}
