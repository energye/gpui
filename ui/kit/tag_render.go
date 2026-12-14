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
	"sync"

	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// tagInlineLayout holds one tag's inline child anchors.
type tagInlineLayout struct {
	icon, label, close float64
}

// resolveTagInlineLayout mirrors icon/label/close order under RTL（官方
// direction:rtl 下 close 到最左、icon 到最右）.
func resolveTagInlineLayout(rtl bool, w, padding, iconW, gap, labelW, closeW, closeMargin float64, hasIcon, closable bool) tagInlineLayout {
	if rtl {
		lay := tagInlineLayout{label: padding}
		if closable {
			lay.close = padding
			lay.label += closeW + closeMargin
		}
		if hasIcon {
			lay.icon = lay.label + labelW + gap
		}
		return lay
	}
	lay := tagInlineLayout{icon: padding, label: padding}
	if hasIcon {
		lay.label += iconW + gap
	}
	if closable {
		lay.close = w - padding - closeW
	}
	return lay
}

// tagIconPaint builds one tag icon as a live-color custom paint (color
// resolves at paint time from colorFn — hover/checked/animation recolor
// without rebuild). Spin rides an outer transform (SyncIconSpin).
func tagIconPaint(c scope.Ctx, name string, edge float64, colorFn func() theme.Color) *rendering.RenderBox {
	return prim.NewCustomPaint(edge, edge, func(pc *rendering.PaintContext, size rendering.Size) {
		ip := DefaultIconProps(name)
		ip.Variant = "outlined"
		ip.Size, ip.SizeSet = edge, true
		col := colorFn()
		ip.Color, ip.ColorSet = colorString(col), true
		spec := ResolveStaticIconPaintSpec(ResolveIconSpec(c, ip))
		IconPainterForSpec(spec)(pc, size)
	}, true, nil)
}

// TagInstance owns one mounted Tag (WIDGET_MODEL State segment). Appearance
// resolves from props + live region state at paint time; close/entrance
// animation rides the opacity/transform layers (paint-only, no rebuild).
type TagInstance struct {
	props TagProps
	ctx   scope.Ctx
	res   ResolvedTag

	region      *behavior.InteractiveRegion // whole tag (link tap)
	closeRegion *behavior.InteractiveRegion // close hot zone（A1 根 Opaque 分流）
	bg          *rendering.RenderBox
	iconPaint   *rendering.RenderBox
	iconTrans   *rendering.RenderTransform
	label       *rendering.RenderText
	closePaint  *rendering.RenderBox
	closeLabel  *rendering.RenderText
	opacity     *rendering.RenderOpacity
	transform   *rendering.RenderTransform

	w, h float64

	// onCloseRequest wires the close hot zone to the state ticker (set by
	// tagState.Build); triggerClose runs the official preventDefault chain.
	onCloseRequest func()

	mu sync.Mutex
}

