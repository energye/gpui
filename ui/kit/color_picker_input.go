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

// color_picker_input.go — 面板操作栏（官方 operation：mode Segmented + clear）
// 与颜色文本输入（官方 ColorInput：hex/rgb/hsb + alpha，键入复用 typedInput）。

import (
	"strconv"
	"strings"

	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/input"
)

const (
	cpFieldHex   = "hex"
	cpFieldR     = "r"
	cpFieldG     = "g"
	cpFieldB     = "b"
	cpFieldH     = "h"
	cpFieldS     = "s"
	cpFieldV     = "v"
	cpFieldAlpha = "alpha"
)

// cpInputField is one laid-out panel input (panel-local rect + kind).
type cpInputField struct {
	Kind string
	X, Y float64
	W, H float64
}

// cpSegment is one mode Segmented item.
type cpSegment struct {
	Label string
	Mode  string
	X, Y  float64
	W, H  float64
}

// ---------- RTL ----------

func (in *ColorPickerInstance) rtl() bool { return in.ctx.Dir == ScopeDirRTL }

// mxBox mirrors an LTR box within total width (RTL display x).
func (in *ColorPickerInstance) mxBox(x, w, total float64) float64 {
	if in.rtl() {
		return total - x - w
	}
	return x
}

// mxCenter mirrors an LTR center within total width.
func (in *ColorPickerInstance) mxCenter(c, total float64) float64 {
	if in.rtl() {
		return total - c
	}
	return c
}

// ltrX converts a displayed x back to LTR space (hit-testing reuse).
func (in *ColorPickerInstance) ltrX(x, total float64) float64 {
	if in.rtl() {
		return total - x
	}
	return x
}

// ---------- mode / format ----------

func (in *ColorPickerInstance) modeOptions() []string {
	if len(in.props.ModeOptions) > 0 {
		return in.props.ModeOptions
	}
	if in.props.Mode != "" {
		return []string{in.props.Mode}
	}
	return nil
}

// gradientMode: 用户 Segmented 选择优先；否则按 mode/值推导。
func (in *ColorPickerInstance) gradientMode() bool {
	if in.modeOverride != "" {
		return in.modeOverride == ColorPickerModeGradient
	}
	if in.props.Mode == ColorPickerModeGradient {
		return true
	}
	if opts := in.modeOptions(); len(opts) == 1 && opts[0] == ColorPickerModeGradient {
		return true
	}
	return in.isGradient()
}

func (in *ColorPickerInstance) showModeSwitch() bool { return len(in.modeOptions()) > 1 }

// showOperation reports the official operation bar (segmented layout + clear).
func (in *ColorPickerInstance) showOperation() bool {
	return in.props.AllowClear || in.showModeSwitch()
}

func (in *ColorPickerInstance) effectiveFormat() ColorPickerFormat {
	if in.formatState != "" {
		return in.formatState
	}
	if in.props.Format != "" {
		return in.props.Format
	}
	return ColorPickerHex
}

// setMode switches the panel editing mode (Segmented) without touching the
// value; the next edit commits the corresponding value shape.
func (in *ColorPickerInstance) setMode(m string) {
	if m == "" || m == in.modeOverride {
		return
	}
	for _, o := range in.modeOptions() {
		if o != m {
			continue
		}
		in.modeOverride = m
		if m == ColorPickerModeGradient && in.activeStop < 0 {
			in.activeStop = 0
		}
		in.refresh()
		in.notifyChanged()
		return
	}
}

// formatOptions returns the official format menu order.
func (in *ColorPickerInstance) formatOptions() []ColorPickerFormat {
	return []ColorPickerFormat{ColorPickerHex, ColorPickerHsb, ColorPickerRgb}
}

// FormatOpen reports whether the format menu is open (facts).
func (in *ColorPickerInstance) FormatOpen() bool { return in.formatOpen }

// FormatRect reports the selector rect in panel-local coordinates (facts).
func (in *ColorPickerInstance) FormatRect() (x, y, w, h float64) { return in.formatRect() }

// formatDropdownRects lays out the open format menu（LTR panel space）.
func (in *ColorPickerInstance) formatDropdownRects() []cpInputField {
	fx, fy, fw, fh := in.formatRect()
	const optionH = 24.0
	out := make([]cpInputField, 0, 3)
	y := fy + fh + 2
	for i, f := range in.formatOptions() {
		out = append(out, cpInputField{Kind: string(f), X: fx, Y: y + float64(i)*optionH, W: fw, H: optionH})
	}
	return out
}

func (in *ColorPickerInstance) formatDropdownHeight() float64 {
	return float64(len(in.formatOptions()))*24 + 4
}

