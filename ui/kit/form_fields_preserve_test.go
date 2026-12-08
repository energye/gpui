//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

import "testing"

func TestFormFieldsControlled(t *testing.T) {
	inst := &FormInstance{m: newFormModel()}
	inst.m.values = map[string]any{}
	inst.m.controlledFields = map[string]FormFieldData{
		formPathKey([]string{"user"}): {
			Name: []string{"user"}, Value: "Ant", ValueSet: true,
			Touched: true, Errors: []string{"required"},
		},
	}
	inst.register(FormItemProps{Form: inst, Name: []string{"user"}})
	e := inst.m.fields[formPathKey([]string{"user"})]
	if e == nil || e.touched != true || len(e.errors) != 1 || inst.GetFieldValue([]string{"user"}) != "Ant" {
		t.Fatalf("controlled entry = %+v value=%v", e, inst.GetFieldValue([]string{"user"}))
	}
}

func TestFormPreserveRegisteredVsAll(t *testing.T) {
	inst := &FormInstance{m: newFormModel()}
	inst.m.values = map[string]any{
		formPathKey([]string{"user"}):  "Ant",
		formPathKey([]string{"extra"}): "keep",
	}
	inst.m.order = []string{formPathKey([]string{"user"})}
	if _, ok := inst.GetFieldsValue()["extra"]; ok {
		t.Fatal("GetFieldsValue must exclude unregistered preserve")
	}
	if v, ok := inst.GetFieldsValuePreserve()["extra"]; !ok || v != "keep" {
		t.Fatalf("preserve all = %v", inst.GetFieldsValuePreserve())
	}
}

func TestFormItemPreserveOverridesForm(t *testing.T) {
	inst := &FormInstance{m: newFormModel()}
	inst.m.values = map[string]any{}
	inst.m.preserve = true
	off := false
	inst.register(FormItemProps{Form: inst, Name: []string{"user"}, Preserve: &off})
	delete(inst.m.values, formPathKey([]string{"user"}))
	inst.unregister([]string{"user"})
	// item preserve=false overrides form default true → value removed path
	if _, ok := inst.m.values[formPathKey([]string{"user"})]; ok {
		t.Fatal("item preserve=false must drop the value on unmount")
	}
	on := true
	inst.register(FormItemProps{Form: inst, Name: []string{"user"}, Preserve: &on})
	inst.SetFieldValueSilent([]string{"user"}, "keep")
	inst.unregister([]string{"user"})
	if _, ok := inst.m.values[formPathKey([]string{"user"})]; !ok {
		t.Fatal("item preserve=true must keep the value on unmount")
	}
}

func TestFormOnFieldsChangeFlatData(t *testing.T) {
	inst := &FormInstance{m: newFormModel()}
	inst.m.values = map[string]any{}
	var all, changed []FormFieldData
	inst.m.onFields = func(c []FormFieldData, a []FormFieldData) { changed, all = c, a }
	inst.m.preserve = true
	inst.register(FormItemProps{Form: inst, Name: []string{"user"}})
	inst.SetFieldValue([]string{"user"}, "Ant")
	if len(all) != 1 || len(changed) != 1 || changed[0].Name[0] != "user" || changed[0].Value != "Ant" {
		t.Fatalf("fields = changed %v all %v", changed, all)
	}
}
