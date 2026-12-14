//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode/utf8"
)

// form_rules.go — 校验规则执行 + 默认中文文案（官方 validateMessages 镜像）。

// DefaultFormValidateMessages returns the antd zh_CN Form.validateMessages
// copy (official builtin language pack).
func DefaultFormValidateMessages() FormValidateMessages {
	return FormValidateMessagesForLocale("zh-CN")
}

// DefaultFormValidateMessagesEn returns the antd en_US copy.
func DefaultFormValidateMessagesEn() FormValidateMessages {
	return FormValidateMessagesForLocale("en-US")
}

// FormValidateMessagesForLocale reads the official Form.validateMessages tree
// from the builtin locale packs, mapping antd's nested keys
// (types.string/string.len/…) onto FormValidateMessages fields and `${label}`
// onto the kit's `${name}` placeholder. Missing keys fall back zh-CN.
func FormValidateMessagesForLocale(lang string) FormValidateMessages {
	read := func(key string) string {
		k := "Form.defaultValidateMessages." + key
		v := LocaleText(lang, k)
		if v == k {
			return ""
		}
		return strings.ReplaceAll(v, "${label}", "${name}")
	}
	pick := func(keys ...string) string {
		for _, key := range keys {
			if v := read(key); v != "" {
				return v
			}
		}
		return ""
	}
	m := FormValidateMessages{
		Required:    pick("required"),
		Enum:        pick("enum"),
		Whitespace:  pick("whitespace"),
		TypeString:  pick("types.string"),
		TypeNumber:  pick("types.number"),
		TypeInteger: pick("types.integer"),
		TypeBoolean: pick("types.boolean"),
		TypeArray:   pick("types.array"),
		TypeEmail:   pick("types.email"),
		TypeURL:     pick("types.url"),
		StringLen:   pick("string.len"),
		StringMin:   pick("string.min"),
		StringMax:   pick("string.max"),
		StringRange: pick("string.range"),
		NumberLen:   pick("number.len"),
		NumberMin:   pick("number.min"),
		NumberMax:   pick("number.max"),
		NumberRange: pick("number.range"),
		ArrayLen:    pick("array.len"),
		ArrayMin:    pick("array.min"),
		ArrayMax:    pick("array.max"),
		ArrayRange:  pick("array.range"),
		Pattern:     pick("pattern.mismatch"),
	}
	fallback := FormValidateMessages{
		Required:    "请输入${name}",
		Enum:        "${name}必须是其中一个[${enum}]",
		Whitespace:  "${name}不能为空字符",
		TypeString:  "${name}不是一个有效的${type}",
		TypeNumber:  "${name}不是一个有效的${type}",
		TypeInteger: "${name}不是一个有效的${type}",
		TypeBoolean: "${name}不是一个有效的${type}",
		TypeArray:   "${name}不是一个有效的${type}",
		TypeEmail:   "${name}不是一个有效的${type}",
		TypeURL:     "${name}不是一个有效的${type}",
		StringLen:   "${name}须为${len}个字符",
		StringMin:   "${name}最少${min}个字符",
		StringMax:   "${name}最多${max}个字符",
		StringRange: "${name}须在${min}-${max}字符之间",
		NumberLen:   "${name}必须等于${len}",
		NumberMin:   "${name}最小值为${min}",
		NumberMax:   "${name}最大值为${max}",
		NumberRange: "${name}须在${min}-${max}之间",
		ArrayLen:    "须为${len}个${name}",
		ArrayMin:    "最少${min}个${name}",
		ArrayMax:    "最多${max}个${name}",
		ArrayRange:  "${name}数量须在${min}-${max}之间",
		Pattern:     "${name}与模式不匹配${pattern}",
	}
	overlay := func(p *string, v string) {
		if *p == "" {
			*p = v
		}
	}
	overlay(&m.Required, fallback.Required)
	overlay(&m.Enum, fallback.Enum)
	overlay(&m.Whitespace, fallback.Whitespace)
	overlay(&m.TypeString, fallback.TypeString)
	overlay(&m.TypeNumber, fallback.TypeNumber)
	overlay(&m.TypeInteger, fallback.TypeInteger)
	overlay(&m.TypeBoolean, fallback.TypeBoolean)
	overlay(&m.TypeArray, fallback.TypeArray)
	overlay(&m.TypeEmail, fallback.TypeEmail)
	overlay(&m.TypeURL, fallback.TypeURL)
	overlay(&m.StringLen, fallback.StringLen)
	overlay(&m.StringMin, fallback.StringMin)
	overlay(&m.StringMax, fallback.StringMax)
	overlay(&m.StringRange, fallback.StringRange)
	overlay(&m.NumberLen, fallback.NumberLen)
	overlay(&m.NumberMin, fallback.NumberMin)
	overlay(&m.NumberMax, fallback.NumberMax)
	overlay(&m.NumberRange, fallback.NumberRange)
	overlay(&m.ArrayLen, fallback.ArrayLen)
	overlay(&m.ArrayMin, fallback.ArrayMin)
	overlay(&m.ArrayMax, fallback.ArrayMax)
	overlay(&m.ArrayRange, fallback.ArrayRange)
	overlay(&m.Pattern, fallback.Pattern)
	return m
}

