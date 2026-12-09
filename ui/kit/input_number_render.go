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

// input_number_render.go — InputNumber 实例模式（外壳 + 编辑内核 + 右侧上下
// 步进器；点击步进器按 step 加减并钳制 [min,max]，读活态零重建）。

import (
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/textinput"
	"github.com/energye/gpui/ui/theme"
)

// InputNumberInstance owns one mounted InputNumber render tree.
type InputNumberInstance struct {
	props        InputNumberProps
	ctx          ScopeCtx
	r            InputNumberResolved
	value        float64
	lastNotified float64
	// strValue is the exact decimal authority in StringMode (float path unused).
	strValue string
	lastStr  string
	// typing/inputText carry the official formatter info while the editor is
	// being typed (userTyping=true, input=the raw editor text).
	typing    bool
	inputText string
	box       *textinput.Box
	region    *behavior.InteractiveRegion
	face      *rendering.RenderBox
	canvas    *rendering.AbsoluteBox
	outer     rendering.RenderObject
}

// BuildInputNumber constructs one InputNumber render subtree.
func BuildInputNumber(ctx ScopeCtx, p InputNumberProps) *InputNumberInstance {
	c := ctx.Normalize()
	in := &InputNumberInstance{props: p, ctx: c, r: ResolveInputNumber(c.Theme, p)}
	if p.StringMode {
		switch {
		case p.ValueStrSet:
			in.strValue = p.ValueStr
		case p.DefaultStrSet:
			in.strValue = p.DefaultValueStr
		}
		in.lastStr = in.strValue
		in.refresh()
		return in
	}
	if p.ValueSet {
		in.value = p.Value
	} else {
		in.value = p.DefaultValue
	}
	in.lastNotified = in.value
	in.refresh()
	return in
}

// Value reports the live value.
func (in *InputNumberInstance) Value() float64 { return in.value }

// ValueStr reports the exact decimal string in StringMode (the displayed value).
func (in *InputNumberInstance) ValueStr() string {
	if in.props.StringMode {
		return in.strValue
	}
	return inNumStr(in.value)
}

// displayText returns the editor text for the current value.
func (in *InputNumberInstance) displayText() string {
	if in.props.StringMode {
		return FormatInputNumberStr(in.props, in.strValue)
	}
	return FormatInputNumberInfo(in.props, in.value, InputNumberFormatterInfo{UserTyping: in.typing, Input: in.inputText})
}

// width returns the control width (90 default or explicit).
func (in *InputNumberInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return in.r.ControlWidth
}

func (in *InputNumberInstance) controlsShown() bool {
	if in.props.ControlsSet {
		return in.props.Controls
	}
	return in.props.Controls
}

func (in *InputNumberInstance) spinnerMode() bool { return in.props.Mode == "spinner" }

// spinnerActionWidth is the official mode=spinner side action content width.
func (in *InputNumberInstance) spinnerActionWidth(w float64) float64 {
	bw := in.ctx.Theme.LineWidth
	return (w - 2*bw) / 4
}

