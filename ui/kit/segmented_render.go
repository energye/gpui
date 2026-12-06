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

// segmented_render.go — Segmented 实例模式（Button/Slider 同款：单 region +
// OnTapAt 命中点 → 反查点击项 → 切换选中；track/thumb/item 文字全 paint 面
// 读活态，切换只 MarkNeedsPaint 零重建）。

import (
	"fmt"
	"math"

	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// SegmentedInstance owns one mounted Segmented render tree.
type SegmentedInstance struct {
	props  SegmentedProps
	ctx    ScopeCtx
	r      SegmentedResolved
	value  SegmentedValue // 非受控活值（受控时读 props.Value）
	items  []segItemGeom  // 各 item 的 x/y/宽高（paint + 命中共用）
	width  float64
	height float64
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	outer  rendering.RenderObject
	block  *segmentedBlockBox

	// thumb 滑动动效（transform+width 过渡 motionDurationSlow/motionEaseInOut）。
	thumbFrom, thumbTo segThumb
	thumbProgress      float64
	thumbReady         bool
	onAnimChange       func()

	// hover 态 + option.tooltip 浮层（F4 PopupHost）。
	hoverIdx                     int
	focusIdx                     int
	popups                       *PopupRegistry
	viewportW, viewportH, scroll float64
	tipR                         TooltipResolved
	tipFace                      *rendering.RenderBox
	tipW                         float64
	tipH                         float64
	tipText                      string
	tipActual                    overlay.Placement
	tipOriginX, tipOriginY       float64
	tipAnchorCx, tipAnchorCy     float64
	tipID                        string
}

// segItemGeom is one item's layout geometry (track-local px).
type segItemGeom struct {
	x, y, w, h float64
	opt        SegmentedOption
	labelW     float64
	hasIcon    bool
}

// segThumb is the selected backdrop rect (track-local px, includes padding).
type segThumb struct{ x, y, w, h float64 }

// segmentedBlockBox stretches a block Segmented to the parent's max width
// before laying the face out (官方 .ant-segmented-block display:flex + flex:1).
type segmentedBlockBox struct {
	*rendering.RenderBox
	inst *SegmentedInstance
}

func (b *segmentedBlockBox) Layout(c rendering.Constraints) rendering.Size {
	if b.inst != nil && c.MaxWidth > 0 && c.MaxWidth < rendering.Unbounded/2 {
		b.inst.SetWidth(c.MaxWidth)
	}
	return b.RenderBox.Layout(c)
}

// BuildSegmented constructs one Segmented render subtree.
func BuildSegmented(ctx ScopeCtx, p SegmentedProps) *SegmentedInstance {
	c := ctx.Normalize()
	in := &SegmentedInstance{props: p, ctx: c, r: ResolveSegmented(c.Theme, p), hoverIdx: -1, focusIdx: -1}
	in.value = SegmentedResolveInitialValue(p)
	if p.TrackID != "" {
		in.tipID = p.TrackID + ".tip"
	} else {
		in.tipID = fmt.Sprintf("segmented-tip-%p", in)
	}
	in.refresh()
	return in
}

// Value reports the live selected value.
func (in *SegmentedInstance) Value() SegmentedValue {
	if in.props.ValueSet {
		return in.props.Value
	}
	return in.value
}

// SelectedIndex reports the selected item index (-1 none).
func (in *SegmentedInstance) SelectedIndex() int {
	v := in.Value()
	for i, it := range in.items {
		if SegmentedValueEqual(SegmentedOptionValue(it.opt), v) {
			return i
		}
	}
	return -1
}

// refresh rebuilds the paint face + item geometry（根链身份稳定，只内容重建）.
func (in *SegmentedInstance) refresh() { in.rebuild(true) }

// rebuild re-resolves tokens, geometry and the interactive region. snapThumb
// pins the thumb on mount; controlled value changes animate from the current
// interpolated rect.
func (in *SegmentedInstance) rebuild(snapThumb bool) {
	in.r = ResolveSegmented(in.ctx.Theme, in.props)
	in.measureItems()
	in.face = prim.NewCustomPaint(in.width, in.height, in.paint, true, nil)
	in.face.SetDebugName("segmented-" + in.props.TrackID)

	outer := rendering.RenderObject(in.face)
	in.region = nil
	if !in.props.Disabled {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Label:        in.props.TrackID,
			Focusable:    true,
			OnHoverPoint: in.onHoverPoint,
		}, in.face)
		reg.SetDebugName("segmented-" + in.props.TrackID)
		reg.OnTapAt = in.onTapAt
		reg.OnStateChange = func() {
			if !reg.States().Has(scope.StateHover) {
				in.setHover(-1)
			}
		}
		in.region = reg
		outer = reg
		if node := in.FocusNode(); node != nil {
			node.TabIndex = 0
			node.OnKey = in.keyDown
			node.OnActivate = nil
		}
	}
	in.outer = outer
	in.block = nil
	if in.props.Block {
		box := &segmentedBlockBox{RenderBox: rendering.NewRenderBox(), inst: in}
		box.AddChild(outer)
		in.block = box
	}
	if in.focusIdx < 0 || in.focusIdx >= len(in.items) {
		in.focusIdx = in.SelectedIndex()
	}
	in.syncThumb(snapThumb)
	in.syncTooltip()
}

