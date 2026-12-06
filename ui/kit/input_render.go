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

// input_render.go — Input 实例模式（外壳 paint 面画边框/底/焦点环 + 内嵌
// textinput.Box 编辑内核 + 前后缀/清除/计数叠放；焦点走窗口 FocusManager）。

import (
	"math"
	"strings"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/textinput"
	"github.com/energye/gpui/ui/theme"
)

// InputInstance owns one mounted Input render tree.
type InputInstance struct {
	props  InputProps
	ctx    ScopeCtx
	r      InputResolved
	box    *textinput.Box
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	canvas *rendering.AbsoluteBox
	outer  rendering.RenderObject
	// spinPhase rotates the loading spinner (Search loading), driven by a ticker
	// in the owning state (official loading spinner spins).
	spinPhase float64
}

// SetSpinPhase advances the loading spinner rotation (radians = phase·2π).
func (in *InputInstance) SetSpinPhase(p float64) {
	if in == nil {
		return
	}
	in.spinPhase = p
	in.repaintShell()
}

// BuildInput constructs one Input render subtree.
func BuildInput(ctx ScopeCtx, p InputProps) *InputInstance {
	c := ctx.Normalize()
	in := &InputInstance{props: p, ctx: c, r: ResolveInput(c.Theme, p)}
	in.refresh()
	return in
}

func (in *InputInstance) hoverActive() bool {
	return in.region != nil && in.region.States().Has(scope.StateHover)
}

func (in *InputInstance) focused() bool {
	return in.box != nil && in.box.IsFocused()
}

// width returns the control width.
func (in *InputInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 200
}

// refresh rebuilds the whole render tree.
func (in *InputInstance) refresh() {
	in.r = ResolveInput(in.ctx.Theme, in.props)
	w := in.width()
	h := in.r.Height

	// 外壳 paint 面（边框/底/焦点环）。
	in.face = prim.NewCustomPaint(w, h, in.paintShell, true, nil)
	in.face.SetDebugName("input-" + in.props.TrackID)

	// 编辑内核（textinput.Box）。
	ed := textinput.New()
	if in.props.ValueSet {
		ed.SetTextSimple(in.props.Value)
	} else if in.props.DefaultValue != "" {
		ed.SetTextSimple(in.props.DefaultValue)
	}
	contentW := w - in.r.PadInline*2
	contentH := h - in.r.PadBlock*2
	in.box = textinput.NewInputBox(ed, contentW, contentH, in.r.FontSize)
	in.box.SetOwnChrome(false)
	in.box.SetFace(in.ctx.Face)
	in.box.SetTextColor(in.r.TextColor.R, in.r.TextColor.G, in.r.TextColor.B, in.r.TextColor.A)
	// 占位单源：由组件 chrome 画（见 paintShell）；Box placeholder 不再设置，
	// 避免 face 接上后 Box 与 chrome 双画（带前缀时位置错位/无前缀处加深）。
	in.box.SetDisabled(in.props.Disabled)
	// 保留 box 自身的文本 sync（b.sync），再叠加组件回调；直接覆盖会让
	// 绘制用的文本节点永不更新（键入有字、画面无字）。
	boxSync := ed.OnChange
	ed.OnChange = func() {
		if boxSync != nil {
			boxSync()
		}
		if in.props.OnChange != nil {
			in.props.OnChange(ed.Text())
		}
	}

	// 叠放：外壳 paint → 编辑盒 → 前缀/后缀/清除/计数。
	in.canvas = rendering.NewAbsoluteBox(w, h)
	in.canvas.Place(in.face, 0, 0)
	in.canvas.Place(in.box, in.r.PadInline, in.r.PadBlock)

	outer := rendering.RenderObject(in.canvas)
	in.region = nil
	if !in.props.Disabled {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Label: in.props.TrackID,
		}, in.canvas)
		reg.SetDebugName("input-" + in.props.TrackID)
		reg.OnStateChange = in.repaintShell
		reg.OnTapAt = in.onTapAt
		reg.OnPointerForward = func(ev input.PointerEvent) { in.box.OnPointer(ev) }
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// onTapAt routes suffix/clear-zone clicks（右缘命中→清除或后缀回调）.
func (in *InputInstance) onTapAt(x, y float64) {
	w := in.width()
	r := in.r
	right := w - r.PadInline
	// 清除图标区（allowClear + 有值）。
	if in.props.AllowClear && in.Text() != "" {
		if x >= right-r.ClearIconSize && x <= right {
			if in.props.OnClear != nil {
				in.props.OnClear()
			}
			if ed := in.box.Editor(); ed != nil {
				ed.SetTextSimple("")
			}
			if in.props.OnChange != nil {
				in.props.OnChange("")
			}
			in.repaintShell()
			return
		}
		right -= r.ClearIconSize + r.AffixPadding
	}
	// 后缀图标区。
	if in.props.Suffix != "" {
		if x >= right-r.ClearIconSize && x <= right {
			if in.props.OnSuffixTap != nil {
				in.props.OnSuffixTap()
			}
		}
	}
}