// toggleFormat opens/closes the format menu（官方 Select trigger）.
func (in *ColorPickerInstance) toggleFormat() {
	in.formatOpen = !in.formatOpen
	in.refresh()
	in.notifyChanged()
}

// setFormat selects one format and closes the menu.
func (in *ColorPickerInstance) setFormat(f ColorPickerFormat) {
	in.formatOpen = false
	if f == in.effectiveFormat() {
		in.refresh()
		in.notifyChanged()
		return
	}
	in.formatState = f
	if in.props.OnFormatChange != nil {
		in.props.OnFormatChange(f)
	}
	in.refresh()
	in.notifyChanged()
}

// cycleFormat is kept as a compatibility control（tests/demo old path）；the
// visual surface uses the dropdown menu above.
func (in *ColorPickerInstance) cycleFormat() {
	in.setFormat(ColorPickerNextFormat(in.effectiveFormat()))
}

// displayStops returns the gradient ramp shown in the panel: stored stops, or
// the current single color duplicated at both ends (UI 先展示，首次编辑才提交).
func (in *ColorPickerInstance) displayStops() []ColorModelStop {
	if len(in.props.GradientStops) >= 2 {
		return NormalizeColorModelStops(in.props.GradientStops)
	}
	c := in.value
	return []ColorModelStop{{Color: c, Percent: 0}, {Color: c, Percent: 100}}
}

// activeColor reports the color the panel edits (active stop / single value).
func (in *ColorPickerInstance) activeColor() ColorModelColor {
	if in.gradientMode() {
		stops := in.displayStops()
		if in.activeStop >= 0 && in.activeStop < len(stops) {
			return stops[in.activeStop].Color
		}
	}
	return in.value
}

// ---------- panel geometry ----------

func (in *ColorPickerInstance) panelRows() float64 {
	if in.props.DisabledAlpha {
		return 1
	}
	return 2
}

func (in *ColorPickerInstance) opRowH() float64 {
	if in.showOperation() {
		return in.r.OpRowH + 8
	}
	return 0
}

// panelSatTop reports the saturation block top (operation + gradient rows above).
func (in *ColorPickerInstance) panelSatTop() float64 {
	y := 8 + in.opRowH()
	if in.gradientMode() {
		y += in.r.SliderHeight + 8
	}
	return y
}

// panelInputTop reports the color-input row top.
func (in *ColorPickerInstance) panelInputTop() float64 {
	return in.panelSatTop() + (in.r.PanelWidth - 16) + in.panelRows()*(in.r.SliderHeight+8) + 8
}

// panelPresetsTop reports the first preset row top.
func (in *ColorPickerInstance) panelPresetsTop() float64 {
	return in.panelInputTop() + in.r.InputRowH + 8
}

// panelHeight reports the current panel height (instance mode included).
func (in *ColorPickerInstance) panelHeight() float64 {
	h := in.panelPresetsTop()
	if len(in.props.Presets) > 0 {
		h += in.r.PresetColorSize + 8
	}
	if len(in.props.GradientPresets) > 0 {
		h += in.r.PresetColorSize + 8
	}
	if in.formatOpen {
		h += in.formatDropdownHeight()
	}
	return h
}

// segmentRects lays out the mode Segmented items (operation row, left).
func (in *ColorPickerInstance) segmentRects() []cpSegment {
	if !in.showModeSwitch() {
		return nil
	}
	var out []cpSegment
	x := 8.0
	y := 8.0
	h := in.r.OpRowH
	for _, m := range in.modeOptions() {
		label := m
		switch m {
		case ColorPickerModeSingle:
			label = in.loc.SingleColor
		case ColorPickerModeGradient:
			label = in.loc.GradientColor
		}
		w := measureLabel(in.ctx, label, in.r.InputFont, in.r.TextColor) + 14
		out = append(out, cpSegment{Label: label, Mode: m, X: x, Y: y, W: w, H: h})
		x += w
	}
	return out
}

// opClearRect reports the operation-row clear icon rect.
func (in *ColorPickerInstance) opClearRect() (x, y, w, h float64) {
	sz := in.r.HandlerSizeSM
	return in.r.PanelWidth - 8 - sz, 8 + (in.r.OpRowH-sz)/2, sz, sz
}

// formatRect reports the format selector rect (input row, left).
func (in *ColorPickerInstance) formatRect() (x, y, w, h float64) {
	label := strings.ToUpper(string(in.effectiveFormat()))
	w = measureLabel(in.ctx, label, in.r.InputFont, in.r.TextColor) + 14
	return 8, in.panelInputTop(), w, in.r.InputRowH
}

