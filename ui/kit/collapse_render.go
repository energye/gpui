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

// collapse_render.go — Collapse 实例（折叠面板：header + body，展开/收起）。
// header 点击切换 active（手风琴模式互斥）；展开项画 body 内容。

import (
	"math"

	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// CollapseInstance owns one mounted Collapse render tree.
type CollapseInstance struct {
	props  CollapseProps
	ctx    ScopeCtx
	r      CollapseResolved
	active []string
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	outer  rendering.RenderObject
	// header 命中矩形（key→rect）。
	headerRects map[string]rendering.Rect
	w, h        float64
	// 官方展开过渡：body height+opacity motionDurationMid/EaseInOut；
	// 箭头 transform motionDurationSlow。
	bodyPhases    map[string]float64
	arrowPhases   map[string]float64
	motionOn      bool
	bodyDur       float64
	arrowDur      float64
	onMotionStart func()
}

// BuildCollapse constructs one Collapse render subtree.
func BuildCollapse(ctx ScopeCtx, p CollapseProps) *CollapseInstance {
	c := ctx.Normalize()
	in := &CollapseInstance{props: p, ctx: c, r: ResolveCollapse(c.Theme, p),
		headerRects: map[string]rendering.Rect{}, bodyPhases: map[string]float64{}, arrowPhases: map[string]float64{}}
	if p.ActiveKeySet {
		in.active = append([]string(nil), p.ActiveKey...)
	} else {
		in.active = append([]string(nil), p.DefaultActiveKey...)
		if p.Accordion && len(in.active) == 0 && len(p.Items) > 0 {
			in.active = []string{p.Items[0].Key}
		}
	}
	in.seedPhases()
	in.refresh()
	return in
}

// ActiveKeys reports the live active keys (facts).
func (in *CollapseInstance) ActiveKeys() []string { return append([]string(nil), in.active...) }

// Size reports the collapse edges.
func (in *CollapseInstance) Size() (float64, float64) { return in.w, in.h }

func (in *CollapseInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 400
}

// headerHeight returns the resolved header height (padding + line-height).
func (in *CollapseInstance) headerHeight() float64 {
	return in.r.HeaderPadT + in.r.HeaderPadB + in.r.FontSize*in.r.LineHeight
}

// seedPhases initialises enter/leave progress from the current active set
// (initial mount never plays appear motion).
func (in *CollapseInstance) seedPhases() {
	for _, it := range in.props.Items {
		v := 0.0
		if CollapseHasKey(in.active, it.Key) {
			v = 1
		}
		if _, ok := in.bodyPhases[it.Key]; !ok {
			in.bodyPhases[it.Key] = v
		}
		if _, ok := in.arrowPhases[it.Key]; !ok {
			in.arrowPhases[it.Key] = v
		}
	}
}

func collapseTarget(active bool) float64 {
	if active {
		return 1
	}
	return 0
}

func (in *CollapseInstance) motionGate() bool {
	return in.ctx.Motion.MotionEnabled() && !in.ctx.Motion.ReducedMotion
}

// bodyAnim reports the animated body height and opacity for one item.
func (in *CollapseInstance) bodyAnim(it CollapseItem) (h, alpha float64, render bool) {
	phase := in.bodyPhases[it.Key]
	if it.Children == "" || phase <= 0 {
		// forceRender 的 web 语义是把隐藏面板内容保留在 DOM（SEO/测量）；
		// 桌面无 DOM，隐藏态内容不可见，但字段仍按官方语义消费。
		destroyHidden := in.props.DestroyOnHidden || in.props.DestroyInactivePanel
		if !CollapseHasKey(in.active, it.Key) && it.ForceRender && !destroyHidden {
			return 0, 0, false
		}
		return 0, 0, false
	}
	full := in.r.ContentPadV*2 + in.bodyTextHeight(it.Children)
	if phase >= 1 || !in.motionOn {
		return full, 1, true
	}
	e := segEaseInOut(phase)
	return full * e, e, true
}

// snapPhases settles all transitions instantly (reduced motion/off).
func (in *CollapseInstance) snapPhases() {
	for _, it := range in.props.Items {
		v := collapseTarget(CollapseHasKey(in.active, it.Key))
		in.bodyPhases[it.Key] = v
		in.arrowPhases[it.Key] = v
	}
}

// motionRunning reports an active body/arrow transition.
func (in *CollapseInstance) motionRunning() bool {
	if !in.motionOn {
		return false
	}
	for _, it := range in.props.Items {
		t := collapseTarget(CollapseHasKey(in.active, it.Key))
		if in.bodyPhases[it.Key] != t || in.arrowPhases[it.Key] != t {
			return true
		}
	}
	return false
}

// advanceMotion steps body（Mid/EaseInOut）与 arrow（Slow/ease）过渡.
func (in *CollapseInstance) advanceMotion(dt float64) bool {
	if !in.motionRunning() {
		in.refresh()
		return false
	}
	bd, ad := in.bodyDur, in.arrowDur
	if bd <= 0 {
		bd = 0.2
	}
	if ad <= 0 {
		ad = 0.3
	}
	bs, as := dt/bd, dt/ad
	for _, it := range in.props.Items {
		t := collapseTarget(CollapseHasKey(in.active, it.Key))
		bp := in.bodyPhases[it.Key]
		if bp < t {
			bp = math.Min(bp+bs, t)
		} else if bp > t {
			bp = math.Max(bp-bs, t)
		}
		in.bodyPhases[it.Key] = bp
		ap := in.arrowPhases[it.Key]
		if ap < t {
			ap = math.Min(ap+as, t)
		} else if ap > t {
			ap = math.Max(ap-as, t)
		}
		in.arrowPhases[it.Key] = ap
	}
	in.refresh()
	return in.motionRunning()
}

// refresh rebuilds the paint face + header rects.
func (in *CollapseInstance) refresh() {
	in.r = ResolveCollapse(in.ctx.Theme, in.props)
	in.motionOn = in.motionGate()
	in.bodyDur = motionSeconds(in.ctx.Theme.MotionDurationMid)
	in.arrowDur = motionSeconds(in.ctx.Theme.MotionDurationSlow)
	for _, it := range in.props.Items {
		if _, ok := in.bodyPhases[it.Key]; !ok {
			in.bodyPhases[it.Key] = collapseTarget(CollapseHasKey(in.active, it.Key))
		}
		if _, ok := in.arrowPhases[it.Key]; !ok {
			in.arrowPhases[it.Key] = collapseTarget(CollapseHasKey(in.active, it.Key))
		}
	}
	headerH := in.headerHeight()
	y := 0.0
	in.headerRects = map[string]rendering.Rect{}
	for _, it := range in.props.Items {
		in.headerRects[it.Key] = rendering.Rect{
			Min: rendering.Point{X: 0, Y: y},
			Max: rendering.Point{X: in.width(), Y: y + headerH},
		}
		y += headerH
		if _, _, render := in.bodyAnim(it); render {
			bh, _, _ := in.bodyAnim(it)
			y += bh
		}
	}
	in.w, in.h = in.width(), y
	in.face = prim.NewCustomPaint(in.w, in.h, in.paint, true, nil)
	in.face.SetDebugName("collapse-" + in.props.TrackID)
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.face)
	reg.OnTapAt = in.onTapAt
	in.region = reg
	in.outer = reg
}