var (
	formEmailRE = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	formURLRE   = regexp.MustCompile(`^(https?|ftp)://[^\s/$.?#].[^\s]*$`)
)

func formIsEmpty(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return x == ""
	case []any:
		return len(x) == 0
	case []string:
		return len(x) == 0
	case map[string]any:
		return len(x) == 0
	}
	return false
}

func formTemplate(tpl, label string, vars map[string]string) string {
	out := strings.ReplaceAll(tpl, "${name}", label)
	for k, v := range vars {
		out = strings.ReplaceAll(out, "${"+k+"}", v)
	}
	return out
}

func formTypeName(t string) string {
	switch t {
	case "string":
		return "string"
	case "number":
		return "number"
	case "integer":
		return "integer"
	case "boolean":
		return "boolean"
	case "array":
		return "array"
	case "email":
		return "email"
	case "url":
		return "url"
	}
	return t
}

func formLen(v any) (int, bool) {
	switch x := v.(type) {
	case string:
		return utf8.RuneCountInString(x), true
	case []any:
		return len(x), true
	case []string:
		return len(x), true
	}
	return 0, false
}

func formNumber(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case int32:
		return float64(x), true
	}
	return 0, false
}

func formHasRequired(rules []FormRule) bool {
	for _, r := range rules {
		if r.Required {
			return true
		}
	}
	return false
}

// validateFormRules runs the rules in order. first=true stops at the first
// failed rule (Form.Item validateFirst); warnings never block. Async
// validators are collected into asyncFn（返回首个异步错误，nil=通过）；
// 异步校验由调用方驱动 done 回调。
func validateFormRules(label string, value any, rules []FormRule, values map[string]any,
	first bool, msgs FormValidateMessages) (errors, warnings []string, asyncFn func() error) {
	// 空值：只有 required/whitespace/validator 规则参与（官方 async-validator 语义）。
	empty := formIsEmpty(value)
	var asyncRules []FormRule
	for _, r := range rules {
		if empty && !r.Required && r.Validator == nil && r.AsyncValidator == nil {
			continue
		}
		if r.AsyncValidator != nil {
			asyncRules = append(asyncRules, r)
		}
		msg := ""
		switch {
		case r.Required && (empty || (r.Whitespace && isBlankString(value))):
			if r.Whitespace && !empty && isBlankString(value) {
				msg = r.Message
				if msg == "" {
					msg = formTemplate(msgs.Whitespace, label, nil)
				}
			} else {
				msg = r.Message
				if msg == "" {
					msg = formTemplate(msgs.Required, label, nil)
				}
			}
		case r.Whitespace && isBlankString(value):
			msg = r.Message
			if msg == "" {
				msg = formTemplate(msgs.Whitespace, label, nil)
			}
		case r.Type != "" && !formTypeOK(r.Type, value):
			msg = r.Message
			if msg == "" {
				msg = formTemplate(formTypeMessage(r.Type, msgs), label, map[string]string{"type": formTypeName(r.Type)})
			}
		case r.Enum != nil && !formEnumOK(r.Enum, value):
			msg = r.Message
			if msg == "" {
				msg = formTemplate(msgs.Enum, label, map[string]string{"enum": strings.Join(r.Enum, ",")})
			}
		case r.Len > 0 && !formLenOK(value, r.Len):
			msg = r.Message
			if msg == "" {
				msg = formLenMessage(value, r, msgs, label)
			}
		case (r.Min != nil || r.Max != nil) && !formRangeOK(value, r.Min, r.Max):
			msg = r.Message
			if msg == "" {
				msg = formRangeMessage(value, r, msgs, label)
			}
		case r.Pattern != "" && !formPatternOK(r.Pattern, value):
			msg = r.Message
			if msg == "" {
				msg = formTemplate(msgs.Pattern, label, map[string]string{"pattern": r.Pattern})
			}
		}
		var verr error
		if r.Validator != nil {
			verr = r.Validator(value, values)
			if verr != nil && msg == "" {
				msg = verr.Error()
			}
		}
		if msg == "" && r.DefaultField != nil && r.Type == "array" {
			for _, item := range formAnySlice(value) {
				es, ws, _ := validateFormRules(label, item, []FormRule{*r.DefaultField}, values, true, msgs)
				warnings = append(warnings, ws...)
				if len(es) > 0 {
					msg = es[0]
					break
				}
			}
		}
		if msg != "" && len(r.MessageVariables) > 0 {
			for k, v := range r.MessageVariables {
				msg = strings.ReplaceAll(msg, "${"+k+"}", v)
			}
		}
		if msg == "" {
			continue
		}
		if r.WarningOnly {
			warnings = append(warnings, msg)
			continue
		}
		errors = append(errors, msg)
		if first {
			break
		}
	}
	// 异步校验器：按序执行，首个错误即返回（与同步 first 语义一致）。
	if len(asyncRules) > 0 {
		asyncFn = func() error {
			for _, r := range asyncRules {
				var err error
				done := make(chan error, 1)
				r.AsyncValidator(value, values, func(e error) { done <- e })
				err = <-done
				if err != nil {
					if msg := r.Message; msg != "" {
						return fmt.Errorf("%s", msg)
					}
					return err
				}
			}
			return nil
		}
	}
	return errors, warnings, asyncFn
}

