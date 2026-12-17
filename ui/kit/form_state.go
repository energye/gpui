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

// 实现模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）。

import (
	"strconv"
	"strings"

	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/theme"
)

// form_state.go — Form / Form.Item / Form.List / Form.ErrorList 声明式
// Widget：数据域由 FormInstance 持有，Item builder 显式绑定控件值。

// FormFieldState is the typed binding handed to Form.Item.Children.
type FormFieldState struct {
	Name   []string
	Label  string
	Value  any
	Errors []string
	Warn   []string
	// Touched reports whether the field was changed/blurred (error visibility).
	Touched        bool
	Validating     bool
	Required       bool
	ValidateStatus string
	Trigger        string

	Disabled bool
	Size     string
	Variant  string
	// 输入控件类型化下发（Input 家族直接消费）。
	CtrlSize    InputSize
	CtrlVariant InputVariant
	CtrlStatus  InputStatus
	// WrapperWidth 控件列宽（horizontal/vertical）；inline = 0（控件自有宽）。
	WrapperWidth float64
	// Values 全表单值的嵌套快照（dependencies/shouldUpdate 场景可读）。
	Values map[string]any
	// ValuePropName 官方绑定属性名（value | checked，控件语义标注）。
	ValuePropName string

	SetValue       func(v any)
	SetValueSilent func(v any)
	Blur           func()
}

// StringValue returns the field value as string.
func (s FormFieldState) StringValue() string {
	v, _ := s.Value.(string)
	return v
}

// CommitValue writes v only when event matches the configured Trigger
// （官方 trigger：自定义控件在对应事件上收集值）.
func (s FormFieldState) CommitValue(event string, v any) {
	if event == s.Trigger && s.SetValue != nil {
		s.SetValue(v)
	}
}

// FloatValue returns the field value as float64.
func (s FormFieldState) FloatValue() float64 {
	n, _ := formNumber(s.Value)
	return n
}

// IntValue returns the field value as int.
func (s FormFieldState) IntValue() int { return int(s.FloatValue()) }

// BoolValue returns the field value as bool.
func (s FormFieldState) BoolValue() bool {
	v, _ := s.Value.(bool)
	return v
}

// Status returns the semantic status string（"" / error / warning）.
func (s FormFieldState) Status() string {
	if s.ValidateStatus != "" {
		return s.ValidateStatus
	}
	if len(s.Errors) > 0 {
		return "error"
	}
	if len(s.Warn) > 0 {
		return "warning"
	}
	return ""
}

func formCtrlSize(size string) InputSize {
	switch size {
	case "small":
		return InputSizeSmall
	case "large":
		return InputSizeLarge
	}
	return InputSizeMedium
}

func formCtrlVariant(v string) InputVariant {
	switch v {
	case "filled":
		return InputVariantFilled
	case "borderless":
		return InputVariantBorderless
	case "underlined":
		return InputVariantUnderlined
	}
	return InputVariantOutlined
}

func formCtrlStatus(status string) InputStatus {
	switch status {
	case "error":
		return InputStatusError
	case "warning":
		return InputStatusWarning
	}
	return ""
}

// ---- Form ----

// Form builds one antd Form（联调组件：Item builder 显式绑定输入控件）.
func Form(props FormProps) Widget { return formWidget{props: props} }

type formWidget struct{ props FormProps }

func (w formWidget) CreateState() State { return &formState{props: w.props} }

type formState struct {
	StateBase
	props FormProps
	inst  *FormInstance
	ready bool
}

func (s *formState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(formWidget); ok {
		s.props = w.props
	}
}

// formPropsFromScope fills unset Form props from ConfigProvider scope.
func formPropsFromScope(p FormProps, c ScopeCtx) FormProps {
	if p.Size == "" {
		switch c.Size {
		case ScopeSizeSmall:
			p.Size = "small"
		case ScopeSizeLarge:
			p.Size = "large"
		default:
			p.Size = "middle"
		}
	}
	if p.Variant == "" {
		p.Variant = string(c.Variant)
	}
	if c.Disabled {
		p.Disabled = true
	}
	return p
}