// hoverClearIcon reports whether the pointer is over the clear-icon box.
func (in *InputInstance) hoverClearIcon(w, cx, cy, size float64) bool {
	if in.region == nil {
		return false
	}
	hx, hy := in.region.HitPoint()
	return hx >= cx-1 && hx <= cx+size+1 && hy >= cy-size/2-1 && hy <= cy+size/2+1
}

// paintShell draws bg + border + focus ring + affix/clear/count per live state.
func (in *InputInstance) paintShell(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	w, h := size.Width, size.Height
	variant := InputResolveVariant(in.props)

	// 底（filled/borderless/outlined 都有底；borderless 无边框）。
	if r.Bg.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, w, h, r.Radius, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A)
	}
	// 边框：outlined 全框；underlined 仅底线；borderless 无框。
	border := InputBorderColor(r, in.props, variant)
	bw := in.ctx.Theme.LineWidth
	switch variant {
	case InputVariantBorderless:
		// 无边框。
	case InputVariantUnderlined:
		if border.A > 0 {
			rendering.FillRect(pc, 0, h-bw, w, bw, border.R, border.G, border.B, border.A)
		}
	default:
		if border.A > 0 {
			rendering.StrokeRectBorder(pc, 0, 0, w, h, r.Radius, bw, border.R, border.G, border.B, border.A)
		}
	}
	// 焦点环（activeShadow：controlOutlineWidth 2px 外扩；underlined 由底线承担）。
	if in.focused() && variant != InputVariantBorderless && variant != InputVariantUnderlined {
		ring := InputActiveShadowColor(r, in.props)
		ow := in.ctx.Theme.ControlOutlineWidth
		rendering.StrokeRectBorder(pc, -ow, -ow, w+ow*2, h+ow*2, r.Radius+ow, ow, ring.R, ring.G, ring.B, ring.A)
	}

	// 图标/操作符纵向位置：多行（TextArea）贴顶，否则垂直居中。
	cyAffix := h / 2
	if in.props.Multiline {
		cyAffix = r.PadBlock + r.ClearIconSize/2
	}
	// 前缀（左侧；图标或文本）。
	if in.props.Prefix != "" {
		in.paintAffix(pc, in.props.Prefix, r.PadInline, cyAffix, r.ClearIconSize, r.PlaceholderColor, r.TextColor, true)
	}
	// 占位提示（空值时组件自绘；Box placeholder 真窗不渲染）。
	if in.Text() == "" && in.props.Placeholder != "" {
		cx := r.PadInline
		if in.props.Prefix != "" {
			cx += AffixWidth(in.ctx.Theme, in.ctx.Face, in.props.Prefix, r.FontSize) + r.AffixPadding
		}
		lbl := prim.NewLabel(prim.LabelProps{
			Text:  in.props.Placeholder,
			Style: prim.TextStyle{FontSize: r.FontSize, Color: r.PlaceholderColor, HasColor: true, Weight: 400},
			Seed:  in.ctx.Theme,
			Face:  in.ctx.Face,
		})
		th := r.FontSize * in.ctx.Theme.LineHeight
		pc.PaintChildAt(lbl, cx, cyAffix-th/2)
	}
	// 后缀（右侧）：loading 旋转 spinner / 图标或文本。
	if in.props.Spin {
		edge := r.ClearIconSize
		cx := w - r.PadInline - edge/2
		in.paintGlyphSpin(pc, "LoadingOutlined", cx, cyAffix, edge, in.spinPhase, r.PlaceholderColor)
	} else if in.props.Suffix != "" {
		in.paintAffix(pc, in.props.Suffix, w-r.PadInline, cyAffix, r.ClearIconSize, r.PlaceholderColor, r.TextColor, false)
	}
	// 清除图标（allowClear + 有值：右缘，后缀左侧；悬停高亮 colorIcon）。
	if in.props.AllowClear && in.Text() != "" && !in.props.Disabled {
		cx := w - r.PadInline - r.ClearIconSize
		if in.props.Suffix != "" {
			cx -= r.ClearIconSize + r.AffixPadding
		}
		cy := cyAffix
		col := r.PlaceholderColor
		if in.hoverClearIcon(w, cx, cy, r.ClearIconSize) {
			col = in.ctx.Theme.ColorText // 官方 clear 图标 hover colorIcon（默认=colorText）
		}
		in.paintGlyph(pc, "CloseCircleFilled", cx, cy, r.ClearIconSize-2, col)
	}
	// 计数（showCount/count：右缘小字；多行贴底）。
	if in.props.ShowCount || in.props.Count != nil {
		txt := inputCountText(in.props, in.Text())
		if txt != "" {
			cy := h / 2
			if in.props.Multiline {
				cy = h - r.PadBlock - (r.FontSize-2)/2
			}
			col := r.PlaceholderColor
			if inputCountExceeded(in.props, in.Text()) {
				col = in.ctx.Theme.ColorError // 超 max 标红（不截断）
			}
			in.paintCountText(pc, txt, w-r.PadInline, cy, r.FontSize-2, col)
		}
	}
}

