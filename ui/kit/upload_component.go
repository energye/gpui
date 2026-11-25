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

// upload_component.go — Upload 声明式 Widget（Flutter W1-W7）。

// Upload builds one antd Upload（声明式入口）.
func Upload(props UploadProps) Widget { return uploadWidget{props: props} }

type uploadWidget struct{ props UploadProps }

func (w uploadWidget) CreateState() State { return &uploadState{props: w.props} }

type uploadState struct {
	StateBase
	props UploadProps
	inst  *UploadInstanceWidget
}

func (s *uploadState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(uploadWidget); ok {
		s.props = w.props
	}
}

func (s *uploadState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildUploadWidget(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	s.inst.onChanged = func() { s.SetState(func() {}) }
	w, h := s.inst.Size()
	return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
}

func (s *uploadState) Dispose() { s.inst = nil }
