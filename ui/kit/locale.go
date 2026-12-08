//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

// Locale mechanism (COMPONENT_DEV_MODE §1#10): component built-in copy comes
// from locale tables, never hardcoded; the language tag rides scope.Ctx.Locale
// (already threaded) and the table lookup falls back zh-CN defaults → key.
// Copy is assertable through the v2 text assertion (G-02/G-09 channels).
//
// 默认文案逐条镜像 antd 6.5.1 components/locale/zh_CN.ts（组件内置文案的对齐
// 口径与外观一致：写死即缺陷）。

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// LocaleTable maps dotted keys ("Modal.okText") to copy. Values may carry
// {placeholder} templates.
type LocaleTable map[string]string

var (
	localeMu     sync.RWMutex
	localeTables = map[string]LocaleTable{}
)

// RegisterLocale registers/overrides a language table (thread-safe). Keys are
// deep-merged into an existing pack: overriding one key keeps the rest of the
// builtin official copy (antd ConfigProvider locale merge semantics).
func RegisterLocale(lang string, table LocaleTable) {
	localeMu.Lock()
	defer localeMu.Unlock()
	lang = normalizeLocale(lang)
	src := localeTables[lang]
	dst := make(LocaleTable, len(src)+len(table))
	for k, v := range src {
		dst[k] = v
	}
	for k, v := range table {
		dst[k] = v
	}
	localeTables[lang] = dst
}

// normalizeLocale canonicalizes a language tag to the internal form: antd
// users idiomatically pass underscore tags ("zh_CN"/"en_US") while components
// and the builtin tables use hyphen ("zh-CN"/"en-US") — accept BOTH by mapping
// underscore → hyphen and empty → zh-CN. Without this, LocaleText("en_US")
// would miss the en-US table and silently fall back to Chinese.
func normalizeLocale(lang string) string {
	if lang == "" {
		return "zh-CN"
	}
	if strings.IndexByte(lang, '_') >= 0 {
		return strings.ReplaceAll(lang, "_", "-")
	}
	return lang
}

// builtinZhCN mirrors the antd zh_CN component copy the kit consumes.
var builtinZhCN = LocaleTable{
	"Modal.okText":               "确定",
	"Modal.cancelText":           "取消",
	"Popconfirm.okText":          "确定",
	"Popconfirm.cancelText":      "取消",
	"Empty.description":          "暂无数据",
	"Pagination.totalText":       "共 {total} 条记录",
	"Pagination.prevText":        "上一页",
	"Pagination.nextText":        "下一页",
	"Table.filterConfirm":        "确定",
	"Table.filterReset":          "重置",
	"Transfer.searchPlaceholder": "请输入搜索内容",
	"Transfer.notFoundContent":   "暂无数据",
	"Transfer.itemUnit":          "项",
	"Transfer.itemsUnit":         "项",
	"Upload.trigger":             "点击上传",
	"Upload.dragText":            "点击或拖拽文件到此区域上传",
	"Upload.dragHint":            "支持单个或批量上传。",
	"Upload.uploadButton":        "上传",
	"ColorPicker.presets":        "预设",
}

// builtinEnUS mirrors the antd en_US counterparts for switching tests.
var builtinEnUS = LocaleTable{
	"Modal.okText":               "OK",
	"Modal.cancelText":           "Cancel",
	"Popconfirm.okText":          "OK",
	"Popconfirm.cancelText":      "Cancel",
	"Empty.description":          "No data",
	"Pagination.totalText":       "Total {total} items",
	"Pagination.prevText":        "Previous Page",
	"Pagination.nextText":        "Next Page",
	"Table.filterConfirm":        "OK",
	"Table.filterReset":          "Reset",
	"Transfer.searchPlaceholder": "Please enter search content",
	"Transfer.notFoundContent":   "No data",
	"Transfer.itemUnit":          "item",
	"Transfer.itemsUnit":         "items",
	"Upload.trigger":             "Click to Upload",
	"Upload.dragText":            "Click or drag file to this area to upload",
	"Upload.dragHint":            "Support for a single or bulk upload.",
	"Upload.uploadButton":        "Upload",
	"ColorPicker.presets":        "Presets",
}

var builtinLocales []string

func init() {
	for lang, table := range builtinLocaleData() {
		localeTables[lang] = table
	}
	overlayLocaleTable("zh-CN", builtinZhCN)
	overlayLocaleTable("en-US", builtinEnUS)
	builtinLocales = make([]string, 0, len(localeTables))
	for lang := range localeTables {
		builtinLocales = append(builtinLocales, lang)
	}
	sort.Strings(builtinLocales)
}

// overlayLocaleTable merges kit-specific keys into an official pack without
// dropping the remaining official keys.
func overlayLocaleTable(lang string, table LocaleTable) {
	dst := localeTables[lang]
	if dst == nil {
		dst = LocaleTable{}
		localeTables[lang] = dst
	}
	for k, v := range table {
		dst[k] = v
	}
}

// BuiltinLocaleLanguages returns the shipped official tags only (sorted,
// unaffected by RegisterLocale).
func BuiltinLocaleLanguages() []string {
	return append([]string(nil), builtinLocales...)
}

// LocaleLanguages returns the registered tags, sorted (builtin packs + custom).
func LocaleLanguages() []string {
	localeMu.RLock()
	defer localeMu.RUnlock()
	out := make([]string, 0, len(localeTables))
	for lang := range localeTables {
		out = append(out, lang)
	}
	sort.Strings(out)
	return out
}

// localeRawText looks up one key in the language's own pack without falling
// back to another language (optional keys must not import foreign copy).
func localeRawText(lang, key string) (string, bool) {
	localeMu.RLock()
	defer localeMu.RUnlock()
	text, ok := localeTables[normalizeLocale(lang)][key]
	return text, ok
}

// LocaleText resolves one key for the language tag (scope.Ctx.Locale field)
// with placeholder substitution: lang table → zh-CN fallback → key itself
// (缺表兜底, 不吞错误：未注册键返回 key 让缺失可见可断言).
func LocaleText(lang string, key string, args ...any) string {
	lang = normalizeLocale(lang)
	localeMu.RLock()
	table := localeTables[lang]
	fallback := localeTables["zh-CN"]
	localeMu.RUnlock()
	text, ok := table[key]
	if !ok {
		text, ok = fallback[key]
	}
	if !ok {
		return key // 未注册键原样返回，缺失可见
	}
	for i := 0; i+1 < len(args); i += 2 {
		text = strings.ReplaceAll(text, "{"+fmt.Sprint(args[i])+"}", fmt.Sprint(args[i+1]))
	}
	return text
}