// bodyTextHeight returns the body content height (single-line approx per text).
func (in *CollapseInstance) bodyTextHeight(text string) float64 {
	return in.r.FontSize * in.ctx.Theme.LineHeight
}

// onTapAt routes a header click to toggle that panel.
func (in *CollapseInstance) onTapAt(x, y float64) {
	for _, it := range in.props.Items {
		rc, ok := in.headerRects[it.Key]
		if !ok || !rectContains(rc, x, y) {
			continue
		}
		// collapsible=disabled：不可折叠。
		collapsible := in.props.Collapsible
		if it.Collapsible != "" {
			collapsible = it.Collapsible
		}
		if collapsible == "disabled" {
			return
		}
		in.active = CollapseToggleKey(in.active, it.Key, in.props.Accordion)
		if in.props.OnChange != nil {
			in.props.OnChange(append([]string(nil), in.active...))
		}
		if !in.motionOn {
			in.snapPhases()
		}
		in.refresh()
		if in.motionRunning() && in.onMotionStart != nil {
			in.onMotionStart()
		}
		return
	}
}

// paint draws the panels.
func (in *CollapseInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	bordered := CollapseBordered(in.props)
	ghost := in.props.Ghost
	headerH := r.HeaderPadT + r.HeaderPadB + r.FontSize*r.LineHeight
	// 容器底（官方 .ant-collapse 背景 colorFillAlter；ghost 透明）。
	if !ghost {
		rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.Radius, r.HeaderBg.R, r.HeaderBg.G, r.HeaderBg.B, r.HeaderBg.A)
	}
	y := 0.0
	for idx, it := range in.props.Items {
		// 展开图标（start 左 / end 右）：官方 expand-icon marginInlineStart/End。
		var iconX, titleX float64
		if in.props.ExpandIconPlacement == "end" {
			iconX = size.Width - r.HeaderPadR - r.IconSize
			titleX = r.HeaderPadL
		} else {
			iconX = r.HeaderPadL + r.IconGapStart
			titleX = iconX + r.IconSize + r.IconGapEnd
		}
		if !(it.ShowArrowSet && !it.ShowArrow) && in.props.ExpandIcon == nil {
			in.paintArrow(pc, iconX+r.IconSize/2, y+headerH/2, in.arrowPhases[it.Key], r.IconColor)
		}
		in.paintText(pc, it.Label, titleX, y+headerH/2-r.FontSize*r.LineHeight/2, r.FontSize, r.Text)
		// extra（右上，抵 padR）。
		if it.Extra != "" && it.ExtraWidget == nil {
			ex := size.Width - r.HeaderPadR - in.measure(it.Extra)
			in.paintText(pc, it.Extra, ex, y+headerH/2-r.FontSize*r.LineHeight/2, r.FontSize, r.IconColor)
		}
		y += headerH
		// body（展开/离场过渡；静置态与旧绘制逐像素一致）。
		bodyH, alpha, renderBody := in.bodyAnim(it)
		if renderBody {
			fullH := r.ContentPadV*2 + in.bodyTextHeight(it.Children)
			clip := bodyH < fullH-0.01
			if clip {
				pc.PushClipRect(0, y, size.Width, bodyH)
			}
			if !ghost {
				cg := r.ContentBg
				rendering.FillRect(pc, 0, y, size.Width, bodyH, cg.R, cg.G, cg.B, cg.A*alpha)
				if bordered {
					bc := r.Border
					rendering.FillRect(pc, 0, y, size.Width, 1, bc.R, bc.G, bc.B, bc.A*alpha)
				}
			}
			tc := r.Text
			tc.A *= alpha
			paintKitText(pc, in.ctx, it.Children, r.ContentPadH, y+r.ContentPadV, r.FontSize, tc)
			if clip {
				pc.PopClip()
			}
			y += bodyH
		}
		// 项底分隔线（官方 item borderBottom 1px；末项无；bordered 非 ghost）。
		if bordered && !ghost && idx < len(in.props.Items)-1 {
			rendering.FillRect(pc, 0, y, size.Width, 1, r.Border.R, r.Border.G, r.Border.B, r.Border.A)
		}
	}
	// 外边框（bordered 非 ghost；圆角 8）。
	if bordered && !ghost {
		rendering.StrokeRectBorder(pc, 0, 0, size.Width, size.Height, r.Radius, 1, r.Border.R, r.Border.G, r.Border.B, r.Border.A)
	}
}

