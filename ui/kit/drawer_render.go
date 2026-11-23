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

// drawer_render.go — Drawer 实例（遮罩 + 侧边面板：title/content/footer）。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// DrawerInstance owns one mounted Drawer render tree.
type DrawerInstance struct {
	props  DrawerProps
	ctx    ScopeCtx
	open   bool
	panel  rendering.Rect
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	outer  rendering.RenderObject
}

// BuildDrawer constructs one Drawer render subtree.
func BuildDrawer(ctx ScopeCtx, p DrawerProps) *DrawerInstance {
	c := ctx.Normalize()
	in := &DrawerInstance{props: p, ctx: c}
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
	return in
}

// IsOpen reports the drawer state.
func (in *DrawerInstance) IsOpen() bool { return in.open }

// SetOpen flips the drawer.
func (in *DrawerInstance) SetOpen(o bool) {
	in.open = o
	if in.props.AfterOpenChange != nil {
		in.props.AfterOpenChange(o)
	}
	in.refresh()
}

// CloseByKeyboard handles Esc close (consumes Keyboard; returns true if closed).
func (in *DrawerInstance) CloseByKeyboard() bool {
	if !in.open || !in.props.Keyboard {
		return false
	}
	if in.props.OnClose != nil {
		in.props.OnClose()
	}
	in.SetOpen(false)
	return true
}

// PanelRect reports the panel geometry (facts).
func (in *DrawerInstance) PanelRect() rendering.Rect { return in.panel }

// refresh rebuilds the overlay face + panel geometry.
func (in *DrawerInstance) refresh() {
	in.panel = computeDrawerPanel(in.props)
	in.face = prim.NewCustomPaint(in.props.ViewportW, in.props.ViewportH, in.paint, true, nil)
	in.face.SetDebugName("drawer-" + in.props.TrackID)
	outer := rendering.RenderObject(in.face)
	if in.open {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.face)
		reg.OnTapAt = in.onTapAt
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// computeDrawerPanel computes the side panel rect.
func computeDrawerPanel(p DrawerProps) rendering.Rect {
	size := DrawerSize(p)
	W, H := p.ViewportW, p.ViewportH
	switch p.Placement {
	case DrawerLeft:
		return rendering.Rect{Min: rendering.Point{X: 0, Y: 0}, Max: rendering.Point{X: size, Y: H}}
	case DrawerTop:
		return rendering.Rect{Min: rendering.Point{X: 0, Y: 0}, Max: rendering.Point{X: W, Y: size}}
	case DrawerBottom:
		return rendering.Rect{Min: rendering.Point{X: 0, Y: H - size}, Max: rendering.Point{X: W, Y: H}}
	default: // right
		return rendering.Rect{Min: rendering.Point{X: W - size, Y: 0}, Max: rendering.Point{X: W, Y: H}}
	}
}

// onTapAt routes mask click close.
func (in *DrawerInstance) onTapAt(x, y float64) {
	if rectContains(in.panel, x, y) {
		return
	}
	if in.props.Mask {
		closable := true
		if in.props.MaskClosable != nil {
			closable = *in.props.MaskClosable
		}
		if closable {
			if in.props.OnClose != nil {
				in.props.OnClose()
			}
			in.SetOpen(false)
		}
	}
}

// paint draws mask + side panel + title/content/footer.
func (in *DrawerInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	t := in.ctx.Theme
	if in.props.Mask {
		m := t.ColorBgMask
		rendering.FillRect(pc, 0, 0, size.Width, size.Height, m.R, m.G, m.B, m.A)
	}
	p := in.panel
	pw := p.Max.X - p.Min.X
	ph := p.Max.Y - p.Min.Y
	rendering.FillRect(pc, p.Min.X, p.Min.Y, pw, ph, t.ColorBgElevated.R, t.ColorBgElevated.G, t.ColorBgElevated.B, t.ColorBgElevated.A)
	// title（面板内 16 pad）。
	if in.props.Title != "" {
		in.paintText(pc, in.props.Title, p.Min.X+16, p.Min.Y+20, t.FontSizeLG, t.ColorTextHeading, 600)
	}
	// content。
	if in.props.Content != "" {
		in.paintText(pc, in.props.Content, p.Min.X+16, p.Min.Y+56, t.FontSize, t.ColorText, 400)
	}
	// extra（右上）。
	if in.props.Extra != "" {
		in.paintText(pc, in.props.Extra, p.Max.X-80, p.Min.Y+20, t.FontSize, t.ColorText, 400)
	}
	// 关闭图标（右上角，Closable）。
	if in.props.Closable {
		rendering.FillRect(pc, p.Max.X-28, p.Min.Y+16, 14, 14, t.ColorText.R, t.ColorText.G, t.ColorText.B, t.ColorText.A*0.6)
	}
	// footer（底部）。
	if in.props.Footer != "" {
		rendering.FillRect(pc, p.Min.X, p.Max.Y-48, pw, 1, t.ColorSplit.R, t.ColorSplit.G, t.ColorSplit.B, t.ColorSplit.A)
		in.paintText(pc, in.props.Footer, p.Min.X+16, p.Max.Y-24, t.FontSize, t.ColorText, 400)
	}
}

func (in *DrawerInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color, weight int) {
	if text == "" {
		return
	}
	w := 400
	if weight > 400 {
		w = 600
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: prim.FontWeight(w)}, Seed: in.ctx.Theme})
	th := fontSize * in.ctx.Theme.LineHeight
	lbl.SetOffset(rendering.Point{X: x, Y: cy - th/2})
	lbl.Paint(pc)
}

// Outer returns the overlay render root.
func (in *DrawerInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// updateProps swaps props and refreshes.
func (in *DrawerInstance) updateProps(p DrawerProps) {
	in.props = p
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
}
