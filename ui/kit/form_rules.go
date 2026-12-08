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

// DefaultFormValidateMessages mirrors antd zh_CN Form.validateMessages.
func DefaultFormValidateMessages() FormValidateMessages {
	return FormValidateMessages{
		Required:    "'${name}' 是必选字段",
		Enum:        "'${name}' 必须是 [${enum}] 中的一个",
		Whitespace:  "'${name}' 不能为空白字符",
		TypeString:  "'${name}' 不是有效的 ${type}",
		TypeNumber:  "'${name}' 不是有效的 ${type}",
		TypeInteger: "'${name}' 不是有效的 ${type}",
		TypeBoolean: "'${name}' 不是有效的 ${type}",
		TypeArray:   "'${name}' 不是有效的 ${type}",
		TypeEmail:   "'${name}' 不是有效的 ${type}",
		TypeURL:     "'${name}' 不是有效的 ${type}",
		StringLen:   "'${name}' 长度必须为 ${len}",
		StringMin:   "'${name}' 至少 ${min} 个字符",
		StringMax:   "'${name}' 至多 ${max} 个字符",
		StringRange: "'${name}' 长度必须在 ${min} 到 ${max} 个字符之间",
		NumberLen:   "'${name}' 必须等于 ${len}",
		NumberMin:   "'${name}' 不能小于 ${min}",
		NumberMax:   "'${name}' 不能大于 ${max}",
		NumberRange: "'${name}' 必须在 ${min} 到 ${max} 之间",
		ArrayLen:    "'${name}' 长度必须为 ${len}",
		ArrayMin:    "'${name}' 至少 ${min} 项",
		ArrayMax:    "'${name}' 至多 ${max} 项",
		ArrayRange:  "'${name}' 项数必须在 ${min} 到 ${max} 之间",
		Pattern:     "'${name}' 与模式 ${pattern} 不匹配",
	}
}

// DefaultFormValidateMessagesEn mirrors antd en_US Form.validateMessages.
func DefaultFormValidateMessagesEn() FormValidateMessages {
	return FormValidateMessages{
		Required:    "'${name}' is required",
		Enum:        "'${name}' must be one of [${enum}]",
		Whitespace:  "'${name}' cannot be empty",
		TypeString:  "'${name}' is not a valid ${type}",
		TypeNumber:  "'${name}' is not a valid ${type}",
		TypeInteger: "'${name}' is not a valid ${type}",
		TypeBoolean: "'${name}' is not a valid ${type}",
		TypeArray:   "'${name}' is not a valid ${type}",
		TypeEmail:   "'${name}' is not a valid ${type}",
		TypeURL:     "'${name}' is not a valid ${type}",
		StringLen:   "'${name}' must be exactly ${len} characters",
		StringMin:   "'${name}' must be at least ${min} characters",
		StringMax:   "'${name}' cannot be longer than ${max} characters",
		StringRange: "'${name}' must be between ${min} and ${max} characters",
		NumberLen:   "'${name}' must be exactly ${len}",
		NumberMin:   "'${name}' cannot be less than ${min}",
		NumberMax:   "'${name}' cannot be greater than ${max}",
		NumberRange: "'${name}' must be between ${min} and ${max}",
		ArrayLen:    "'${name}' must be exactly ${len} items",
		ArrayMin:    "'${name}' must be at least ${min} items",
		ArrayMax:    "'${name}' cannot be more than ${max} items",
		ArrayRange:  "'${name}' must be between ${min} and ${max} items",
		Pattern:     "'${name}' does not match pattern ${pattern}",
	}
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