// iconPaintTheme derives the antd icon theme from the registry name.
func iconPaintTheme(name string) string {
	switch {
	case strings.HasSuffix(name, "TwoTone"):
		return "twotone"
	case strings.HasSuffix(name, "Filled"):
		return "filled"
	}
	return "outlined"
}

// paintGlyph draws a real antd glyph (official icon paths via prim).
func (in *InputInstance) paintGlyph(pc *rendering.PaintContext, name string, x, cy, edge float64, col theme.Color) {
	spec := prim.IconPaintSpec{Name: name, Theme: iconPaintTheme(name), Main: col}
	pc.Save()
	pc.Translate(x, cy-edge/2)
	prim.PaintIconGlyph(pc, rendering.Size{Width: edge, Height: edge}, edge, spec)
	pc.RestoreCanvas()
}

// paintGlyphSpin draws a glyph rotated about its center (cx, cy) by phase·2π
// — the loading spinner spin.
func (in *InputInstance) paintGlyphSpin(pc *rendering.PaintContext, name string, cx, cy, edge, phase float64, col theme.Color) {
	spec := prim.IconPaintSpec{Name: name, Theme: iconPaintTheme(name), Main: col}
	pc.Save()
	pc.RotateAbout(phase*2*math.Pi, cx, cy)
	pc.Translate(cx-edge/2, cy-edge/2)
	prim.PaintIconGlyph(pc, rendering.Size{Width: edge, Height: edge}, edge, spec)
	pc.RestoreCanvas()
}

// paintAffix delegates to the shared affix painter.
func (in *InputInstance) paintAffix(pc *rendering.PaintContext, s string, anchor, cy, edge float64, iconCol, textCol theme.Color, prefix bool) {
	PaintAffix(pc, in.ctx.Theme, in.ctx.Face, s, anchor, cy, edge, in.r.FontSize, iconCol, textCol, prefix)
}

// paintCountText draws right-aligned count text.
func (in *InputInstance) paintCountText(pc *rendering.PaintContext, text string, rightX, cy, fontSize float64, col theme.Color) {
	lbl := prim.NewLabel(prim.LabelProps{
		Text:  text,
		Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400},
		Seed:  in.ctx.Theme,
		Face:  in.ctx.Face,
	})
	tw := lbl.MeasureWidth(text)
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, rightX-tw, cy-th/2)
}

// inputCountValue counts the value by the configured strategy (nil = runes).
func inputCountValue(p InputProps, text string) int {
	if p.Count != nil && p.Count.Strategy != nil {
		return p.Count.Strategy(text)
	}
	return len([]rune(text))
}

// inputCountMax is the count ceiling (Count.Max wins over MaxLength).
func inputCountMax(p InputProps) int {
	if p.Count != nil && p.Count.Max > 0 {
		return p.Count.Max
	}
	return p.MaxLength
}

// inputCountText builds the count label (official showCount: count [/max],
// with Count.Formatter overriding the default text).
func inputCountText(p InputProps, text string) string {
	if !p.ShowCount && p.Count == nil {
		return ""
	}
	n := inputCountValue(p, text)
	max := inputCountMax(p)
	if p.Count != nil && p.Count.Formatter != nil {
		return p.Count.Formatter(n, max)
	}
	if max > 0 {
		return itoaInt(n) + " / " + itoaInt(max)
	}
	return itoaInt(n)
}

// inputCountExceeded reports whether the count is over the ceiling (exceed →
// official marks the count in the error color; text is never truncated).
func inputCountExceeded(p InputProps, text string) bool {
	max := inputCountMax(p)
	return max > 0 && inputCountValue(p, text) > max
}

func (in *InputInstance) repaintShell() {
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
}

// Outer returns the render root.
func (in *InputInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the control edges.
func (in *InputInstance) Size() (float64, float64) { return in.width(), in.r.Height }

// Text returns the live edit text.
func (in *InputInstance) Text() string {
	if in.box == nil || in.box.Editor() == nil {
		return in.props.Value
	}
	return in.box.Editor().Text()
}

// FocusNode returns the edit focus node (host registers with FocusManager).
func (in *InputInstance) FocusNode() any {
	if in.box == nil {
		return nil
	}
	return in.box.FocusNode()
}

// updateProps swaps props and refreshes.
func (in *InputInstance) updateProps(p InputProps) {
	in.props = p
	in.r = ResolveInput(in.ctx.Theme, p)
	in.refresh()
}

// inputBorderShadowColor exposes the resolved ring for facts.
func inputRingColor(c theme.Color) string { return colorString(c) }
