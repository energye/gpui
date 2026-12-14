//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

import "testing"

func TestFormRuleDefaultField(t *testing.T) {
	ten := 10.0
	rules := []FormRule{{Type: "array", DefaultField: &FormRule{Type: "number", Min: &ten, Message: "LESS_THAN_10"}}}
	msgs := DefaultFormValidateMessages()
	if errs, _, _ := validateFormRules("items", []any{12.0}, rules, nil, true, msgs); len(errs) != 0 {
		t.Fatalf("valid array errors = %v", errs)
	}
	errs, _, _ := validateFormRules("items", []any{12.0, 5.0}, rules, nil, true, msgs)
	if len(errs) != 1 || errs[0] != "LESS_THAN_10" {
		t.Fatalf("defaultField errors = %v", errs)
	}
	if errs, _, _ := validateFormRules("items", []string{"x", "y"}, rules, nil, true, msgs); len(errs) != 1 {
		t.Fatalf("[]string defaultField errors = %v", errs)
	}
}
