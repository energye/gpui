//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Package util ports the antd runtime `_util/` helpers that have a pure-Go
// equivalent (colors/is/toList/transKeys/capitalize/easings). Browser/React
// only helpers (responsiveObserver/scrollTo/wave/placements/throttle) are
// intentionally not ported (docs/antd/util.md §6.4 取舍表).
package util

import (
	"math"
	"reflect"
	"strings"
)

// PresetColors is the antd preset color keyword list (13, theme/interface).
var PresetColors = []string{
	"blue", "purple", "cyan", "green", "magenta", "pink", "red", "orange",
	"yellow", "volcano", "geekblue", "lime", "gold",
}

// PresetStatusColors is the antd preset status color list.
var PresetStatusColors = []string{"success", "processing", "error", "default", "warning"}

// IsPresetColor reports whether keyword is one of PresetColors; includeInverse
// additionally accepts the `${color}-inverse` variants (官方 colors.ts).
func IsPresetColor(color string, includeInverse bool) bool {
	if includeInverse {
		if strings.HasSuffix(color, "-inverse") {
			base := strings.TrimSuffix(color, "-inverse")
			return contains(PresetColors, base)
		}
	}
	return contains(PresetColors, color)
}

// IsPresetStatusColor reports whether keyword is a preset status color.
func IsPresetStatusColor(color string) bool { return contains(PresetStatusColors, color) }

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// IsNonNullable reports whether v is not nil (typed nil interfaces count as nil).
func IsNonNullable(v any) bool {
	if v == nil {
		return false
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return !rv.IsNil()
	}
	return true
}

// IsNumber reports whether v is a numeric type and not NaN (官方 isNumber).
func IsNumber(v any) bool {
	switch n := v.(type) {
	case float64:
		return !math.IsNaN(n)
	case float32:
		return !math.IsNaN(float64(n))
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return true
	}
	return false
}

// IsString reports whether v is a string.
func IsString(v any) bool { _, ok := v.(string); return ok }

// IsFunction reports whether v is a func value.
func IsFunction(v any) bool {
	return v != nil && reflect.ValueOf(v).Kind() == reflect.Func
}

// ToList wraps a single value into a one-element slice (官方 toList).
func ToList[T any](v T) []T { return []T{v} }

// ToListPointer wraps a non-nil pointer's value; nil → empty slice
// (官方 toList 的 skipEmpty 语义).
func ToListPointer[T any](v *T) []T {
	if v == nil {
		return nil
	}
	return []T{*v}
}

// Capitalize upper-cases the first rune, leaving the rest unchanged (官方 capitalize).
func Capitalize(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	r[0] = []rune(strings.ToUpper(string(r[0])))[0]
	return string(r)
}

// KeyDisabled is one record with a transfer key and disabled flag
// (官方 transKeys.groupDisabledKeysMap 入参形状).
type KeyDisabled struct {
	Key      string
	Disabled bool
}

// GroupKeysMap maps each key to its index (官方 groupKeysMap).
func GroupKeysMap(keys []string) map[string]int {
	m := make(map[string]int, len(keys))
	for i, k := range keys {
		m[k] = i
	}
	return m
}

// GroupDisabledKeysMap maps index for each disabled record (官方 groupDisabledKeysMap).
func GroupDisabledKeysMap(items []KeyDisabled) map[string]int {
	m := map[string]int{}
	for i, it := range items {
		if it.Disabled {
			m[it.Key] = i
		}
	}
	return m
}

// EaseInOutCubic ports 官方 easings.easeInOutCubic（t: 当前, b: 起点,
// c: 变化量, d: 总时长）.
func EaseInOutCubic(t, b, c, d float64) float64 {
	if d == 0 {
		return b
	}
	cc := c - b
	t /= d / 2
	if t < 1 {
		return (cc/2)*t*t*t + b
	}
	t -= 2
	return (cc/2)*(t*t*t+2) + b
}