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

// form_props.go — Form 配置面（官方 FormProps + Form.Item + Form.List +
// Form.ErrorList 的 Go 类型化等价面）。字段绑定走 builder(FieldState)
// 显式类型化（React clone-child 语义 DIFF-001）。

// FormCol mirrors官方 { span, offset }（24 栅格）.
type FormCol struct {
	Span   int
	Offset int
}

// FormRule mirrors官方 Rule 的核心规则集（同步 validator + 异步 DIFF-002）。
type FormRule struct {
	Required   bool
	Type       string // "" | string | number | integer | boolean | array | email | url
	Min        *float64
	Max        *float64
	Len        int
	Pattern    string // 正则源码（空 = 不校验）
	Whitespace bool
	Enum       []string
	Message    string
	// Validator 自定义同步校验（返回 nil = 通过）。
	Validator func(value any, values map[string]any) error
	// AsyncValidator 自定义异步校验（官方 Promise validator 等价）：done 回调
	// 携带结果（nil=通过）。存在时该字段进入 validating 态，结果返回后回写。
	AsyncValidator func(value any, values map[string]any, done func(err error))
	// WarningOnly 只告警不阻塞提交（P1）。
	WarningOnly bool
	// DefaultField is the official array-element rule（仅 Type=array 生效）.
	DefaultField *FormRule
	// MessageVariables replaces ${name} placeholders in this rule's messages.
	MessageVariables map[string]string
}

// FormValidateMessages carries文案模板 overrides（默认中文，官方 locale 镜像）.
type FormValidateMessages struct {
	Required    string
	Enum        string
	Whitespace  string
	TypeString  string
	TypeNumber  string
	TypeInteger string
	TypeBoolean string
	TypeArray   string
	TypeEmail   string
	TypeURL     string
	StringLen   string
	StringMin   string
	StringMax   string
	StringRange string
	NumberLen   string
	NumberMin   string
	NumberMax   string
	NumberRange string
	ArrayLen    string
	ArrayMin    string
	ArrayMax    string
	ArrayRange  string
	Pattern     string
}

// FormFeedbackIcons configures the official feedback icon nodes by status.
// Empty field = official default icon; names are antd icon names.
type FormFeedbackIcons struct {
	Success    string
	Error      string
	Warning    string
	Validating string
}

// FormFieldData is one flat field record (official FieldData): value plus
// touched/validating/errors/warnings snapshots for controlled stores.
type FormFieldData struct {
	Name       []string
	Value      any
	ValueSet   bool
	Touched    bool
	Validating bool
	Errors     []string
	Warnings   []string
}

// FormProps configures one antd Form（官方 Form API 全文，平台不可映射项挂 DIFF）.
type FormProps struct {
	// Layout horizontal（默认）| vertical | inline.
	Layout string
	// Disabled 下发字段控件禁用。
	Disabled bool
	// Size small | middle | large；"" = 用默认 middle（scope 的 Small 映射 small）。
	Size string
	// Variant outlined | filled | borderless | underlined；"" = outlined（scope 变体透传）。
	Variant string
	// Colon label 冒号（horizontal 有效）；nil = true.
	Colon *bool
	// LabelAlign left | right（默认 right，仅 horizontal 生效）。
	LabelAlign string
	// LabelWrap label 是否换行（默认 false → 省略号）。
	LabelWrap bool
	// RequiredMark true（默认）| false | optional.
	RequiredMark string
	// LabelCol/WrapperCol 默认 8/16（官方 demo 节奏）。
	LabelCol, WrapperCol FormCol
	// InitialValues 初始化与 reset 值（嵌套 map，key 为路径分段）。
	InitialValues map[string]any
	// ValidateTrigger onChange（默认）| onBlur | onSubmit.
	ValidateTrigger string
	// ValidateDebounce 防抖校验延迟（ms；>0 时字段变更校验延迟该时长，
	// 官方 validateDebounce 等价）。
	ValidateDebounce int
	// ValidateMessages 文案模板覆盖（nil = 默认中文）。
	ValidateMessages *FormValidateMessages
	// FeedbackIcons 全局反馈图标（官方 feedbackIcons；item 级可覆盖）。
	FeedbackIcons *FormFeedbackIcons
	// Name 表单名（事件回调透传语义）。
	Name string
	// ScrollToFirstError 提交失败时滚动到首个错误字段（官方 scrollToFirstError）。
	ScrollToFirstError bool
	// Fields controlled field store (official fields; nil = uncontrolled).
	Fields    []FormFieldData
	FieldsSet bool
	// Preserve 字段卸载后保留值（nil = true）。
	Preserve *bool
	// Controller 外部表单实例（可选；Nil = 内部创建并经 Children 下发）。
	Controller *FormInstance
	// Children 表单内容 builder（接收表单实例用于 Form.Item 绑定与方法调用）；
	// 返回 item 切片，由 Form 按 layout 摆放（horizontal/vertical 纵排、inline 横排）。
	Children func(form *FormInstance) []Widget
	// Width 表单宽度（栅格 labelCol/wrapperCol 计算基准；默认 600）。
	Width float64
	// Hooks.
	OnValuesChange func(changedValues, allValues map[string]any)
	OnFieldsChange func(changed []FormFieldData, all []FormFieldData)
	OnFinish       func(values map[string]any)
	OnFinishFailed func(values map[string]any, errors []FormFieldError)
	TrackID        string
}

// DefaultFormProps returns antd 6.5.1 aligned defaults.
func DefaultFormProps() FormProps {
	return FormProps{Layout: "horizontal", LabelAlign: "right", RequiredMark: "true", Width: 600}
}

