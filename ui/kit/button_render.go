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

// button_render.go — Button 实例模式（IconCard/Tag 同款：region 五态机 +
// 状态解析油漆——bg/icon/text 读活态，hover/active 零重建）。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

func isCJKPair(a, b rune) bool {
	return isCJK(a) && isCJK(b)
}

func isCJK(r rune) bool {
	return (r >= 0x4E00 && r <= 0x9FFF) || (r >= 0x3400 && r <= 0x4DBF)
}

// ButtonInstance owns one mounted Button render tree.
type ButtonInstance struct {
	props ButtonProps
	ctx   ScopeCtx
	r     ResolvedButton

	bg     *rendering.RenderBox       // 状态解析油漆（bg+border）
	text   *rendering.RenderText      // 标题（SetColor 活态）
	icon   *rendering.RenderTransform // 图标（spec 活态选择）
	region *behavior.InteractiveRegion
	outer  rendering.RenderObject
	wave   *wavePaint
	// onWaveStart notifies the state ticker driver.
	onWaveStart func()
}

// BuildButton constructs one button render subtree.
func BuildButton(ctx ScopeCtx, p ButtonProps) *ButtonInstance {
	c := ctx.Normalize()
	in := &ButtonInstance{props: p, ctx: c, r: ResolveButton(c.Theme, p), wave: &wavePaint{}}
	in.refresh()
	return in
}

// hoverActive reports the live region hover state.
func (in *ButtonInstance) hoverActive() bool {
	return in.region != nil && in.region.States().Has(scope.StateHover)
}

// pressedActive reports the live pressed state.
func (in *ButtonInstance) pressedActive() bool {
	return in.region != nil && in.region.States().Has(scope.StatePressed)
}

// faceNow picks the paint face per live state（rest/hover/active/disabled）.
func (in *ButtonInstance) faceNow() buttonFace {
	f := in.r.Face
	if in.props.Disabled {
		return buttonFace{
			Bg: f.DisabledBg, Text: f.DisabledText, Border: f.DisabledBorder,
			HoverBg: f.DisabledBg, HoverText: f.DisabledText, HoverBorder: f.DisabledBorder,
			ActiveBg: f.DisabledBg, ActiveText: f.DisabledText, ActiveBorder: f.DisabledBorder,
		}
	}
	if in.pressedActive() {
		return buttonFace{Bg: f.ActiveBg, Text: f.ActiveText, Border: f.ActiveBorder,
			HoverBg: f.ActiveBg, HoverText: f.ActiveText, HoverBorder: f.ActiveBorder}
	}
	if in.hoverActive() {
		return buttonFace{Bg: f.HoverBg, Text: f.HoverText, Border: f.HoverBorder}
	}
	return f
}

// buttonAutoInsertSpace resolves prop > ConfigProvider global > default true.
func buttonAutoInsertSpace(ctx ScopeCtx, p ButtonProps) bool {
	if p.AutoInsertSpaceSet {
		return p.AutoInsertSpace
	}
	if ctx.AutoInsertSpaceInButton != nil {
		return *ctx.AutoInsertSpaceInButton
	}
	return true
}

