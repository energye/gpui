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

// tree_select_render.go — TreeSelect 实例模式（触发框 paint 面 + 树下拉叠层）。
// 触发框复用 Input 几何；下拉复用 Tree 展平/缩进/展开/勾选语义。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// TreeSelectInstance owns one mounted TreeSelect render tree.
type TreeSelectInstance struct {
	props   TreeSelectProps
	ctx     ScopeCtx
	r       TreeSelectResolved
	live    []string
	expanded []string
	checked  []string
	open    bool
	region  *behavior.InteractiveRegion
	trigger *rendering.RenderBox
	list    *rendering.RenderBox
	canvas  *rendering.AbsoluteBox
	outer   rendering.RenderObject
	rows    []tsRow
	// onChanged rebuilds the owning widget state after runtime interaction
	// (open/expand/select/clear) so the declarative host re-renders the new
	// row tree and popup size.
	onChanged func()
	// F4 out-of-flow popup: registry handle + id + trigger absolute anchor.
	popups     *PopupRegistry
	popupID    string
	triggerAbs rendering.Rect
}

type tsRow struct {
	node   TreeSelectNode
	y, h   float64
	level  int
	hasKid bool
}

// BuildTreeSelect constructs one TreeSelect render subtree.
func BuildTreeSelect(ctx ScopeCtx, p TreeSelectProps) *TreeSelectInstance {
	c := ctx.Normalize()
	in := &TreeSelectInstance{props: p, ctx: c, r: ResolveTreeSelect(c.Theme, p), popupID: "ts-popup-" + p.TrackID}
	if p.ValueSet {
		in.live = append([]string(nil), p.Value...)
	} else {
		in.live = append([]string(nil), p.DefaultValue...)
	}
	switch {
	case p.TreeExpandedKeysSet:
		in.expanded = append([]string(nil), p.TreeExpandedKeys...)
	case p.TreeDefaultExpandAll:
		in.expanded = tsAllKeys(p.TreeData)
	default:
		in.expanded = append([]string(nil), p.TreeDefaultExpandedKeys...)
	}
	in.checked = append([]string(nil), in.live...)
	if p.OpenSet {
		in.open = p.Open
	} else {
		in.open = p.DefaultOpen
	}
	in.refresh()
	return in
}

// Value reports the live value.
func (in *TreeSelectInstance) Value() []string { return append([]string(nil), in.live...) }

// IsOpen reports the popup state.
func (in *TreeSelectInstance) IsOpen() bool { return in.open }

// ExpandedKeys reports expanded keys.
func (in *TreeSelectInstance) ExpandedKeys() []string { return append([]string(nil), in.expanded...) }

func (in *TreeSelectInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 184
}