// paintArrow draws the expand/collapse chevron（官方 anticon-right，展开转 down）。
func (in *CollapseInstance) paintArrow(pc *rendering.PaintContext, cx, cy, progress float64, col theme.Color) {
	name := "right"
	angle := 0.0
	if progress >= 1 {
		name = "down"
	} else if progress > 0 {
		angle = math.Pi / 2 * motionEase(progress)
	}
	sz := in.r.IconSize
	pc.Save()
	if angle != 0 {
		pc.RotateAbout(angle, cx, cy)
	}
	pc.Translate(cx-sz/2, cy-sz/2)
	if !prim.PaintAntdIcon(pc, sz, name, "outlined", col, col, false) {
		path := rendering.NewPath()
		const s = 4.0
		if progress >= 1 {
			path.MoveTo(cx-s, cy+s/2)
			path.LineTo(cx+s, cy+s/2)
			path.LineTo(cx, cy-s)
		} else {
			path.MoveTo(cx-s, cy-s/2)
			path.LineTo(cx+s, cy-s/2)
			path.LineTo(cx, cy+s)
		}
		path.Close()
		rendering.FillPath(pc, path, col.R, col.G, col.B, col.A)
	}
	pc.RestoreCanvas()
}

func (in *CollapseInstance) paintText(pc *rendering.PaintContext, text string, x, y, fontSize float64, col theme.Color) {
	paintKitText(pc, in.ctx, text, x, y, fontSize, col)
}

func (in *CollapseInstance) measure(text string) float64 {
	return measureKitText(in.ctx, text, in.r.FontSize, 400)
}

// Outer returns the render root.
func (in *CollapseInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// updateProps swaps props and refreshes.
func (in *CollapseInstance) updateProps(p CollapseProps) {
	in.props = p
	if p.ActiveKeySet {
		in.active = append([]string(nil), p.ActiveKey...)
	}
	if !in.motionOn {
		in.snapPhases()
	}
	in.refresh()
	if in.motionRunning() && in.onMotionStart != nil {
		in.onMotionStart()
	}
}