func (s *formState) ensure(ctx BuildContext) {
	p := formPropsFromScope(s.props, ctx.ScopeCtx())
	r := ResolveForm(ctx.Theme(), p)
	r.RequiredMark = FormRequiredMark(p)
	r.LabelWrap = p.LabelWrap
	r.Colon = FormColon(p)
	if !s.ready {
		if p.Controller != nil {
			s.inst = p.Controller
		} else {
			s.inst = &FormInstance{}
		}
		if s.inst.m == nil {
			s.inst.m = newFormModel()
		}
		m := s.inst.m
		m.mounted = true
		m.initial = map[string]any{}
		formFlattenInto(m.initial, nil, p.InitialValues)
		for k, v := range m.initial {
			if _, ok := m.values[k]; !ok {
				m.values[k] = v
			}
		}
		m.wake = func() { s.SetState(func() {}) }
		if w := ctx.Window(); w != nil {
			m.post = w.Post
		}
		s.ready = true
	}
	m := s.inst.m
	m.resolved = r
	m.width = FormWidth(p)
	m.trigger = FormValidateTrigger(p)
	m.preserve = FormPreserve(p)
	m.feedbackIcons = p.FeedbackIcons
	m.debounceMs = p.ValidateDebounce
	if p.ValidateDebounce > 0 && m.debounceTimer != nil {
		m.debounceTimer.Stop()
		m.debounceTimer = nil
	}
	m.formName = p.Name
	sig := formFieldsSignature(p.Fields)
	if p.FieldsSet && sig != m.controlledSig {
		m.controlledFields = map[string]FormFieldData{}
		for _, fd := range p.Fields {
			key := formPathKey(fd.Name)
			m.controlledFields[key] = fd
			if fd.ValueSet {
				m.values[key] = fd.Value
			}
		}
		m.controlledSig = sig
	} else if !p.FieldsSet {
		m.controlledFields = map[string]FormFieldData{}
		m.controlledSig = ""
	}
	m.rootID = p.TrackID
	m.scrollToFirstError = p.ScrollToFirstError
	m.window = ctx.Window()
	m.msgs = FormValidateMessagesForLocale(ctx.Locale())
	if p.ValidateMessages != nil {
		formOverlayMessages(&m.msgs, *p.ValidateMessages)
	}
	m.onValues = p.OnValuesChange
	m.onFields = p.OnFieldsChange
	m.onFinish = p.OnFinish
	m.onFail = p.OnFinishFailed
	// Form.Provider 聚合：当前构建栈顶有 Provider 时，把值变更/提交事件
	// 一并投递给 Provider（保留表单自身回调）。
	if reg := currentFormProvider(); reg != nil {
		name := m.formName
		prevValues, prevFinish := m.onValues, m.onFinish
		m.onValues = func(changed, all map[string]any) {
			if prevValues != nil {
				prevValues(changed, all)
			}
			if reg.onChange != nil {
				reg.onChange(FormProviderInfo{Name: name, Values: all})
			}
		}
		m.onFinish = func(values map[string]any) {
			if prevFinish != nil {
				prevFinish(values)
			}
			if reg.onFinish != nil {
				reg.onFinish(FormProviderInfo{Name: name, Values: values})
			}
		}
	}
}

func formOverlayMessages(dst *FormValidateMessages, src FormValidateMessages) {
	override := func(p *string, v string) {
		if v != "" {
			*p = v
		}
	}
	override(&dst.Required, src.Required)
	override(&dst.Enum, src.Enum)
	override(&dst.Whitespace, src.Whitespace)
	override(&dst.TypeString, src.TypeString)
	override(&dst.TypeNumber, src.TypeNumber)
	override(&dst.TypeInteger, src.TypeInteger)
	override(&dst.TypeBoolean, src.TypeBoolean)
	override(&dst.TypeArray, src.TypeArray)
	override(&dst.TypeEmail, src.TypeEmail)
	override(&dst.TypeURL, src.TypeURL)
	override(&dst.StringLen, src.StringLen)
	override(&dst.StringMin, src.StringMin)
	override(&dst.StringMax, src.StringMax)
	override(&dst.StringRange, src.StringRange)
	override(&dst.NumberLen, src.NumberLen)
	override(&dst.NumberMin, src.NumberMin)
	override(&dst.NumberMax, src.NumberMax)
	override(&dst.NumberRange, src.NumberRange)
	override(&dst.ArrayLen, src.ArrayLen)
	override(&dst.ArrayMin, src.ArrayMin)
	override(&dst.ArrayMax, src.ArrayMax)
	override(&dst.ArrayRange, src.ArrayRange)
	override(&dst.Pattern, src.Pattern)
}