// BuildTag constructs one tag render subtree (animation layers neutral).
func BuildTag(ctx scope.Ctx, p TagProps) *TagInstance {
	c := ctx.Normalize()
	in := &TagInstance{props: p, ctx: c, res: ResolveTag(c.Theme, p)}
	r := in.res

	in.label = prim.NewLabel(prim.LabelProps{
		Text: p.Children,
		Style: prim.TextStyle{
			FontSize: r.FontSize,
			Color:    r.TextColor,
			HasColor: true,
			LineMult: c.Theme.LineHeightSM,
		},
		Seed: c.Theme,
		Face: c.Face,
	})
	lw := in.label.MeasureWidth(p.Children)

	var iconW float64
	if p.Icon != "" {
		in.iconPaint = tagIconPaint(c, p.Icon, r.IconSize, func() theme.Color {
			in.mu.Lock()
			defer in.mu.Unlock()
			return in.res.IconColor
		})
		in.iconTrans = prim.NewTransformed(0, 1, 1, in.iconPaint)
		in.iconTrans.FixedWidth, in.iconTrans.FixedHeight = r.IconSize, r.IconSize
		iconW = r.IconSize
	}

	var closeW float64
	if p.Closable {
		ci := p.CloseIcon
		if ci == "" {
			ci = "close"
		}
		if isIconName(ci) {
			in.closePaint = tagIconPaint(c, ci, r.IconSize, in.liveCloseColor)
			closeW = r.IconSize
		} else {
			in.closeLabel = prim.NewLabel(prim.LabelProps{
				Text: ci,
				Style: prim.TextStyle{
					FontSize: r.FontSize,
					Color:    r.CloseColor,
					HasColor: true,
					LineMult: c.Theme.LineHeightSM,
				},
				Seed: c.Theme,
				Face: c.Face,
			})
			closeW = in.closeLabel.MeasureWidth(ci)
		}
	}

	in.w = r.PaddingInline*2 + iconW + lw
	if iconW > 0 {
		in.w += r.ContentGap
	}
	if p.Closable {
		in.w += r.CloseMargin + closeW
	}
	in.h = r.LineHeightPx + 2*r.BorderWidth

	lay := resolveTagInlineLayout(c.Dir == ScopeDirRTL, in.w, r.PaddingInline,
		iconW, r.ContentGap, lw, closeW, r.CloseMargin, p.Icon != "", p.Closable)

	in.bg = prim.NewCustomPaint(in.w, in.h, func(pc *rendering.PaintContext, size rendering.Size) {
		in.mu.Lock()
		res := in.res
		in.mu.Unlock()
		rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, res.Radius,
			res.Bg.R, res.Bg.G, res.Bg.B, res.Bg.A)
		if res.ShowBorder {
			rendering.StrokeRectBorder(pc, 0, 0, size.Width, size.Height, res.Radius,
				res.BorderWidth, res.BorderColor.R, res.BorderColor.G, res.BorderColor.B, res.BorderColor.A)
		}
	}, false, nil)
	in.bg.SetDebugName("tag-bg")

	canvas := rendering.NewAbsoluteBox(in.w, in.h)
	canvas.Place(in.bg, 0, 0)
	if in.iconTrans != nil {
		canvas.Place(in.iconTrans, lay.icon, (in.h-iconW)/2)
	}
	canvas.Place(in.label, lay.label, r.BorderWidth)
	if p.Closable {
		cx := lay.close
		var closeChild rendering.RenderObject
		if in.closePaint != nil {
			closeChild = in.closePaint
		} else {
			closeChild = in.closeLabel
		}
		in.closeRegion = behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Disabled: p.Disabled || c.Disabled,
			Label:    "close",
			Role:     "button",
		}, closeChild)
		in.closeRegion.SetDebugName("tag-close")
		in.closeRegion.OnTap = in.triggerClose
		in.closeRegion.OnStateChange = in.repaintClose
		if p.TrackID != "" {
			TrackNode(p.TrackID, in.closeRegion)
		}
		canvas.Place(in.closeRegion, cx, (in.h-closeW)/2)
	}

	clip := rendering.NewRenderClipRRect(canvas)
	clip.FixedWidth, clip.FixedHeight = in.w, in.h
	clip.Radius = r.Radius

	in.opacity = prim.NewOpacity(1, clip)
	in.transform = prim.NewTransformed(0, 1, 1, in.opacity)
	in.transform.FixedWidth, in.transform.FixedHeight = in.w, in.h

	in.region = behavior.NewInteractiveRegion(behavior.InteractiveConfig{
		Disabled: p.Disabled || c.Disabled,
		Label:    p.AriaLabel,
	}, in.transform)
	in.region.SetDebugName("tag-" + p.Children)
	in.region.OnTap = func() {
		if in.props.Href != "" && in.props.OnLinkClick != nil {
			in.props.OnLinkClick()
		}
	}
	return in
}

