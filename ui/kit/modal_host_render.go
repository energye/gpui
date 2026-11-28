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

import "github.com/energye/gpui/ui/rendering"

// ModalHostPanelRect is the pure panel geometry for one entry.
type ModalHostPanelRect struct {
	X, Y, W, H float64
	ZIndex     int
	Centered   bool
}

// ModalPanelLayout is the content-driven panel geometry: panel + header/body/
// footer bands + close and footer button rects (all viewport-local).
type ModalPanelLayout struct {
	ModalHostPanelRect
	PadTop, PadRight, PadBottom, PadLeft float64
	Header                               rendering.Rect
	Body                                 rendering.Rect
	Footer                               rendering.Rect
	Close                                rendering.Rect
	OkRect, CancelRect                   rendering.Rect
}

// ResolveModalHostWidth returns explicit width else 416 for confirm family.
func ResolveModalHostWidth(cfg ModalHostConfirmConfig) float64 {
	if cfg.WidthSet && cfg.Width > 0 {
		return cfg.Width
	}
	if cfg.Width > 0 && cfg.WidthSet {
		return cfg.Width
	}
	return 416
}

// ComputeModalPanel lays out one Modal panel from its content (antd 6.5.1:
// panel height is content-driven; the container never fixes it).
//
//	header→body gap  = max(headerMarginBottom, paragraphMargin)  (margin collapse)
//	body→footer gap  = max(paragraphMargin, footerMarginTop)
//	body height      = lines*lineHeight + (lines-1)*paragraphMargin
func ComputeModalPanel(viewportW, viewportH, width float64, centered bool, zIndex int,
	ch ModalChrome, lines int, hasTitle, hasBody, hasFooter, hasClose bool,
	measure func(string) float64, okText, cancelText string) ModalPanelLayout {
	if width <= 0 {
		width = 520
	}
	if maxW := viewportW - 32; width > maxW {
		width = maxW
	}
	if lines < 0 {
		lines = 0
	}
	if !hasBody {
		lines = 0
	}
	headerH := 0.0
	if hasTitle {
		headerH = ch.HeaderLineHeight
	}
	bodyH := 0.0
	if lines > 0 {
		bodyH = float64(lines)*ch.BodyLineHeight + float64(lines-1)*ch.ParagraphMargin
	}
	headerGap := 0.0
	if hasTitle && lines > 0 {
		headerGap = maxFloat(ch.HeaderMarginBottom, ch.ParagraphMargin)
	}
	footerGap := 0.0
	footerH := 0.0
	if hasFooter {
		footerH = ch.ButtonHeight
		if lines > 0 {
			footerGap = maxFloat(ch.ParagraphMargin, ch.FooterMarginTop)
		}
	}
	h := ch.PadTop + headerH + headerGap + bodyH + footerGap + footerH + ch.PadBottom

	x := (viewportW - width) / 2
	y := 100.0
	if centered {
		y = (viewportH - h) / 2
	}
	if y+h > viewportH-24 {
		y = viewportH - h - 24
	}
	if y < 24 {
		y = 24
	}

	lay := ModalPanelLayout{
		ModalHostPanelRect: ModalHostPanelRect{X: x, Y: y, W: width, H: h, ZIndex: zIndex, Centered: centered},
		PadTop:             ch.PadTop, PadRight: ch.PadRight, PadBottom: ch.PadBottom, PadLeft: ch.PadLeft,
	}
	innerW := width - ch.PadLeft - ch.PadRight
	cursor := y + ch.PadTop
	if hasTitle {
		lay.Header = rectXYWH(x+ch.PadLeft, cursor, innerW, headerH)
		cursor += headerH + headerGap
	}
	if lines > 0 {
		lay.Body = rectXYWH(x+ch.PadLeft, cursor, innerW, bodyH)
		cursor += bodyH + footerGap
	}
	if hasFooter {
		lay.Footer = rectXYWH(x+ch.PadLeft, cursor, innerW, footerH)
		btnH := ch.ButtonHeight
		pad := ch.ButtonPadH + 1 // button paddingInline + 1px border each side
		okW := measure(okText) + 2*pad
		okRight := lay.Footer.Max.X
		lay.OkRect = rectXYWH(okRight-okW, cursor+(footerH-btnH)/2, okW, btnH)
		canW := measure(cancelText) + 2*pad
		lay.CancelRect = rectXYWH(lay.OkRect.Min.X-ch.ButtonGap-canW, cursor+(footerH-btnH)/2, canW, btnH)
	}
	if hasClose {
		lay.Close = rectXYWH(x+width-ch.CloseInset-ch.CloseSize, y+ch.CloseInset, ch.CloseSize, ch.CloseSize)
	}
	return lay
}

func rectXYWH(x, y, w, h float64) rendering.Rect {
	return rendering.Rect{Min: rendering.Point{X: x, Y: y}, Max: rendering.Point{X: x + w, Y: y + h}}
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// ZIndexForDepth returns base + depth*10 stacking.
func ZIndexForDepth(base, depth int) int {
	if base == 0 {
		base = 1000
	}
	if depth < 0 {
		depth = 0
	}
	return base + depth*10
}