// refresh rebuilds the render tree.
func (in *InputNumberInstance) refresh() {
	in.r = ResolveInputNumber(in.ctx.Theme, in.props)
	w := in.width()
	h := in.r.Height

	in.face = prim.NewCustomPaint(w, h, in.paintShell, true, nil)
	in.face.SetDebugName("input-number-" + in.props.TrackID)

	ed := textinput.New()
	ed.SetTextSimple(in.displayText())
	handleW := 0.0
	spinner := in.spinnerMode()
	if in.controlsShown() && !spinner {
		handleW = in.r.HandleWidth
	}
	prefixW, suffixW := 0.0, 0.0
	if in.props.Prefix != "" {
		prefixW = AffixWidth(in.ctx.Theme, in.ctx.Face, in.props.Prefix, in.r.FontSize) + in.r.AffixPadding
	}
	if in.props.Suffix != "" {
		suffixW = AffixWidth(in.ctx.Theme, in.ctx.Face, in.props.Suffix, in.r.FontSize) + in.r.AffixPadding
	}
	boxX := in.r.PadInline + prefixW
	contentW := w - in.r.PadInline*2 - handleW - prefixW - suffixW
	actionW := 0.0
	if spinner {
		actionW = in.spinnerActionWidth(w)
		bw := in.ctx.Theme.LineWidth
		boxX = bw + actionW + in.r.PadInline + prefixW
		contentW = (w - 2*bw - 2*actionW) - 2*in.r.PadInline - prefixW - suffixW
	}
	if contentW < 0 {
		contentW = 0
	}
	contentH := h - in.r.PadBlock*2
	in.box = textinput.NewInputBox(ed, contentW, contentH, in.r.FontSize)
	in.box.SetOwnChrome(false)
	in.box.SetFace(in.ctx.Face)
	in.box.SetTextColor(in.r.TextColor.R, in.r.TextColor.G, in.r.TextColor.B, in.r.TextColor.A)
	if in.props.Placeholder != "" {
		in.box.SetPlaceholder(in.props.Placeholder)
	}
	in.box.SetDisabled(in.props.Disabled || in.props.ReadOnly)
	// 保留 box 自身文本 sync 再叠加提交回调（覆盖会丢键入的画面更新）。
	boxSync := ed.OnChange
	ed.OnChange = func() {
		if boxSync != nil {
			boxSync()
		}
		in.commitText(ed.Text())
	}
	in.box.SetWheelHook(in.handleWheel)
	in.box.SetFocusHook(in.onFocusChange)
	in.box.SetKeyHook(func(ev input.KeyEvent) bool {
		if ev.Key == input.KeyEnter {
			if in.props.OnPressEnter != nil {
				in.props.OnPressEnter()
			}
			return true
		}
		if in.props.Disabled || in.props.ReadOnly || !in.props.Keyboard {
			return false
		}
		if ev.Mods.Control || ev.Mods.Meta || ev.Mods.Alt {
			return false
		}
		step := InputNumberStep(in.props)
		switch ev.Key {
		case input.KeyArrowUp:
			in.stepBy(step, "key")
			return true
		case input.KeyArrowDown:
			in.stepBy(-step, "key")
			return true
		}
		return false
	})

	in.canvas = rendering.NewAbsoluteBox(w, h)
	in.canvas.Place(in.face, 0, 0)
	in.canvas.Place(in.box, boxX, in.r.PadBlock)

	outer := rendering.RenderObject(in.canvas)
	in.region = nil
	if !in.props.Disabled {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Label:   in.props.TrackID,
			OnWheel: in.handleWheel,
		}, in.canvas)
		reg.SetDebugName("input-number-" + in.props.TrackID)
		reg.OnTapAt = in.onTapAt
		reg.OnStateChange = in.repaintShell
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// handleWheel steps on wheel when changeOnWheel is on; consumes the wheel so
// the page does not scroll (official InputNumber changeOnWheel).
func (in *InputNumberInstance) handleWheel(ev input.PointerEvent) bool {
	if !in.props.ChangeOnWheel || in.props.Disabled || in.props.ReadOnly || ev.ScrollY == 0 {
		return false
	}
	step := InputNumberStep(in.props)
	if ev.ScrollY > 0 {
		in.stepBy(step, "wheel")
	} else {
		in.stepBy(-step, "wheel")
	}
	return true
}

// commitText parses typed text (official parser/DecimalSeparator) and commits.
func (in *InputNumberInstance) commitText(s string) {
	in.inputText = s
	in.typing = true
	if in.props.StringMode {
		if _, ok := inParseRat(s); !ok {
			return
		}
		if in.props.ChangeOnBlur {
			in.strValue = s // 输入暂存，失焦再钳制/规范化并回调
			in.repaintShell()
			return
		}
		in.strValue = inNumClampRound(in.props, s)
		if in.strValue != in.lastStr {
			in.lastStr = in.strValue
			if in.props.OnChangeStr != nil {
				in.props.OnChangeStr(in.strValue)
			}
		}
		in.repaintShell()
		return
	}
	v, ok := ParseInputNumber(in.props, s)
	if !ok {
		return
	}
	if in.props.ChangeOnBlur {
		// 官方 changeOnBlur=true：输入只更新内部值，失焦再钳制并回调。
		in.value = v
		in.repaintShell()
		return
	}
	v = InputNumberClamp(in.props, v)
	in.value = v
	in.lastNotified = v
	if in.props.OnChange != nil {
		in.props.OnChange(v)
	}
	in.repaintShell()
}

