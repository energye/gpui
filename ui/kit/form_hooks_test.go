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

func TestFormValidateStatusAndMessageVariables(t *testing.T) {
	st := FormFieldState{ValidateStatus: "success"}
	if st.Status() != "success" || formFeedbackStatus(st) != "success" {
		t.Fatalf("forced status = %q", st.Status())
	}
	one := 1.0
	rule := FormRule{Min: &one, Message: "need ${min} chars for ${who}", MessageVariables: map[string]string{"min": "3", "who": "name"}}
	errs, _, _ := validateFormRules("field", 0.0, []FormRule{rule}, nil, true, DefaultFormValidateMessages())
	if len(errs) != 1 || errs[0] != "need 3 chars for name" {
		t.Fatalf("messageVariables = %v", errs)
	}
}

func TestFormTriggerCommitValue(t *testing.T) {
	var got any
	st := FormFieldState{Trigger: "onBlur", SetValue: func(v any) { got = v }}
	st.CommitValue("onChange", "a")
	if got != nil {
		t.Fatalf("onChange must not commit when trigger=onBlur")
	}
	st.CommitValue("onBlur", "b")
	if got != "b" {
		t.Fatalf("onBlur commit = %v", got)
	}
}