// refresh rebuilds rows + render tree.
func (in *TreeSelectInstance) refresh() {
	in.r = ResolveTreeSelect(in.ctx.Theme, in.props)
	in.rows = nil
	rh := in.r.Tree.TitleHeight
	gap := in.r.Tree.RowGap
	rowFull := rh + gap
	var walk func(nodes []TreeSelectNode, level int)
	walk = func(nodes []TreeSelectNode, level int) {
		for _, n := range nodes {
			hasKid := len(n.Children) > 0
			y := float64(len(in.rows)) * rowFull
			in.rows = append(in.rows, tsRow{node: n, y: y, h: rh, level: level, hasKid: hasKid})
			if hasKid && treeContainsStr(in.expanded, n.Value) {
				walk(n.Children, level+1)
			}
		}
	}
	walk(in.props.TreeData, 0)

	w := in.width()
	h := in.r.Height
	// 重建触发器前，从上一帧已布局的触发器捕获窗口绝对锚点（滚动正确）。
	if in.trigger != nil {
		if sz := in.trigger.Size(); sz.Width > 0 && sz.Height > 0 {
			in.triggerAbs = AbsRenderRect(in.trigger)
		}
	}

	in.trigger = prim.NewCustomPaint(w, h, in.paintTrigger, true, nil)
	in.trigger.SetDebugName("tree-select-trigger-" + in.props.TrackID)

	var listH float64
	in.list = nil
	if in.open {
		listH = float64(len(in.rows)) * rowFull
		if listH > in.r.ListHeight {
			listH = in.r.ListHeight
		}
		if listH > 0 {
			in.list = prim.NewCustomPaint(w, listH, in.paintList, true, nil)
			in.list.SetDebugName("tree-select-list-" + in.props.TrackID)
		}
	}
	in.canvas = rendering.NewAbsoluteBox(w, h)
	in.canvas.Place(in.trigger, 0, 0)
	// 树下拉由窗口 PopupHost 出流渲染（不再放进本组件 canvas）。

	outer := rendering.RenderObject(in.canvas)
	in.region = nil
	if !in.props.Disabled {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.canvas)
		reg.SetDebugName("tree-select-" + in.props.TrackID)
		reg.OnTapAt = in.onTapAt
		reg.OnStateChange = in.repaint
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// onTapAt routes trigger toggle / clear (tree row clicks come via PopupHost).
func (in *TreeSelectInstance) onTapAt(x, y float64) {
	h := in.r.Height
	if y >= h {
		return
	}
	w := in.width()
	if TreeSelectAllowClear(in.props) && len(in.live) > 0 && x >= w-in.r.ClearIconSize-in.r.PadInline {
		in.clear()
		return
	}
	in.toggle()
}

// onPanelTapAt routes a click inside the tree dropdown (panel rendered by the
// window PopupHost; receives local panel coords, origin = list top-left).
func (in *TreeSelectInstance) onPanelTapAt(x, y float64) {
	rowFull := in.r.Tree.TitleHeight + in.r.Tree.RowGap
	idx := int(y / rowFull)
	if idx < 0 || idx >= len(in.rows) {
		return
	}
	row := in.rows[idx]
	if row.node.Disabled {
		return
	}
	indent := float64(row.level) * in.r.Tree.IndentSize
	// switcher 展开。
	if x >= indent && x < indent+in.r.Tree.SwitcherSize && row.hasKid {
		if treeContainsStr(in.expanded, row.node.Value) {
			in.expanded = treeRemoveStr(in.expanded, row.node.Value)
		} else {
			in.expanded = append(in.expanded, row.node.Value)
		}
		in.refresh()
		in.notifyChanged()
		return
	}
	// checkable 勾选。
	if in.props.TreeCheckable && !row.node.DisableCheckbox {
		cbX := indent + in.r.Tree.SwitcherSize + in.r.Tree.SwitcherGap
		if x >= cbX && x < cbX+in.r.Tree.CheckboxSize {
			in.toggleCheck(row.node.Value)
			return
		}
	}
	// 选择节点。
	if tsNodeSelectable(row.node) {
		in.selectNode(row.node)
	}
}

func (in *TreeSelectInstance) toggleCheck(key string) {
	check := !treeContainsStr(in.checked, key)
	if in.props.TreeCheckStrictly {
		if check {
			in.checked = append(in.checked, key)
		} else {
			in.checked = treeRemoveStr(in.checked, key)
		}
	} else {
		in.checked = tsComputeChecked(in.props.TreeData, in.checked, key, check)
	}
	if !in.props.ValueSet {
		in.live = append([]string(nil), in.checked...)
	}
	if in.props.OnChange != nil {
		in.props.OnChange(append([]string(nil), in.checked...))
	}
	in.refresh()
	in.notifyChanged()
}

func (in *TreeSelectInstance) selectNode(n TreeSelectNode) {
	if TreeSelectIsMultiple(in.props) {
		if treeContainsStr(in.live, n.Value) {
			in.live = treeRemoveStr(in.live, n.Value)
		} else {
			in.live = append(in.live, n.Value)
		}
		if !in.props.ValueSet {
			in.checked = append([]string(nil), in.live...)
		}
		if in.props.OnChange != nil {
			in.props.OnChange(append([]string(nil), in.live...))
		}
		in.refresh()
		in.notifyChanged()
		return
	}
	if !in.props.ValueSet {
		in.live = []string{n.Value}
	}
	if in.props.OnChange != nil {
		in.props.OnChange([]string{n.Value})
	}
	in.open = false
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(false)
	}
	in.refresh()
	in.notifyChanged()
}

