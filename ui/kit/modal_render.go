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

// modal_render.go — Modal 实例（遮罩铺满 + 面板：title/content/footer 按钮）。
// 几何复用 G1 ComputeModalHostPanel；确认/取消按钮 OnTapAt 分区命中。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// ModalInstance owns one mounted Modal render tree.
type ModalInstance struct {
	props  ModalProps
	ctx    ScopeCtx
	open   bool
	panel  ModalHostPanelRect
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	outer  rendering.RenderObject
	okRect, cancelRect rendering.Rect
}

// BuildModal constructs one Modal render subtree.
func BuildModal(ctx ScopeCtx, p ModalProps) *ModalInstance {
	c := ctx.Normalize()
	in := &ModalInstance{props: p, ctx: c}
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
	return in
}

// IsOpen reports the modal state.
func (in *ModalInstance) IsOpen() bool { return in.open }

// SetOpen flips the modal.
func (in *ModalInstance) SetOpen(o bool) {
	in.open = o
	if o == false && in.props.AfterClose != nil {
		in.props.AfterClose()
	}
	in.refresh()
}

// PanelRect reports the panel geometry (facts).
func (in *ModalInstance) PanelRect() ModalHostPanelRect { return in.panel }

// refresh rebuilds the overlay face (mask + panel).
func (in *ModalInstance) refresh() {
	cfg := ModalToHostConfig(in.props)
	in.panel = ComputeModalHostPanel(in.props.ViewportW, in.props.ViewportH, cfg, 1000)
	// 页脚按钮几何（右对齐）。
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.ctx.Theme.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	btnH := 32.0
	by := in.panel.Y + in.panel.H - 16 - btnH
	okW := probe.MeasureWidth(in.props.OkText) + 24
	okX := in.panel.X + in.panel.W - 16 - okW
	in.okRect = rendering.Rect{Min: rendering.Point{X: okX, Y: by}, Max: rendering.Point{X: okX + okW, Y: by + btnH}}
	canW := probe.MeasureWidth(in.props.CancelText) + 24
	canX := okX - 8 - canW
	in.cancelRect = rendering.Rect{Min: rendering.Point{X: canX, Y: by}, Max: rendering.Point{X: canX + canW, Y: by + btnH}}

	in.face = prim.NewCustomPaint(in.props.ViewportW, in.props.ViewportH, in.paint, true, nil)
	in.face.SetDebugName("modal-" + in.props.TrackID)
	outer := rendering.RenderObject(in.face)
	if in.open {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.face)
		reg.OnTapAt = in.onTapAt
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// onTapAt routes ok/cancel/mask clicks.
func (in *ModalInstance) onTapAt(x, y float64) {
	if rectContains(in.okRect, x, y) {
		if in.props.OnOk != nil {
			in.props.OnOk()
		}
		return
	}
	if rectContains(in.cancelRect, x, y) {
		if in.props.OnCancel != nil {
			in.props.OnCancel()
		}
		in.SetOpen(false)
		return
	}
	// 遮罩点击关闭（maskClosable 默认 true）。
	if in.props.Mask && !rectContains(rendering.Rect{
		Min: rendering.Point{X: in.panel.X, Y: in.panel.Y},
		Max: rendering.Point{X: in.panel.X + in.panel.W, Y: in.panel.Y + in.panel.H},
	}, x, y) {
		closable := true
		if in.props.MaskClosable != nil {
			closable = *in.props.MaskClosable
		}
		if closable {
			if in.props.OnCancel != nil {
				in.props.OnCancel()
			}
			in.SetOpen(false)
		}
	}
}

// paint draws mask + panel + title + content + footer.
func (in *ModalInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	t := in.ctx.Theme
	// 遮罩。
	if in.props.Mask {
		m := t.ColorBgMask
		rendering.FillRect(pc, 0, 0, size.Width, size.Height, m.R, m.G, m.B, m.A)
	}
	// 面板。
	p := in.panel
	rendering.FillRoundRect(pc, p.X, p.Y, p.W, p.H, t.RadiusLG, t.ColorBgElevated.R, t.ColorBgElevated.G, t.ColorBgElevated.B, t.ColorBgElevated.A)
	// title。
	y := p.Y + 16
	if in.props.Title != "" {
		in.paintText(pc, in.props.Title, p.X+24, y+12, t.FontSizeLG, t.ColorTextHeading, 600)
		y += 32
	}
	// content。
	if in.props.Content != "" {
		in.paintText(pc, in.props.Content, p.X+24, y+10, t.FontSize, t.ColorText, 400)
	}
	// 关闭图标（右上）。
	if in.props.Closable {
		rendering.FillRect(pc, p.X+p.W-32, p.Y+16, 14, 14, t.ColorText.R, t.ColorText.G, t.ColorText.B, t.ColorText.A*0.6)
	}
	// 页脚按钮（Footer=true 时）。
	if in.props.Footer {
		in.paintButton(pc, in.cancelRect, in.props.CancelText, t.ColorText, theme.RGBA(0, 0, 0, 0), t.ColorBorder)
		if in.props.OkType == "default" {
			in.paintButton(pc, in.okRect, in.props.OkText, t.ColorText, theme.RGBA(0, 0, 0, 0), t.ColorBorder)
		} else {
			in.paintButton(pc, in.okRect, in.props.OkText, theme.Hex("#ffffff"), t.ColorPrimary, t.ColorPrimary)
		}
	}
}

func (in *ModalInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color, weight int) {
	if text == "" {
		return
	}
	w := 400
	if weight > 400 {
		w = 600
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: prim.FontWeight(w)}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, x, cy - th/2)
}

func (in *ModalInstance) paintButton(pc *rendering.PaintContext, rc rendering.Rect, text string, fg, bg, border theme.Color) {
	w := rc.Max.X - rc.Min.X
	h := rc.Max.Y - rc.Min.Y
	if bg.A > 0 {
		rendering.FillRoundRect(pc, rc.Min.X, rc.Min.Y, w, h, in.ctx.Theme.Radius, bg.R, bg.G, bg.B, bg.A)
	}
	if border.A > 0 {
		rendering.StrokeRectBorder(pc, rc.Min.X, rc.Min.Y, w, h, in.ctx.Theme.Radius, 1, border.R, border.G, border.B, border.A)
	}
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.ctx.Theme.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	tw := probe.MeasureWidth(text)
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: in.ctx.Theme.FontSize, Color: fg, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	pc.PaintChildAt(lbl, rc.Min.X + (w-tw)/2, rc.Min.Y + (h-in.ctx.Theme.FontSize*in.ctx.Theme.LineHeight)/2)
}

// Outer returns the overlay render root.
func (in *ModalInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// updateProps swaps props and refreshes.
func (in *ModalInstance) updateProps(p ModalProps) {
	in.props = p
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
}