// refresh rebuilds all paint surfaces（根链身份稳定，只内容重建）.
func (in *ButtonInstance) refresh() {
	p := in.props
	r := in.r
	seed := in.ctx.Theme

	// 内容面。
	title := p.Title
	if buttonAutoInsertSpace(in.ctx, p) {
		if runes := []rune(title); len(runes) == 2 && isCJKPair(runes[0], runes[1]) {
			title = string(runes[0]) + " " + string(runes[1])
		}
	}
	// 初建字色按"当前活态面"取（disabled/hover/active），不能只用启用态
	// r.Face.Text：disabled 实心按钮字色=白会压在 #f5f5f5 灰底上不可见。
	txtColor := in.faceNow().Text
	in.text = prim.NewLabel(prim.LabelProps{
		Text:  title,
		Style: prim.TextStyle{FontSize: r.FontSize, Color: txtColor, HasColor: true, Weight: 400},
		Seed:  seed,
		Face:  in.ctx.Face,
	})
	in.text.SetDebugName("button-text")

	var icon *rendering.RenderTransform
	if p.Loading {
		icon = buildStatefulIcon(in, "loading")
	} else if p.Icon != "" {
		icon = buildStatefulIcon(in, p.Icon)
	}

	// 行：icon + text（gap iconGap；iconPlacement end 反排；RTL 读序镜像）。
	bw := buttonWidth(in)
	canvas := rendering.NewAbsoluteBox(bw, r.Height)
	if icon != nil || title != "" {
		tw := 0.0
		if title != "" {
			tw = in.text.MeasureWidth(title)
		}
		iconX, textX := resolveButtonInlineLayout(in.ctx.Dir == ScopeDirRTL, bw, r.PadH,
			r.FontSize, r.IconGap, tw, icon != nil, p.IconPlacement == "end", p.Block)
		if icon != nil {
			canvas.Place(icon, iconX, (r.Height-r.FontSize)/2)
		}
		if title != "" {
			canvas.Place(in.text, textX, (r.Height-textHeight(seed, r.FontSize))/2)
		}
	}

	// bg 油漆（状态解析：bg+border 读活态）。
	in.bg = prim.NewCustomPaint(buttonWidth(in), r.Height, in.paintBg, true, canvas)
	in.bg.SetDebugName("button-bg")

	outer := rendering.RenderObject(in.bg)
	if !p.Disabled {
		in.region = behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Label: p.TrackID, Disabled: false,
		}, in.bg)
		in.region.SetDebugName("button-" + p.TrackID)
		in.region.OnTap = func() {
			in.startWave()
			if p.Loading {
				return
			}
			if p.OnTap != nil {
				p.OnTap()
			}
			if p.Href != "" && p.OnLinkClick != nil {
				p.OnLinkClick(p.Href, p.Target)
			}
		}
		in.region.OnStateChange = in.repaintState
		outer = in.region
	}
	in.outer = outer
}

// resolveButtonInlineLayout places icon/text under LTR/RTL and block centering.
func resolveButtonInlineLayout(rtl bool, w, padH, iconSize, gap, textW float64, hasIcon, iconEnd, block bool) (iconX, textX float64) {
	if block {
		total := textW
		if hasIcon {
			total += iconSize + gap
		}
		start := (w - total) / 2
		if !hasIcon {
			return 0, start
		}
		if rtl != iconEnd {
			// LTR start / RTL end：icon 在左，text 在右。
			return start, start + iconSize + gap
		}
		// LTR end / RTL start：text 在左，icon 在右。
		return start + textW + gap, start
	}
	if !hasIcon {
		if rtl {
			return 0, w - padH - textW
		}
		return 0, padH
	}
	if !rtl {
		if iconEnd {
			return w - padH - iconSize, padH
		}
		return padH, padH + iconSize + gap
	}
	if iconEnd {
		return padH, w - padH - textW
	}
	return w - padH - iconSize, w - padH - iconSize - gap - textW
}

// buttonWidth computes the row width（内容宽+2×padH；icon-only=height；block=）.
func buttonWidth(in *ButtonInstance) float64 {
	r := in.r
	if in.props.Block {
		return r.Height // block 由外层 SizedBox 定宽——油漆以传入 size 为准
	}
	if r.IconOnly {
		return r.Height
	}
	w := 2 * r.PadH
	if in.props.Loading {
		w += r.FontSize + r.IconGap
	} else if in.props.Icon != "" {
		w += r.FontSize + r.IconGap
	}
	if in.props.Title != "" {
		w += in.text.MeasureWidth(buttonDisplayTitle(in))
	}
	return w
}

