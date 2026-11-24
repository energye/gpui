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
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// SegmentedInstance owns one mounted Segmented render tree.
type SegmentedInstance struct {
	props  SegmentedProps
	ctx    ScopeCtx
	r      SegmentedResolved
	value  SegmentedValue // 非受控活值（受控时读 props.Value）
	items  []segItemGeom  // 各 item 的 x/宽（paint + 命中共用）
	width  float64
	height float64
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	outer  rendering.RenderObject
}

// segItemGeom is one item's layout geometry (track-local px).
type segItemGeom struct {
	x, w    float64
	opt     SegmentedOption
	labelW  float64
	hasIcon bool
}

// BuildSegmented constructs one Segmented render subtree.
func BuildSegmented(ctx ScopeCtx, p SegmentedProps) *SegmentedInstance {
	c := ctx.Normalize()
	in := &SegmentedInstance{props: p, ctx: c, r: ResolveSegmented(c.Theme, p)}
	in.value = SegmentedResolveInitialValue(p)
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
func (in *SegmentedInstance) refresh() {
	in.r = ResolveSegmented(in.ctx.Theme, in.props)
	in.measureItems()
	in.face = prim.NewCustomPaint(in.width, in.height, in.paint, true, nil)
	in.face.SetDebugName("segmented-" + in.props.TrackID)

	outer := rendering.RenderObject(in.face)
	in.region = nil
	if !in.props.Disabled {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Label: in.props.TrackID,
		}, in.face)
		reg.SetDebugName("segmented-" + in.props.TrackID)
		reg.OnTapAt = in.onTapAt
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// measureItems computes each item's intrinsic width and x offset.
func (in *SegmentedInstance) measureItems() {
	r := in.r
	probe := prim.NewLabel(prim.LabelProps{
		Style: prim.TextStyle{FontSize: r.FontSize, Weight: 400},
		Seed:  in.ctx.Theme,
		Face: in.ctx.Face,
	})
	n := len(in.props.Options)
	in.items = make([]segItemGeom, n)
	var total float64
	for i, opt := range in.props.Options {
		labelW := probe.MeasureWidth(opt.Label)
		hasIcon := opt.Icon != ""
		w := SegmentedItemWidth(r, labelW, hasIcon)
		in.items[i] = segItemGeom{x: total, w: w, opt: opt, labelW: labelW, hasIcon: hasIcon}
		total += w
	}
	// block：撑满父宽（宽度由外层 SizedBox 给定）；非 block 用内容宽。
	if in.props.Block && in.width > 0 {
		// 均分（flex:1）：以当前宽度均分，忽略内容宽。
		per := in.width / float64(n)
		for i := range in.items {
			in.items[i].x = per * float64(i)
			in.items[i].w = per
		}
	} else {
		in.width = total + 2*r.TrackPadding
	}
	in.height = r.OuterHeight
}

// SetWidth drives block layout width (host sets it before layout).
func (in *SegmentedInstance) SetWidth(w float64) {
	if w <= 0 {
		return
	}
	in.width = w
	in.measureItems()
	if in.face != nil {
		in.face.FixedWidth = in.width
		in.face.MarkNeedsPaint()
	}
}

// onTapAt resolves which item was hit and selects it.
func (in *SegmentedInstance) onTapAt(x, y float64) {
	// x 是 track-local；减去 trackPadding 得 item 区坐标。
	lx := x - in.r.TrackPadding
	idx := -1
	for i, it := range in.items {
		if lx >= it.x && lx < it.x+it.w {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	in.selectIndex(idx)
}

// selectIndex selects item idx（disabled 项/整体 disabled 忽略；受控只回调）.
func (in *SegmentedInstance) selectIndex(idx int) {
	if idx < 0 || idx >= len(in.items) {
		return
	}
	if in.props.Disabled || in.items[idx].opt.Disabled {
		return
	}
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
	in.repaint()
}

// repaint repaints the single paint face on selection flip.
func (in *SegmentedInstance) repaint() {
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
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

	// 选中 thumb（itemSelectedBg；boxShadowTertiary 可选——P0 无影）。
	sel := in.SelectedIndex()
	if sel >= 0 {
		it := in.items[sel]
		tx := tp + it.x
		ty := tp
		tw := it.w
		th := h - tp*2
		rad := r.ItemRadius
		if rad > 9999 {
			rad = 9999
		}
		if r.ItemSelectedBg.A > 0 {
			rendering.FillRoundRect(pc, tx, ty, tw, th, rad,
				r.ItemSelectedBg.R, r.ItemSelectedBg.G, r.ItemSelectedBg.B, r.ItemSelectedBg.A)
		}
	}

	// 各 item 文字/图标（选中色 vs 默认色；disabled 灰）。
	for i, it := range in.items {
		selected := i == sel
		col := r.ItemColor
		if selected {
			col = r.ItemSelectedColor
		}
		if it.opt.Disabled || in.props.Disabled {
			col = r.DisabledColor
		}
		contentW := it.labelW
		if it.hasIcon {
			contentW += r.IconSize + r.IconGap
		}
		cx := tp + it.x + (it.w-contentW)/2
		cy := h / 2
		if it.hasIcon {
			// 图标（简化为色块占位，禁图资产；图标名走 IconBox 子节点另行叠加）。
			rendering.FillRect(pc, cx, cy-r.IconSize/2, r.IconSize, r.IconSize,
				col.R, col.G, col.B, col.A*0.5)
			cx += r.IconSize + r.IconGap
		}
		if it.opt.Label != "" {
			in.paintLabel(pc, it.opt.Label, cx, cy, r.FontSize, col)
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
		Face: in.ctx.Face,
	})
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, x, cy - th/2)
}

// Outer returns the render root.
func (in *SegmentedInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the track edges.
func (in *SegmentedInstance) Size() (float64, float64) { return in.width, in.height }

// updateProps swaps props and refreshes.
func (in *SegmentedInstance) updateProps(p SegmentedProps) {
	in.props = p
	in.r = ResolveSegmented(in.ctx.Theme, p)
	if p.ValueSet {
		in.value = p.Value
	}
	in.refresh()
}