// measureItems computes each item's intrinsic size and track-local position.
func (in *SegmentedInstance) measureItems() {
	r := in.r
	probe := prim.NewLabel(prim.LabelProps{
		Style: prim.TextStyle{FontSize: r.FontSize, Weight: 400},
		Seed:  in.ctx.Theme,
		Face:  in.ctx.Face,
	})
	n := len(in.props.Options)
	in.items = make([]segItemGeom, n)
	var total, maxW float64
	for i, opt := range in.props.Options {
		labelW := probe.MeasureWidth(opt.Label)
		hasIcon := opt.Icon != ""
		w := SegmentedItemWidth(r, labelW, hasIcon)
		in.items[i] = segItemGeom{w: w, opt: opt, labelW: labelW, hasIcon: hasIcon, h: r.LabelHeight}
		total += w
		if w > maxW {
			maxW = w
		}
	}
	if n == 0 {
		in.width, in.height = 2*r.TrackPadding, r.OuterHeight
		return
	}
	if in.vertical() {
		itemW := maxW
		if in.props.Block && in.width > 0 {
			itemW = in.width - 2*r.TrackPadding
		} else {
			in.width = maxW + 2*r.TrackPadding
		}
		for i := range in.items {
			in.items[i].x = 0
			in.items[i].y = r.LabelHeight * float64(i)
			in.items[i].w = itemW
		}
		in.height = float64(n)*r.LabelHeight + 2*r.TrackPadding
		return
	}
	if in.props.Block && in.width > 0 {
		// 均分（官方 flex:1）：以宿主宽度均分，忽略内容宽。
		per := in.width / float64(n)
		for i := range in.items {
			in.items[i].x = per * float64(i)
			in.items[i].y = 0
			in.items[i].w = per
		}
	} else {
		var x float64
		for i := range in.items {
			in.items[i].x = x
			in.items[i].y = 0
			x += in.items[i].w
		}
		in.width = total + 2*r.TrackPadding
	}
	in.height = r.OuterHeight
	// RTL：flex row 的视觉顺序镜像。
	if in.rtl() {
		for i := range in.items {
			in.items[i].x = total - (in.items[i].x + in.items[i].w)
		}
	}
}

// SetWidth drives block layout width (host sets it from layout constraints).
func (in *SegmentedInstance) SetWidth(w float64) {
	if w <= 0 || (in.width > 0 && w == in.width) {
		return
	}
	in.width = w
	in.measureItems()
	if in.face != nil {
		in.face.FixedWidth = in.width
		in.face.MarkNeedsPaint()
	}
	in.syncThumb(true)
}

// onTapAt resolves which item was hit and selects it.
func (in *SegmentedInstance) onTapAt(x, y float64) {
	idx := in.itemAt(x, y)
	if idx < 0 {
		return
	}
	in.selectIndex(idx)
}

// itemAt maps a track-local point to an item index (-1 miss).
func (in *SegmentedInstance) itemAt(x, y float64) int {
	lx := x - in.r.TrackPadding
	ly := y - in.r.TrackPadding
	for i, it := range in.items {
		if in.vertical() {
			if lx >= 0 && lx < in.width-in.r.TrackPadding*2 && ly >= it.y && ly < it.y+it.h {
				return i
			}
			continue
		}
		if lx >= it.x && lx < it.x+it.w && ly >= 0 && ly < it.h {
			return i
		}
	}
	return -1
}

