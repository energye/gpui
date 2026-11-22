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
	"github.com/energye/gpui/ui/rendering"
)

// image_widget.go — Image 基础显示面（RenderImage + error 回退链 +
// placeholder 垫层；preview 浮层挂账 DIFF-003）。

// Image builds one antd Image.
func Image(props ImageProps) Widget { return imageWidget{props: props} }

type imageWidget struct{ props ImageProps }

func (w imageWidget) CreateState() State { return &imageState{props: w.props} }

type imageState struct {
	StateBase
	props ImageProps
}

func (s *imageState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(imageWidget); ok {
		s.props = w.props
	}
}

func (s *imageState) Build(ctx BuildContext) Widget {
	p := s.props
	seed := ctx.Theme()
	r := ResolveImage(seed, p)

	// 官方 img 层：SetImage（error 态走 fallback/占位）。
	im := rendering.NewRenderImage(r.W, r.H)
	if p.Alt != "" {
		im.SetDebugName("image-" + p.Alt)
	}
	switch {
	case p.SrcBuf != nil:
		im.SetImage(p.SrcBuf)
	case p.FallbackBuf != nil:
		im.SetImage(p.FallbackBuf) // error → fallback 链
	default:
		im.SetImage(nil)
	}
	ro := rendering.RenderObject(im)
	if r.Radius > 0 {
		clip := rendering.NewRenderClipRRect(ro)
		clip.FixedWidth, clip.FixedHeight = r.W, r.H
		clip.Radius = r.Radius
		ro = clip
	}
	imgW := renderObjectWidget{ro: ro}

	// placeholder 垫层（官方 placeholder 在 img 下层）：无图时直出垫层。
	if p.SrcBuf == nil && p.Placeholder != nil {
		return Stack(
			PositionedSize(0, 0, r.W, r.H, p.Placeholder),
			PositionedSize(0, 0, r.W, r.H, imgW),
		)
	}
	return imgW
}
