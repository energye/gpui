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
	"errors"
	"testing"
	"time"

	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// TestResolveForm_OfficialGeometry pins prepareComponentToken 度量
// （labelHeight=controlHeight=32、itemMarginBottom=marginLG=24、
// colon 前 2 后 8、vertical label 底距 paddingXS=8、错误距 marginXXS=4、错误 12px）。
func TestResolveForm_OfficialGeometry(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveForm(seed, DefaultFormProps())
	if r.LabelHeight != seed.ControlHeight {
		t.Fatalf("label height = %v, want controlHeight %v", r.LabelHeight, seed.ControlHeight)
	}
	if r.ItemMarginBottom != seed.MarginLG || r.ItemMarginBottom != 24 {
		t.Fatalf("item margin = %v, want marginLG 24", r.ItemMarginBottom)
	}
	if r.ColonMarginStart != 2 || r.ColonMarginEnd != 8 {
		t.Fatalf("colon margins = %v/%v, want 2/8", r.ColonMarginStart, r.ColonMarginEnd)
	}
	if r.VerticalLabelGap != 8 {
		t.Fatalf("vertical label gap = %v, want paddingXS 8", r.VerticalLabelGap)
	}
	if r.HelperGap != 4 || r.ErrorFontSize != seed.FontSizeSM {
		t.Fatalf("error gap/size = %v/%v, want 4/%v", r.HelperGap, r.ErrorFontSize, seed.FontSizeSM)
	}
	if r.LabelColSpan != 8 || r.WrapperColSpan != 16 {
		t.Fatalf("default cols = %v/%v, want 8/16", r.LabelColSpan, r.WrapperColSpan)
	}
	small := ResolveForm(seed, FormProps{Size: "small"})
	if small.ControlHeight != seed.ControlHeightSM {
		t.Fatalf("small control height = %v, want %v", small.ControlHeight, seed.ControlHeightSM)
	}
}

