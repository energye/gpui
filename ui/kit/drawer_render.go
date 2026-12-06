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

// drawer_render.go — Drawer 实例（遮罩 + 侧边面板：header/body/footer）。
// 几何按官方 6.5.1 读数：header padding 16/24（compact 8/16）+ 下边线 1，
// 关闭按钮 fontSizeLG+paddingXS，body padding paddingLG。

import (
	"strings"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// DrawerLayout is the resolved panel + band geometry (viewport-local).
type DrawerLayout struct {
	Panel   rendering.Rect
	Header  rendering.Rect
	Close   rendering.Rect
	Title   rendering.Rect
	Body    rendering.Rect
	Footer  rendering.Rect
	HasHead bool
	HasFoot bool
}

// DrawerInstance owns one mounted Drawer render tree.
type DrawerInstance struct {
	props  DrawerProps
	ctx    ScopeCtx
	open   bool
	chrome DrawerChrome
	lines  []string
	layout DrawerLayout
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	outer  rendering.RenderObject
	// 入场/离场：mask 淡入淡出 + 面板侧滑（motionDurationMid）.
	motion        float64
	closing       bool
	animating     bool
	onMotionStart func()
	onChanged     func()
}

// BuildDrawer constructs one Drawer render subtree.
func BuildDrawer(ctx ScopeCtx, p DrawerProps) *DrawerInstance {
	c := ctx.Normalize()
	in := &DrawerInstance{props: p, ctx: c, motion: 1}
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
	return in
}

// IsOpen reports the drawer state.
func (in *DrawerInstance) IsOpen() bool { return in.open && !in.closing }

// Visible reports whether the overlay must still be painted.
func (in *DrawerInstance) Visible() bool { return in.open }

// SetOpen flips the drawer.
func (in *DrawerInstance) SetOpen(o bool) {
	if o {
		if in.open && !in.closing {
			return
		}
		in.open = true
		in.closing = false
		in.motion = 1
		in.animating = false
		if in.motionOn() {
			in.motion = 0
			in.animating = true
			if in.onMotionStart != nil {
				in.onMotionStart()
			}
		}
	} else {
		if !in.open || in.closing {
			return
		}
		if in.motionOn() {
			in.closing = true
			in.animating = true
			if in.onMotionStart != nil {
				in.onMotionStart()
			}
		} else {
			in.finishClose()
			return
		}
	}
	if in.props.AfterOpenChange != nil {
		in.props.AfterOpenChange(o)
	}
	in.refresh()
}

// CloseByKeyboard fires onClose when the keyboard option is on.
func (in *DrawerInstance) CloseByKeyboard() bool {
	if !in.open {
		return false
	}
	kb := true
	if in.props.KeyboardSet {
		kb = in.props.Keyboard
	}
	if !kb {
		return false
	}
	if in.props.OnClose != nil {
		in.props.OnClose()
	}
	return true
}

// HandleKey routes one key event into the drawer (window overlay interceptor).
func (in *DrawerInstance) HandleKey(ev input.KeyEvent) bool {
	if ev.Pressed && ev.Key == input.KeyEscape {
		return in.CloseByKeyboard()
	}
	return false
}

// finishClose removes the overlay after leave animation.
func (in *DrawerInstance) finishClose() {
	in.open = false
	in.closing = false
	in.motion = 0
	in.animating = false
	in.refresh()
	if in.onChanged != nil {
		in.onChanged()
	}
}

func (in *DrawerInstance) motionOn() bool {
	return in.ctx.Motion.MotionEnabled() && !in.ctx.Motion.ReducedMotion
}

func (in *DrawerInstance) advanceMotion(dt float64) bool {
	if !in.motionOn() {
		in.motion = 1
		in.animating = false
		if in.closing {
			in.finishClose()
		}
		return false
	}
	dur := motionSeconds(in.ctx.Theme.MotionDurationMid)
	if dur <= 0 {
		dur = 0.2
	}
	step := dt / dur
	if in.closing {
		in.motion -= step
		if in.motion <= 0 {
			in.finishClose()
			return false
		}
	} else if in.motion < 1 {
		in.motion += step
		if in.motion > 1 {
			in.motion = 1
		}
	}
	if in.motion >= 1 && !in.closing {
		in.animating = false
	}
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
	return in.motionRunning()
}

func (in *DrawerInstance) motionRunning() bool {
	return in.animating && in.motionOn()
}

// PanelRect reports the panel geometry (facts).
func (in *DrawerInstance) PanelRect() rendering.Rect { return in.layout.Panel }

// Layout reports the full drawer layout (facts).
func (in *DrawerInstance) Layout() DrawerLayout { return in.layout }

// refresh rebuilds the overlay face + panel geometry.
func (in *DrawerInstance) refresh() {
	in.chrome = ResolveDrawerChrome(in.ctx.Theme)
	in.lines = splitDrawerLines(in.props.Content)
	in.layout = ComputeDrawerLayout(in.props, in.chrome)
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

// ComputeDrawerLayout resolves the side panel and its bands.
func ComputeDrawerLayout(p DrawerProps, ch DrawerChrome) DrawerLayout {
	size := DrawerSize(p)
	W, H := p.ViewportW, p.ViewportH
	panel := rendering.Rect{Min: rendering.Point{X: W - size, Y: 0}, Max: rendering.Point{X: W, Y: H}}
	switch p.Placement {
	case DrawerLeft:
		panel = rendering.Rect{Min: rendering.Point{X: 0, Y: 0}, Max: rendering.Point{X: size, Y: H}}
	case DrawerTop:
		panel = rendering.Rect{Min: rendering.Point{X: 0, Y: 0}, Max: rendering.Point{X: W, Y: size}}
	case DrawerBottom:
		panel = rendering.Rect{Min: rendering.Point{X: 0, Y: H - size}, Max: rendering.Point{X: W, Y: H}}
	}
	lay := DrawerLayout{Panel: panel}
	lay.HasHead = p.Title != "" || p.Closable || p.Extra != ""
	lay.HasFoot = p.Footer != ""
	top := panel.Min.Y
	if lay.HasHead {
		headH := ch.PadBlock*2 + ch.LineHeight + ch.BorderWidth
		lay.Header = rectXYWH(panel.Min.X, top, panel.Max.X-panel.Min.X, headH)
		lay.Close = rectXYWH(panel.Min.X+ch.PadInline,
			panel.Min.Y+ch.PadBlock+(ch.LineHeight-ch.CloseSize)/2, ch.CloseSize, ch.CloseSize)
		titleX := lay.Close.Max.X + ch.CloseMargin
		lay.Title = rectXYWH(titleX, panel.Min.Y+ch.PadBlock, panel.Max.X-ch.PadInline-titleX, ch.LineHeight)
		top = lay.Header.Max.Y
	}
	footH := 0.0
	if lay.HasFoot {
		footH = ch.FooterPadBlock*2 + ch.FontSize*inLineFactor
		lay.Footer = rectXYWH(panel.Min.X, panel.Max.Y-footH, panel.Max.X-panel.Min.X, footH)
	}
	lay.Body = rectXYWH(panel.Min.X, top, panel.Max.X-panel.Min.X, panel.Max.Y-top-footH)
	return lay
}

// inLineFactor is the browser "normal" line-height ratio for drawer body copy.
const inLineFactor = 1.15

func splitDrawerLines(content string) []string {
	if content == "" {
		return nil
	}
	return strings.Split(content, "\n")
}

// onTapAt routes close/mask clicks (callbacks only; open state is app-owned).
func (in *DrawerInstance) onTapAt(x, y float64) {
	if in.layout.HasHead && in.props.Closable && rectContains(in.layout.Close, x, y) {
		if in.props.OnClose != nil {
			in.props.OnClose()
		}
		return
	}
	if rectContains(in.layout.Panel, x, y) {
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
		}
	}
}

// paint draws mask + panel + header/body/footer.
func (in *DrawerInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	ch := in.chrome
	motion := in.motion
	if motion <= 0 {
		return
	}
	if in.props.Mask {
		m := ch.Mask
		rendering.FillRect(pc, 0, 0, size.Width, size.Height, m.R, m.G, m.B, m.A*motion)
	}
	p := in.layout
	bg := ch.PanelBg
	pw := p.Panel.Max.X - p.Panel.Min.X
	ph := p.Panel.Max.Y - p.Panel.Min.Y
	if motion < 1 && pw > 0 && ph > 0 {
		var dx, dy float64
		switch in.props.Placement {
		case DrawerLeft:
			dx = -(1 - motion) * pw
		case DrawerTop:
			dy = -(1 - motion) * ph
		case DrawerBottom:
			dy = (1 - motion) * ph
		default:
			dx = (1 - motion) * pw
		}
		pc.DC.Push()
		pc.DC.Translate(dx, dy)
		defer pc.DC.Pop()
	}
	if pw > 0 && ph > 0 {
		rendering.FillRect(pc, p.Panel.Min.X, p.Panel.Min.Y, pw, ph, bg.R, bg.G, bg.B, bg.A)
	}
	if p.HasHead {
		in.paintText(pc, in.props.Title, p.Title.Min.X, p.Title.Min.Y, ch.FontSize, ch.LineHeight, ch.Title, 600)
		if in.props.Extra != "" {
			tw := in.measure(ch.FontSize, 400)(in.props.Extra)
			in.paintText(pc, in.props.Extra, p.Panel.Max.X-ch.PadInline-tw, p.Title.Min.Y, ch.FontSize, ch.LineHeight, ch.Title, 400)
		}
		if in.props.Closable {
			in.paintClose(pc, p.Close, ch)
		}
		b := ch.Border
		rendering.FillRect(pc, p.Header.Min.X, p.Header.Max.Y-ch.BorderWidth, p.Header.Max.X-p.Header.Min.X, ch.BorderWidth, b.R, b.G, b.B, b.A)
	}
	paraH := ch.FontSize * inLineFactor
	paraGap := ch.FontSize
	cy := p.Body.Min.Y + ch.BodyPad + paraGap
	for _, line := range in.lines {
		in.paintText(pc, line, p.Body.Min.X+ch.BodyPad, cy, ch.FontSize, paraH, ch.Body, 400)
		cy += paraH + paraGap
	}
	if p.HasFoot {
		b := ch.Border
		rendering.FillRect(pc, p.Footer.Min.X, p.Footer.Min.Y, p.Footer.Max.X-p.Footer.Min.X, ch.BorderWidth, b.R, b.G, b.B, b.A)
		in.paintText(pc, in.props.Footer, p.Footer.Min.X+ch.FooterPadInline, p.Footer.Min.Y+ch.FooterPadBlock, ch.FontSize, ch.LineHeight, ch.Body, 400)
	}
}

func (in *DrawerInstance) measure(fontSize float64, weight int) func(string) float64 {
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: fontSize, Weight: prim.FontWeight(weight)}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	return probe.MeasureWidth
}

func (in *DrawerInstance) paintText(pc *rendering.PaintContext, text string, x, y, fontSize, lineHeight float64, col theme.Color, weight int) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: prim.FontWeight(weight)}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	pc.PaintChildAt(lbl, x, y+(lineHeight-fontSize*in.ctx.Theme.LineHeight)/2)
}

func (in *DrawerInstance) paintClose(pc *rendering.PaintContext, rc rendering.Rect, ch DrawerChrome) {
	cx := (rc.Min.X + rc.Max.X) / 2
	cy := (rc.Min.Y + rc.Max.Y) / 2
	half := ch.FontSize * 0.34
	col := ch.Icon
	rendering.StrokeLine(pc, cx-half, cy-half, cx+half, cy+half, 1, col.R, col.G, col.B, col.A)
	rendering.StrokeLine(pc, cx+half, cy-half, cx-half, cy+half, 1, col.R, col.G, col.B, col.A)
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
		if p.Open && !in.open {
			in.SetOpen(true)
		} else if !p.Open && in.open && !in.closing {
			in.SetOpen(false)
		}
	}
	in.refresh()
}
