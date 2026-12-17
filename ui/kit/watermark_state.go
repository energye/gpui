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

// watermark_state.go — Watermark：
// children 内容 + 上层 HitTransparent 印层，容器 overflow hidden。

// Watermark builds one antd Watermark（装饰层，不拦截命中）。
func Watermark(props WatermarkProps) Widget { return watermarkWidget{props: props} }

type watermarkWidget struct{ props WatermarkProps }

func (w watermarkWidget) CreateState() State { return &watermarkState{props: w.props} }

type watermarkState struct {
	StateBase
	props   WatermarkProps
	removed bool
}

func (s *watermarkState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(watermarkWidget); ok {
		s.props = w.props
	}
}

// Dispose fires the official onRemove lifecycle once on unmount.
func (s *watermarkState) Dispose() {
	if s.removed {
		return
	}
	s.removed = true
	if s.props.OnRemove != nil {
		s.props.OnRemove()
	}
}

func (s *watermarkState) Build(ctx BuildContext) Widget {
	p := s.props
	boxW, boxH := WatermarkBox(p)
	res := ResolveWatermark(ctx.Theme(), p, ctx.Face())
	mark := watermarkMarkWidget{w: boxW, h: boxH, res: res, face: ctx.Face()}

	var content Widget = p.Child
	if content == nil {
		content = SizedBox(boxW, boxH, nil)
	}
	child := SizedBox(boxW, boxH, content)
	layer := PositionedSize(0, 0, boxW, boxH, mark)
	var stack Widget
	if res.MarkBelow {
		stack = Stack(layer, child)
	} else {
		stack = Stack(child, layer)
	}
	return ClipRRect(0, stack)
}
