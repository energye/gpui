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

// upload_widget.go — Upload 声明式组件（复用 G6 UploadInstance 文件语义：
// 文件列表 text/picture-card 渲染 + 触发按钮 + 移除；禁图资产，缩略图色块占位）。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// UploadInstanceWidget owns one mounted Upload render tree (G6 语义 + 组件油漆).
type UploadInstanceWidget struct {
	core   *UploadInstance
	props  UploadProps
	ctx    ScopeCtx
	r      UploadPaintResolved
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	canvas *rendering.AbsoluteBox
	outer  rendering.RenderObject
	// onChanged rebuilds the owning widget state after file add/remove so the
	// declarative host re-renders the new list size.
	onChanged func()
}

// UploadPaintResolved carries Upload paint geometry.
type UploadPaintResolved struct {
	InputResolved
	RowHeight   float64
	CardSize    float64
	TriggerIcon float64
}

// ResolveUploadPaint resolves Upload paint geometry.
func ResolveUploadPaint(seed theme.Tokens, p UploadProps) UploadPaintResolved {
	base := ResolveInput(seed, InputProps{Disabled: p.Disabled})
	return UploadPaintResolved{
		InputResolved: base,
		RowHeight:     base.Height,
		CardSize:      104,
		TriggerIcon:   seed.FontSizeIcon * 2,
	}
}

// BuildUploadWidget constructs one Upload render subtree.
func BuildUploadWidget(ctx ScopeCtx, p UploadProps) *UploadInstanceWidget {
	c := ctx.Normalize()
	in := &UploadInstanceWidget{props: p, ctx: c, r: ResolveUploadPaint(c.Theme, p)}
	in.core = newUploadInstance(c, p)
	in.refresh()
	return in
}

// Core exposes the G6 semantic kernel.
func (in *UploadInstanceWidget) Core() *UploadInstance { return in.core }

func (in *UploadInstanceWidget) width() float64 {
	if in.props.ListType == UploadListPictureCard || in.props.ListType == UploadListPictureCircle {
		return in.r.CardSize*3 + 16
	}
	return 360
}

// refresh rebuilds the render tree.
func (in *UploadInstanceWidget) refresh() {
	in.r = ResolveUploadPaint(in.ctx.Theme, in.props)
	files := in.core.FileList()
	w := in.width()
	h := in.heightFor(files)

	in.face = prim.NewCustomPaint(w, h, in.paint, true, nil)
	in.face.SetDebugName("upload-" + in.props.AriaLabel)

	in.canvas = rendering.NewAbsoluteBox(w, h)
	in.canvas.Place(in.face, 0, 0)

	outer := rendering.RenderObject(in.canvas)
	in.region = nil
	if !in.props.Disabled {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Label: in.props.AriaLabel,
		}, in.canvas)
		reg.SetDebugName("upload-" + in.props.AriaLabel)
		reg.OnTapAt = in.onTapAt
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

func (in *UploadInstanceWidget) heightFor(files []UploadFile) float64 {
	if in.props.ListType == UploadListPictureCard || in.props.ListType == UploadListPictureCircle {
		return in.r.CardSize + 16
	}
	h := in.r.Height
	if in.props.ShowUploadList || !in.props.ShowUploadSet {
		h += float64(len(files)) * in.r.RowHeight
	}
	return h
}

func (in *UploadInstanceWidget) onTapAt(x, y float64) {
	files := in.core.FileList()
	triggerH := in.r.Height
	if y < triggerH {
		// 单选模式：取新文件前清空旧列表（官方 single 语义）。
		if !in.props.Multiple && len(files) > 0 {
			for _, f := range files {
				in.core.Remove(f.UID)
			}
		}
		in.core.PickFromHost()
		in.refresh()
		in.notifyChanged()
		return
	}
	row := int((y - triggerH) / in.r.RowHeight)
	if row < 0 || row >= len(files) {
		return
	}
	w := in.width()
	if x >= w-32 && x <= w-8 {
		in.core.Remove(files[row].UID)
		in.refresh()
		in.notifyChanged()
	}
}

func (in *UploadInstanceWidget) notifyChanged() {
	if in.onChanged != nil {
		in.onChanged()
	}
}

func (in *UploadInstanceWidget) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	w := size.Width
	files := in.core.FileList()

	if in.props.ListType == UploadListPictureCard || in.props.ListType == UploadListPictureCircle {
		in.paintPictureCard(pc, w, files)
		return
	}

	rendering.StrokeRectBorder(pc, 0, 0, w, r.Height, r.Radius, 1, r.Border.R, r.Border.G, r.Border.B, r.Border.A)
	label := in.props.TriggerLabel
	if label == "" {
		label = "Click to Upload"
	}
	in.paintText(pc, label, r.PadInline, r.Height/2, r.FontSize, r.TextColor)

	if in.props.ShowUploadList || !in.props.ShowUploadSet {
		for i, f := range files {
			ry := r.Height + float64(i)*r.RowHeight
			col := r.TextColor
			if f.Status == UploadStatusError {
				col = r.ErrorBorder
			}
			in.paintText(pc, f.Name, r.PadInline, ry+r.RowHeight/2, r.FontSize, col)
			rendering.FillRect(pc, w-24, ry+r.RowHeight/2-6, 12, 12, r.PlaceholderColor.R, r.PlaceholderColor.G, r.PlaceholderColor.B, r.PlaceholderColor.A*0.7)
		}
	}
}

func (in *UploadInstanceWidget) paintPictureCard(pc *rendering.PaintContext, w float64, files []UploadFile) {
	r := in.r
	card := r.CardSize
	gap := 8.0
	cols := 3
	for i, f := range files {
		col := i % cols
		cx := float64(col) * (card + gap)
		rendering.FillRoundRect(pc, cx, 0, card, card, r.Radius, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A)
		rendering.StrokeRectBorder(pc, cx, 0, card, card, r.Radius, 1, r.Border.R, r.Border.G, r.Border.B, r.Border.A)
		in.paintText(pc, truncName(f.Name, 10), cx+6, card/2, r.FontSize-2, r.TextColor)
	}
	ti := len(files)
	if UploadTriggerVisible(len(files), in.props.MaxCount) {
		cx := float64(ti%cols) * (card + gap)
		rendering.StrokeRectBorder(pc, cx, 0, card, card, r.Radius, 1, r.Border.R, r.Border.G, r.Border.B, r.Border.A)
		plusX := cx + card/2
		rendering.FillRect(pc, plusX-r.TriggerIcon/2, card/2-r.TriggerIcon/4, r.TriggerIcon, r.TriggerIcon/2, r.PlaceholderColor.R, r.PlaceholderColor.G, r.PlaceholderColor.B, r.PlaceholderColor.A)
	}
}

func (in *UploadInstanceWidget) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{
		Text:  text,
		Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400},
		Seed:  in.ctx.Theme,
		Face: in.ctx.Face,
	})
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, x, cy - th/2)
}

// Outer returns the render root.
func (in *UploadInstanceWidget) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the control edges.
func (in *UploadInstanceWidget) Size() (float64, float64) {
	return in.width(), in.heightFor(in.core.FileList())
}

// updateProps swaps props and refreshes.
func (in *UploadInstanceWidget) updateProps(p UploadProps) {
	in.props = p
	in.core.Update(in.ctx, p)
	in.refresh()
}

// truncName truncates a name to max runes with ellipsis.
func truncName(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}