func (in *TreeSelectInstance) toggle() {
	if in.props.OpenSet {
		if in.props.OnOpenChange != nil {
			in.props.OnOpenChange(!in.props.Open)
		}
		return
	}
	in.open = !in.open
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(in.open)
	}
	in.refresh()
	in.notifyChanged()
}

func (in *TreeSelectInstance) clear() {
	if !in.props.ValueSet {
		in.live = nil
		in.checked = nil
	}
	if in.props.OnChange != nil {
		in.props.OnChange(nil)
	}
	in.refresh()
	in.notifyChanged()
}

// labelFor returns the title for a value.
func (in *TreeSelectInstance) labelFor(v string) string {
	var find func(ns []TreeSelectNode) string
	find = func(ns []TreeSelectNode) string {
		for _, n := range ns {
			if n.Value == v {
				return n.Title
			}
			if len(n.Children) > 0 {
				if r := find(n.Children); r != "" {
					return r
				}
			}
		}
		return ""
	}
	return find(in.props.TreeData)
}

// displayValues applies showCheckedStrategy to the checked values for the
// trigger label (SHOW_PARENT: collapse fully-checked subtrees to parent;
// SHOW_CHILD: leaves only; SHOW_ALL: as-is).
func (in *TreeSelectInstance) displayValues() []string {
	if !in.props.TreeCheckable || len(in.live) == 0 {
		labels := make([]string, 0, len(in.live))
		for _, v := range in.live {
			labels = append(labels, in.labelFor(v))
		}
		return labels
	}
	checked := map[string]bool{}
	for _, v := range in.live {
		checked[v] = true
	}
	var out []string
	var walk func(ns []TreeSelectNode) bool // returns all-checked
	walk = func(ns []TreeSelectNode) bool {
		all := true
		for _, n := range ns {
			if len(n.Children) > 0 {
				kids := walk(n.Children)
				if kids && checked[n.Value] && in.props.ShowCheckedStrategy == "SHOW_PARENT" {
					// 整棵子树选中：只显示父。
					out = append(out, n.Value)
				}
				if !kids {
					all = false
				}
			} else {
				if checked[n.Value] {
					if in.props.ShowCheckedStrategy != "SHOW_PARENT" {
						out = append(out, n.Value)
					}
				} else {
					all = false
				}
			}
		}
		return all
	}
	walk(in.props.TreeData)
	if in.props.ShowCheckedStrategy == "SHOW_ALL" {
		out = append([]string(nil), in.live...)
	}
	if len(out) == 0 {
		out = append([]string(nil), in.live...)
	}
	labels := make([]string, 0, len(out))
	for _, v := range out {
		labels = append(labels, in.labelFor(v))
	}
	return labels
}

// paintTrigger draws the trigger box.
func (in *TreeSelectInstance) paintTrigger(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	w, h := size.Width, size.Height
	variant := InputResolveVariant(InputProps{Variant: in.props.Variant, VariantSet: in.props.VariantSet})
	if r.Bg.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, w, h, r.Radius, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A)
	}
	border := InputBorderColor(r.InputResolved, InputProps{Status: in.props.Status}, variant)
	if variant != InputVariantBorderless && border.A > 0 {
		bw := in.ctx.Theme.LineWidth
		rendering.StrokeRectBorder(pc, 0, 0, w, h, r.Radius, bw, border.R, border.G, border.B, border.A)
	}
	arrowX := w - r.PadInline - r.ShowArrowPad
	contentX := r.PadInline
	if in.props.Prefix != "" {
		in.paintGlyph(pc, r.PadInline, h/2, r.ClearIconSize, r.PlaceholderColor)
		contentX += r.ClearIconSize + r.AffixPadding
	}
	if len(in.live) > 0 {
		labels := in.displayValues()
		txt := ""
		for i, l := range labels {
			if i > 0 {
				txt += ", "
			}
			txt += l
		}
		in.paintText(pc, txt, contentX, h/2, r.FontSize, r.TextColor)
	} else if in.props.Placeholder != "" {
		in.paintText(pc, in.props.Placeholder, contentX, h/2, r.FontSize, r.PlaceholderColor)
	}
	if TreeSelectAllowClear(in.props) && len(in.live) > 0 && !in.props.Disabled {
		in.paintGlyph(pc, arrowX-r.ClearIconSize-r.AffixPadding, h/2, r.ClearIconSize, r.PlaceholderColor)
	}
	in.paintGlyph(pc, arrowX, h/2, r.ClearIconSize, r.PlaceholderColor)
}