func (s *formState) Build(ctx BuildContext) Widget {
	s.ensure(ctx)
	var items []Widget
	if s.props.Children != nil {
		items = s.props.Children(s.inst)
	}
	var root Widget
	if s.inst.m.resolved.Layout == "inline" {
		return RowSpacing(0, items...)
	}
	root = Column(items...)
	return SizedBox(FormWidth(s.props), 0, root)
}

func (s *formState) Dispose() {
	if s.inst != nil && s.inst.m != nil {
		if s.inst.m.debounceTimer != nil {
			s.inst.m.debounceTimer.Stop()
			s.inst.m.debounceTimer = nil
		}
		s.inst.m.wake = nil
		s.inst.m.mounted = false
	}
	s.inst = nil
	s.ready = false
}

// ---- Form.Item ----

// FormItem builds one Form.Item（label + 控件 builder + 错误文案三段式）.
func FormItem(props FormItemProps) Widget { return formItemWidget{props: props} }

type formItemWidget struct{ props FormItemProps }

func (w formItemWidget) CreateState() State { return &formItemState{props: w.props} }

type formItemState struct {
	StateBase
	props      FormItemProps
	form       *FormInstance
	name       []string
	registered bool
}

func (s *formItemState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(formItemWidget); ok {
		if s.form != nil && s.registered && !formPathEqual(s.name, w.props.Name) {
			s.form.unregister(s.name)
			s.registered = false
		}
		s.props = w.props
	}
}

func (s *formItemState) Build(ctx BuildContext) Widget {
	p := s.props
	f := p.Form
	if f == nil || f.m == nil {
		r := ResolveForm(ctx.Theme(), DefaultFormProps())
		r.RequiredMark = "true"
		r.Colon = true
		return formItemRender(ctx, r, p, FormFieldState{
			Name: p.Name, Label: p.Label, Required: p.Required,
			ValidateStatus: p.ValidateStatus, Trigger: p.Trigger,
			Disabled: r.Disabled, Size: r.Size, Variant: r.Variant,
			CtrlSize: formCtrlSize(r.Size), CtrlVariant: formCtrlVariant(r.Variant),
			SetValue: func(any) {}, SetValueSilent: func(any) {}, Blur: func() {},
		}, 0)
	}
	r := f.m.resolved
	var e *formFieldEntry
	if len(p.Name) > 0 {
		e = f.register(p)
		s.form = f
		s.name = append([]string{}, p.Name...)
		s.registered = true
	}
	if p.Hidden {
		return SizedBox(0, 0, nil)
	}
	required := p.Required
	if !p.RequiredSet {
		required = formHasRequired(p.Rules)
	}
	st := FormFieldState{
		Name: p.Name, Label: p.Label, Required: required,
		Disabled: r.Disabled, Size: r.Size, Variant: r.Variant,
		CtrlSize: formCtrlSize(r.Size), CtrlVariant: formCtrlVariant(r.Variant),
		Values:         formNestValues(f.m.values),
		ValidateStatus: p.ValidateStatus,
		Trigger:        p.Trigger,
	}
	if st.Trigger == "" {
		st.Trigger = "onChange"
	}
	if len(p.Name) > 0 {
		name := append([]string{}, p.Name...)
		st.SetValue = func(v any) { f.m.setFieldValue(name, v, false) }
		st.SetValueSilent = func(v any) { f.m.setFieldValue(name, v, true) }
		st.Blur = func() { f.m.blurField(name) }
	} else {
		st.SetValue = func(any) {}
		st.SetValueSilent = func(any) {}
		st.Blur = func() {}
	}
	if e != nil {
		st.Value = f.m.values[e.key]
		st.Errors = append([]string{}, e.errors...)
		st.Warn = append([]string{}, e.warnings...)
		st.Touched = e.touched
		st.Validating = e.validating
	}
	if len(p.Name) > 0 {
		if p.ValuePropName == "" {
			st.ValuePropName = "value"
		} else {
			st.ValuePropName = p.ValuePropName
		}
	}
	st.CtrlStatus = formCtrlStatus(st.Status())
	return formItemRender(ctx, r, p, st, 0)
}

