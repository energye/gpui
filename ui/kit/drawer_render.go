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
	Dragger rendering.Rect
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
	// size is the live edge length: seeded from props and rewritten by the
	// resize drag (uncontrolled currentSize, rc-drawer useDrag semantics).
	size        float64
	lastSize    float64
	lastSizeSet bool
	resizing    bool
	dragStartX  float64
	dragStartY  float64
	dragStartSz float64
	hoverHandle bool
	// 入场/离场：mask 淡入淡出 + 面板侧滑（motionDurationMid）.
	motion        popupMotionState
	onMotionStart func()
	onChanged     func()
}

// BuildDrawer constructs one Drawer render subtree.
func BuildDrawer(ctx ScopeCtx, p DrawerProps) *DrawerInstance {
	c := ctx.Normalize()
	in := &DrawerInstance{props: p, ctx: c, motion: popupMotionState{Progress: 1},
		size: DrawerSize(p), lastSize: p.Size, lastSizeSet: p.SizeSet}
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
	return in
}

// IsOpen reports the drawer state.
func (in *DrawerInstance) IsOpen() bool { return in.open && !in.motion.Closing }

// Visible reports whether the overlay must still be painted.
func (in *DrawerInstance) Visible() bool { return in.open }

// SetOpen flips the drawer.
func (in *DrawerInstance) SetOpen(o bool) {
	setAnimatedPopupOpen(o, &in.open, &in.motion, in.motionOn(), in.onMotionStart, in.finishClose, in.props.AfterOpenChange, in.refresh)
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
	in.motion = popupMotionState{}
	in.refresh()
	if in.onChanged != nil {
		in.onChanged()
	}
}

func (in *DrawerInstance) motionOn() bool {
	return in.ctx.Motion.MotionEnabled() && !in.ctx.Motion.ReducedMotion
}

func (in *DrawerInstance) advanceMotion(dt float64) bool {
	dur := motionSeconds(in.ctx.Theme.MotionDurationMid)
	if dur <= 0 {
		dur = 0.2
	}
	done := in.motion.Step(dt, dur, in.motionOn())
	if done && in.motion.Closing {
		in.finishClose()
		return false
	}
	if in.motion.Progress >= 1 {
		in.motion.Animating = false
	}
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
	return in.motion.Running(in.motionOn())
}

func (in *DrawerInstance) motionRunning() bool {
	return in.motion.Running(in.motionOn())
}

// PanelRect reports the panel geometry (facts).
func (in *DrawerInstance) PanelRect() rendering.Rect { return in.layout.Panel }

// Layout reports the full drawer layout (facts).
func (in *DrawerInstance) Layout() DrawerLayout { return in.layout }

// Size reports the live edge length (facts).
func (in *DrawerInstance) Size() float64 { return in.size }

// layoutProps folds the live resized length into the declarative props.
func (in *DrawerInstance) layoutProps() DrawerProps {
	p := in.props
	p.Size = in.size
	p.SizeSet = true
	return p
}

// refresh rebuilds the overlay face + panel geometry.
func (in *DrawerInstance) refresh() {
	in.chrome = ResolveDrawerChrome(in.ctx.Theme)
	in.hoverHandle = false
	in.lines = splitDrawerLines(in.props.Content)
	in.layout = ComputeDrawerLayout(in.layoutProps(), in.chrome)
	in.face = prim.NewCustomPaint(in.props.ViewportW, in.props.ViewportH, in.paint, true, nil)
	in.face.SetDebugName("drawer-" + in.props.TrackID)
	outer := rendering.RenderObject(in.face)
	if in.open {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Label:        in.props.TrackID,
			DragCapture:  in.props.Resizable,
			OnHoverPoint: in.onHoverPoint,
		}, in.face)
		reg.OnTapAt = in.onTapAt
		reg.OnDragStart = in.onDragStart
		reg.OnDragMove = in.onDragMove
		reg.OnDragEnd = in.onDragEnd
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// relayout recomputes panel geometry after a resize step without rebuilding
// the face (the gesture region must survive an active drag).
func (in *DrawerInstance) relayout() {
	in.layout = ComputeDrawerLayout(in.layoutProps(), in.chrome)
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
}