// paintList draws the tree dropdown.
func (in *TreeSelectInstance) paintList(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r.Tree
	rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, in.ctx.Theme.Radius, in.r.SelectorBg.R, in.r.SelectorBg.G, in.r.SelectorBg.B, in.r.SelectorBg.A)
	for _, row := range in.rows {
		if row.y >= size.Height {
			break
		}
		indent := float64(row.level) * r.IndentSize
		selected := treeContainsStr(in.live, row.node.Value)
		if selected {
			rendering.FillRoundRect(pc, indent, row.y, size.Width-indent, row.h, r.Radius, r.NodeSelectBg.R, r.NodeSelectBg.G, r.NodeSelectBg.B, r.NodeSelectBg.A)
		}
		col := r.Text
		if row.node.Disabled {
			col = r.TextDisabled
		}
		// switcher。
		swX := indent + r.SwitcherSize/2
		swY := row.y + row.h/2
		if row.hasKid {
			in.paintSwitcher(pc, swX, swY, treeContainsStr(in.expanded, row.node.Value), col)
		}
		// checkbox。
		x := indent + r.SwitcherSize + r.SwitcherGap
		if in.props.TreeCheckable {
			checked := treeContainsStr(in.checked, row.node.Value)
			half := !in.props.TreeCheckStrictly && tsIsHalfChecked(in.checked, row.node)
			in.paintCheckbox(pc, x, row.y+(row.h-r.CheckboxSize)/2, checked, half, row.node.Disabled || row.node.DisableCheckbox)
			x += r.CheckboxSize + r.SwitcherGap
		}
		in.paintText(pc, row.node.Title, x+r.NodePadInline, row.y+row.h/2, in.ctx.Theme.FontSize, col)
	}
}

func (in *TreeSelectInstance) paintSwitcher(pc *rendering.PaintContext, cx, cy float64, open bool, col theme.Color) {
	path := rendering.NewPath()
	const s = 4.0
	if open {
		path.MoveTo(cx-s, cy-s/2)
		path.LineTo(cx+s, cy-s/2)
		path.LineTo(cx, cy+s)
	} else {
		path.MoveTo(cx-s/2, cy-s)
		path.LineTo(cx-s/2, cy+s)
		path.LineTo(cx+s, cy)
	}
	path.Close()
	rendering.FillPath(pc, path, col.R, col.G, col.B, col.A*0.75)
}

func (in *TreeSelectInstance) paintCheckbox(pc *rendering.PaintContext, x, y float64, checked, half, disabled bool) {
	sz := in.r.Tree.CheckboxSize
	border := in.ctx.Theme.ColorBorder
	bg := theme.RGBA(255, 255, 255, 0)
	if checked || half {
		bg = in.ctx.Theme.ColorPrimary
	}
	if disabled {
		border = in.ctx.Theme.ColorBorderDisabled
	}
	rendering.FillRoundRect(pc, x, y, sz, sz, in.ctx.Theme.RadiusXS, bg.R, bg.G, bg.B, bg.A)
	rendering.StrokeRoundRect(pc, x, y, sz, sz, in.ctx.Theme.RadiusXS, 1, border.R, border.G, border.B, border.A)
	if checked {
		white := theme.Hex("#ffffff")
		rendering.StrokeLine(pc, x+3.5, y+sz/2, x+sz/2-0.5, y+sz-4, 1.6, white.R, white.G, white.B, white.A)
		rendering.StrokeLine(pc, x+sz/2-0.5, y+sz-4, x+sz-3, y+3.5, 1.6, white.R, white.G, white.B, white.A)
	} else if half {
		white := theme.Hex("#ffffff")
		rendering.FillRect(pc, x+3, y+sz/2-1, sz-6, 2, white.R, white.G, white.B, white.A)
	}
}

