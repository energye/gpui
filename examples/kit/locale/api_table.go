//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package main

import "github.com/energye/gpui/examples/internal/doc"

// localeAPITable 桌面等价功能行（antd locale 面）。
func localeAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "LocaleText", Type: "(lang, key, args...) => string", Default: "-", Desc: "解析组件内置文案：表→zh-CN 兜底→key 原文（缺失可见）；支持 {placeholder} 替换"},
		{Name: "RegisterLocale", Type: "(lang, table)", Default: "-", Desc: "注册/覆盖一门语言的文案表（线程安全）"},
		{Name: "LocaleTable", Type: "map[string]string", Default: "-", Desc: "dotted key（如 Modal.okText）→ 文案；内置 72 官方语言包"},
		{Name: "BuiltinLocaleLanguages", Type: "() => []string", Default: "-", Desc: "返回内置官方语言 tag（72 包，排序；不含 RegisterLocale 自定义）"},
		{Name: "LocaleLanguages", Type: "() => []string", Default: "-", Desc: "返回已注册语言 tag（官方 72 包 + RegisterLocale 自定义），排序"},
	}
}
