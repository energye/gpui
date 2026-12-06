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

// modal_render.go — Modal 实例（遮罩铺满 + 内容驱动面板：title/body/footer 按钮）。
// 几何走 ComputeModalPanel（官方 6.5.1 读数），点击回调不改开合状态（官方语义：
// onOk/onCancel 由使用方决定是否关闭）。

import (
	"strings"

	"github.com/energye/gpui/ui/input"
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
	chrome ModalChrome
	lines  []string
	layout ModalPanelLayout
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	outer  rendering.RenderObject
	// 入场/离场：mask 淡入淡出 + panel zoom（motionDurationMid）.
	motion        float64
	closing       bool
	animating     bool
	onMotionStart func()
	onChanged     func()
}

// BuildModal constructs one Modal render subtree.
func BuildModal(ctx ScopeCtx, p ModalProps) *ModalInstance {
	c := ctx.Normalize()
	in := &ModalInstance{props: p, ctx: c, motion: 1}
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
	return in
}

// IsOpen reports the modal state.
func (in *ModalInstance) IsOpen() bool { return in.open && !in.closing }

// Visible reports whether the overlay must still be painted（closing ghost）.
func (in *ModalInstance) Visible() bool { return in.open }

// SetOpen flips the modal.
func (in *ModalInstance) SetOpen(o bool) {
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
	in.refresh()
}

// finishClose removes the overlay after the leave animation.
func (in *ModalInstance) finishClose() {
	in.open = false
	in.closing = false
	in.motion = 0
	in.animating = false
	if in.props.AfterClose != nil {
		in.props.AfterClose()
	}
	in.refresh()
	if in.onChanged != nil {
		in.onChanged()
	}
}

func (in *ModalInstance) motionOn() bool {
	return in.ctx.Motion.MotionEnabled() && !in.ctx.Motion.ReducedMotion
}

// advanceMotion steps mask fade + panel zoom.
func (in *ModalInstance) advanceMotion(dt float64) bool {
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

func (in *ModalInstance) motionRunning() bool {
	return in.animating && in.motionOn()
}

// PanelRect reports the panel geometry (facts).
func (in *ModalInstance) PanelRect() ModalHostPanelRect { return in.layout.ModalHostPanelRect }

// Layout reports the full panel layout (facts).
func (in *ModalInstance) Layout() ModalPanelLayout { return in.layout }

// PressEsc fires onCancel when the keyboard option is on.
func (in *ModalInstance) PressEsc() bool {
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
	if in.props.OnCancel != nil {
		in.props.OnCancel()
	}
	return true
}

// HandleKey routes one key event into the modal (window overlay interceptor).
func (in *ModalInstance) HandleKey(ev input.KeyEvent) bool {
	if ev.Pressed && ev.Key == input.KeyEscape {
		return in.PressEsc()
	}
	return false
}

// measure returns text width in logical px for the current face.
func (in *ModalInstance) measure(fontSize float64, weight int) func(string) float64 {
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: fontSize, Weight: prim.FontWeight(weight)}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	return probe.MeasureWidth
}