func (in *TreeSelectInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, x, cy - th/2)
}

func (in *TreeSelectInstance) paintGlyph(pc *rendering.PaintContext, x, cy, edge float64, col theme.Color) {
	rendering.FillRect(pc, x, cy-edge/2, edge, edge, col.R, col.G, col.B, col.A*0.7)
}

func (in *TreeSelectInstance) repaint() {
	if in.trigger != nil {
		in.trigger.MarkNeedsPaint()
	}
	if in.list != nil {
		in.list.MarkNeedsPaint()
	}
}

func (in *TreeSelectInstance) notifyChanged() {
	in.syncPopup()
	if in.onChanged != nil {
		in.onChanged()
	}
}

// syncPopup registers/clears the out-of-flow tree dropdown panel.
func (in *TreeSelectInstance) syncPopup() {
	if in.popups == nil {
		return
	}
	if in.open && in.list != nil {
		lh := float64(len(in.rows)) * (in.r.Tree.TitleHeight + in.r.Tree.RowGap)
		if lh > in.r.ListHeight {
			lh = in.r.ListHeight
		}
		in.popups.Set(in.popupID, PopupEntry{
			Anchor: in.triggerAbs, Width: in.width(), Height: lh,
			Placement: overlay.Bottom, Content: in.popupContent(),
			OnDismiss: in.dismiss,
		})
	} else {
		in.popups.Clear(in.popupID)
	}
}

func (in *TreeSelectInstance) popupContent() Widget {
	return GestureBox(renderObjectWidget{ro: in.list},
		GestureProps{Label: in.popupID, OnTapAt: in.onPanelTapAt})
}

// dismiss closes the dropdown on outside-click.
func (in *TreeSelectInstance) dismiss() {
	if !in.open {
		return
	}
	in.open = false
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(false)
	}
	in.refresh()
	in.notifyChanged()
}

// Outer returns the render root.
func (in *TreeSelectInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the trigger edges (tree dropdown is out-of-flow via PopupHost).
func (in *TreeSelectInstance) Size() (float64, float64) {
	return in.width(), in.r.Height
}

// updateProps swaps props and refreshes.
func (in *TreeSelectInstance) updateProps(p TreeSelectProps) {
	in.props = p
	if p.ValueSet {
		in.live = append([]string(nil), p.Value...)
		in.checked = append([]string(nil), p.Value...)
	}
	if p.TreeExpandedKeysSet {
		in.expanded = append([]string(nil), p.TreeExpandedKeys...)
	}
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
}

// ---- helpers ----

func tsNodeSelectable(n TreeSelectNode) bool {
	if n.SelectableSet {
		return n.Selectable
	}
	return true
}

// tsNodeKey / tsNodeKids / tsNodeCheckDisabled are TreeSelectNode accessors
// feeding the shared generic tree algorithms (tree_algo.go).
func tsNodeKey(n TreeSelectNode) string          { return n.Value }
func tsNodeKids(n TreeSelectNode) []TreeSelectNode { return n.Children }
func tsNodeCheckDisabled(n TreeSelectNode) bool  { return n.DisableCheckbox }

func tsAllKeys(nodes []TreeSelectNode) []string {
	return treeAllExpandableKeys(nodes, tsNodeKey, tsNodeKids)
}

func tsFlattenKeys(nodes []TreeSelectNode) []string {
	return treePreorderKeys(nodes, tsNodeKey, tsNodeKids)
}

// tsComputeChecked applies parent/child linkage after toggling key.
func tsComputeChecked(data []TreeSelectNode, cur []string, key string, check bool) []string {
	return treeCheckedAfterToggle(data, cur, key, check, tsNodeKey, tsNodeKids, tsNodeCheckDisabled)
}

func tsIsHalfChecked(checked []string, node TreeSelectNode) bool {
	return treeIsHalfChecked(node, checked, tsNodeKey, tsNodeKids)
}
