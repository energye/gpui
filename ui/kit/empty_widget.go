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
	"math"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// emptyGrayscaleMatrix builds the CSS grayscale(amount) color matrix.
func emptyGrayscaleMatrix(a float64) [20]float32 {
	if a > 1 {
		a = 1
	}
	lr, lg, lb := 0.2126, 0.7152, 0.0722
	m := [20]float32{
		float32(1 - a + a*lr), float32(a * lg), float32(a * lb), 0, 0,
		float32(a * lr), float32(1 - a + a*lg), float32(a * lb), 0, 0,
		float32(a * lr), float32(a * lg), float32(1 - a + a*lb), 0, 0,
		0, 0, 0, 1, 0,
	}
	return m
}

// emptyHueMatrix builds the CSS hue-rotate(deg) color matrix.
func emptyHueMatrix(deg float64) [20]float32 {
	rad := deg * math.Pi / 180
	c, s := math.Cos(rad), math.Sin(rad)
	return [20]float32{
		float32(0.213 + c*0.787 - s*0.213), float32(0.715 - c*0.715 - s*0.715), float32(0.072 - c*0.072 + s*0.928), 0, 0,
		float32(0.213 - c*0.213 + s*0.143), float32(0.715 + c*0.285 + s*0.140), float32(0.072 - c*0.072 - s*0.283), 0, 0,
		float32(0.213 - c*0.213 - s*0.787), float32(0.715 - c*0.715 + s*0.715), float32(0.072 + c*0.928 + s*0.072), 0, 0,
		0, 0, 0, 1, 0,
	}
}

// Empty builds one antd Empty（纯静态布局组件；内置插图矢量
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
	scopeCtx := ctx.ScopeCtx()
	r := ResolveEmpty(seed, p, ctx.Locale())
	if scopeCtx.RenderEmptySet && scopeCtx.RenderEmpty != nil && !p.DescriptionSet && p.Description == "" {
		r.DescText = scopeCtx.RenderEmpty("Empty")
	}
	pal := emptyPaletteFor(seed)

	// 插图：SrcBuf 自定义图（RenderImage，官方 image URL 等价）；否则内置
	// 矢量 painter（无位图资产）。styles.image.filter 走 RenderColorFilter。
	var imgRO rendering.RenderObject
	if p.SrcBuf != nil {
		im := rendering.NewRenderImage(r.ImgW, r.ImgH)
		im.SetImage(p.SrcBuf)
		if p.TrackID != "" {
			im.SetDebugName("empty-image-" + p.TrackID)
		}
		imgRO = im
	} else {
		variant := p.Image
		imgRO = prim.NewCustomPaint(r.ImgW, r.ImgH, func(pc *rendering.PaintContext, size rendering.Size) {
			if variant == EmptyImageSimple {
				paintEmptySimple(pc, size, pal)
			} else {
				paintEmptyDefault(pc, size, pal)
			}
		}, false, nil)
	}
	if p.Styles.ImageGrayscale != nil && *p.Styles.ImageGrayscale > 0 {
		imgRO = rendering.NewRenderColorFilter(emptyGrayscaleMatrix(*p.Styles.ImageGrayscale), imgRO)
	}
	if p.Styles.ImageHueRotate != nil && *p.Styles.ImageHueRotate != 0 {
		imgRO = rendering.NewRenderColorFilter(emptyHueMatrix(*p.Styles.ImageHueRotate), imgRO)
	}
	img := renderObjectWidget{ro: imgRO}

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