// onFocusChange implements the changeOnBlur commit (official semantics:
// clamp/format on blur and fire onChange once when the value changed).
func (in *InputNumberInstance) onFocusChange(on bool) {
	if on || !in.props.ChangeOnBlur {
		return
	}
	if in.props.StringMode {
		text := ""
		if ed := in.box.Editor(); ed != nil {
			text = ed.Text()
		}
		cur := in.strValue
		if _, ok := inParseRat(text); ok {
			cur = inNumClampRound(in.props, text)
		} else {
			cur = inNumClampRound(in.props, cur)
		}
		in.strValue = cur
		in.typing = false
		if ed := in.box.Editor(); ed != nil {
			ed.SetTextSimple(FormatInputNumberStr(in.props, cur))
		}
		if cur != in.lastStr {
			if in.props.OnChangeStr != nil {
				in.props.OnChangeStr(cur)
			}
		}
		in.lastStr = cur
		in.repaintShell()
		return
	}
	text := ""
	if ed := in.box.Editor(); ed != nil {
		text = ed.Text()
	}
	v, ok := ParseInputNumber(in.props, text)
	if !ok {
		v = in.value
	}
	v = InputNumberClamp(in.props, v)
	in.value = v
	formatInfo := InputNumberFormatterInfo{UserTyping: false, Input: in.inputText}
	in.typing = false
	if ed := in.box.Editor(); ed != nil {
		ed.SetTextSimple(FormatInputNumberInfo(in.props, v, formatInfo))
	}
	if in.props.OnChange != nil && v != in.lastNotified {
		in.props.OnChange(v)
	}
	in.lastNotified = v
	in.repaintShell()
}

// onTapAt routes stepper up/down clicks (right edge split top/bottom half).
func (in *InputNumberInstance) onTapAt(x, y float64) {
	if !in.controlsShown() {
		return
	}
	w := in.width()
	h := in.r.Height
	step := InputNumberStep(in.props)
	if in.spinnerMode() {
		bw := in.ctx.Theme.LineWidth
		aw := in.spinnerActionWidth(w)
		switch {
		case x < bw+aw:
			in.stepBy(-step, "down")
		case x > w-bw-aw:
			in.stepBy(step, "up")
		default:
			if in.box != nil {
				in.box.FocusNode().RequestFocus()
			}
		}
		return
	}
	handleX := w - in.r.HandleWidth
	if x < handleX {
		if in.box != nil {
			in.box.FocusNode().RequestFocus()
		}
		return
	}
	if y < h/2 {
		in.stepBy(step, "up")
	} else {
		in.stepBy(-step, "down")
	}
}

// stepBy adds delta, clamps, and fires onChange/onStep.
func (in *InputNumberInstance) stepBy(delta float64, emitter string) {
	if in.props.StringMode {
		in.setStrValue(inNumStepStr(in.props, in.strValue, delta))
		return
	}
	next := InputNumberClamp(in.props, in.value+delta)
	in.setValue(next)
	typ := "up"
	if delta < 0 {
		typ = "down"
	}
	if in.props.OnStep != nil {
		in.props.OnStep(next, int(delta), typ)
	}
	_ = emitter
}

// setStrValue commits an exact decimal string (StringMode), refreshing the
// editor text (uncontrolled) and notifying OnChangeStr.
func (in *InputNumberInstance) setStrValue(s string) {
	in.strValue = s
	in.typing = false
	if !in.props.ValueStrSet {
		if ed := in.box.Editor(); ed != nil {
			ed.SetTextSimple(FormatInputNumberStr(in.props, s))
		}
	}
	if in.props.OnChangeStr != nil {
		in.props.OnChangeStr(s)
	}
	in.lastStr = s
	in.repaintShell()
}

func (in *InputNumberInstance) setValue(v float64) {
	in.value = v
	in.typing = false
	if !in.props.ValueSet {
		// 非受控：写活值并刷新编辑框文本。
		if ed := in.box.Editor(); ed != nil {
			ed.SetTextSimple(FormatInputNumberInfo(in.props, v, InputNumberFormatterInfo{UserTyping: false, Input: in.inputText}))
		}
	}
	if in.props.OnChange != nil {
		in.props.OnChange(v)
	}
	in.lastNotified = v
	in.repaintShell()
}