func (in *DrawerInstance) onDragStart(x, y float64) {
	if !in.props.Resizable || !rectContains(in.layout.Dragger, x, y) {
		return
	}
	in.resizing = true
	in.dragStartX, in.dragStartY = x, y
	in.dragStartSz = in.size
	if in.props.OnResizeStart != nil {
		in.props.OnResizeStart()
	}
}

func (in *DrawerInstance) onDragMove(x, y float64) {
	if !in.resizing {
		return
	}
	var delta float64
	switch in.props.Placement {
	case DrawerLeft:
		delta = x - in.dragStartX
	case DrawerTop:
		delta = y - in.dragStartY
	case DrawerBottom:
		delta = in.dragStartY - y
	default:
		delta = in.dragStartX - x
	}
	size := in.dragStartSz + delta
	if size < 0 {
		size = 0
	}
	if in.props.MaxSize > 0 && size > in.props.MaxSize {
		size = in.props.MaxSize
	}
	if size == in.size {
		return
	}
	in.size = size
	in.relayout()
	if in.props.OnResize != nil {
		in.props.OnResize(size)
	}
}

func (in *DrawerInstance) onDragEnd() {
	if !in.resizing {
		return
	}
	in.resizing = false
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
	if in.props.OnResizeEnd != nil {
		in.props.OnResizeEnd()
	}
}

func (in *DrawerInstance) onHoverPoint(x, y float64) {
	if !in.props.Resizable {
		return
	}
	hover := rectContains(in.layout.Dragger, x, y)
	if hover == in.hoverHandle {
		return
	}
	in.hoverHandle = hover
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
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
	if push := DrawerPushDistance(p); push > 0 {
		var dx, dy float64
		switch p.Placement {
		case DrawerLeft:
			dx = push
		case DrawerTop:
			dy = push
		case DrawerBottom:
			dy = -push
		default:
			dx = -push
		}
		panel.Min.X += dx
		panel.Max.X += dx
		panel.Min.Y += dy
		panel.Max.Y += dy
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
	if p.Resizable {
		switch p.Placement {
		case DrawerLeft:
			lay.Dragger = rectXYWH(panel.Max.X-ch.DraggerSize, panel.Min.Y, ch.DraggerSize, panel.Max.Y-panel.Min.Y)
		case DrawerTop:
			lay.Dragger = rectXYWH(panel.Min.X, panel.Max.Y-ch.DraggerSize, panel.Max.X-panel.Min.X, ch.DraggerSize)
		case DrawerBottom:
			lay.Dragger = rectXYWH(panel.Min.X, panel.Min.Y, panel.Max.X-panel.Min.X, ch.DraggerSize)
		default:
			lay.Dragger = rectXYWH(panel.Min.X, panel.Min.Y, ch.DraggerSize, panel.Max.Y-panel.Min.Y)
		}
	}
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
	motion := in.motion.Progress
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
	if in.props.Resizable && (in.resizing || in.hoverHandle) {
		alpha := 0.2
		if in.resizing {
			alpha = 0.3
		}
		c := ch.Primary
		rendering.FillRect(pc, p.Dragger.Min.X, p.Dragger.Min.Y,
			p.Dragger.Max.X-p.Dragger.Min.X, p.Dragger.Max.Y-p.Dragger.Min.Y,
			c.R, c.G, c.B, alpha)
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
	if in.lastSizeSet != p.SizeSet || in.lastSize != p.Size {
		in.size = DrawerSize(p)
	}
	in.lastSizeSet, in.lastSize = p.SizeSet, p.Size
	in.props = p
	if p.OpenSet {
		if p.Open && !in.open {
			in.SetOpen(true)
		} else if !p.Open && in.open && !in.motion.Closing {
			in.SetOpen(false)
		}
	}
	in.refresh()
}
