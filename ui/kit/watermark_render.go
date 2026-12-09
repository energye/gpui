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

// watermark_render.go — 印层绘制：背景块 repeat（官方 useClips 交错三枚印）
// + 每枚印按 rotate 绕自身中心旋转，文本按行 textAlign 锚定在印中线。
// 印层 HitTransparent：叠在 children 之上但不吃命中（官方 pointer-events:none）。

// watermarkMarkWidget paints the repeating mark layer above the content.
type watermarkMarkWidget struct {
	w, h float64
	res  WatermarkResolved
	face Face
}

func (w watermarkMarkWidget) Render(ctx BuildContext) rendering.RenderObject {
	ro := prim.NewCustomPaint(w.w, w.h, w.paint, true, nil)
	ro.SetHitTransparent(true)
	ro.SetDebugName("watermark-mark")
	return ro
}

func (w watermarkMarkWidget) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil || size.Width <= 0 || size.Height <= 0 {
		return
	}
	t := w.res.Tile
	if t.TileW <= 0 || t.TileH <= 0 {
		return
	}
	if len(w.res.Lines) == 0 && w.res.ImageBuf == nil {
		return
	}
	pc.PushClipRect(0, 0, size.Width, size.Height)
	var labels []*rendering.RenderText
	if w.res.ImageBuf == nil {
		labels = make([]*rendering.RenderText, len(w.res.Lines))
		for i, ln := range w.res.Lines {
			lbl := prim.NewLabel(prim.LabelProps{
				Text: ln.Text,
				Style: prim.TextStyle{
					FontSize: ln.FontSize, Color: ln.Color, HasColor: true,
					Weight: prim.FontWeight(ln.Weight), Family: ln.Family,
				},
				Face: w.face, Seed: w.res.Seed,
			})
			if ln.Italic {
				lbl.SetItalic(true)
			}
			labels[i] = lbl
		}
	}
	startX := w.res.OffX - w.res.GapX/2
	startY := w.res.OffY - w.res.GapY/2
	for ty := startY; ty < size.Height; ty += t.TileH {
		for tx := startX; tx < size.Width; tx += t.TileW {
			for _, m := range t.Marks {
				w.paintMark(pc, tx+m.X, ty+m.Y, labels)
			}
		}
	}
	pc.PopClip()
}

// paintMark draws one mark whose center is at local (cx, cy).
func (w watermarkMarkWidget) paintMark(pc *rendering.PaintContext, cx, cy float64, labels []*rendering.RenderText) {
	rad := w.res.Tile.RotateRad
	if rad != 0 {
		pc.Save()
		pc.RotateAbout(rad, cx, cy)
		defer pc.RestoreCanvas()
	}
	if w.res.ImageBuf != nil {
		rendering.DrawImageBuf(pc, w.res.ImageBuf, cx-w.res.MarkW/2, cy-w.res.MarkH/2, w.res.MarkW, w.res.MarkH)
		return
	}
	top := cy - w.res.MarkH/2
	acc := 0.0
	for i, ln := range w.res.Lines {
		lbl := labels[i]
		x := cx
		switch ln.Align {
		case "left", "start":
		case "right", "end":
			x = cx - ln.Width
		default: // center
			x = cx - ln.Width/2
		}
		pc.PaintChildAt(lbl, x, top+acc)
		acc += ln.Height + watermarkFontGap
	}
}

// WatermarkInstance carries the resolved logical geometry (facts; no render
// tree — the painted layer is watermarkMarkWidget inside the widget tree).
type WatermarkInstance struct {
	r WatermarkResolved
}

// BuildWatermark resolves one watermark without a face (facts/logic lane).
func BuildWatermark(ctx ScopeCtx, p WatermarkProps) *WatermarkInstance {
	c := ctx.Normalize()
	return &WatermarkInstance{r: ResolveWatermark(c.Theme, p, nil)}
}

// MarkCount reports how many repeat cells cover the container.
func (in *WatermarkInstance) MarkCount() int {
	r := in.r
	return WatermarkTileCount(r.Tile, r.BoxW, r.BoxH, r.OffX, r.OffY, r.GapX, r.GapY)
}

// MarkSize reports the single-mark size.
func (in *WatermarkInstance) MarkSize() (float64, float64) { return in.r.MarkW, in.r.MarkH }

// TileSize reports the repeat tile size.
func (in *WatermarkInstance) TileSize() (float64, float64) { return in.r.Tile.TileW, in.r.Tile.TileH }

// Rotate reports the resolved rotation angle in degrees.
func (in *WatermarkInstance) Rotate() float64 { return in.r.RotateDeg }

// Gap reports the resolved gap.
func (in *WatermarkInstance) Gap() (float64, float64) { return in.r.GapX, in.r.GapY }

// Offset reports the resolved container offset.
func (in *WatermarkInstance) Offset() (float64, float64) { return in.r.OffX, in.r.OffY }

// LineCount reports the resolved content line count.
func (in *WatermarkInstance) LineCount() int { return len(in.r.Lines) }

// HasImage reports whether the image branch resolved.
func (in *WatermarkInstance) HasImage() bool { return in.r.ImageBased }

// ZIndex reports the resolved stacking value.
func (in *WatermarkInstance) ZIndex() float64 { return in.r.ZIndex }

// MarkBelow reports whether the mark layer sits beneath children (zIndex<0).
func (in *WatermarkInstance) MarkBelow() bool { return in.r.MarkBelow }
