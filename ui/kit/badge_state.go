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
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// Badge builds one antd Badge (count/dot/status × wrapper/standalone).
func Badge(props BadgeProps) Widget { return badgeWidget{props: props} }

type badgeWidget struct{ props BadgeProps }

func (w badgeWidget) CreateState() State { return &badgeState{props: w.props} }

type badgeState struct {
	StateBase
	props BadgeProps
	// wrapped indicator geometry cached for leave ghost positioning.
	lastLeft, lastTop, lastW, lastH float64
	hasLast                         bool
}

func (s *badgeState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(badgeWidget); ok {
		s.props = w.props
	}
}

func (s *badgeState) Build(ctx BuildContext) Widget {
	p := s.props
	seed := ctx.Theme()
	res := ResolveBadge(seed, p)

	if res.Mode == "hidden" {
		z := badgeZoomWidget{visible: false}
		if p.Child == nil {
			return z // always mounted so a later 0→n can play enter zoom
		}
		left, top := s.lastLeft, s.lastTop
		if !s.hasLast {
			left, top = p.ChildW, -p.ChildH/2
		}
		return Stack(p.Child, Positioned(left, top, z))
	}

	// status：点 + 文本横排（独立形态）。
	if res.Mode == "status" {
		var dot Widget
		if res.Processing {
			dot = processingDotWidget{bg: res.Bg, size: res.StatusSize, shadow: res.ShadowColor, shadowSize: res.ShadowSize}
		} else {
			dot = badgeCircle(res.StatusSize, res.Bg, theme.Color{}, 0)
		}
		if p.Text != "" {
			return RowSpacing(seed.MarginXS, dot,
				Text(p.Text, TextSize(seed.FontSize), TextColor(seed.ColorText)))
		}
		return dot
	}

	ind := badgeIndicator(ctx, res, p)
	zoom := badgeZoomWidget{child: ind, visible: true}
	if p.Child == nil {
		// 独立使用：indicator 行内（无 translate）。
		if p.Href != "" {
			return Interactive(zoom, p.OnLinkClick, false, p.Title)
		}
		return zoom
	}

	// 包裹形态：Stack(child, indicator@右上角 translate(50%,-50%) + offset)。
	iw, ih := badgeIndicatorSize(ctx, res, p)
	rtl := ctx.Dir() == scope.DirRTL
	left := badgeIndicatorLeft(rtl, p.ChildW, iw, p.Offset[0])
	top := -ih/2 + p.Offset[1]
	s.lastLeft, s.lastTop, s.lastW, s.lastH = left, top, iw, ih
	s.hasLast = true
	stack := Stack(p.Child, Positioned(left, top, zoom))
	if p.Href != "" {
		return Interactive(stack, p.OnLinkClick, false, p.Title)
	}
	return stack
}

// badgeIndicatorLeft mirrors translate(50%,-50%) → translate(-50%,-50%) in RTL.
func badgeIndicatorLeft(rtl bool, childW, iw, offset float64) float64 {
	if rtl {
		return -iw/2 - offset
	}
	return childW - iw/2 + offset
}

// ribbonLeft mirrors placement start/end under RTL（方位=物理边反转）.
func ribbonLeft(rtl bool, childW, ribbonW, offset float64, placement string) float64 {
	left := childW - ribbonW + offset
	if placement == "start" {
		left = -offset
	}
	if rtl {
		return childW - left - ribbonW
	}
	return left
}

// Ribbon builds Badge.Ribbon（缎带 + 折角）。
func Ribbon(props RibbonProps) Widget { return ribbonWidget{props: props} }

type ribbonWidget struct{ props RibbonProps }

func (w ribbonWidget) CreateState() State { return &ribbonState{props: w.props} }

type ribbonState struct {
	StateBase
	props RibbonProps
}

func (s *ribbonState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(ribbonWidget); ok {
		s.props = w.props
	}
}

func (s *ribbonState) Build(ctx BuildContext) Widget {
	p := s.props
	seed := ctx.Theme()
	res := ResolveRibbon(seed, p)
	rtl := ctx.Dir() == scope.DirRTL

	label := prim.NewLabel(prim.LabelProps{
		Text:  p.Text,
		Style: prim.TextStyle{FontSize: seed.FontSizeSM, Color: res.TextColor, HasColor: true},
		Seed:  seed,
		Face:  ctx.Face(),
	})
	rw := label.MeasureWidth(p.Text) + res.PaddingH*2

	corner := prim.NewCustomPaint(res.Offset, res.Offset, func(pc *rendering.PaintContext, sz rendering.Size) {
		// 折角三角（官方 border trick 等价）。
		path := rendering.NewPath()
		mx := func(x float64) float64 {
			if rtl {
				return sz.Width - x
			}
			return x
		}
		if res.Placement == "end" {
			path.MoveTo(mx(0), 0)
			path.LineTo(mx(sz.Width), 0)
			path.LineTo(mx(0), sz.Height)
		} else {
			path.MoveTo(mx(sz.Width), 0)
			path.LineTo(mx(sz.Width), sz.Height)
			path.LineTo(mx(0), 0)
		}
		path.Close()
		cc := res.CornerColor
		rendering.FillPath(pc, path, cc.R, cc.G, cc.B, cc.A)
	}, false, nil)

	ribbon := SizedBox(rw, res.Height, DecoratedBox(PrimDecorSpec{
		FixedW: rw, FixedH: res.Height,
		Bg: res.Bg, Radius: res.Radius,
	}, Center(Text(p.Text, TextSize(seed.FontSizeSM), TextColor(res.TextColor)))))

	cornerX := 0.0
	if res.Placement == "end" {
		cornerX = rw - res.Offset
	}
	if rtl {
		cornerX = rw - cornerX - res.Offset
	}
	ribbonCol := Stack(ribbon, Positioned(cornerX, res.Height, SizedBox(res.Offset, res.Offset, renderObjectWidget{ro: corner})))

	left := ribbonLeft(rtl, p.ChildW, rw, res.Offset, res.Placement)
	return Stack(p.Child, Positioned(left, res.Offset, ribbonCol))
}
