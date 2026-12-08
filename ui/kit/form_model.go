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
	"sort"
	"strconv"
	"strings"
	"time"
)

// form_model.go — Form 数据域/校验状态机 + FormInstance 公开方法。
// 单线程（UI 线程）模型：所有方法由 Build/事件回调调用，wake 触发重组。

const formPathSep = "\x00"

func formPathKey(parts []string) string { return strings.Join(parts, formPathSep) }

func formPathParts(key string) []string {
	if key == "" {
		return nil
	}
	return strings.Split(key, formPathSep)
}

func formPathEqual(a []string, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func formPathPrefix(prefix []string, path []string) bool {
	if len(path) < len(prefix) {
		return false
	}
	for i := range prefix {
		if prefix[i] != path[i] {
			return false
		}
	}
	return true
}

type formFieldEntry struct {
	name          []string
	key           string
	label         string
	rules         []FormRule
	trigger       string
	deps          [][]string
	valueProp     string
	normalize     func(value, prev any) any
	initial       any
	hasInitial    bool
	preserve      bool
	validateFirst bool
	errors        []string
	warnings      []string
	touched       bool
	validating    bool
	order         int
}

type formModel struct {
	fields        map[string]*formFieldEntry
	order         []string
	values        map[string]any
	initial       map[string]any
	resolved      FormResolved
	msgs          FormValidateMessages
	trigger       string
	preserve      bool
	width         float64
	formName      string
	feedbackIcons *FormFeedbackIcons
	wake          func()
	post          func(func()) // 异步校验完成回调的 UI 线程投递（SetState 须在 UI 线程）
	debounceMs    int
	debounceTimer *time.Timer
	mounted       bool
	regSeq        int64
	onValues      func(changedValues, allValues map[string]any)
	onFields      func(changed []FormFieldData, all []FormFieldData)
	onFinish      func(values map[string]any)
	onFail        func(values map[string]any, errors []FormFieldError)
	// scroll-to-first-error（官方 scrollToFirstError）.
	scrollToFirstError bool
	window             *Window
	rootID             string
	scrollTicker       *formScrollTicker
	scrollCount        int
	controlledFields   map[string]FormFieldData
	controlledSig      string
}

// FormInstance is the form handle（外部通过 FormProps.Controller 或
// Form.Children builder 获得）。
type FormInstance struct {
	m *formModel
}

func newFormModel() *formModel {
	return &formModel{
		fields:   map[string]*formFieldEntry{},
		values:   map[string]any{},
		initial:  map[string]any{},
		msgs:     DefaultFormValidateMessages(),
		trigger:  "onChange",
		preserve: true,
		width:    600,
	}
}

// ---- 值域 ----

// GetFieldValue reads one field value（未注册/未设 = nil）.
func (f *FormInstance) GetFieldValue(name []string) any {
	if f == nil || f.m == nil {
		return nil
	}
	return f.m.values[formPathKey(name)]
}

// GetFieldsValue returns registered fields as a nested map (unregistered
// preserved values are excluded; use GetFieldsValuePreserve for them).
func (f *FormInstance) GetFieldsValue() map[string]any {
	if f == nil || f.m == nil {
		return map[string]any{}
	}
	return formNestValuesKeys(f.m.values, f.m.order)
}

// GetFieldsValuePreserve returns all values including unregistered preserved
// fields (official getFieldsValue(true)).
func (f *FormInstance) GetFieldsValuePreserve() map[string]any {
	if f == nil || f.m == nil {
		return map[string]any{}
	}
	return formNestValues(f.m.values)
}

// SetFields applies a controlled FieldData store (official setFields).
func (f *FormInstance) SetFields(fields []FormFieldData) {
	if f == nil || f.m == nil {
		return
	}
	m := f.m
	if m.controlledFields == nil {
		m.controlledFields = map[string]FormFieldData{}
	}
	names := make([][]string, 0, len(fields))
	for _, fd := range fields {
		key := formPathKey(fd.Name)
		m.controlledFields[key] = fd
		if fd.ValueSet {
			m.values[key] = fd.Value
		}
		if e := m.fields[key]; e != nil {
			e.touched = fd.Touched
			e.validating = fd.Validating
			e.errors = append([]string{}, fd.Errors...)
			e.warnings = append([]string{}, fd.Warnings...)
		}
		names = append(names, append([]string{}, fd.Name...))
	}
	m.notify(names)
	m.wake()
}

// SetFieldValue writes one value（触发 onChange 校验与依赖重验）.
func (f *FormInstance) SetFieldValue(name []string, v any) {
	if f == nil || f.m == nil {
		return
	}
	f.m.setFieldValue(name, v, false)
}

// SetFieldValueSilent writes one value WITHOUT change-triggered validation.
func (f *FormInstance) SetFieldValueSilent(name []string, v any) {
	if f == nil || f.m == nil {
		return
	}
	f.m.setFieldValue(name, v, true)
}

// BlurField marks one field touched and runs its blur trigger.
func (f *FormInstance) BlurField(name []string) {
	if f == nil || f.m == nil {
		return
	}
	f.m.blurField(name)
}

// SetFieldsValue writes many values (nested map; 逐字段触发校验).
func (f *FormInstance) SetFieldsValue(values map[string]any) {
	if f == nil || f.m == nil {
		return
	}
	flat := map[string]any{}
	formFlattenInto(flat, nil, values)
	keys := make([]string, 0, len(flat))
	for k := range flat {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		f.m.setFieldValue(formPathParts(k), flat[k], false)
	}
}

// ResetFields resets values/errors/touched to initial state.
func (f *FormInstance) ResetFields() {
	if f == nil || f.m == nil {
		return
	}
	m := f.m
	m.values = map[string]any{}
	for k, v := range m.initial {
		m.values[k] = v
	}
	for _, e := range m.fields {
		e.errors = nil
		e.warnings = nil
		e.touched = false
		e.validating = false
		if _, ok := m.values[e.key]; !ok {
			if e.hasInitial {
				m.values[e.key] = e.initial
				m.initial[e.key] = e.initial
			}
		}
	}
	m.notify(nil)
}

// GetFieldError returns the current errors of one field.
func (f *FormInstance) GetFieldError(name []string) []string {
	if f == nil || f.m == nil {
		return nil
	}
	if e := f.m.fields[formPathKey(name)]; e != nil {
		return append([]string{}, e.errors...)
	}
	return nil
}

// IsFieldTouched reports whether the field was blurred/changed.
func (f *FormInstance) IsFieldTouched(name []string) bool {
	if f == nil || f.m == nil {
		return false
	}
	if e := f.m.fields[formPathKey(name)]; e != nil {
		return e.touched
	}
	return false
}

// ValidateFields validates every registered field.
func (f *FormInstance) ValidateFields() (values map[string]any, errors []FormFieldError, ok bool) {
	if f == nil || f.m == nil {
		return map[string]any{}, nil, true
	}
	values = f.GetFieldsValue()
	errors = f.m.validateAll()
	return values, errors, len(errors) == 0
}

// ValidateOnly runs validation without touching（官方 validateOnly 语义）.
func (f *FormInstance) ValidateOnly() []FormFieldError {
	if f == nil || f.m == nil {
		return nil
	}
	return f.m.validateAll()
}

// ErrorFields snapshots current field errors WITHOUT validating（事实面）.
func (f *FormInstance) ErrorFields() []FormFieldError {
	if f == nil || f.m == nil {
		return nil
	}
	var out []FormFieldError
	for _, key := range f.m.order {
		e := f.m.fields[key]
		if e == nil || len(e.errors) == 0 {
			continue
		}
		label := e.label
		if label == "" {
			label = strings.Join(e.name, ".")
		}
		out = append(out, FormFieldError{Name: append([]string{}, e.name...), Label: label, Errors: append([]string{}, e.errors...)})
	}
	return out
}

// Submit validates all fields and calls onFinish/onFinishFailed.
func (f *FormInstance) Submit() {
	if f == nil || f.m == nil {
		return
	}
	values, errs, ok := f.ValidateFields()
	if ok {
		if f.m.onFinish != nil {
			f.m.onFinish(values)
		}
		return
	}
	if f.m.scrollToFirstError && len(errs) > 0 {
		first := append([]string{}, errs[0].Name...)
		if f.m.post != nil {
			f.m.post(func() { f.scheduleScrollToField(first) })
		} else {
			f.scheduleScrollToField(first)
		}
	}
	if f.m.onFail != nil {
		f.m.onFail(values, errs)
	}
}

// ---- 字段注册（组件内部） ----

func (f *FormInstance) register(p FormItemProps) *formFieldEntry {
	if f == nil || f.m == nil || len(p.Name) == 0 {
		return nil
	}
	m := f.m
	key := formPathKey(p.Name)
	e := m.fields[key]
	if e == nil {
		e = &formFieldEntry{key: key}
		m.fields[key] = e
		m.order = append(m.order, key)
		e.order = len(m.order)
	}
	e.name = append([]string{}, p.Name...)
	e.label = p.Label
	e.rules = p.Rules
	e.trigger = p.ValidateTrigger
	e.deps = p.Dependencies
	e.valueProp = p.ValuePropName
	e.validateFirst = p.ValidateFirst
	e.normalize = p.Normalize
	if p.Preserve != nil {
		e.preserve = *p.Preserve
	} else {
		e.preserve = m.preserve
	}
	if cd, ok := m.controlledFields[key]; ok {
		if cd.ValueSet {
			m.values[key] = cd.Value
		}
		e.touched = cd.Touched
		e.validating = cd.Validating
		e.errors = append([]string{}, cd.Errors...)
		e.warnings = append([]string{}, cd.Warnings...)
	}
	if p.ValuePropName == "" {
		e.valueProp = "value"
	}
	if e.trigger == "" {
		e.trigger = m.trigger
	}
	if e.trigger == "" {
		e.trigger = "onChange"
	}
	if p.InitialValueSet {
		e.initial = p.InitialValue
		e.hasInitial = true
	}
	// 初始值：item.initialValue > Form.initialValues > 保持现值。
	if _, ok := m.values[key]; !ok {
		if e.hasInitial {
			m.values[key] = e.initial
			m.initial[key] = e.initial
		} else if iv, ok := m.initial[key]; ok {
			m.values[key] = iv
		}
	}
	return e
}

func (f *FormInstance) unregister(name []string) {
	if f == nil || f.m == nil || len(name) == 0 {
		return
	}
	m := f.m
	key := formPathKey(name)
	e := m.fields[key]
	if e == nil {
		return
	}
	delete(m.fields, key)
	for i, k := range m.order {
		if k == key {
			m.order = append(m.order[:i], m.order[i+1:]...)
			break
		}
	}
	if !e.preserve {
		delete(m.values, key)
	}
}

func (m *formModel) setFieldValue(name []string, v any, silent bool) {
	key := formPathKey(name)
	prev := m.values[key]
	e := m.fields[key]
	if e != nil && e.normalize != nil {
		v = e.normalize(v, prev)
	}
	m.values[key] = v
	if !silent {
		if e != nil && formTriggerOn(e.trigger, "onChange") {
			if m.debounceMs > 0 {
				m.scheduleDebouncedValidate(e)
			} else {
				m.validateEntry(e)
			}
		}
		m.validateDependents(name)
		m.notify([][]string{name})
	}
	if m.wake != nil {
		m.wake()
	}
}

// scheduleDebouncedValidate 防抖触发字段校验（官方 validateDebounce）：
// 重置定时器，到期后在 UI 线程重跑本字段与依赖字段校验。
func (m *formModel) scheduleDebouncedValidate(e *formFieldEntry) {
	if m.debounceTimer != nil {
		m.debounceTimer.Stop()
	}
	m.debounceTimer = time.AfterFunc(time.Duration(m.debounceMs)*time.Millisecond, func() {
		run := func() {
			m.validateEntry(e)
			m.validateDependents(e.name)
		}
		if m.post != nil {
			m.post(run)
		} else {
			run()
		}
	})
}

func (m *formModel) blurField(name []string) {
	key := formPathKey(name)
	e := m.fields[key]
	if e == nil {
		return
	}
	e.touched = true
	if formTriggerOn(e.trigger, "onBlur") {
		m.validateEntry(e)
	}
	m.validateDependents(name)
	m.notify([][]string{name})
	if m.wake != nil {
		m.wake()
	}
}

func formTriggerOn(trigger, want string) bool {
	if trigger == want {
		return true
	}
	for _, t := range strings.Split(trigger, ",") {
		if strings.TrimSpace(t) == want {
			return true
		}
	}
	return false
}

func (m *formModel) validateDependents(changed []string) {
	for _, key := range m.order {
		e := m.fields[key]
		if e == nil {
			continue
		}
		for _, dep := range e.deps {
			if formPathEqual(dep, changed) || formPathPrefix(dep, changed) || formPathPrefix(changed, dep) {
				m.validateEntry(e)
				break
			}
		}
	}
}

func (m *formModel) validateEntry(e *formFieldEntry) {
	label := e.label
	if label == "" {
		label = strings.Join(e.name, ".")
	}
	var value any
	if len(e.name) > 0 {
		value = m.values[e.key]
	}
	values := formNestValues(m.values)
	errs, warns, asyncFn := validateFormRules(label, value, e.rules, values, e.validateFirst, m.msgs)
	e.errors = errs
	e.warnings = warns
	if asyncFn != nil {
		// 异步校验：先置 validating 态并重绘（反馈图标），结果返回后回写。
		e.validating = true
		m.wakeNow()
		go func() {
			err := asyncFn()
			if err != nil {
				msg := err.Error()
				found := false
				for _, x := range e.errors {
					if x == msg {
						found = true
						break
					}
				}
				if !found {
					e.errors = append(e.errors, msg)
				}
			}
			e.validating = false
			m.wakePost()
		}()
		return
	}
	e.validating = false
}

// wakeNow 同步唤醒重绘（UI 线程调用）。
func (m *formModel) wakeNow() {
	if m.wake != nil {
		m.wake()
	}
}

// wakePost 异步唤醒：有 post 投递到 UI 线程，否则直接唤醒。
func (m *formModel) wakePost() {
	if m.post != nil {
		m.post(m.wakeNow)
		return
	}
	m.wakeNow()
}

func (m *formModel) validateAll() []FormFieldError {
	var out []FormFieldError
	for _, key := range m.order {
		e := m.fields[key]
		if e == nil {
			continue
		}
		m.validateEntry(e)
		e.touched = true
		if len(e.errors) > 0 {
			label := e.label
			if label == "" {
				label = strings.Join(e.name, ".")
			}
			out = append(out, FormFieldError{Name: append([]string{}, e.name...), Label: label, Errors: append([]string{}, e.errors...)})
		}
	}
	if m.wake != nil {
		m.wake()
	}
	return out
}

func (m *formModel) notify(changedNames [][]string) {
	if changedNames == nil {
		changedNames = make([][]string, 0, len(m.order))
		for _, key := range m.order {
			changedNames = append(changedNames, formPathParts(key))
		}
	}
	if m.onFields != nil {
		all := m.formFieldDataAll()
		changed := m.formFieldData(changedNames)
		m.onFields(changed, all)
	}
	if m.onValues != nil {
		changed := map[string]any{}
		for _, name := range changedNames {
			k := formPathKey(name)
			changed[k] = m.values[k]
		}
		m.onValues(formNestValues(changed), formNestValues(m.values))
	}
}

// formFieldsSignature canonicalizes a controlled FieldData store so props are
// re-applied only when they actually change (a state-local SetFields result is
// not overwritten by a stale parent snapshot).
func formFieldsSignature(fields []FormFieldData) string {
	var b strings.Builder
	for _, fd := range fields {
		b.WriteString(fmt.Sprintf("%v|%v|%v|%v|%v|%v;", fd.Name, fd.ValueSet, fd.Value, fd.Touched, fd.Validating, append(append([]string{}, fd.Errors...), fd.Warnings...)))
	}
	return b.String()
}

// formFieldData snapshots the named fields（official FieldData[]）.
func (m *formModel) formFieldData(names [][]string) []FormFieldData {
	out := make([]FormFieldData, 0, len(names))
	for _, name := range names {
		key := formPathKey(name)
		fd := FormFieldData{Name: append([]string{}, name...), ValueSet: true, Value: m.values[key]}
		if e := m.fields[key]; e != nil {
			fd.Touched, fd.Validating = e.touched, e.validating
			fd.Errors = append([]string{}, e.errors...)
			fd.Warnings = append([]string{}, e.warnings...)
		}
		out = append(out, fd)
	}
	return out
}

// formFieldDataAll snapshots registered fields in order（changedFields 之外的
// allFields 面，含 preserve 未注册值）.
func (m *formModel) formFieldDataAll() []FormFieldData {
	names := make([][]string, 0, len(m.order))
	for _, key := range m.order {
		names = append(names, formPathParts(key))
	}
	out := m.formFieldData(names)
	// append unregistered preserved values (sorted keys).
	var rest []string
	for k := range m.values {
		if _, ok := m.fields[k]; !ok {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	for _, k := range rest {
		out = append(out, FormFieldData{Name: formPathParts(k), ValueSet: true, Value: m.values[k]})
	}
	return out
}

// ---- 值嵌套/扁平工具 ----

func formFlattenInto(dst map[string]any, path []string, v any) {
	switch x := v.(type) {
	case map[string]any:
		for k, cv := range x {
			formFlattenInto(dst, append(append([]string{}, path...), k), cv)
		}
	case []any:
		for i, cv := range x {
			formFlattenInto(dst, append(append([]string{}, path...), strconv.Itoa(i)), cv)
		}
	default:
		if len(path) > 0 {
			dst[formPathKey(path)] = v
		}
	}
}

func formNestValuesKeys(flat map[string]any, keys []string) map[string]any {
	subset := map[string]any{}
	for _, k := range keys {
		if v, ok := flat[k]; ok {
			subset[k] = v
		}
	}
	return formNestValues(subset)
}

func formNestValues(flat map[string]any) map[string]any {
	root := map[string]any{}
	keys := make([]string, 0, len(flat))
	for k := range flat {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		formNestSet(root, formPathParts(k), flat[k])
	}
	return root
}

func formNestSet(root map[string]any, path []string, v any) {
	if len(path) == 0 {
		return
	}
	m := root
	for i := 0; i < len(path); i++ {
		seg := path[i]
		last := i == len(path)-1
		if last {
			m[seg] = v
			return
		}
		nextIdx, nextIsIdx := formIndexSeg(path[i+1])
		if nextIsIdx {
			arr, _ := m[seg].([]any)
			for len(arr) <= nextIdx {
				arr = append(arr, nil)
			}
			if i+2 == len(path) {
				arr[nextIdx] = v
				m[seg] = arr
				return
			}
			child, _ := arr[nextIdx].(map[string]any)
			if child == nil {
				child = map[string]any{}
			}
			arr[nextIdx] = child
			m[seg] = arr
			formNestSet(child, path[i+2:], v)
			return
		}
		child, _ := m[seg].(map[string]any)
		if child == nil {
			child = map[string]any{}
			m[seg] = child
		}
		m = child
	}
}

func formIndexSeg(seg string) (int, bool) {
	n, err := strconv.Atoi(seg)
	if err != nil || n < 0 {
		return 0, false
	}
	return n, true
}

// formRemapList re-keys flat values under a list path after a structural
// change（add/remove/move）：oldToNew 为旧下标→新下标；-1 表示丢弃。
func (m *formModel) formRemapList(listKey string, arr []any, oldToNew map[int]int) {
	prefix := listKey + formPathSep
	newValues := map[string]any{}
	for k, v := range m.values {
		if !strings.HasPrefix(k, prefix) {
			newValues[k] = v
			continue
		}
		rest := strings.TrimPrefix(k, prefix)
		first, tail := rest, ""
		if i := strings.Index(rest, formPathSep); i >= 0 {
			first, tail = rest[:i], rest[i:]
		}
		idx, ok := formIndexSeg(first)
		if !ok {
			newValues[k] = v
			continue
		}
		n, mapped := oldToNew[idx]
		if !mapped || n < 0 {
			continue
		}
		newValues[prefix+strconv.Itoa(n)+tail] = v
	}
	m.values = newValues
	m.values[listKey] = append([]any{}, arr...)
}

// ScrollCount reports how many scroll-to-first-error runs succeeded.
func (f *FormInstance) ScrollCount() int {
	if f == nil || f.m == nil {
		return 0
	}
	return f.m.scrollCount
}

// formFieldAnchor resolves the tracked rect id for one field.
func formFieldAnchor(m *formModel, name []string) string {
	if m == nil || len(name) == 0 {
		return ""
	}
	root := m.rootID
	if root == "" {
		root = "form"
	}
	return root + "#" + formPathKey(name)
}

// scheduleScrollToField arms a frame ticker: scrolling waits one layout so the
// freshly built error rows and field rects are settled.
func (f *FormInstance) scheduleScrollToField(name []string) {
	m := f.m
	if m == nil || m.window == nil {
		return
	}
	if m.scrollTicker != nil {
		m.window.RemoveTicker(m.scrollTicker)
	}
	t := &formScrollTicker{f: f, name: append([]string{}, name...)}
	m.scrollTicker = t
	m.window.AddTicker(t)
	m.window.Invalidate()
}

type formScrollTicker struct {
	f     *FormInstance
	name  []string
	tries int
}

func (t *formScrollTicker) Tick(dt float64) bool {
	if t == nil || t.f == nil || t.f.m == nil || t.f.m.window == nil {
		return false
	}
	t.tries++
	if t.f.ScrollToField(t.name) {
		t.f.m.scrollCount++
		t.f.m.scrollTicker = nil
		return false
	}
	if t.tries >= 4 {
		t.f.m.scrollTicker = nil
		return false
	}
	return true
}