// selectIndex selects item idx（disabled 项/整体 disabled 忽略；受控只回调）.
func (in *SegmentedInstance) selectIndex(idx int) {
	if idx < 0 || idx >= len(in.items) {
		return
	}
	if in.props.Disabled || in.items[idx].opt.Disabled {
		return
	}
	in.focusIdx = idx
	v := SegmentedOptionValue(in.items[idx].opt)
	// 再点已选：不反选、不重复 onChange（官方语义）。
	if SegmentedValueEqual(v, in.Value()) {
		return
	}
	if !in.props.ValueSet {
		in.value = v
	}
	if in.props.OnChange != nil {
		in.props.OnChange(v)
	}
	in.syncThumb(false)
	in.repaint()
}

// repaint repaints the single paint face on selection flip.
func (in *SegmentedInstance) repaint() {
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
}

// vertical reports the resolved orientation (orientation wins over vertical).
func (in *SegmentedInstance) vertical() bool { return SegmentedIsVertical(in.props) }

// rtl reports the inline base direction.
func (in *SegmentedInstance) rtl() bool { return in.ctx.Dir == ScopeDirRTL }

// itemThumb returns item i's selected backdrop rect.
func (in *SegmentedInstance) itemThumb(i int) segThumb {
	it := in.items[i]
	tp := in.r.TrackPadding
	if in.vertical() {
		return segThumb{x: tp, y: tp + it.y, w: in.width - 2*tp, h: it.h}
	}
	return segThumb{x: tp + it.x, y: tp, w: it.w, h: it.h}
}

// syncThumb retargets the thumb. Mount snaps; selection flips animate from the
// current interpolated rect（官方 thumb transform+width 过渡）.
func (in *SegmentedInstance) syncThumb(snap bool) {
	sel := in.SelectedIndex()
	if sel < 0 || sel >= len(in.items) {
		in.thumbReady = false
		return
	}
	target := in.itemThumb(sel)
	if !in.thumbReady {
		in.thumbFrom, in.thumbTo = target, target
		in.thumbProgress = 1
		in.thumbReady = true
		return
	}
	if in.thumbTo == target {
		return
	}
	from := in.thumbCurrent()
	in.thumbFrom, in.thumbTo = from, target
	in.thumbProgress = 0
	if snap || !in.motionOn() {
		in.thumbFrom, in.thumbTo = target, target
		in.thumbProgress = 1
		return
	}
	if in.onAnimChange != nil {
		in.onAnimChange()
	}
}

// thumbCurrent returns the eased thumb rect for the current progress.
func (in *SegmentedInstance) thumbCurrent() segThumb {
	e := segEaseInOut(in.thumbProgress)
	return segThumb{
		x: in.thumbFrom.x + (in.thumbTo.x-in.thumbFrom.x)*e,
		y: in.thumbFrom.y + (in.thumbTo.y-in.thumbFrom.y)*e,
		w: in.thumbFrom.w + (in.thumbTo.w-in.thumbFrom.w)*e,
		h: in.thumbFrom.h + (in.thumbTo.h-in.thumbFrom.h)*e,
	}
}

// thumbSettled reports whether the thumb reached its target.
func (in *SegmentedInstance) thumbSettled() bool {
	return !in.thumbReady || in.thumbProgress >= 1
}

// motionOn reports the global motion gate (reduced motion = instant).
func (in *SegmentedInstance) motionOn() bool {
	return in.ctx.Motion.MotionEnabled() && !in.ctx.Motion.ReducedMotion
}

// advanceThumb runs one transition step (motionDurationSlow + motionEaseInOut).
func (in *SegmentedInstance) advanceThumb(dt float64) bool {
	if !in.motionOn() {
		in.thumbFrom = in.thumbTo
		in.thumbProgress = 1
		return false
	}
	if in.thumbProgress >= 1 {
		return false
	}
	dur := motionSeconds(in.ctx.Theme.MotionDurationSlow)
	if dur <= 0 {
		dur = 0.3
	}
	in.thumbProgress += dt / dur
	if in.thumbProgress >= 1 {
		in.thumbProgress = 1
		in.thumbFrom = in.thumbTo
		if in.face != nil {
			in.face.MarkNeedsPaint()
		}
		return false
	}
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
	return true
}