func buttonDisplayTitle(in *ButtonInstance) string {
	title := in.props.Title
	if buttonAutoInsertSpace(in.ctx, in.props) {
		if runes := []rune(title); len(runes) == 2 && isCJKPair(runes[0], runes[1]) {
			title = string(runes[0]) + " " + string(runes[1])
		}
	}
	return title
}

func textHeight(seed theme.Tokens, fontSize float64) float64 {
	return fontSize * seed.LineHeight
}

// buildStatefulIcon builds one state-resolved icon（painter 读活态色）.
func buildStatefulIcon(in *ButtonInstance, name string) *rendering.RenderTransform {
	ip := IconProps{Name: name, Variant: "outlined"}
	ip.Size, ip.SizeSet = in.r.FontSize, true
	ip.Color, ip.ColorSet = colorString(in.faceNow().Text), true
	box := BuildIconBox(in.ctx, ip, in.r.FontSize, "")
	return box.Outer
}

// paintBg draws bg+border per live state.
func (in *ButtonInstance) paintBg(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	f := in.faceNow()
	r := in.r
	if in.wave != nil {
		in.wave.Draw(pc, 0, 0, size.Width, size.Height, r.Radius)
	}
	grad := in.props.Styles.Gradient
	switch {
	case grad != nil && !in.props.Disabled && !in.hoverActive() && !in.pressedActive():
		// 135deg two-stop gradient paints the rest-state background.
		rendering.FillLinearGradient(pc, 0, 0, size.Width, size.Height,
			0, size.Height, size.Width, 0,
			grad.From.R, grad.From.G, grad.From.B, grad.From.A,
			grad.To.R, grad.To.G, grad.To.B, grad.To.A)
	case f.Bg.A > 0:
		rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.Radius, f.Bg.R, f.Bg.G, f.Bg.B, f.Bg.A)
	}
	if f.Border.A > 0 {
		rendering.StrokeRectBorder(pc, 0, 0, size.Width, size.Height, r.Radius, in.ctx.Theme.LineWidth, f.Border.R, f.Border.G, f.Border.B, f.Border.A)
	}
}

// startWave begins the post-tap ripple（text/link/disabled/loading suppressed）.
func (in *ButtonInstance) startWave() {
	if in.wave == nil {
		return
	}
	if in.props.Wave != nil && !*in.props.Wave {
		return
	}
	f := in.faceNow()
	isTextLink := in.props.Variant == ButtonVariantText || in.props.Variant == ButtonVariantLink
	cfg := BehaviorWaveConfig{
		Enabled:    true,
		HasBorder:  f.Border.A > 0,
		IsTextLink: isTextLink,
		Disabled:   in.props.Disabled,
		Loading:    in.props.Loading,
	}
	if in.wave.Start(in.ctx.Motion, cfg, f.Border, f.Bg) && in.onWaveStart != nil {
		in.onWaveStart()
	}
}

// advanceWave steps the ripple; paints bg while active.
func (in *ButtonInstance) advanceWave(dt float64) bool {
	live := in.wave != nil && in.wave.Tick(dt)
	if in.bg != nil {
		in.bg.MarkNeedsPaint()
	}
	return live
}

// waveRunning reports an active ripple.
func (in *ButtonInstance) waveRunning() bool { return in.wave != nil && in.wave.Running() }

// repaintState repaints paint-only faces on hover/active flip.
func (in *ButtonInstance) repaintState() {
	if in.bg != nil {
		in.bg.MarkNeedsPaint()
	}
	if in.text != nil {
		c := in.faceNow().Text
		in.text.SetColor(c.R, c.G, c.B, c.A)
	}
}

// Outer returns the render root.
func (in *ButtonInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the button edges.
func (in *ButtonInstance) Size() (float64, float64) { return in.r.Height, in.r.Height }

// updateProps swaps props and refreshes.
func (in *ButtonInstance) updateProps(p ButtonProps) {
	in.props = p
	in.r = ResolveButton(in.ctx.Theme, p)
	in.refresh()
}

// Button state bridge（widget 层）.
//
