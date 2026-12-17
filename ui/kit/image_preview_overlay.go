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

// image_preview_overlay.go — shared full-window image preview overlay
// (antd Image.PreviewGroup shape): mask + centered scaled/rotated image +
// toolbar + group prev/next counting. State (open/current/transform) stays
// with the caller; this widget renders one snapshot and reports verbs.

import (
	"math"

	"github.com/energye/gpui/render"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// ImagePreviewOverlayProps configures one preview snapshot.
type ImagePreviewOverlayProps struct {
	TrackID string
	Width   float64
	Height  float64
	Images  []*render.ImageBuf
	Current int
	Scale   float64
	Rotate  int
	OffsetX float64
	OffsetY float64
	// Mask default true; MaskSet distinguishes explicit false.
	Mask    bool
	MaskSet bool
	// Movable default true.
	Movable    bool
	MovableSet bool

	OnClose  func()
	OnZoom   func(direction int)
	OnRotate func(direction int)
	OnStep   func(delta int)
	OnDrag   func(dx, dy float64)
	// Custom preview slots（官方 cover/actionsRender/closeIcon/imageRender）.
	Cover       Widget
	Actions     Widget
	CloseIcon   Widget
	ImageRender func(original Widget, info ImageRenderInfo) Widget
}

// ImagePreviewOverlay builds the full-window preview layer.
func ImagePreviewOverlay(props ImagePreviewOverlayProps) Widget {
	return imagePreviewOverlayBuilder{props: props}
}

type imagePreviewOverlayBuilder struct{ props ImagePreviewOverlayProps }

func (b imagePreviewOverlayBuilder) Build(ctx BuildContext) Widget {
	p := b.props
	seed := ctx.Theme()
	rtl := ctx.Dir() == ScopeDirRTL
	maskCol := seed.ColorBgMask
	if p.MaskSet && !p.Mask {
		maskCol = theme.Color{}
	}
	var mask Widget = SizedBox(p.Width, p.Height, nil)
	if p.Cover != nil {
		mask = p.Cover
	} else if maskCol.A > 0 {
		mc := maskCol
		mp := prim.NewCustomPaint(p.Width, p.Height, func(pc *rendering.PaintContext, size rendering.Size) {
			rendering.FillRect(pc, 0, 0, size.Width, size.Height, mc.R, mc.G, mc.B, mc.A)
		}, true, nil)
		mask = renderObjectWidget{ro: mp} // visual mask only; close via toolbar/Esc
	}

	current := p.Current
	if current < 0 {
		current = 0
	}
	if len(p.Images) > 0 && current >= len(p.Images) {
		current = len(p.Images) - 1
	}
	var buf *render.ImageBuf
	if current >= 0 && current < len(p.Images) {
		buf = p.Images[current]
	}
	var img Widget = SizedBox(0, 0, nil)
	imgW, imgH := 0.0, 0.0
	if buf != nil {
		bw, bh := float64(buf.Width()), float64(buf.Height())
		if bw > 0 && bh > 0 {
			fit := math.Min(p.Width*0.8/bw, p.Height*0.8/bh)
			if fit > 1 {
				fit = 1
			}
			scale := p.Scale
			if scale <= 0 {
				scale = 1
			}
			imgW = bw * fit * scale
			imgH = bh * fit * scale
			im := rendering.NewRenderImage(imgW, imgH)
			im.SetImage(buf)
			var ro rendering.RenderObject = im
			if p.Rotate%360 != 0 {
				tr := rendering.NewRenderTransform(ro)
				tr.SetRotation(float64(p.Rotate) * math.Pi / 180)
				tr.FixedWidth, tr.FixedHeight = imgW, imgH
				ro = tr
			}
			img = renderObjectWidget{ro: ro}
			movable := true
			if p.MovableSet {
				movable = p.Movable
			}
			if movable && p.OnDrag != nil {
				img = GestureBox(img, GestureProps{Label: "image-drag-" + p.TrackID,
					OnDragDelta: func(dx, dy float64) { p.OnDrag(dx, dy) }})
			}
		}
	}

	tool := RowSpacing(8,
		previewToolBtn(seed, "zoom-out", func() { p.OnZoom(-1) }),
		previewToolBtn(seed, "zoom-in", func() { p.OnZoom(1) }),
		previewToolBtn(seed, "rotate-left", func() { p.OnRotate(-90) }),
		previewToolBtn(seed, "rotate-right", func() { p.OnRotate(90) }),
		previewToolBtn(seed, "close", p.OnClose),
	)

	kids := []Widget{
		mask,
		Positioned(p.Width/2-imgW/2+p.OffsetX, p.Height/2-imgH/2+p.OffsetY, img),
		Positioned(imagePreviewToolX(rtl, p.Width), 16, tool),
	}
	if len(p.Images) > 1 {
		if current > 0 {
			icon := "left"
			if rtl {
				icon = "right"
			}
			kids = append(kids, Positioned(imagePreviewNavX(rtl, true, p.Width), p.Height/2-16, previewToolBtn(seed, icon, func() { p.OnStep(-1) })))
		}
		if current < len(p.Images)-1 {
			icon := "right"
			if rtl {
				icon = "left"
			}
			kids = append(kids, Positioned(imagePreviewNavX(rtl, false, p.Width), p.Height/2-16, previewToolBtn(seed, icon, func() { p.OnStep(1) })))
		}
		count := prim.NewLabel(prim.LabelProps{
			Text:  formatSliderNumber(float64(current+1)) + " / " + formatSliderNumber(float64(len(p.Images))),
			Style: prim.TextStyle{FontSize: 14, Color: seed.ColorTextLightSolid, HasColor: true, Weight: 400},
			Seed:  seed,
			Face:  ctx.Face(),
		})
		kids = append(kids, Positioned(p.Width/2-20, p.Height-40, renderObjectWidget{ro: count}))
	}
	return Stack(kids...)
}

// imagePreviewToolX anchors the operations bar at the inline-start edge in
// RTL and inline-end in LTR（官方方向感知定位）.
func imagePreviewToolX(rtl bool, width float64) float64 {
	if rtl {
		return 0
	}
	return width - 190
}

// imagePreviewNavX swaps the physical prev/next anchors under RTL.
func imagePreviewNavX(rtl, prev bool, width float64) float64 {
	if prev {
		if rtl {
			return width - 48
		}
		return 16
	}
	if rtl {
		return 16
	}
	return width - 48
}

func previewToolBtn(seed theme.Tokens, icon string, onTap func()) Widget {
	if onTap == nil {
		onTap = func() {}
	}
	size := theme.ComponentTokenNumber(seed, "Image", "previewOperationSize", 18)
	col := theme.ComponentTokenColor(seed, "Image", "previewOperationColor", seed.ColorTextLightSolid)
	return GestureBox(Icon(IconProps{Name: icon, Size: size, Color: colorString(col), ColorSet: true}),
		GestureProps{Label: "image-tool-" + icon, OnTap: onTap})
}