// TestValidateFormRules covers required/type/range/pattern/enum/whitespace/
// validator/warningOnly/validateFirst + 默认中文文案。
func TestValidateFormRules(t *testing.T) {
	msgs := DefaultFormValidateMessages()
	min2, max5 := 2.0, 5.0

	if errs, _, _ := validateFormRules("Name", "", []FormRule{{Required: true}}, nil, false, msgs); len(errs) != 1 || !contains(errs[0], "必选字段") {
		t.Fatalf("required errors = %v", errs)
	}
	if errs, _, _ := validateFormRules("Mail", "a@b", []FormRule{{Type: "email"}}, nil, false, msgs); len(errs) != 1 || !contains(errs[0], "email") {
		t.Fatalf("email errors = %v", errs)
	}
	if errs, _, _ := validateFormRules("Age", 1.0, []FormRule{{Type: "number", Min: &min2}}, nil, false, msgs); len(errs) != 1 || !contains(errs[0], "不能小于 2") {
		t.Fatalf("number min errors = %v", errs)
	}
	if errs, _, _ := validateFormRules("Nick", "a", []FormRule{{Min: &min2}}, nil, false, msgs); len(errs) != 1 || !contains(errs[0], "至少 2 个字符") {
		t.Fatalf("string min errors = %v", errs)
	}
	if errs, _, _ := validateFormRules("Range", 9.0, []FormRule{{Type: "number", Min: &min2, Max: &max5}}, nil, false, msgs); len(errs) != 1 || !contains(errs[0], "必须在 2 到 5 之间") {
		t.Fatalf("number range errors = %v", errs)
	}
	if errs, _, _ := validateFormRules("Code", "abc", []FormRule{{Pattern: "^[0-9]+$"}}, nil, false, msgs); len(errs) != 1 || !contains(errs[0], "模式") {
		t.Fatalf("pattern errors = %v", errs)
	}
	if errs, _, _ := validateFormRules("Color", "green", []FormRule{{Enum: []string{"red", "blue"}}}, nil, false, msgs); len(errs) != 1 || !contains(errs[0], "red,blue") {
		t.Fatalf("enum errors = %v", errs)
	}
	if errs, _, _ := validateFormRules("Blank", "   ", []FormRule{{Whitespace: true}}, nil, false, msgs); len(errs) != 1 || !contains(errs[0], "空白") {
		t.Fatalf("whitespace errors = %v", errs)
	}
	verr := errors.New("自定义失败")
	if errs, _, _ := validateFormRules("X", "v", []FormRule{{Validator: func(any, map[string]any) error { return verr }}}, nil, false, msgs); len(errs) != 1 || errs[0] != "自定义失败" {
		t.Fatalf("validator errors = %v", errs)
	}
	errs, warns, _ := validateFormRules("W", "", []FormRule{{Required: true, WarningOnly: true}}, nil, false, msgs)
	if len(errs) != 0 || len(warns) != 1 {
		t.Fatalf("warningOnly = %v/%v, want 0 errors 1 warning", errs, warns)
	}
	if errs, _, _ := validateFormRules("F", "", []FormRule{{Required: true}, {Min: &min2}}, nil, true, msgs); len(errs) != 1 {
		t.Fatalf("validateFirst errors = %v", errs)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// TestFormModel_ValuesValidateReset covers initial values, nested paths,
// validate/reset and field state flags.
func TestFormModel_ValuesValidateReset(t *testing.T) {
	inst := &FormInstance{}
	page := Form(FormProps{
		Controller:    inst,
		InitialValues: map[string]any{"user": map[string]any{"name": "Ann"}},
		Children: func(f *FormInstance) []Widget {
			return []Widget{
				FormItem(FormItemProps{Form: f, Name: []string{"user", "name"}, Label: "Name",
					Rules: []FormRule{{Required: true, Min: lo(2)}}}),
				FormItem(FormItemProps{Form: f, Name: []string{"age"}, Label: "Age",
					Rules: []FormRule{{Type: "number", Min: lo(18)}}}),
			}
		},
	})
	root, release := HeadlessTree(page, 900, 800)
	defer release()
	if root == nil {
		t.Fatal("nil tree")
	}
	if got := inst.GetFieldValue([]string{"user", "name"}); got != "Ann" {
		t.Fatalf("initial value = %v, want Ann", got)
	}
	inst.SetFieldValue([]string{"age"}, 12.0)
	values, errs, ok := inst.ValidateFields()
	if ok || len(errs) != 1 {
		t.Fatalf("validate = ok:%v errs:%v", ok, errs)
	}
	age := values["age"]
	if n, _ := formNumber(age); n != 12 {
		t.Fatalf("nested values age = %v", values)
	}
	inst.SetFieldValue([]string{"age"}, 20.0)
	if _, errs, ok := inst.ValidateFields(); !ok || len(errs) != 0 {
		t.Fatalf("after fix validate = %v %v", ok, errs)
	}
	inst.ResetFields()
	if got := inst.GetFieldValue([]string{"age"}); got != nil {
		t.Fatalf("reset age = %v, want nil", got)
	}
	if got := inst.GetFieldError([]string{"age"}); len(got) != 0 {
		t.Fatalf("reset errors = %v", got)
	}
}

func lo(f float64) *float64 { v := f; return &v }

// TestFormModel_ListRemap covers structural remap of nested list values.
func TestFormModel_ListRemap(t *testing.T) {
	m := newFormModel()
	m.values[formPathKey([]string{"users"})] = []any{"a", "b", "c"}
	m.values[formPathKey([]string{"users", "0", "name"})] = "A"
	m.values[formPathKey([]string{"users", "1", "name"})] = "B"
	m.values[formPathKey([]string{"users", "2", "name"})] = "C"
	arr, _ := m.values[formPathKey([]string{"users"})].([]any)
	newArr := []any{arr[0], arr[2]}
	m.formRemapList(formPathKey([]string{"users"}), newArr, map[int]int{0: 0, 1: -1, 2: 1})
	if got := m.values[formPathKey([]string{"users", "1", "name"})]; got != "C" {
		t.Fatalf("remapped user[1] = %v, want C", got)
	}
	if _, ok := m.values[formPathKey([]string{"users", "2", "name"})]; ok {
		t.Fatal("stale user[2] kept")
	}
}

// TestFormItem_HorizontalLayout checks labelCol/wrapperCol widths + item bottom.
func TestFormItem_HorizontalLayout(t *testing.T) {
	page := SizedBox(600, 0, Form(FormProps{
		Width: 600,
		Children: func(f *FormInstance) []Widget {
			return []Widget{TrackedRect("item#0", FormItem(FormItemProps{
				Form: f, Name: []string{"nick"}, Label: "Nickname",
				Children: func(FormFieldState) Widget { return SizedBox(10, 10, nil) },
			}))}
		},
	}))
	root, release := HeadlessTree(page, 900, 800)
	defer release()
	rects := TrackedRects(root)
	r, ok := rects["item#0"]
	if !ok {
		t.Fatalf("item rect missing: %v", rects)
	}
	w := r.Max.X - r.Min.X
	if w < 580 || w > 620 {
		t.Fatalf("item width = %v, want ≈600", w)
	}
	// 32 label height + 24 bottom margin（feedback 空）。
	h := r.Max.Y - r.Min.Y
	if h < 55 || h > 60 {
		t.Fatalf("item height = %v, want ≈56", h)
	}
}

var _ = rendering.Size{}
// 异步校验：validating 态进入，done 回调返回后回写错误并退出 validating。
func TestFormAsyncValidator(t *testing.T) {
	m := newFormModel()
	e := &formFieldEntry{
		name: []string{"a"}, key: "a", label: "A",
		rules: []FormRule{{AsyncValidator: func(_ any, _ map[string]any, done func(error)) {
			done(errors.New("async 失败")) // 同步完成（异步回写仍走 validating→done 通道）
		}}},
	}
	m.fields["a"] = e
	m.order = []string{"a"}
	m.wake = func() {}
	m.validateEntry(e)
	if !e.validating {
		t.Fatal("async must enter validating state")
	}
	deadline := time.Now().Add(2 * time.Second)
	for e.validating && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if e.validating {
		t.Fatal("async must clear validating after done")
	}
	if len(e.errors) != 1 || !contains(e.errors[0], "async 失败") {
		t.Fatalf("async errors = %v", e.errors)
	}
}

// validateDebounce：字段变更后校验延迟触发（到期前不校验，到期后校验）。
func TestFormValidateDebounce(t *testing.T) {
	m := newFormModel()
	m.debounceMs = 40
	m.wake = func() {}
	e := &formFieldEntry{name: []string{"a"}, key: "a", label: "A",
		rules: []FormRule{{Required: true}}}
	e.trigger = "onChange"
	m.fields["a"] = e
	m.order = []string{"a"}
	m.setFieldValue([]string{"a"}, "", false)
	if len(e.errors) != 0 {
		t.Fatal("debounce must delay validation")
	}
	deadline := time.Now().Add(2 * time.Second)
	for len(e.errors) == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if len(e.errors) != 1 {
		t.Fatalf("debounce should validate after delay, errors = %v", e.errors)
	}
}

// Form.Provider 栈：push/pop 与 currentFormProvider 语义。
func TestFormProviderStack(t *testing.T) {
	if currentFormProvider() != nil {
		t.Fatal("empty stack must be nil")
	}
	r := &formProviderReg{onChange: func(FormProviderInfo) {}}
	pushFormProvider(r)
	if currentFormProvider() != r {
		t.Fatal("pushed reg must be current")
	}
	popFormProvider()
	if currentFormProvider() != nil {
		t.Fatal("pop must clear")
	}
}