// liveCloseColor resolves the close icon color from live hover state
// (official close-icon:hover → colorTextHeading).
func (in *TagInstance) liveCloseColor() theme.Color {
	in.mu.Lock()
	res := in.res
	disabled := in.props.Disabled
	in.mu.Unlock()
	if !disabled && in.closeRegion != nil && in.closeRegion.States().Has(scope.StateHover) {
		return in.ctx.Theme.ColorTextHeading
	}
	return res.CloseColor
}

// triggerClose ports official triggerClose: disabled guard → onClose →
// preventDefault check → close animation request.
func (in *TagInstance) triggerClose() {
	if in.props.Disabled {
		return
	}
	if in.props.OnClose != nil && in.props.OnClose() {
		return // preventDefault：保持打开
	}
	if in.onCloseRequest != nil {
		in.onCloseRequest()
	}
}

func (in *TagInstance) repaintClose() {
	if in.closePaint != nil {
		in.closePaint.MarkNeedsPaint()
	}
	if in.closeLabel != nil {
		col := in.liveCloseColor()
		in.closeLabel.SetColor(col.R, col.G, col.B, col.A)
	}
}

// updateProps swaps props + re-resolves appearance (paint-only refresh).
func (in *TagInstance) updateProps(p TagProps) {
	in.mu.Lock()
	in.props = p
	in.res = ResolveTag(in.ctx.Theme, p)
	in.mu.Unlock()
	if in.label != nil {
		in.label.SetColor(in.res.TextColor.R, in.res.TextColor.G, in.res.TextColor.B, in.res.TextColor.A)
	}
	if in.bg != nil {
		in.bg.MarkNeedsPaint()
	}
	if in.iconPaint != nil {
		in.iconPaint.MarkNeedsPaint()
	}
	in.repaintClose()
}

// SetAnim applies close/entrance animation phase (paint-only).
// closing: opacity 1→0, scale 1→0; entrance: opacity 0→1, scale 0.8→1.
func (in *TagInstance) SetAnim(phase float64, closing bool) {
	if in.opacity == nil || in.transform == nil {
		return
	}
	if closing {
		in.opacity.SetOpacity(1 - phase)
		s := 1 - phase
		in.transform.SetScale(s, s)
	} else {
		in.opacity.SetOpacity(phase)
		s := 0.8 + 0.2*phase
		in.transform.SetScale(s, s)
	}
}

// SyncIconSpin pushes spin phase to the icon transform layer.
func (in *TagInstance) SyncIconSpin(phase float64) {
	if in.iconTrans != nil {
		in.iconTrans.SetRotation(IconSpinAngleRad(phase))
	}
}

// Outer returns the render root (interactive region).
func (in *TagInstance) Outer() *behavior.InteractiveRegion {
	if in == nil {
		return nil
	}
	return in.region
}

// Size reports the tag box edges.
func (in *TagInstance) Size() (float64, float64) { return in.w, in.h }

// ---- CheckableTag ----

// CheckableTagInstance owns one checkable tag（完全受控：checked 来自 props，
// 点击 → OnChange(!checked)，宿主翻指针后 updateProps 刷新）.
type CheckableTagInstance struct {
	props     CheckableTagProps
	ctx       scope.Ctx
	region    *behavior.InteractiveRegion
	bg        *rendering.RenderBox
	label     *rendering.RenderText
	iconPaint *rendering.RenderBox
	w, h      float64
}