func (s *formItemState) Dispose() {
	if s.form != nil && s.registered {
		s.form.unregister(s.name)
	}
	s.registered = false
	s.form = nil
}

// formItemRender lays out one item frame (shared by bound/detached paths).
func formItemRender(ctx BuildContext, r FormResolved, p FormItemProps, st FormFieldState, _ float64) Widget {
	layout := p.Layout
	if layout == "" {
		layout = r.Layout
	}
	colon := r.Colon
	if p.Colon != nil {
		colon = *p.Colon
	}
	labelSpan, labelOffset := r.LabelColSpan, 0
	wrapperSpan, wrapperOffset := r.WrapperColSpan, 0
	if p.LabelCol != nil {
		if p.LabelCol.Span > 0 {
			labelSpan = p.LabelCol.Span
		}
		labelOffset = p.LabelCol.Offset
	}
	if p.WrapperCol != nil {
		if p.WrapperCol.Span > 0 {
			wrapperSpan = p.WrapperCol.Span
		}
		wrapperOffset = p.WrapperCol.Offset
	}
	formW := r.FormWidth
	labelW := formColWidth(labelSpan, formW)
	labelLead := formColWidth(labelOffset, formW)
	wrapperW := formColWidth(wrapperSpan, formW)
	wrapperLead := formColWidth(wrapperOffset, formW)
	if layout == "vertical" {
		labelW, wrapperW, labelLead, wrapperLead = formW, formW, 0, 0
	}
	if layout == "inline" {
		labelW, wrapperW = 0, 0
	}
	st.WrapperWidth = wrapperW

	var ctrl Widget
	if p.Children != nil {
		ctrl = p.Children(st)
	} else {
		ctrl = SizedBox(0, 0, nil)
	}
	if p.HasFeedback {
		if status := formFeedbackStatus(st); status != "" {
			icons := p.FeedbackIcons
			if icons == nil && p.Form != nil && p.Form.m != nil {
				icons = p.Form.m.feedbackIcons
			}
			ctrl = formFeedbackControl(ctx, r, ctrl, wrapperW, status, icons)
		}
	}
	if p.NoStyle {
		return ctrl
	}
	required := st.Required
	align := r.LabelAlign
	if p.LabelAlign != "" {
		align = p.LabelAlign
	}
	hasLabelContent := p.Label != "" || (required && r.RequiredMark == "true")
	var labelWg Widget = SizedBox(0, 0, nil)
	if hasLabelContent {
		labelWg = formItemLabel(ctx, r, p, layout, labelW, required, colon, align)
	} else if layout == "horizontal" {
		labelWg = SizedBox(labelW, r.LabelHeight, nil)
	}
	feedback := formItemFeedback(ctx, r, st.Errors, st.Warn, p.Help, p.Extra)

	var body Widget
	switch layout {
	case "vertical":
		kids := []Widget{labelWg, SizedBox(0, r.VerticalLabelGap, nil), SizedBox(wrapperW, 0, ctrl)}
		if feedback != nil {
			kids = append(kids, SizedBox(wrapperW, 0, feedback))
		}
		body = Column(kids...)
	case "inline":
		kids := []Widget{}
		if hasLabelContent {
			kids = append(kids, labelWg, SizedBox(r.ColonMarginEnd, 0, nil))
		}
		kids = append(kids, ctrl)
		row := RowMin(kids...)
		if feedback != nil {
			row = ColumnMin(row, feedback)
		}
		body = Padding(EdgeInsets{Right: r.InlineMarginEnd}, row)
	default: // horizontal
		wrapKids := []Widget{SizedBox(wrapperW, 0, ctrl)}
		if feedback != nil {
			wrapKids = append(wrapKids, SizedBox(wrapperW, 0, feedback))
		}
		body = RowMin(
			SizedBox(labelLead, 0, nil),
			labelWg,
			SizedBox(wrapperLead, 0, nil),
			ColumnMin(wrapKids...),
		)
	}
	if layout != "inline" {
		body = Padding(EdgeInsets{Bottom: r.ItemMarginBottom}, body)
	}
	if p.Form != nil && p.Form.m != nil && len(p.Name) > 0 {
		anchor := p.TrackID
		if anchor == "" {
			anchor = formFieldAnchor(p.Form.m, p.Name)
		}
		return TrackedRect(anchor, body)
	}
	return body
}