// paintShell draws bg + border + focus ring + stepper.
func (in *InputNumberInstance) paintShell(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	w, h := size.Width, size.Height
	variant := InputResolveVariant(InputProps{Variant: in.props.Variant, VariantSet: in.props.VariantSet,
		Bordered: in.props.Bordered, BorderedSet: in.props.BorderedSet,
		AddonBefore: in.props.AddonBefore, AddonAfter: in.props.AddonAfter})

	if r.Bg.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, w, h, r.Radius, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A)
	}
	border := InputBorderColor(r.InputResolved, InputProps{Status: in.props.Status}, variant)
	if variant != InputVariantBorderless && border.A > 0 {
		bw := in.ctx.Theme.LineWidth
		rendering.StrokeRectBorder(pc, 0, 0, w, h, r.Radius, bw, border.R, border.G, border.B, border.A)
	}
	if in.box != nil && in.box.IsFocused() && variant != InputVariantBorderless {
		ring := InputActiveShadowColor(r.InputResolved, InputProps{Status: in.props.Status})
		ow := in.ctx.Theme.ControlOutlineWidth
		rendering.StrokeRectBorder(pc, -ow, -ow, w+ow*2, h+ow*2, r.Radius+ow, ow, ring.R, ring.G, ring.B, ring.A)
	}

	// 前缀/后缀（左侧/右侧，步进器左侧；真图标或文本）。
	if in.props.Prefix != "" {
		PaintAffix(pc, in.ctx.Theme, in.ctx.Face, in.props.Prefix, r.PadInline, h/2, r.FontSize, r.FontSize, r.PlaceholderColor, r.TextColor, true)
	}
	if in.props.Suffix != "" {
		sx := w - r.PadInline
		if in.controlsShown() {
			sx -= r.HandleWidth
		}
		if in.spinnerMode() {
			sx = w - in.ctx.Theme.LineWidth - in.spinnerActionWidth(w)
		}
		PaintAffix(pc, in.ctx.Theme, in.ctx.Face, in.props.Suffix, sx, h/2, r.FontSize, r.FontSize, r.PlaceholderColor, r.TextColor, false)
	}

	// spinner 模式：左右两侧 action（左降/右升），无右缘手柄。
	if in.spinnerMode() && in.controlsShown() {
		aw := in.spinnerActionWidth(w)
		cy := h / 2
		in.paintArrow(pc, in.ctx.Theme.LineWidth+aw/2, cy, r.HandleFont, false, r.TextColor)
		in.paintArrow(pc, w-in.ctx.Theme.LineWidth-aw/2, cy, r.HandleFont, true, r.TextColor)
		return
	}
	// 步进器（右缘上下两半：上箭头/下箭头 + 分隔线）。
	if in.controlsShown() {
		hw := r.HandleWidth
		hx := w - hw
		// 上/下底（handleBg）。
		rendering.FillRect(pc, hx, 0, hw, h/2, r.HandleBg.R, r.HandleBg.G, r.HandleBg.B, r.HandleBg.A)
		rendering.FillRect(pc, hx, h/2, hw, h/2, r.HandleBg.R, r.HandleBg.G, r.HandleBg.B, r.HandleBg.A)
		// 分隔线（上/下之间 + 左缘）。
		bc := r.HandleBorderColor
		lw := in.ctx.Theme.LineWidth
		rendering.FillRect(pc, hx, h/2-lw/2, hw, lw, bc.R, bc.G, bc.B, bc.A)
		rendering.FillRect(pc, hx, 0, lw, h, bc.R, bc.G, bc.B, bc.A)
		// 箭头（三角用色块占位）。
		col := r.TextColor
		cx := hx + hw/2
		in.paintArrow(pc, cx, h*0.25, r.HandleFont, true, col)
		in.paintArrow(pc, cx, h*0.75, r.HandleFont, false, col)
	}
}

// paintArrow draws an up/down chevron placeholder.
func (in *InputNumberInstance) paintArrow(pc *rendering.PaintContext, cx, cy, size float64, up bool, col theme.Color) {
	_ = up
	rendering.FillRect(pc, cx-size/2, cy-size/4, size, size/2, col.R, col.G, col.B, col.A*0.7)
}

func (in *InputNumberInstance) repaintShell() {
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
}

// Outer returns the render root.
func (in *InputNumberInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the control edges.
func (in *InputNumberInstance) Size() (float64, float64) { return in.width(), in.r.Height }

// FocusNode returns the edit focus node.
func (in *InputNumberInstance) FocusNode() any {
	if in.box == nil {
		return nil
	}
	return in.box.FocusNode()
}

// updateProps swaps props and refreshes.
func (in *InputNumberInstance) updateProps(p InputNumberProps) {
	in.typing = false
	in.props = p
	if p.ValueSet {
		in.value = p.Value
	}
	in.r = ResolveInputNumber(in.ctx.Theme, p)
	in.refresh()
}