// segEaseInOut evaluates cubic-bezier(0.645, 0.045, 0.355, 1)（官方
// motionEaseInOut）by solving x(t)=p then reading y(t).
func segEaseInOut(p float64) float64 {
	if p <= 0 {
		return 0
	}
	if p >= 1 {
		return 1
	}
	bez := func(t, a, b float64) float64 {
		mt := 1 - t
		return 3*mt*mt*t*a + 3*mt*t*t*b + t*t*t
	}
	lo, hi := 0.0, 1.0
	for i := 0; i < 24; i++ {
		mid := (lo + hi) / 2
		if bez(mid, 0.645, 0.355) < p {
			lo = mid
		} else {
			hi = mid
		}
	}
	return bez((lo+hi)/2, 0.045, 1)
}

// keyDown implements the radio-group semantics: Tab enters once; arrows move
// focus+selection（水平 ←→ / 垂直 ↑↓，跳过 disabled、环绕）; Enter/Space 激活.
func (in *SegmentedInstance) keyDown(e focus.KeyEvent) bool {
	if in == nil || !e.Pressed || in.props.Disabled || len(in.items) == 0 {
		return false
	}
	switch e.KeyCode {
	case 0xFF0D, 0x0020: // Enter / Space
		if in.focusIdx >= 0 {
			in.selectIndex(in.focusIdx)
		}
		return true
	case 0xFF51, 0xFF52, 0xFF53, 0xFF54: // Left/Up/Right/Down
	default:
		return false
	}
	step := 0
	if in.vertical() {
		if e.KeyCode == 0xFF52 { // Up
			step = -1
		} else if e.KeyCode == 0xFF54 { // Down
			step = 1
		}
	} else {
		if e.KeyCode == 0xFF51 { // Left
			step = -1
		} else if e.KeyCode == 0xFF53 { // Right
			step = 1
		}
	}
	if step == 0 {
		return false
	}
	idx := in.nextEnabled(in.focusIdx, step)
	if idx < 0 {
		return true
	}
	in.focusIdx = idx
	in.selectIndex(idx)
	return true
}

// nextEnabled walks from idx in step order, wrapping and skipping disabled.
func (in *SegmentedInstance) nextEnabled(idx, step int) int {
	n := len(in.items)
	if n == 0 {
		return -1
	}
	start := idx
	if start < 0 || start >= n {
		if step > 0 {
			start = -1
		} else {
			start = n
		}
	}
	for k := 1; k <= n; k++ {
		i := ((start+step*k)%n + n) % n
		if !in.items[i].opt.Disabled {
			return i
		}
	}
	return -1
}

// onHoverPoint tracks the hovered item（hover 底色/文字色 + tooltip）.
func (in *SegmentedInstance) onHoverPoint(x, y float64) {
	idx := in.itemAt(x, y)
	if idx == in.hoverIdx {
		return
	}
	in.setHover(idx)
}

// setHover flips the hovered index and resyncs the tooltip popup.
func (in *SegmentedInstance) setHover(idx int) {
	in.hoverIdx = idx
	in.repaint()
	in.syncTooltip()
}

// SetWindow wires the owning window（popup registry / viewport / scroll）.
func (in *SegmentedInstance) SetWindow(w *Window) {
	if w == nil {
		return
	}
	in.popups = w.Popups()
	if a, b := w.Size(); a > 0 && b > 0 {
		in.viewportW, in.viewportH = float64(a), float64(b)
	}
	in.scroll = w.PageScrollY()
}