// ---- Form.List ----

// FormList builds one Form.List（动态增减）.
func FormList(props FormListProps) Widget { return formListWidget{props: props} }

type formListWidget struct{ props FormListProps }

func (w formListWidget) CreateState() State { return &formListState{props: w.props} }

type formListState struct {
	StateBase
	props    FormListProps
	sortable behavior.Sortable
}

func (s *formListState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(formListWidget); ok {
		s.props = w.props
	}
}

func (s *formListState) Build(ctx BuildContext) Widget {
	p := s.props
	f := p.Form
	if f == nil || f.m == nil {
		return SizedBox(0, 0, nil)
	}
	m := f.m
	key := formPathKey(p.Name)
	// 列表规则注册（数组整体校验）。
	if len(p.Name) > 0 && len(p.Rules) > 0 {
		f.register(FormItemProps{Form: f, Name: p.Name, Rules: p.Rules})
	}
	if _, ok := m.values[key]; !ok {
		arr := append([]any{}, p.InitialValue...)
		m.values[key] = arr
		if _, ok := m.initial[key]; !ok {
			m.initial[key] = arr
		}
		// 展平初始数组到子字段路径（users.0.first 等），供 Item 注册取值。
		flat := map[string]any{}
		formFlattenInto(flat, p.Name, arr)
		for k, v := range flat {
			if _, exists := m.values[k]; !exists {
				m.values[k] = v
				if _, initOK := m.initial[k]; !initOK {
					m.initial[k] = v
				}
			}
		}
	}
	arr, _ := m.values[key].([]any)
	fields := make([]FormListField, 0, len(arr))
	count := len(arr)
	seed := ctx.Theme()
	for i := range arr {
		idx := i
		fd := FormListField{
			Index: idx,
			Key:   key + formPathSep + strconv.Itoa(idx),
			Path: func(parts ...string) []string {
				full := append([]string{}, p.Name...)
				full = append(full, strconv.Itoa(idx))
				full = append(full, parts...)
				return full
			},
		}
		if p.DragSorting {
			fd.DragHandle = func() Widget {
				return s.dragHandle(idx, count, seed)
			}
		}
		fields = append(fields, fd)
	}
	op := FormListOperation{
		Add: func(defaultValue any) {
			s.listAdd(defaultValue)
		},
		Remove: func(index int) {
			s.listRemove(index)
		},
		Move: func(from, to int) {
			s.listMove(from, to)
		},
	}
	if p.Children == nil {
		return SizedBox(0, 0, nil)
	}
	return p.Children(fields, op)
}

func (s *formListState) currentArray() ([]any, string, bool) {
	p := s.props
	if p.Form == nil || p.Form.m == nil {
		return nil, "", false
	}
	key := formPathKey(p.Name)
	arr, _ := p.Form.m.values[key].([]any)
	return arr, key, true
}

func (s *formListState) wake() {
	if s.props.Form != nil && s.props.Form.m != nil && s.props.Form.m.wake != nil {
		s.props.Form.m.wake()
	}
}

func (s *formListState) listAdd(defaultValue any) {
	arr, key, ok := s.currentArray()
	if !ok {
		return
	}
	newArr := append(append([]any{}, arr...), defaultValue)
	mapping := map[int]int{}
	for i := range arr {
		mapping[i] = i
	}
	s.props.Form.m.formRemapList(key, newArr, mapping)
	flat := map[string]any{}
	formFlattenInto(flat, append(append([]string{}, s.props.Name...), strconv.Itoa(len(newArr)-1)), defaultValue)
	for k, v := range flat {
		s.props.Form.m.values[k] = v
	}
	s.props.Form.m.validateDependents(s.props.Name)
	s.props.Form.m.notify([][]string{s.props.Name})
	s.wake()
}