// FormWidth resolves the form width (default 600).
func FormWidth(p FormProps) float64 {
	if p.Width > 0 {
		return p.Width
	}
	return 600
}

// FormLayout resolves the layout (default horizontal).
func FormLayout(p FormProps) string {
	if p.Layout == "" {
		return "horizontal"
	}
	return p.Layout
}

// FormColon resolves the colon flag (default true).
func FormColon(p FormProps) bool {
	if p.Colon == nil {
		return true
	}
	return *p.Colon
}

// FormRequiredMark resolves requiredMark (true/false/optional).
func FormRequiredMark(p FormProps) string {
	switch p.RequiredMark {
	case "false", "optional":
		return p.RequiredMark
	}
	return "true"
}

// FormValidateTrigger resolves the default trigger.
func FormValidateTrigger(p FormProps) string {
	switch p.ValidateTrigger {
	case "onBlur", "onSubmit":
		return p.ValidateTrigger
	}
	return "onChange"
}

// FormPreserve resolves preserve (default true).
func FormPreserve(p FormProps) bool {
	if p.Preserve == nil {
		return true
	}
	return *p.Preserve
}

// FormItemProps configures one Form.Item.
type FormItemProps struct {
	// Form 所属表单实例（由 Form.Children builder 下发）。
	Form *FormInstance
	// Name 字段路径（多段 = 嵌套；nil = 纯布局项）。
	Name  []string
	Label string
	// Rules 校验规则（required/message/validator 等）。
	Rules []FormRule
	// Required 仅控制必选样式星号；nil/未设时由 rules 推导（RequiredSet）。
	Required    bool
	RequiredSet bool
	// ValidateTrigger 覆盖 Form 级时机。
	ValidateTrigger string
	// ValidateStatus forces the item status（success|warning|error|validating）.
	ValidateStatus string
	// Trigger is the value-collection event used by custom controls
	// （官方 trigger；通过 FormFieldState.CommitValue 消费）.
	Trigger string
	// Dependencies 依赖字段路径（变更时重跑本项校验）。
	Dependencies [][]string
	// ValuePropName value（默认）| checked（布尔控件语义标注）。
	ValuePropName string
	// InitialValue 字段初始值（无则取 Form.initialValues / 零值）。
	InitialValue    any
	InitialValueSet bool
	// Help 手填帮助文案（优先于自动错误）。
	Help string
	// Extra 额外说明（错误/帮助下方）。
	Extra string
	// HasFeedback 显示校验反馈图标（官方 hasFeedback）。
	HasFeedback bool
	// FeedbackIcons item 级反馈图标覆盖（官方 hasFeedback 对象形态）。
	FeedbackIcons *FormFeedbackIcons
	// Preserve 字段卸载后保留值（nil = 继承 Form.preserve）。
	Preserve *bool
	// Hidden 隐藏字段（仍注册/校验）。
	Hidden bool
	// NoStyle 去chrome（不渲染 label/错误，仅供受控联动）。
	NoStyle bool
	// 布局覆盖（nil = 继承 Form）。
	Colon      *bool
	LabelCol   *FormCol
	WrapperCol *FormCol
	Layout     string
	LabelAlign string
	// ValidateFirst 命中第一条错误即停（"parallel"/debounce 挂 DIFF）。
	ValidateFirst bool
	// Normalize 值写入前转换（官方 normalize 等价）。
	Normalize func(value, prev any) any
	// Children 字段末端 builder：把值/状态喂给输入控件并回写。
	Children func(state FormFieldState) Widget
	TrackID  string
}

// FormListProps configures Form.List（动态增减）.
type FormListProps struct {
	Form         *FormInstance
	Name         []string
	InitialValue []any
	Rules        []FormRule
	Children     func(fields []FormListField, op FormListOperation) Widget
	// DragSorting 开启 Form.List 行拖拽排序（官方 drag-sorting）.
	DragSorting bool
	// DragRowHeight 拖拽行高（用于 dy→index 换算；默认 40）.
	DragRowHeight float64
	TrackID       string
}

// FormListField is one list entry.
type FormListField struct {
	Index int
	Key   string
	// Path 返回该行下子字段的完整路径（如 Path("name")）。
	Path func(parts ...string) []string
	// DragHandle returns the row drag handle when DragSorting is on.
	DragHandle func() Widget
}

// FormListOperation mirrors官方 operation.
type FormListOperation struct {
	Add    func(defaultValue any)
	Remove func(index int)
	Move   func(from, to int)
}

// FormFieldError is one failed field (submit/validate results).
type FormFieldError struct {
	Name   []string
	Label  string
	Errors []string
}

// FormErrorListProps renders the errors block（Form.ErrorList）.
type FormErrorListProps struct {
	Errors []string
}

// FormProviderInfo is one form-change/finish event delivered to Form.Provider.
type FormProviderInfo struct {
	// Name 表单名（FormProps.Name）。
	Name string
	// Values 触发时的全表单值（onFormChange 仅该表单值；onFormFinish 全值）。
	Values map[string]any
}

// FormProviderProps configures Form.Provider（多表单事件总线，DIFF-003）.
type FormProviderProps struct {
	// OnFormChange 任一子表单值变更时回调（官方 onFormChange）。
	OnFormChange func(info FormProviderInfo)
	// OnFormFinish 任一子表单校验通过并提交时回调（官方 onFormFinish）。
	OnFormFinish func(info FormProviderInfo)
	// Children 被聚合的表单 builder。
	Children func() []Widget
	TrackID  string
}
