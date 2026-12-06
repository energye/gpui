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
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// Empty builds one antd Empty（纯静态布局组件，widget 组合；内置插图矢量
// 直绘见 empty_image.go，几何/色值见 empty_theme.go）.
func Empty(props EmptyProps) Widget { return emptyWidget{props: props} }

type emptyWidget struct{ props EmptyProps }

func (w emptyWidget) CreateState() State { return &emptyState{props: w.props} }

type emptyState struct {
	StateBase
	props EmptyProps
}

func (s *emptyState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(emptyWidget); ok {
		s.props = w.props
	}
}

func (s *emptyState) Build(ctx BuildContext) Widget {
	p := s.props
	seed := ctx.Theme()
	r := ResolveEmpty(seed, p, ctx.ScopeCtx().Locale)
	pal := emptyPaletteFor(seed)

	// 插图：SrcBuf 自定义图（RenderImage，官方 image URL 等价）；否则内置
	// 矢量 painter（无位图资产）。
	var img Widget
	if p.SrcBuf != nil {
		im := rendering.NewRenderImage(r.ImgW, r.ImgH)
		im.SetImage(p.SrcBuf)
		if p.TrackID != "" {
			im.SetDebugName("empty-image-" + p.TrackID)
		}
		img = renderObjectWidget{ro: im}
	} else {
		variant := p.Image
		img = CustomPaint(r.ImgW, r.ImgH, func(pc *rendering.PaintContext, size rendering.Size) {
			if variant == EmptyImageSimple {
				paintEmptySimple(pc, size, pal)
			} else {
				paintEmptyDefault(pc, size, pal)
			}
		}, false, nil)
	}

	// root：textAlign center（横向居中）+ 收缩高度；image marginBottom
	// marginXS；description colorTextDescription；footer marginTop margin；
	// root marginInline marginXS（-normal 再加 marginBlock marginXL）。
	var items []Widget
	items = append(items, Padding(EdgeInsets{Bottom: r.ImageMarginBottom}, img))
	if r.HasDescription {
		items = append(items, Text(r.DescText, TextSize(seed.FontSize), TextColor(r.DescColor)))
	}
	if p.Footer != nil {
		items = append(items, Padding(EdgeInsets{Top: r.FooterMarginTop}, p.Footer))
	}
	var root Widget = emptyRootWidget{children: items}
	root = Padding(EdgeInsets{
		Left: r.MarginInline, Right: r.MarginInline,
		Top: r.MarginBlock, Bottom: r.MarginBlock,
	}, root)
	if p.Styles.RootBg != nil || p.Styles.RootRadius != nil {
		spec := PrimDecorSpec{}
		if p.Styles.RootBg != nil {
			spec.Bg = *p.Styles.RootBg
		}
		if p.Styles.RootRadius != nil {
			spec.Radius = *p.Styles.RootRadius
		}
		root = DecoratedBox(spec, root)
	}
	return root
}

// emptyRootWidget is a shrink-height cross-centered column（官方 root
// textAlign:center 语义；prim flex cross=center + main=min，私有不扩面）.
type emptyRootWidget struct{ children []Widget }

func (w emptyRootWidget) childWidgets() []Widget { return w.children }

func (w emptyRootWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	return prim.NewFlexBoxMin(false, 0, prim.CrossCenter, ctx.Dir(), children)
}