// refresh rebuilds the overlay face (mask + panel).
func (in *ModalInstance) refresh() {
	in.chrome = ResolveModalChrome(in.ctx.Theme)
	in.lines = splitModalLines(in.props.Content)
	w := in.props.Width
	if !in.props.WidthSet && w <= 0 {
		w = 520
	}
	hasTitle := in.props.Title != ""
	hasBody := len(in.lines) > 0
	hasFooter := in.props.Footer
	hasClose := in.props.Closable
	in.layout = ComputeModalPanel(in.props.ViewportW, in.props.ViewportH, w, in.props.Centered, 1000,
		in.chrome, len(in.lines), hasTitle, hasBody, hasFooter, hasClose,
		in.measure(in.chrome.ButtonFontSize, 400), in.props.OkText, in.props.CancelText)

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

func splitModalLines(content string) []string {
	if content == "" {
		return nil
	}
	raw := strings.Split(content, "\n")
	out := raw[:0]
	for _, s := range raw {
		out = append(out, s)
	}
	return out
}

// onTapAt routes close/ok/cancel/mask clicks (callbacks only; no auto-close).
func (in *ModalInstance) onTapAt(x, y float64) {
	if in.props.Closable && rectContains(in.layout.Close, x, y) {
		if in.props.OnCancel != nil {
			in.props.OnCancel()
		}
		return
	}
	if in.props.Footer {
		if rectContains(in.layout.OkRect, x, y) {
			if in.props.OnOk != nil {
				in.props.OnOk()
			}
			return
		}
		if rectContains(in.layout.CancelRect, x, y) {
			if in.props.OnCancel != nil {
				in.props.OnCancel()
			}
			return
		}
	}
	panel := rectXYWH(in.layout.X, in.layout.Y, in.layout.W, in.layout.H)
	if in.props.Mask && !rectContains(panel, x, y) {
		closable := true
		if in.props.MaskClosable != nil {
			closable = *in.props.MaskClosable
		}
		if closable {
			if in.props.OnCancel != nil {
				in.props.OnCancel()
			}
		}
	}
}

// paint draws mask + panel + title + body + close icon + footer.
func (in *ModalInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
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
	if motion < 1 && p.W > 0 && p.H > 0 {
		cx, cy := p.X+p.W/2, p.Y+p.H/2
		sc := 0.2 + 0.8*motion
		pc.DC.Push()
		pc.DC.Translate(cx, cy)
		pc.DC.Scale(sc, sc)
		pc.DC.Translate(-cx, -cy)
		defer pc.DC.Pop()
	}
	if p.W > 0 && p.H > 0 {
		bg := ch.PanelBg
		rendering.FillRoundRect(pc, p.X, p.Y, p.W, p.H, ch.Radius, bg.R, bg.G, bg.B, bg.A)
	}
	if p.Header.Max.Y > p.Header.Min.Y {
		in.paintText(pc, in.props.Title, p.Header.Min.X, p.Header.Min.Y, ch.HeaderFontSize, ch.HeaderLineHeight, ch.Title, 600)
	}
	for i, line := range in.lines {
		ly := p.Body.Min.Y + float64(i)*(ch.BodyLineHeight+ch.ParagraphMargin)
		in.paintText(pc, line, p.Body.Min.X, ly, ch.BodyFontSize, ch.BodyLineHeight, ch.Content, 400)
	}
	if p.Close.Max.X > p.Close.Min.X {
		in.paintClose(pc, p.Close, ch)
	}
	if in.props.Footer {
		in.paintButton(pc, p.CancelRect, in.props.CancelText, ch.ButtonText, ch.ButtonBg, ch.ButtonBorder, ch)
		okBg, okBorder, okText := ch.OkBg, ch.OkBorder, ch.OkText
		if in.props.OkType == "default" {
			okBg, okBorder, okText = ch.ButtonBg, ch.ButtonBorder, ch.ButtonText
		}
		in.paintButton(pc, p.OkRect, in.props.OkText, okText, okBg, okBorder, ch)
	}
}

func (in *ModalInstance) paintText(pc *rendering.PaintContext, text string, x, y, fontSize, lineHeight float64, col theme.Color, weight int) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: prim.FontWeight(weight)}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	pc.PaintChildAt(lbl, x, y+(lineHeight-fontSize*in.ctx.Theme.LineHeight)/2)
}

func (in *ModalInstance) paintClose(pc *rendering.PaintContext, rc rendering.Rect, ch ModalChrome) {
	cx := (rc.Min.X + rc.Max.X) / 2
	cy := (rc.Min.Y + rc.Max.Y) / 2
	half := ch.CloseIconSize * 0.34 // anticon close path spans ~12.3 of the 16 box
	col := ch.Icon
	rendering.StrokeLine(pc, cx-half, cy-half, cx+half, cy+half, 1, col.R, col.G, col.B, col.A)
	rendering.StrokeLine(pc, cx+half, cy-half, cx-half, cy+half, 1, col.R, col.G, col.B, col.A)
}

func (in *ModalInstance) paintButton(pc *rendering.PaintContext, rc rendering.Rect, text string, fg, bg, border theme.Color, ch ModalChrome) {
	w := rc.Max.X - rc.Min.X
	h := rc.Max.Y - rc.Min.Y
	if w <= 0 || h <= 0 {
		return
	}
	if bg.A > 0 {
		rendering.FillRoundRect(pc, rc.Min.X, rc.Min.Y, w, h, ch.ButtonRadius, bg.R, bg.G, bg.B, bg.A)
	}
	if border.A > 0 {
		rendering.StrokeRectBorder(pc, rc.Min.X, rc.Min.Y, w, h, ch.ButtonRadius, 1, border.R, border.G, border.B, border.A)
	}
	tw := in.measure(ch.ButtonFontSize, 400)(text)
	lineH := ch.ButtonFontSize * in.ctx.Theme.LineHeight
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: ch.ButtonFontSize, Color: fg, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	pc.PaintChildAt(lbl, rc.Min.X+(w-tw)/2, rc.Min.Y+(h-lineH)/2)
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
		if p.Open && !in.open {
			in.SetOpen(true)
		} else if !p.Open && in.open && !in.closing {
			in.SetOpen(false)
		}
	}
	in.refresh()
}