// layoutInputFields lays out the color text inputs (hex | rgb | hsb + alpha).
func (in *ColorPickerInstance) layoutInputFields() []cpInputField {
	y := in.panelInputTop()
	h := in.r.InputRowH
	left := 8.0
	right := in.r.PanelWidth - 8
	if !in.props.DisabledFormat {
		fx, _, fw, _ := in.formatRect()
		left = fx + fw + 8
	}
	alphaW := 0.0
	if !in.props.DisabledAlpha {
		alphaW = in.r.AlphaInputW + in.r.InputGap
	}
	area := right - alphaW - left
	if area < 20 {
		area = 20
	}
	var out []cpInputField
	switch in.effectiveFormat() {
	case ColorPickerRgb, ColorPickerHsb:
		kinds := [3]string{cpFieldH, cpFieldS, cpFieldV}
		if in.effectiveFormat() == ColorPickerRgb {
			kinds = [3]string{cpFieldR, cpFieldG, cpFieldB}
		}
		gap := in.r.InputGap
		fw := (area - 2*gap) / 3
		x := left
		for _, k := range kinds {
			out = append(out, cpInputField{Kind: k, X: x, Y: y, W: fw, H: h})
			x += fw + gap
		}
	default:
		out = append(out, cpInputField{Kind: cpFieldHex, X: left, Y: y, W: area, H: h})
	}
	if !in.props.DisabledAlpha {
		ax := right - in.r.AlphaInputW
		out = append(out, cpInputField{Kind: cpFieldAlpha, X: ax, Y: y, W: in.r.AlphaInputW, H: h})
	}
	return out
}

// editorRect maps a field rect to its typed editor rect (chrome is painted).
func (in *ColorPickerInstance) editorRect(f cpInputField) (x, y, w, h float64) {
	pad := 4.0
	x = f.X + pad
	w = f.W - pad*2
	switch f.Kind {
	case cpFieldHex:
		x += 8 // "#" 前缀
		w -= 8
	case cpFieldAlpha:
		w -= 6 // "100%" 的 % 后缀
	default:
		w -= in.r.StepperW
	}
	if w < 6 {
		w = 6
	}
	return x, f.Y + 3, w, f.H - 6
}

// ---------- input fields: text / focus / commit ----------

func (in *ColorPickerInstance) inputText(kind string) string {
	c := in.activeColor()
	h, s, b, _ := c.ToHSB()
	switch kind {
	case cpFieldHex:
		return strings.ToUpper(c.ToHex())
	case cpFieldR:
		return strconv.Itoa(c.R)
	case cpFieldG:
		return strconv.Itoa(c.G)
	case cpFieldB:
		return strconv.Itoa(c.BL)
	case cpFieldH:
		return strconv.Itoa(int(h + 0.5))
	case cpFieldS:
		return strconv.Itoa(int(s*100 + 0.5))
	case cpFieldV:
		return strconv.Itoa(int(b*100 + 0.5))
	case cpFieldAlpha:
		return strconv.Itoa(int(c.A*100 + 0.5))
	}
	return ""
}

func (in *ColorPickerInstance) inputFor(kind string) *typedInput {
	if in.inputs == nil {
		in.inputs = map[string]*typedInput{}
	}
	if ti := in.inputs[kind]; ti != nil {
		return ti
	}
	ti := newTypedInput(in.ctx, 10, 10, in.r.InputFont, in.r.TextColor, in.props.Disabled,
		func(ev input.KeyEvent) bool { return in.onInputKey(kind, ev) },
		func(on bool) {
			if !on {
				in.commitInput(kind)
			}
		})
	in.inputs[kind] = ti
	return ti
}

// syncPanelInputs (re)lays the editors over the panel canvas.
func (in *ColorPickerInstance) syncPanelInputs() {
	if in.panelCanvas == nil {
		in.inputFields = nil
		return
	}
	in.inputFields = in.layoutInputFields()
	for _, f := range in.inputFields {
		ti := in.inputFor(f.Kind)
		if ti == nil {
			continue
		}
		x, y, w, h := in.editorRect(f)
		ti.Resize(w, h)
		ti.SetText(in.inputText(f.Kind))
		ti.Place(in.panelCanvas, in.mxBox(x, w, in.r.PanelWidth), y)
	}
}

// PanelFocusNodes exposes the active input editors' focus nodes for window
// registration (keyboard routing).
func (in *ColorPickerInstance) PanelFocusNodes() []*focus.FocusNode {
	if !in.open || in.panelCanvas == nil {
		return nil
	}
	out := make([]*focus.FocusNode, 0, len(in.inputFields))
	for _, f := range in.inputFields {
		if ti := in.inputs[f.Kind]; ti != nil {
			if n := ti.FocusNode(); n != nil {
				out = append(out, n)
			}
		}
	}
	return out
}

