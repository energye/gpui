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