// syncTooltip registers/clears the option tooltip in the window PopupRegistry.
func (in *SegmentedInstance) syncTooltip() {
	if in.popups == nil {
		return
	}
	if in.props.Disabled || in.hoverIdx < 0 || in.hoverIdx >= len(in.items) {
		in.clearTip()
		return
	}
	text := in.items[in.hoverIdx].opt.Tooltip
	if text == "" {
		in.clearTip()
		return
	}
	if text != in.tipText || in.tipFace == nil {
		in.buildTipFace(text)
	}
	base := AbsRenderRect(in.face)
	if base.Max.X-base.Min.X <= 0 && base.Max.Y-base.Min.Y <= 0 {
		return // 未布局：等下一帧事件再登记
	}
	it := in.items[in.hoverIdx]
	tp := in.r.TrackPadding
	anchor := rendering.NewRect(base.Min.X+tp+it.x, base.Min.Y+tp+it.y, it.w, it.h)
	vw, vh := in.viewportW, in.viewportH
	if vw <= 0 || vh <= 0 {
		vw, vh = 1200, 800
	}
	win := popupAnchorWindow(anchor, in.scroll)
	res := ResolvePopupPlacement(win, in.tipW, in.tipH, vw, vh, overlay.Top)
	in.tipActual = res.Actual
	in.tipOriginX, in.tipOriginY = res.X, res.Y
	in.tipAnchorCx = (win.Min.X + win.Max.X) / 2
	in.tipAnchorCy = (win.Min.Y + win.Max.Y) / 2
	in.popups.Set(in.tipID, PopupEntry{
		Anchor: anchor, Width: in.tipW, Height: in.tipH,
		Placement: overlay.Top, Content: renderObjectWidget{ro: in.tipFace},
		OnDismiss: in.dismissTip,
	})
}

// clearTip unregisters the tooltip popup.
func (in *SegmentedInstance) clearTip() {
	if in.popups != nil {
		in.popups.Clear(in.tipID)
	}
}

// dismissTip closes the tooltip on outside click.
func (in *SegmentedInstance) dismissTip() {
	in.hoverIdx = -1
	in.clearTip()
	in.repaint()
}

// ClearPopup unregisters the tooltip（Dispose 用）.
func (in *SegmentedInstance) ClearPopup() { in.clearTip() }

// buildTipFace measures and builds one option tooltip bubble face.
func (in *SegmentedInstance) buildTipFace(text string) {
	r := ResolveTooltip(in.ctx.Theme, DefaultTooltipProps())
	inner := r.MaxWidth - r.PadH*2
	probe := prim.NewLabel(prim.LabelProps{
		Style: prim.TextStyle{FontSize: r.FontSize, Weight: 400},
		Seed:  in.ctx.Theme,
		Face:  in.ctx.Face,
	})
	tw := probe.MeasureWidth(text)
	lines := 1
	if inner > 0 && tw > inner {
		lines = int(math.Ceil(tw / inner))
		tw = inner
	}
	h := float64(lines)*r.FontSize*in.ctx.Theme.LineHeight + r.PadV*2
	if h < r.MinHeight {
		h = r.MinHeight
	}
	in.tipR = r
	in.tipText = text
	in.tipW, in.tipH = tw+r.PadH*2, h
	in.tipFace = prim.NewCustomPaint(in.tipW, in.tipH, in.paintTip, true, nil)
	in.tipFace.SetDebugName("segmented-tip-" + in.props.TrackID)
}

// paintTip draws the bubble bg + caret + one-line tooltip text.
func (in *SegmentedInstance) paintTip(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.tipR
	if r.Bg.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.Radius, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A)
	}
	x, y := PopupArrowBox(in.tipActual, in.tipW, in.tipH, in.tipAnchorCx, in.tipAnchorCy, in.tipOriginX, in.tipOriginY, r.ArrowSize)
	b := r.ArrowSize
	half := b / 2
	path := rendering.NewPath()
	path.MoveTo(x+half, y)
	path.LineTo(x+b, y+half)
	path.LineTo(x+half, y+b)
	path.LineTo(x, y+half)
	path.Close()
	rendering.FillPath(pc, path, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A)
	lbl := prim.NewLabel(prim.LabelProps{
		Text:     in.tipText,
		Style:    prim.TextStyle{FontSize: r.FontSize, Color: r.Fg, HasColor: true, Weight: 400},
		MaxWidth: size.Width - r.PadH*2,
		Seed:     in.ctx.Theme,
		Face:     in.ctx.Face,
	})
	pc.PaintChildAt(lbl, r.PadH, r.PadV)
}