// focusInput focuses one panel editor (click on its field).
func (in *ColorPickerInstance) focusInput(kind string) {
	ti := in.inputFor(kind)
	if ti == nil {
		return
	}
	if n := ti.FocusNode(); n != nil {
		n.RequestFocus()
	}
	ti.SelectAll()
}

func (in *ColorPickerInstance) inputFieldAt(x, y float64) (cpInputField, bool) {
	for _, f := range in.inputFields {
		if x >= f.X && x <= f.X+f.W && y >= f.Y && y <= f.Y+f.H {
			return f, true
		}
	}
	return cpInputField{}, false
}

func (in *ColorPickerInstance) onInputKey(kind string, ev input.KeyEvent) bool {
	switch ev.Key {
	case input.KeyEnter:
		in.commitInput(kind)
		return true
	case input.KeyEscape:
		in.dismiss()
		return true
	}
	return false
}

// commitInput parses one editor and applies the resulting color.
func (in *ColorPickerInstance) commitInput(kind string) {
	if in.committing {
		return
	}
	ti := in.inputs[kind]
	if ti == nil {
		return
	}
	txt := strings.TrimSpace(ti.Text())
	cur := in.activeColor()
	var next ColorModelColor
	ok := false
	parseInt := func(max int) (int, bool) {
		v, err := strconv.Atoi(txt)
		if err != nil || v < 0 || v > max {
			return 0, false
		}
		return v, true
	}
	switch kind {
	case cpFieldHex:
		hex := strings.TrimPrefix(txt, "#")
		if c, good := ParseColorModelColor("#" + hex); good && (len(hex) == 6 || len(hex) == 8) {
			next, ok = c, true
		}
	case cpFieldR:
		if v, good := parseInt(255); good {
			next, ok = NewColorModelColorRGB(v, cur.G, cur.BL, cur.A), true
		}
	case cpFieldG:
		if v, good := parseInt(255); good {
			next, ok = NewColorModelColorRGB(cur.R, v, cur.BL, cur.A), true
		}
	case cpFieldB:
		if v, good := parseInt(255); good {
			next, ok = NewColorModelColorRGB(cur.R, cur.G, v, cur.A), true
		}
	case cpFieldH:
		if v, good := parseInt(360); good {
			next, ok = NewColorModelColor(float64(v), cur.S, cur.B, cur.A), true
		}
	case cpFieldS:
		if v, good := parseInt(100); good {
			next, ok = NewColorModelColor(cur.H, float64(v)/100, cur.B, cur.A), true
		}
	case cpFieldV:
		if v, good := parseInt(100); good {
			next, ok = NewColorModelColor(cur.H, cur.S, float64(v)/100, cur.A), true
		}
	case cpFieldAlpha:
		if v, good := parseInt(100); good {
			next, ok = NewColorModelColor(cur.H, cur.S, cur.B, float64(v)/100), true
		}
	}
	if !ok {
		in.syncPanelInputs() // 非法输入回显当前值
		return
	}
	in.committing = true
	in.applyEditedColor(next)
	in.committing = false
}

// applyEditedColor commits a panel edit into the current value shape.
func (in *ColorPickerInstance) applyEditedColor(c ColorModelColor) {
	if in.gradientMode() {
		stops := in.displayStops()
		idx := in.activeStop
		if idx < 0 || idx >= len(stops) {
			idx = 0
		}
		stops[idx].Color = c
		in.activeStop = idx
		in.gradEmit(stops)
		return
	}
	in.props.Gradient = false
	in.props.GradientStops = nil
	in.value, in.hasVal = c, true
	in.valueOwned = true
	if in.props.OnChange != nil {
		in.props.OnChange(c)
	}
	in.refresh()
	in.notifyChanged()
}

// stepField bumps one numeric editor by delta (stepper click).
func (in *ColorPickerInstance) stepField(kind string, delta float64) {
	ti := in.inputs[kind]
	if ti == nil {
		return
	}
	v, err := strconv.Atoi(strings.TrimSpace(ti.Text()))
	if err != nil {
		v = 0
	}
	limit := 100
	switch kind {
	case cpFieldH:
		limit = 360
	case cpFieldR, cpFieldG, cpFieldB:
		limit = 255
	}
	v += int(delta)
	if v < 0 {
		v = 0
	}
	if v > limit {
		v = limit
	}
	ti.SetText(strconv.Itoa(v))
	in.commitInput(kind)
}
