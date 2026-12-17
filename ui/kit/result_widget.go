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
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// Result builds one antd Result（纯静态布局组件；status 图标走
// kit Icon filled 家族，404/500/403 内置插画矢量直绘见 result_image.go）.
func Result(props ResultProps) Widget { return resultWidget{props: props} }

type resultWidget struct{ props ResultProps }

func (w resultWidget) CreateState() State { return &resultState{props: w.props} }

type resultState struct {
	StateBase
	props ResultProps
}

func (s *resultState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(resultWidget); ok {
		s.props = w.props
	}
}

func (s *resultState) Build(ctx BuildContext) Widget {
	p := s.props
	seed := ctx.Theme()
	r := ResolveResult(seed, p)

	var items []Widget
	switch r.Kind {
	case "image":
		var glyphs []resultGlyph
		var sw, sh float64
		switch r.Status {
		case ResultStatus404:
			glyphs, sw, sh = resultNoFound, resultNoFoundW, resultNoFoundH
		case ResultStatus500:
			glyphs, sw, sh = resultServerError, resultServerErrorW, resultServerErrorH
		case ResultStatus403:
			glyphs, sw, sh = resultUnauthorized, resultUnauthorizedW, resultUnauthorizedH
		}
		items = append(items, Center(CustomPaint(r.ImageW, r.ImageH, func(pc *rendering.PaintContext, size rendering.Size) {
			paintResultIllustration(pc, size, glyphs, sw, sh)
		}, false, nil)))
	case "icon":
		ip := IconProps{Name: r.IconName, Variant: "filled"}
		ip.Size, ip.SizeSet = r.IconFontSize, true
		ip.Color, ip.ColorSet = colorString(r.IconColor), true
		items = append(items, Center(Padding(EdgeInsets{Bottom: r.IconMarginBottom}, Icon(ip))))
	}
	if r.HasTitle {
		// 官方 title marginBlock=8 与相邻区块做 CSS margin 折叠（取 max，不相加）：
		// icon 底距 24 吞掉 title 顶 8 → title 顶距仅 image 态（无 icon 底距）保留 8；
		// title 底 8 仅在有 subtitle 时生效（否则被 extra/body 的 24 顶距吞掉）。
		top := 0.0
		if r.Kind == "image" {
			top = r.TitleMarginBlock
		}
		bottom := 0.0
		if r.HasSubTitle || (p.Extra == nil && p.Children == nil) {
			bottom = r.TitleMarginBlock
		}
		items = append(items, Center(Padding(EdgeInsets{Top: top, Bottom: bottom},
			Text(p.Title, TextSize(r.TitleFontSize), TextColor(r.TitleColor),
				TextLineHeight(r.TitleLineHeight)))))
	}
	if r.HasSubTitle {
		items = append(items, Center(Text(p.SubTitle, TextSize(r.SubTitleFontSize),
			TextColor(seed.ColorTextDescription))))
	}
	if p.Children != nil {
		body := Padding(EdgeInsets{Top: r.BodyPadV, Bottom: r.BodyPadV,
			Left: r.BodyPadH, Right: r.BodyPadH}, p.Children)
		items = append(items, Padding(EdgeInsets{Top: r.BodyMarginTop},
			DecoratedBox(PrimDecorSpec{Bg: r.BodyBg}, body)))
	}
	if p.Extra != nil {
		items = append(items, Padding(EdgeInsets{Top: r.ExtraMarginTop}, Center(p.Extra)))
	}

	root := resultRootWidget{children: items}
	return Padding(EdgeInsets{Top: r.RootPadV, Bottom: r.RootPadV,
		Left: r.RootPadH, Right: r.RootPadH}, root)
}

// resultRootWidget is a shrink-height cross-centered column（官方 icon/title/
// subtitle textAlign center 语义，私有不扩面，同 Empty）.
type resultRootWidget struct{ children []Widget }

func (w resultRootWidget) childWidgets() []Widget { return w.children }

func (w resultRootWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	return prim.NewFlexBoxMin(false, 0, prim.CrossCenter, ctx.Dir(), children)
}
