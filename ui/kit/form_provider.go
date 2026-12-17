//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under the Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// 实现模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）。

// form_provider.go — Form.Provider 多表单事件总线（DIFF-003）。
//
// Provider 在构建期把自身压入一个构建栈，其子表单在 Build 时读取栈顶注册，
// 把值变更/提交事件聚合到 Provider 回调（官方 onFormChange/onFormFinish）。
// 构建是 UI 线程单线程同步嵌套，栈安全。

// formProviderReg 聚合子表单事件的注册表。
type formProviderReg struct {
	onChange func(FormProviderInfo)
	onFinish func(FormProviderInfo)
}

var formProviderStack []*formProviderReg

func pushFormProvider(r *formProviderReg) { formProviderStack = append(formProviderStack, r) }

func popFormProvider() { formProviderStack = formProviderStack[:len(formProviderStack)-1] }

// currentFormProvider 返回当前构建栈顶的 Provider（无则 nil）。
func currentFormProvider() *formProviderReg {
	if len(formProviderStack) == 0 {
		return nil
	}
	return formProviderStack[len(formProviderStack)-1]
}

// FormProvider builds the multi-form event bus（官方 Form.Provider）.
func FormProvider(props FormProviderProps) Widget { return formProviderWidget{props: props} }

type formProviderWidget struct{ props FormProviderProps }

func (w formProviderWidget) CreateState() State { return &formProviderState{props: w.props} }

type formProviderState struct {
	StateBase
	props FormProviderProps
}

func (s *formProviderState) Build(ctx BuildContext) Widget {
	reg := &formProviderReg{onChange: s.props.OnFormChange, onFinish: s.props.OnFormFinish}
	pushFormProvider(reg)
	defer popFormProvider()
	kids := s.props.Children()
	if len(kids) == 0 {
		return SizedBox(0, 0, nil)
	}
	return ColumnSpacing(16, kids...)
}
