//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package theme

// component_tokens.go — 官方 ConfigProvider theme.components 的共享覆盖框架。
// 组件 token 以字符串表（数字/颜色/字符串）挂到 Tokens.Components；
// 各组件 Resolve 通过 ComponentTokenNumber/Color/String 读取并回退官方默认。

import (
	"strconv"
	"strings"
)

// ComponentTokenSet stores component-token overrides by component name then key.
type ComponentTokenSet struct {
	Values map[string]map[string]string
}

// WithComponentTokens returns a Tokens copy with nested component token
// overrides merged over the current set. The original set is not mutated.
func (t Tokens) WithComponentTokens(overrides map[string]map[string]string) Tokens {
	if len(overrides) == 0 {
		return t
	}
	merged := map[string]map[string]string{}
	if t.Components != nil {
		for comp, kv := range t.Components.Values {
			cp := make(map[string]string, len(kv))
			for k, v := range kv {
				cp[k] = v
			}
			merged[comp] = cp
		}
	}
	for comp, kv := range overrides {
		if merged[comp] == nil {
			merged[comp] = map[string]string{}
		}
		for k, v := range kv {
			merged[comp][k] = v
		}
	}
	t.Components = &ComponentTokenSet{Values: merged}
	return t
}

// Lookup returns one component token string (case-sensitive component/key).
func (t Tokens) LookupComponentToken(component, key string) (string, bool) {
	if t.Components == nil || t.Components.Values == nil {
		return "", false
	}
	kv, ok := t.Components.Values[component]
	if !ok {
		return "", false
	}
	v, ok := kv[key]
	return v, ok
}

// ComponentTokenNumber resolves a numeric component token, else def.
func ComponentTokenNumber(t Tokens, component, key string, def float64) float64 {
	v, ok := t.LookupComponentToken(component, key)
	if !ok {
		return def
	}
	n, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
	if err != nil {
		return def
	}
	return n
}

// ComponentTokenColor resolves a CSS color component token, else def.
func ComponentTokenColor(t Tokens, component, key string, def Color) Color {
	v, ok := t.LookupComponentToken(component, key)
	if !ok || strings.TrimSpace(v) == "" {
		return def
	}
	return ParseCSSColor(v)
}

// ComponentTokenString resolves a string component token, else def.
func ComponentTokenString(t Tokens, component, key, def string) string {
	v, ok := t.LookupComponentToken(component, key)
	if !ok {
		return def
	}
	return v
}

// ComponentTokenPadding resolves a CSS padding shorthand component token
// ("8px 12px" / "16px 24px" / single value) into vertical/horizontal px.
func ComponentTokenPadding(t Tokens, component, key string, defV, defH float64) (float64, float64) {
	v, ok := t.LookupComponentToken(component, key)
	if !ok {
		return defV, defH
	}
	fields := strings.Fields(strings.ReplaceAll(strings.TrimSpace(v), ",", " "))
	parse := func(s string) (float64, bool) {
		s = strings.TrimSuffix(strings.TrimSpace(s), "px")
		n, err := strconv.ParseFloat(s, 64)
		return n, err == nil
	}
	switch len(fields) {
	case 1:
		if n, okN := parse(fields[0]); okN {
			return n, n
		}
	case 2:
		v1, ok1 := parse(fields[0])
		v2, ok2 := parse(fields[1])
		if ok1 && ok2 {
			return v1, v2
		}
	}
	return defV, defH
}