func (s *formListState) listRemove(index int) {
	arr, key, ok := s.currentArray()
	if !ok || index < 0 || index >= len(arr) {
		return
	}
	newArr := append([]any{}, arr[:index]...)
	newArr = append(newArr, arr[index+1:]...)
	mapping := map[int]int{}
	for i := range arr {
		switch {
		case i == index:
			mapping[i] = -1
		case i > index:
			mapping[i] = i - 1
		default:
			mapping[i] = i
		}
	}
	s.props.Form.m.formRemapList(key, newArr, mapping)
	s.props.Form.m.validateDependents(s.props.Name)
	s.props.Form.m.notify([][]string{s.props.Name})
	s.wake()
}

// dragHandle builds one row handle backed by the shared Sortable kernel.
func (s *formListState) dragHandle(index, count int, seed theme.Tokens) Widget {
	pitch := s.props.DragRowHeight
	if pitch <= 0 {
		pitch = 40
	}
	anchor := s.props.TrackID
	if anchor == "" {
		anchor = "form-list"
	}
	return TrackedRect(anchor+"#drag-"+strconv.Itoa(index), GestureBox(Icon(IconProps{Name: "holder", Size: 12, Color: colorString(seed.ColorTextTertiary), ColorSet: true}),
		GestureProps{Label: "form-list-drag", DragCapture: true,
			OnDragDelta: func(dx, dy float64) {
				if !s.sortable.Active {
					s.sortable.Start(index)
				}
				s.sortable.UpdateBy(dy, pitch, count)
			},
			OnDragEnd: func() {
				from, to, moved := s.sortable.End()
				s.sortable.Cancel()
				if moved {
					s.listMove(from, to)
				}
			}}))
}

func (s *formListState) listMove(from, to int) {
	arr, key, ok := s.currentArray()
	if !ok || from < 0 || to < 0 || from >= len(arr) || to >= len(arr) || from == to {
		return
	}
	newArr := append([]any{}, arr...)
	moved := newArr[from]
	newArr = append(newArr[:from], newArr[from+1:]...)
	newArr = append(newArr[:to], append([]any{moved}, newArr[to:]...)...)
	// old index → new index
	mapping := map[int]int{}
	for old := range arr {
		switch {
		case old == from:
			mapping[old] = to
		case from < to:
			if old > from && old <= to {
				mapping[old] = old - 1
			} else {
				mapping[old] = old
			}
		default: // from > to
			if old >= to && old < from {
				mapping[old] = old + 1
			} else {
				mapping[old] = old
			}
		}
	}
	s.props.Form.m.formRemapList(key, newArr, mapping)
	s.props.Form.m.validateDependents(s.props.Name)
	s.props.Form.m.notify([][]string{s.props.Name})
	s.wake()
}

// ---- Form.ErrorList ----

// FormErrorList renders the error lines block（官方 Form.ErrorList）.
func FormErrorList(props FormErrorListProps) Widget {
	return Stateless(func(ctx BuildContext) Widget {
		var lines []Widget
		for _, e := range props.Errors {
			if e == "" {
				continue
			}
			lines = append(lines, Text(e, TextSize(ctx.Theme().FontSizeSM), TextColor(ctx.Theme().ColorError)))
		}
		if len(lines) == 0 {
			return SizedBox(0, 0, nil)
		}
		return ColumnSpacingMin(2, lines...)
	})
}

// FormErrorsText joins errors with newlines（与 FormItem 展示口径一致）.
func FormErrorsText(errs []string) string { return strings.Join(errs, "\n") }

// ScrollToField scrolls the window to one tracked field anchor.
func (f *FormInstance) ScrollToField(name []string) bool {
	if f == nil || f.m == nil || f.m.window == nil {
		return false
	}
	return f.m.window.ScrollToTracked(formFieldAnchor(f.m, name), 8)
}