func formAnySlice(v any) []any {
	switch arr := v.(type) {
	case []any:
		return arr
	case []string:
		out := make([]any, len(arr))
		for i, x := range arr {
			out[i] = x
		}
		return out
	}
	return nil
}

func isBlankString(v any) bool {
	s, ok := v.(string)
	if !ok {
		return false
	}
	return strings.TrimSpace(s) == ""
}

func formTypeOK(t string, v any) bool {
	switch t {
	case "string":
		_, ok := v.(string)
		return ok
	case "number":
		_, ok := formNumber(v)
		return ok
	case "integer":
		n, ok := formNumber(v)
		return ok && math.Trunc(n) == n
	case "boolean":
		_, ok := v.(bool)
		return ok
	case "array":
		switch v.(type) {
		case []any, []string:
			return true
		}
		return false
	case "email":
		s, ok := v.(string)
		return ok && formEmailRE.MatchString(s)
	case "url":
		s, ok := v.(string)
		return ok && formURLRE.MatchString(s)
	}
	return true
}

func formTypeMessage(t string, msgs FormValidateMessages) string {
	switch t {
	case "string":
		return msgs.TypeString
	case "number":
		return msgs.TypeNumber
	case "integer":
		return msgs.TypeInteger
	case "boolean":
		return msgs.TypeBoolean
	case "array":
		return msgs.TypeArray
	case "email":
		return msgs.TypeEmail
	case "url":
		return msgs.TypeURL
	}
	return msgs.TypeString
}

func formEnumOK(enum []string, v any) bool {
	s, ok := v.(string)
	if !ok {
		return false
	}
	for _, e := range enum {
		if e == s {
			return true
		}
	}
	return false
}

func formLenOK(v any, want int) bool {
	if n, ok := formLen(v); ok {
		return n == want
	}
	if n, ok := formNumber(v); ok {
		return n == float64(want)
	}
	return false
}

func formRangeOK(v any, min, max *float64) bool {
	if n, ok := formNumber(v); ok {
		if min != nil && n < *min {
			return false
		}
		if max != nil && n > *max {
			return false
		}
		return true
	}
	if n, ok := formLen(v); ok {
		if min != nil && float64(n) < *min {
			return false
		}
		if max != nil && float64(n) > *max {
			return false
		}
		return true
	}
	// 无长度/数值语义：有 min/max 即不满足。
	return min == nil && max == nil
}

func formLenMessage(v any, r FormRule, msgs FormValidateMessages, label string) string {
	vars := map[string]string{"len": fmt.Sprint(r.Len)}
	switch v.(type) {
	case string:
		return formTemplate(msgs.StringLen, label, vars)
	case []any, []string:
		return formTemplate(msgs.ArrayLen, label, vars)
	}
	return formTemplate(msgs.NumberLen, label, vars)
}

func formRangeMessage(v any, r FormRule, msgs FormValidateMessages, label string) string {
	vars := map[string]string{}
	if r.Min != nil {
		vars["min"] = fmt.Sprint(*r.Min)
	}
	if r.Max != nil {
		vars["max"] = fmt.Sprint(*r.Max)
	}
	isRange := r.Min != nil && r.Max != nil
	switch v.(type) {
	case string:
		if isRange {
			return formTemplate(msgs.StringRange, label, vars)
		}
		if r.Min != nil {
			return formTemplate(msgs.StringMin, label, vars)
		}
		return formTemplate(msgs.StringMax, label, vars)
	case []any, []string:
		if isRange {
			return formTemplate(msgs.ArrayRange, label, vars)
		}
		if r.Min != nil {
			return formTemplate(msgs.ArrayMin, label, vars)
		}
		return formTemplate(msgs.ArrayMax, label, vars)
	}
	if isRange {
		return formTemplate(msgs.NumberRange, label, vars)
	}
	if r.Min != nil {
		return formTemplate(msgs.NumberMin, label, vars)
	}
	return formTemplate(msgs.NumberMax, label, vars)
}

func formPatternOK(pattern string, v any) bool {
	s, ok := v.(string)
	if !ok {
		return true
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return true
	}
	return re.MatchString(s)
}
