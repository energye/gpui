//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

import "testing"

// Locale mechanism tests: default copy mirrors antd zh_CN verbatim, language
// switching, fallback chain and placeholder substitution (G-02/G-09 文案断言
// 的数据源).

func TestLocaleDefaultsMirrorAntd(t *testing.T) {
	if got := LocaleText("zh-CN", "Modal.okText"); got != "确定" {
		t.Fatalf("Modal.okText = %q, want 确定 (antd zh_CN verbatim)", got)
	}
	if got := LocaleText("zh-CN", "Empty.description"); got != "暂无数据" {
		t.Fatalf("Empty.description = %q, want 暂无数据", got)
	}
}

func TestLocaleSwitchAndFallback(t *testing.T) {
	if got := LocaleText("en-US", "Modal.okText"); got != "OK" {
		t.Fatalf("en-US Modal.okText = %q, want OK", got)
	}
	// 未注册语言 → zh-CN 兜底。
	if got := LocaleText("fr-FR", "Modal.cancelText"); got != "取消" {
		t.Fatalf("unregistered lang must fall back zh-CN, got %q", got)
	}
	// 未注册键 → key 原样（缺失可见可断言）。
	if got := LocaleText("zh-CN", "Nope.key"); got != "Nope.key" {
		t.Fatalf("unregistered key must echo, got %q", got)
	}
	// 空语言 → zh-CN 默认。
	if got := LocaleText("", "Empty.description"); got != "暂无数据" {
		t.Fatalf("empty lang defaults zh-CN, got %q", got)
	}
}

func TestLocalePlaceholder(t *testing.T) {
	got := LocaleText("zh-CN", "Pagination.totalText", "total", 42)
	if got != "共 42 条记录" {
		t.Fatalf("placeholder = %q, want 共 42 条记录", got)
	}
	got = LocaleText("en-US", "Pagination.totalText", "total", 42)
	if got != "Total 42 items" {
		t.Fatalf("en placeholder = %q, want Total 42 items", got)
	}
}

func TestLocaleRegisterOverride(t *testing.T) {
	RegisterLocale("xx-XX", LocaleTable{"Modal.okText": "好"})
	if got := LocaleText("xx-XX", "Modal.okText"); got != "好" {
		t.Fatalf("registered override = %q", got)
	}
	// 表内缺键仍走 zh-CN 兜底。
	if got := LocaleText("xx-XX", "Empty.description"); got != "暂无数据" {
		t.Fatalf("partial table must fall back, got %q", got)
	}
}

// TestLocaleText_TagNormalization pins the underscore↔hyphen tag unification:
// bug was LocaleText("en_US",...) falling back to Chinese; now both forms and
// custom registered underscore languages resolve identically.
func TestLocaleText_TagNormalization(t *testing.T) {
	if a, b := LocaleText("en_US", "Empty.description"), LocaleText("en-US", "Empty.description"); a != b || b != "No data" {
		t.Fatalf("en_US/en-US = %q / %q, want both \"No data\"", a, b)
	}
	if LocaleText("zh_CN", "Empty.description") != "暂无数据" || LocaleText("zh-CN", "Empty.description") != "暂无数据" {
		t.Fatal("zh underscore/hyphen mismatch")
	}
	if got := LocaleText("en_US", "Pagination.totalText", "total", 10); got != "Total 10 items" {
		t.Fatalf("en_US totalText = %q, want \"Total 10 items\"", got)
	}
	RegisterLocale("xx_YY", LocaleTable{"T.k": "sehr"})
	if LocaleText("xx_YY", "T.k") != "sehr" || LocaleText("xx-YY", "T.k") != "sehr" {
		t.Fatal("custom underscore/hyphen lookup mismatch")
	}
}