// BuildCheckableTag constructs the checkable render subtree.
func BuildCheckableTag(ctx scope.Ctx, p CheckableTagProps) *CheckableTagInstance {
	c := ctx.Normalize()
	in := &CheckableTagInstance{props: p, ctx: c}
	r := ResolveTag(c.Theme, TagProps{Children: p.Children})
	in.w = r.PaddingInline * 2
	in.h = r.LineHeightPx + 2*r.BorderWidth

	var iconW float64
	if p.Icon != "" {
		in.iconPaint = tagIconPaint(c, p.Icon, r.IconSize, func() theme.Color {
			return in.liveState().TextColor
		})
		iconW = r.IconSize
		in.w += iconW + r.ContentGap
	}
	in.label = prim.NewLabel(prim.LabelProps{
		Text: p.Children,
		Style: prim.TextStyle{
			FontSize: r.FontSize,
			LineMult: c.Theme.LineHeightSM,
		},
		Seed: c.Theme,
		Face: c.Face,
	})
	in.w += in.label.MeasureWidth(p.Children)

	in.bg = prim.NewCustomPaint(in.w, in.h, func(pc *rendering.PaintContext, size rendering.Size) {
		cr := in.liveState()
		rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, in.ctx.Theme.RadiusSM,
			cr.Bg.R, cr.Bg.G, cr.Bg.B, cr.Bg.A)
	}, false, nil)
	in.bg.SetDebugName("checkable-tag-bg")

	canvas := rendering.NewAbsoluteBox(in.w, in.h)
	canvas.Place(in.bg, 0, 0)
	x := r.PaddingInline
	if in.iconPaint != nil {
		canvas.Place(in.iconPaint, x, (in.h-iconW)/2)
		x += iconW + r.ContentGap
	}
	canvas.Place(in.label, x, r.BorderWidth)

	clip := rendering.NewRenderClipRRect(canvas)
	clip.FixedWidth, clip.FixedHeight = in.w, in.h
	clip.Radius = c.Theme.RadiusSM

	in.region = behavior.NewInteractiveRegion(behavior.InteractiveConfig{
		Disabled:  p.Disabled || c.Disabled,
		Focusable: true,
		Label:     p.AriaLabel,
	}, clip)
	in.region.SetDebugName("checkable-tag-" + p.Children)
	in.region.OnStateChange = func() {
		in.bg.MarkNeedsPaint()
		in.repaintText()
	}
	in.region.OnTap = func() {
		if in.props.Disabled {
			return
		}
		if in.props.OnChange != nil {
			in.props.OnChange(!in.props.Checked)
		}
	}
	in.repaintText()
	return in
}

// liveState resolves the checkable appearance from live region bits.
func (in *CheckableTagInstance) liveState() ResolvedCheckableTag {
	hover, pressed := false, false
	if in.region != nil {
		st := in.region.States()
		hover = st.Has(scope.StateHover)
		pressed = st.Has(scope.StatePressed)
	}
	return ResolveCheckableTag(in.ctx.Theme, in.props, hover, pressed)
}

func (in *CheckableTagInstance) repaintText() {
	cr := in.liveState()
	if in.label != nil {
		in.label.SetColor(cr.TextColor.R, cr.TextColor.G, cr.TextColor.B, cr.TextColor.A)
	}
	if in.iconPaint != nil {
		in.iconPaint.MarkNeedsPaint()
	}
}

func (in *CheckableTagInstance) updateProps(p CheckableTagProps) {
	in.props = p
	in.bg.MarkNeedsPaint()
	in.repaintText()
}

// Outer returns the render root.
func (in *CheckableTagInstance) Outer() *behavior.InteractiveRegion { return in.region }

// Size reports the box edges.
func (in *CheckableTagInstance) Size() (float64, float64) { return in.w, in.h }

// ---- helpers ----

// colorString renders a Color as #rrggbb (icon props Color string face).
func colorString(c theme.Color) string {
	r := int(c.R*255 + 0.5)
	g := int(c.G*255 + 0.5)
	b := int(c.B*255 + 0.5)
	const hex = "0123456789abcdef"
	return string([]byte{'#', hex[r>>4], hex[r&15], hex[g>>4], hex[g&15], hex[b>>4], hex[b&15]})
}

// isIconName reports whether s names a registered antd icon (vs literal
// close text like "Close").
func isIconName(s string) bool {
	return prim.IsKnownAntdIcon(s, "outlined") || prim.IsKnownAntdIcon(s, "filled")
}
