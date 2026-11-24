//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package main

import "github.com/energye/gpui/examples/internal/doc"

// formAPITable 桌面等价功能行（官方 68 行逐名镜像：Form + Form.Item +
// Form.List + Form.Provider + operation + Form.ErrorList）。
func formAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (info: { props })", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "colon", Type: "boolean", Default: "true", Desc: "配置 Form.Item 的 `colon` 的默认值。表示是否显示 label 后面的冒号 (只有在属性 layout 为 horizon"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "设置表单组件禁用，仅对 antd 组件有效"},
		{Name: "component", Type: "ComponentType | false", Default: "form", Desc: "设置 Form 渲染元素，为 `false` 则不创建 DOM 节点"},
		{Name: "fields", Type: "[FieldData](#fielddata)\\[]", Default: "-", Desc: "通过状态管理（如 redux）控制表单字段，如非强需求不推荐使用。查看[示例](#form-demo-global-state)"},
		{Name: "form", Type: "[FormInstance](#forminstance)", Default: "-", Desc: "经 `Form.useForm()` 创建的 form 控制实例，不提供时会自动创建"},
		{Name: "feedbackIcons", Type: "[FeedbackIcons](#feedbackicons)", Default: "-", Desc: "当 `Form.Item` 有 `hasFeedback` 属性时可以自定义图标"},
		{Name: "initialValues", Type: "object", Default: "-", Desc: "表单默认值，只有初始化以及重置时生效"},
		{Name: "labelAlign", Type: "`left` | `right`", Default: "`right`", Desc: "label 标签的文本对齐方式"},
		{Name: "labelWrap", Type: "boolean", Default: "false", Desc: "label 标签的文本换行方式"},
		{Name: "labelCol", Type: "[object](/components/grid-cn#col)", Default: "-", Desc: "label 标签布局，同 `<Col>` 组件，设置 `span` `offset` 值，如 `{span: 3, offset: 12}`"},
		{Name: "layout", Type: "`horizontal` | `vertical` | `inline`", Default: "`horizontal`", Desc: "表单布局"},
		{Name: "name", Type: "string", Default: "-", Desc: "表单名称，会作为表单字段 `id` 前缀使用"},
		{Name: "preserve", Type: "boolean", Default: "true", Desc: "当字段被删除时保留字段值。你可以通过 `getFieldsValue(true)` 来获取保留字段值"},
		{Name: "requiredMark", Type: "boolean | `optional` | ((label: ReactNode, info: { required: boo", Default: "true", Desc: "必选样式，可以切换为必选或者可选展示样式。此为 Form 配置，Form.Item 无法单独配置"},
		{Name: "scrollToFirstError", Type: "boolean | [Options](https://github.com/stipsan/scroll-into-view-", Default: "false", Desc: "提交失败自动滚动到第一个错误字段"},
		{Name: "size", Type: "`small` | `medium` | `large`", Default: "-", Desc: "设置字段组件的尺寸（仅限 antd 组件）"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties> | (info: { p", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "tooltip", Type: "[TooltipProps](/components/tooltip-cn#api) & { icon?: ReactNode ", Default: "-", Desc: "配置提示属性"},
		{Name: "validateMessages", Type: "[ValidateMessages](https://github.com/ant-design/ant-design/blob", Default: "-", Desc: "验证提示模板，说明[见下](#validatemessages)"},
		{Name: "validateTrigger", Type: "string | string\\[]", Default: "`onChange`", Desc: "统一设置字段触发验证的时机"},
		{Name: "variant", Type: "`outlined` | `borderless` | `filled` | `underlined`", Default: "`outlined`", Desc: "表单内控件变体"},
		{Name: "wrapperCol", Type: "[object](/components/grid-cn#col)", Default: "-", Desc: "需要为输入控件设置布局样式时，使用该属性，用法同 labelCol"},
		{Name: "onFieldsChange", Type: "function(changedFields, allFields)", Default: "-", Desc: "字段更新时触发回调事件"},
		{Name: "onFinish", Type: "function(values)", Default: "-", Desc: "提交表单且数据验证成功后回调事件"},
		{Name: "onFinishFailed", Type: "function({ values, errorFields, outOfDate })", Default: "-", Desc: "提交表单且数据验证失败后回调事件"},
		{Name: "onValuesChange", Type: "function(changedValues, allValues)", Default: "-", Desc: "字段值更新时触发回调事件"},
		{Name: "clearOnDestroy", Type: "boolean", Default: "false", Desc: "当表单被卸载时清空表单值"},
		{Name: "colon", Type: "boolean", Default: "true", Desc: "配合 `label` 属性使用，表示是否显示 `label` 后面的冒号"},
		{Name: "dependencies", Type: "[NamePath](#namepath)\\[]", Default: "-", Desc: "设置依赖字段，说明[见下](#dependencies)"},
		{Name: "extra", Type: "ReactNode", Default: "-", Desc: "额外的提示信息，和 `help` 类似，当需要错误信息和提示文案同时出现时，可以使用这个。"},
		{Name: "getValueFromEvent", Type: "(..args: any\\[]) => any", Default: "-", Desc: "设置如何将 event 的值转换成字段值"},
		{Name: "getValueProps", Type: "(value: any) => Record<string, any>", Default: "-", Desc: "为子元素添加额外的属性 (不建议通过 `getValueProps` 生成动态函数 prop，请直接将其传递给子组件)"},
		{Name: "hasFeedback", Type: "boolean | { icons: [FeedbackIcons](#feedbackicons) }", Default: "false", Desc: "配合 `validateStatus` 属性使用，展示校验状态图标，建议只配合 Input 组件使用 此外，它还可以通过 Icons 属性获"},
		{Name: "help", Type: "ReactNode", Default: "-", Desc: "提示信息，如不设置，则会根据校验规则自动生成"},
		{Name: "hidden", Type: "boolean", Default: "false", Desc: "是否隐藏字段（依然会收集和校验字段）"},
		{Name: "htmlFor", Type: "string", Default: "-", Desc: "设置子元素 label `htmlFor` 属性"},
		{Name: "initialValue", Type: "string", Default: "-", Desc: "设置子元素默认值，如果与 Form 的 `initialValues` 冲突则以 Form 为准"},
		{Name: "label", Type: "ReactNode", Default: "-", Desc: "`label` 标签的文本，当不需要 label 又需要与冒号对齐，可以设为 null"},
		{Name: "labelAlign", Type: "`left` | `right`", Default: "`right`", Desc: "标签文本对齐方式"},
		{Name: "labelCol", Type: "[object](/components/grid-cn#col)", Default: "-", Desc: "`label` 标签布局，同 `<Col>` 组件，设置 `span` `offset` 值，如 `{span: 3, offset: 12"},
		{Name: "messageVariables", Type: "Record&lt;string, string>", Default: "-", Desc: "默认验证字段的信息，查看[详情](#messagevariables)"},
		{Name: "name", Type: "[NamePath](#namepath)", Default: "-", Desc: "字段名，支持数组"},
		{Name: "normalize", Type: "(value, prevValue, prevValues) => any", Default: "-", Desc: "组件获取值后进行转换，再放入 Form 中。不支持异步"},
		{Name: "noStyle", Type: "boolean", Default: "false", Desc: "为 `true` 时不带样式，作为纯字段控件使用。当自身没有 `validateStatus` 而父元素存在有 `validateStatu"},
		{Name: "preserve", Type: "boolean", Default: "true", Desc: "当字段被删除时保留字段值"},
		{Name: "required", Type: "boolean", Default: "false", Desc: "必填样式设置。如不设置，则会根据校验规则自动生成"},
		{Name: "rules", Type: "[Rule](#rule)\\[]", Default: "-", Desc: "校验规则，设置字段的校验逻辑。点击[此处](#form-demo-basic)查看示例"},
		{Name: "shouldUpdate", Type: "boolean | (prevValue, curValue) => boolean", Default: "false", Desc: "自定义字段更新逻辑，说明[见下](#shouldupdate)"},
		{Name: "tooltip", Type: "ReactNode | ([TooltipProps](/components/tooltip-cn#api) & { icon", Default: "-", Desc: "配置提示信息"},
		{Name: "trigger", Type: "string", Default: "`onChange`", Desc: "设置收集字段值变更的时机。点击[此处](#form-demo-customized-form-controls)查看示例"},
		{Name: "validateFirst", Type: "boolean | `parallel`", Default: "false", Desc: "当某一规则校验不通过时，是否停止剩下的规则的校验。设置 `parallel` 时会并行校验"},
		{Name: "validateDebounce", Type: "number", Default: "-", Desc: "设置防抖，延迟毫秒数后进行校验"},
		{Name: "validateStatus", Type: "string", Default: "-", Desc: "校验状态，如不设置，则会根据校验规则自动生成，可选：'success' 'warning' 'error' 'validating'"},
		{Name: "validateTrigger", Type: "string | string\\[]", Default: "`onChange`", Desc: "设置字段校验的时机"},
		{Name: "valuePropName", Type: "string", Default: "`value`", Desc: "子节点的值的属性。注意：Switch、Checkbox 的 valuePropName 应该是 `checked`，否则无法获取这个两个组件"},
		{Name: "wrapperCol", Type: "[object](/components/grid-cn#col)", Default: "-", Desc: "需要为输入控件设置布局样式时，使用该属性，用法同 `labelCol`。你可以通过 Form 的 `wrapperCol` 进行统一设置，不"},
		{Name: "layout", Type: "`horizontal` | `vertical`", Default: "-", Desc: "表单项布局"},
		{Name: "children", Type: "(fields: Field\\[], operation: { add, remove, move }, meta: { err", Default: "-", Desc: "渲染函数"},
		{Name: "initialValue", Type: "any\\[]", Default: "-", Desc: "设置子元素默认值，如果与 Form 的 `initialValues` 冲突则以 Form 为准"},
		{Name: "name", Type: "[NamePath](#namepath)", Default: "-", Desc: "字段名，支持数组。List 本身也是字段，因而 `getFieldsValue()` 默认会返回 List 下所有值，你可以通过[参数](#"},
		{Name: "rules", Type: "{ validator, message }\\[]", Default: "-", Desc: "校验规则，仅支持自定义规则。需要配合 [ErrorList](#formerrorlist) 一同使用。"},
		{Name: "add", Type: "(defaultValue?: any, insertIndex?: number) => void", Default: "insertIndex", Desc: "新增表单项"},
		{Name: "move", Type: "(from: number, to: number) => void", Default: "-", Desc: "移动表单项"},
		{Name: "remove", Type: "(index: number | number\\[]) => void", Default: "number\\[]", Desc: "删除表单项"},
		{Name: "errors", Type: "ReactNode\\[]", Default: "-", Desc: "错误列表"},
		{Name: "onFormChange", Type: "function(formName: string, info: { changedFields, forms })", Default: "-", Desc: "子表单字段更新时触发"},
		{Name: "onFormFinish", Type: "function(formName: string, info: { values, forms })", Default: "-", Desc: "子表单提交时触发"},
	}
}