// paint draws track bg + selected thumb + each item's text/icon per live state.
func (in *SegmentedInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	tp := r.TrackPadding
	w := size.Width
	h := size.Height

	// track 底（trackBg；borderRadius）。
	if r.TrackBg.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, w, h, r.TrackRadius, r.TrackBg.R, r.TrackBg.G, r.TrackBg.B, r.TrackBg.A)
	}

	// 选中 thumb（itemSelectedBg；滑动时按当前插值矩形绘制）。
	sel := in.SelectedIndex()
	if in.thumbReady && r.ItemSelectedBg.A > 0 {
		tb := in.thumbCurrent()
		rad := r.ItemRadius
		if rad > 9999 {
			rad = 9999
		}
		rendering.FillRoundRect(pc, tb.x, tb.y, tb.w, tb.h, rad,
			r.ItemSelectedBg.R, r.ItemSelectedBg.G, r.ItemSelectedBg.B, r.ItemSelectedBg.A)
	}

	pressed := in.region != nil && in.region.States().Has(scope.StatePressed)
	// 各 item 悬停底 + 文字/图标（选中色 vs 默认色；disabled 灰）。
	for i, it := range in.items {
		ix := tp + it.x
		iy := tp + it.y
		selected := i == sel
		col := r.ItemColor
		if selected {
			col = r.ItemSelectedColor
		}
		if it.opt.Disabled || in.props.Disabled {
			col = r.DisabledColor
		} else if !selected && i == in.hoverIdx {
			bg := r.ItemHoverBg
			if pressed {
				bg = r.ItemActiveBg
			}
			rad := r.ItemRadius
			if rad > 9999 {
				rad = 9999
			}
			if bg.A > 0 {
				rendering.FillRoundRect(pc, ix, iy, it.w, it.h, rad, bg.R, bg.G, bg.B, bg.A)
			}
			col = r.ItemHoverColor
		}
		contentW := it.labelW
		if it.hasIcon {
			contentW += r.IconSize
			if it.labelW > 0 {
				contentW += r.IconGap
			}
		}
		cx := ix + (it.w-contentW)/2
		cy := iy + it.h/2
		if it.hasIcon {
			// 图标（简化为色块占位，禁图资产；图标名走 IconBox 子节点另行叠加）。
			rendering.FillRect(pc, cx, cy-r.IconSize/2, r.IconSize, r.IconSize,
				col.R, col.G, col.B, col.A*0.5)
			if it.labelW > 0 {
				cx += r.IconSize + r.IconGap
			}
		}
		if it.opt.Label != "" {
			in.paintLabel(pc, it.opt.Label, cx, cy, r.FontSize, col)
		}
	}

	// 键盘焦点描边（官方 genFocusOutline: lineWidthFocus solid colorPrimaryBorder，
	// outlineOffset 1）。
	if in.region != nil && in.focusIdx >= 0 && in.focusIdx < len(in.items) {
		node := in.region.Ctl().FocusNode()
		if node != nil && node.HasFocus() {
			it := in.items[in.focusIdx]
			rad := r.ItemRadius
			if rad > 9999 {
				rad = 9999
			}
			fc := in.ctx.Theme.ColorPrimaryBorder
			rendering.StrokeRoundRect(pc, tp+it.x-1, tp+it.y-1, it.w+2, it.h+2, rad+1,
				in.ctx.Theme.LineWidthFocus, fc.R, fc.G, fc.B, fc.A)
		}
	}
}

// paintLabel draws one item's label text at (x, centerY) via a transient label.
func (in *SegmentedInstance) paintLabel(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{
		Text:  text,
		Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400},
		Seed:  in.ctx.Theme,
		Face:  in.ctx.Face,
	})
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, x, cy-th/2)
}

// Outer returns the render root.
func (in *SegmentedInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// BlockOuter returns the fill-width wrapper for block mode（nil = 非 block）.
func (in *SegmentedInstance) BlockOuter() rendering.RenderObject {
	if in == nil || in.block == nil {
		return nil
	}
	return in.block
}

// FocusNode exposes the keyboard focus node.
func (in *SegmentedInstance) FocusNode() *focus.FocusNode {
	if in == nil || in.region == nil {
		return nil
	}
	return in.region.Ctl().FocusNode()
}

// Size reports the track edges.
func (in *SegmentedInstance) Size() (float64, float64) { return in.width, in.height }

// updateProps swaps props and refreshes（受控值变化时 thumb 从当前位滑动）.
func (in *SegmentedInstance) updateProps(p SegmentedProps) {
	in.props = p
	if p.ValueSet {
		in.value = p.Value
	}
	if in.focusIdx < 0 {
		in.focusIdx = in.SelectedIndex()
	}
	in.rebuild(false)
}
