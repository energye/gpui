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

// tree_render.go — Tree 实例（展开/选中/勾选）。展平可见行 + 缩进缩排 +
// switcher 展开 + checkable 勾选（父子联动，checkStrictly 关闭联动）。

import (
	"fmt"
	"time"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// TreeInstance owns one mounted Tree render tree.
type TreeInstance struct {
	props    TreeProps
	ctx      ScopeCtx
	r        TreeResolved
	expanded []string
	selected []string
	checked  []string
	region   *behavior.InteractiveRegion
	face     *rendering.RenderBox
	outer    rendering.RenderObject
	rows     []treeRow
	h        float64
	// 拖拽重排活态。
	dragging             bool
	dragKey              string
	dropRow              int
	dropPos              int // -1 前 / 0 内 / 1 后
	scrollY              float64
	loadingKey           string
	lastDown             time.Time
	lastDownX, lastDownY float64
}

type treeRow struct {
	node   TreeNode
	y, h   float64
	level  int
	hasKid bool
}

// BuildTree constructs one Tree render subtree.
func BuildTree(ctx ScopeCtx, p TreeProps) *TreeInstance {
	p = treeNormalizeRawData(p)
	c := ctx.Normalize()
	in := &TreeInstance{props: p, ctx: c, r: ResolveTree(c.Theme)}
	switch {
	case p.ExpandedKeysSet:
		in.expanded = append([]string(nil), p.ExpandedKeys...)
	case p.DefaultExpandAll:
		in.expanded = treeAllKeys(p.TreeData)
	default:
		in.expanded = append([]string(nil), p.DefaultExpandedKeys...)
		// defaultExpandParent（默认 true）：默认展开键的祖先自动展开。
		if p.DefaultExpandParent {
			in.expanded = treeWithAncestors(p.TreeData, in.expanded)
		}
	}
	if p.SelectedKeysSet {
		in.selected = append([]string(nil), p.SelectedKeys...)
	} else {
		in.selected = append([]string(nil), p.DefaultSelectedKeys...)
	}
	if p.CheckedKeysSet {
		in.checked = append([]string(nil), p.CheckedKeys...)
	} else {
		in.checked = append([]string(nil), p.DefaultCheckedKeys...)
	}
	in.refresh()
	return in
}

// ExpandedKeys reports the live expanded keys.
func (in *TreeInstance) ExpandedKeys() []string { return append([]string(nil), in.expanded...) }

// SelectedKeys reports the live selected keys.
func (in *TreeInstance) SelectedKeys() []string { return append([]string(nil), in.selected...) }

// CheckedKeys reports the live checked keys.
func (in *TreeInstance) CheckedKeys() []string { return append([]string(nil), in.checked...) }

// RowHeight reports the title height (facts).
func (in *TreeInstance) RowHeight() float64 { return in.r.TitleHeight }

// Size reports the tree width/height.
func (in *TreeInstance) Size() (float64, float64) { return in.width(), in.h }

func (in *TreeInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 320
}

// refresh rebuilds the flattened visible rows + paint face.
func (in *TreeInstance) refresh() {
	in.rows = nil
	rh := in.r.TitleHeight
	gap := in.r.RowGap
	rowFull := rh + gap
	var walk func(nodes []TreeNode, level int)
	walk = func(nodes []TreeNode, level int) {
		for _, n := range nodes {
			hasKid := treeHasSwitcher(len(n.Children), n.IsLeaf, in.props.LoadData != nil)
			y := float64(len(in.rows)) * rowFull
			in.rows = append(in.rows, treeRow{node: n, y: y, h: rh, level: level, hasKid: hasKid})
			if len(n.Children) > 0 && treeContainsStr(in.expanded, n.Key) {
				walk(n.Children, level+1)
			}
		}
	}
	if in.loadingKey != "" {
		if n := in.findNode(in.loadingKey); n != nil && len(n.Children) > 0 {
			in.loadingKey = ""
		}
	}
	walk(in.props.TreeData, 0)
	contentH := float64(len(in.rows)) * rowFull
	in.h = contentH
	if in.props.Height > 0 {
		in.h = in.props.Height
		vr := VirtualRange{Offset: in.scrollY, Viewport: in.h, Extent: rowFull, Count: len(in.rows)}
		in.scrollY = vr.ClampOffset()
	} else {
		in.scrollY = 0
	}
	in.face = prim.NewCustomPaint(in.width(), in.h, in.paint, true, nil)
	in.face.SetDebugName("tree-" + in.props.TrackID)
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID, Disabled: in.props.Disabled, OnWheel: in.onWheel}, in.face)
	reg.OnTapAt = in.onTapAt
	reg.OnPointerForward = in.onPointerForward
	reg.OnDragMove = in.onDragMove
	reg.OnDragEnd = in.onDragEnd
	in.region = reg
	in.outer = reg
}

// onTapAt routes switcher expand / checkbox check / node select.
func (in *TreeInstance) onTapAt(x, y float64) {
	y += in.scrollY
	for _, row := range in.rows {
		if y < row.y || y >= row.y+row.h {
			continue
		}
		if row.node.Disabled {
			return
		}
		// switcher 命中区：缩进 + switcher 宽度。
		indent := float64(row.level) * in.r.IndentSize
		swX := indent
		if x >= swX && x < swX+in.r.SwitcherSize && row.hasKid {
			in.toggleExpand(row.node.Key)
			return
		}
		// checkbox 命中区：switcher 右侧。
		cbX := indent + in.r.SwitcherSize + in.r.SwitcherGap
		if in.props.Checkable && !row.node.DisableCheckbox && x >= cbX && x < cbX+in.r.CheckboxSize {
			in.toggleCheck(row.node.Key)
			return
		}
		// expandAction=click：标题点击展开（官方默认 false，不改变默认行为）。
		if in.props.ExpandAction == "click" && row.hasKid {
			in.toggleExpand(row.node.Key)
		}
		// 节点选中。
		if TreeSelectable(in.props) && treeNodeSelectable(row.node) {
			in.selectNode(row.node.Key)
		}
		return
	}
}

func (in *TreeInstance) toggleExpand(key string) {
	if n := in.findNode(key); n != nil && len(n.Children) == 0 && in.props.LoadData != nil && !n.IsLeaf && !treeContainsStr(in.props.LoadedKeys, key) {
		in.beginLoad(*n)
		return
	}
	if treeContainsStr(in.expanded, key) {
		in.expanded = treeRemoveStr(in.expanded, key)
	} else {
		in.expanded = append(in.expanded, key)
		// autoExpandParent：展开某节点时确保其祖先展开。
		if in.props.AutoExpandParent {
			in.expanded = treeWithAncestors(in.props.TreeData, in.expanded)
		}
	}
	if in.props.OnExpand != nil {
		in.props.OnExpand(append([]string(nil), in.expanded...))
	}
	in.refresh()
}

// beginLoad requests lazy children and keeps the node expanded while loading.
func (in *TreeInstance) beginLoad(n TreeNode) {
	if in.loadingKey != "" || in.props.LoadData == nil {
		return
	}
	in.loadingKey = n.Key
	if !treeContainsStr(in.expanded, n.Key) {
		in.expanded = append(in.expanded, n.Key)
	}
	in.refresh()
	in.props.LoadData(n)
	if in.props.OnLoad != nil {
		keys := append([]string(nil), in.props.LoadedKeys...)
		if !treeContainsStr(keys, n.Key) {
			keys = append(keys, n.Key)
		}
		in.props.OnLoad(keys)
	}
}

// onWheel scrolls the virtual tree viewport.
func (in *TreeInstance) onWheel(ev input.PointerEvent) bool {
	if in.props.Height <= 0 || ev.ScrollY == 0 {
		return false
	}
	rowFull := in.r.TitleHeight + in.r.RowGap
	vr := VirtualRange{Offset: in.scrollY, Viewport: in.h, Extent: rowFull, Count: len(in.rows)}
	if vr.ContentHeight() <= in.h {
		return false
	}
	in.scrollY += ev.ScrollY
	vr.Offset = in.scrollY
	in.scrollY = vr.ClampOffset()
	if in.props.OnScroll != nil {
		in.props.OnScroll(in.scrollY)
	}
	in.face.MarkNeedsPaint()
	return true
}

// onPointerForward handles right-click and double-click node callbacks.
func (in *TreeInstance) onPointerForward(ev input.PointerEvent) {
	if ev.Kind != input.PointerDown || in.region == nil {
		return
	}
	// router 每次路由前重建 descent 命中点，HitPoint 即本次 region-local 点。
	x, y := in.region.HitPoint()
	if x < 0 || y < 0 {
		return
	}
	idx := in.rowAtY(y)
	if idx < 0 {
		return
	}
	node := in.rows[idx].node
	if ev.Button == 3 {
		if in.props.OnRightClick != nil {
			in.props.OnRightClick(node)
		}
		return
	}
	if ev.Button != 1 && ev.Button != 0 {
		return
	}
	now := time.Now()
	if !in.lastDown.IsZero() && now.Sub(in.lastDown) <= doubleClickWindow {
		dx, dy := x-in.lastDownX, y-in.lastDownY
		if dx*dx+dy*dy <= doubleClickSlop*doubleClickSlop {
			if in.props.OnDoubleClick != nil {
				in.props.OnDoubleClick(node)
			}
			if in.props.ExpandAction == "doubleClick" && in.rows[idx].hasKid {
				in.toggleExpand(node.Key)
			}
			in.lastDown = time.Time{}
			return
		}
	}
	in.lastDown, in.lastDownX, in.lastDownY = now, x, y
}

// findNode finds one node by key in the full tree data.
func (in *TreeInstance) findNode(key string) *TreeNode {
	var find func(ns []TreeNode) *TreeNode
	find = func(ns []TreeNode) *TreeNode {
		for i := range ns {
			if ns[i].Key == key {
				return &ns[i]
			}
			if n := find(ns[i].Children); n != nil {
				return n
			}
		}
		return nil
	}
	return find(in.props.TreeData)
}

func (in *TreeInstance) selectNode(key string) {
	if in.props.Multiple {
		if treeContainsStr(in.selected, key) {
			in.selected = treeRemoveStr(in.selected, key)
		} else {
			in.selected = append(in.selected, key)
		}
	} else {
		// 官方单选默认不因再次点击取消（需 allowDeselect）。
		in.selected = []string{key}
	}
	if in.props.OnSelect != nil {
		in.props.OnSelect(append([]string(nil), in.selected...))
	}
	in.repaint()
}

// toggleCheck checks a node; parent/child linkage unless checkStrictly.
func (in *TreeInstance) toggleCheck(key string) {
	check := !treeContainsStr(in.checked, key)
	if in.props.CheckStrictly {
		if check {
			in.checked = append(in.checked, key)
		} else {
			in.checked = treeRemoveStr(in.checked, key)
		}
	} else {
		in.checked = treeComputeChecked(in.props.TreeData, in.checked, key, check)
	}
	if in.props.OnCheck != nil {
		in.props.OnCheck(append([]string(nil), in.checked...))
	}
	in.repaint()
}

// rowAtY returns the row index at a list-local y (-1 = none).
func (in *TreeInstance) rowAtY(y float64) int {
	y += in.scrollY
	for i := range in.rows {
		row := in.rows[i]
		if y >= row.y && y < row.y+row.h {
			return i
		}
	}
	return -1
}

// onDragMove tracks a draggable node over its drop target.
func (in *TreeInstance) onDragMove(x, y float64) {
	if !in.props.Draggable {
		return
	}
	idx := in.rowAtY(y)
	if idx < 0 {
		return
	}
	if !in.dragging {
		in.dragging = true
		in.dragKey = in.rows[idx].node.Key
		if in.props.OnDragStart != nil {
			in.props.OnDragStart(in.dragKey)
		}
	}
	if idx != in.dropRow {
		if in.props.OnDragLeave != nil && in.dropRow >= 0 && in.dropRow < len(in.rows) {
			in.props.OnDragLeave(in.dragKey, in.rows[in.dropRow].node.Key)
		}
		in.dropRow = idx
		if in.props.OnDragEnter != nil {
			in.props.OnDragEnter(in.dragKey, in.rows[idx].node.Key)
		}
	}
	if in.props.OnDragOver != nil {
		in.props.OnDragOver(in.dragKey, in.rows[idx].node.Key)
	}
	row := in.rows[idx]
	if y < row.y+row.h*0.25 {
		in.dropPos = -1
	} else if y > row.y+row.h*0.75 {
		in.dropPos = 1
	} else {
		in.dropPos = 0
	}
	in.repaint()
}

// onDragEnd commits the drop.
func (in *TreeInstance) onDragEnd() {
	if in.dragging && in.dragKey != "" && in.dropRow >= 0 && in.dropRow < len(in.rows) {
		dropKey := in.rows[in.dropRow].node.Key
		allowed := true
		if in.props.AllowDrop != nil {
			allowed = in.props.AllowDrop(in.rows[in.dropRow].node, in.rows[in.dropRow].node, in.dropPos)
			// 重新按 drag/drop 节点求 AllowDrop（用拖拽节点实体）。
			for _, r := range in.rows {
				if r.node.Key == in.dragKey {
					allowed = in.props.AllowDrop(r.node, in.rows[in.dropRow].node, in.dropPos)
					break
				}
			}
		}
		if allowed && dropKey != in.dragKey && in.props.OnDrop != nil {
			in.props.OnDrop(in.dragKey, dropKey, in.dropPos)
		}
	}
	if in.dragging && in.props.OnDragEnd != nil {
		in.props.OnDragEnd(in.dragKey)
	}
	in.dragging = false
	in.dragKey = ""
	in.dropRow = -1
	in.dropPos = 0
	in.repaint()
}

// paint draws tree rows.
func (in *TreeInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	rendering.FillRect(pc, 0, 0, size.Width, size.Height, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A)
	start, end := 0, len(in.rows)
	if in.props.Height > 0 && (!in.props.VirtualSet || in.props.Virtual) {
		vr := VirtualRange{Offset: in.scrollY, Viewport: in.h, Extent: r.TitleHeight + r.RowGap, Count: len(in.rows)}
		start, end = vr.Bounds(1)
	}
	for i := start; i < end; i++ {
		row := in.rows[i]
		row.y -= in.scrollY
		if row.y >= size.Height || row.y+row.h <= 0 {
			continue
		}
		indent := float64(row.level) * r.IndentSize
		selected := treeContainsStr(in.selected, row.node.Key)
		// 选中底：blockNode 铺满整行，否则仅内容宽（缩进处起算）。
		if selected {
			// 官方选中底只覆盖内容区（从 switcher/checkbox 之后起，不含它们）。
			sx := indent + r.SwitcherSize + r.SwitcherGap
			if in.props.Checkable {
				sx += r.CheckboxSize + r.SwitcherGap
			}
			cw := r.NodePadInline*2 + in.measureTitle(in.titleOf(row.node))
			if in.props.BlockNode {
				cw = size.Width - sx
			}
			rendering.FillRoundRect(pc, sx, row.y, cw, row.h, r.Radius, r.NodeSelectBg.R, r.NodeSelectBg.G, r.NodeSelectBg.B, r.NodeSelectBg.A)
		}
		// showLine：连接线（左侧竖线 + 半横线）。
		if in.props.ShowLine {
			lineX := indent + r.SwitcherSize/2
			lineCol := in.ctx.Theme.ColorBorderSecondary
			rendering.StrokeLine(pc, lineX, row.y, lineX, row.y+row.h, 1, lineCol.R, lineCol.G, lineCol.B, lineCol.A)
			if row.level > 0 {
				rendering.StrokeLine(pc, lineX-r.IndentSize/2, row.y+row.h/2, lineX, row.y+row.h/2, 1, lineCol.R, lineCol.G, lineCol.B, lineCol.A)
			}
		}
		col := r.Text
		weight := 400
		if row.node.Disabled {
			col = r.TextDisabled
		} else if in.props.FilterTreeNode != nil && in.props.FilterTreeNode(row.node) {
			col = in.ctx.Theme.ColorPrimary
			weight = 600
		}
		// switcher：三角（展开▾/收起▸），无子节点留空。
		swX := indent + r.SwitcherSize/2
		swY := row.y + row.h/2
		if in.loadingKey == row.node.Key {
			name := in.props.SwitcherLoadingIcon
			if name == "" {
				name = "loading"
			}
			PaintAffix(pc, in.ctx.Theme, in.ctx.Face, name, swX-r.SwitcherSize/2, swY-r.SwitcherSize/2, r.SwitcherSize, r.SwitcherSize, col, col, true)
		} else if row.hasKid {
			in.paintSwitcher(pc, swX, swY, treeContainsStr(in.expanded, row.node.Key), col)
		}
		// checkbox。
		x := indent + r.SwitcherSize + r.SwitcherGap
		if in.props.Checkable {
			checked := treeContainsStr(in.checked, row.node.Key)
			half := !in.props.CheckStrictly && in.isHalfChecked(row.node)
			in.paintCheckbox(pc, x, row.y+(row.h-r.CheckboxSize)/2, checked, half, row.node.Disabled || row.node.DisableCheckbox)
			x += r.CheckboxSize + r.SwitcherGap
		}
		// title。
		if row.node.Icon && in.props.ShowIcon {
			rendering.FillRect(pc, x, row.y+row.h/2-7, 14, 14, col.R, col.G, col.B, col.A*0.7)
			x += 14 + 6
		}
		in.paintText(pc, in.titleOf(row.node), x+r.NodePadInline, row.y+row.h/2, in.ctx.Theme.FontSize, col, weight)
	}
	// 拖拽落点指示线。
	if in.dragging && in.dropRow >= 0 && in.dropRow < len(in.rows) {
		row := in.rows[in.dropRow]
		iy := row.y
		if in.dropPos > 0 {
			iy = row.y + row.h
		} else if in.dropPos == 0 {
			iy = row.y + row.h/2
		}
		ic := in.ctx.Theme.ColorPrimary
		rendering.FillRect(pc, 0, iy-1, size.Width, 2, ic.R, ic.G, ic.B, ic.A)
	}
}

// paintSwitcher draws the official 10px caret glyph.
func (in *TreeInstance) paintSwitcher(pc *rendering.PaintContext, cx, cy float64, open bool, col theme.Color) {
	name := "caret-right"
	if open {
		name = "caret-down"
	}
	if in.props.SwitcherIcon != "" {
		name = in.props.SwitcherIcon
	}
	const sz = 10.0
	pc.Save()
	pc.Translate(cx-sz/2, cy-sz/2)
	if !prim.PaintAntdIcon(pc, sz, name, "filled", col, col, false) {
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
	pc.RestoreCanvas()
}

// paintCheckbox draws the checkbox box + check/half marks.
func (in *TreeInstance) paintCheckbox(pc *rendering.PaintContext, x, y float64, checked, half, disabled bool) {
	r := in.r
	sz := r.CheckboxSize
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

// isHalfChecked reports partial child selection (parent linkage display).
func (in *TreeInstance) isHalfChecked(node TreeNode) bool {
	return treeIsHalfChecked(node, in.checked, treeNodeKey, treeNodeKids)
}

func (in *TreeInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color, weight int) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: prim.FontWeight(weight)}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, x, cy-th/2)
}

func treeHasSwitcher(childCount int, isLeaf bool, hasLoader bool) bool {
	if isLeaf {
		return false
	}
	return childCount > 0 || hasLoader
}

func (in *TreeInstance) titleOf(n TreeNode) string {
	if in.props.TitleRender != nil {
		return in.props.TitleRender(n)
	}
	return n.Title
}

// treeNormalizeRawData converts TreeDataRaw with FieldNames into TreeNode tree.
func treeNormalizeRawData(p TreeProps) TreeProps {
	if len(p.TreeData) > 0 || len(p.TreeDataRaw) == 0 {
		return p
	}
	fn := p.FieldNames
	if fn.Title == "" {
		fn.Title = "title"
	}
	if fn.Key == "" {
		fn.Key = "key"
	}
	if fn.Children == "" {
		fn.Children = "children"
	}
	if fn.Disabled == "" {
		fn.Disabled = "disabled"
	}
	var convert func(items []map[string]any, level int) []TreeNode
	convert = func(items []map[string]any, level int) []TreeNode {
		out := make([]TreeNode, 0, len(items))
		for _, m := range items {
			n := TreeNode{}
			if v, ok := m[fn.Title]; ok {
				n.Title = fmt.Sprint(v)
			}
			if v, ok := m[fn.Key]; ok {
				n.Key = fmt.Sprint(v)
			}
			if v, ok := m[fn.Disabled]; ok {
				n.Disabled, _ = v.(bool)
			}
			if raw, ok := m[fn.Children].([]any); ok {
				children := make([]map[string]any, 0, len(raw))
				for _, c := range raw {
					if cm, ok := c.(map[string]any); ok {
						children = append(children, cm)
					}
				}
				n.Children = convert(children, level+1)
			} else if raw, ok := m[fn.Children].([]map[string]any); ok {
				n.Children = convert(raw, level+1)
			}
			out = append(out, n)
		}
		return out
	}
	p.TreeData = convert(p.TreeDataRaw, 0)
	return p
}

// measureTitle measures a node title width for non-block selected background.
func (in *TreeInstance) measureTitle(text string) float64 {
	if text == "" {
		return 0
	}
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.ctx.Theme.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	return probe.MeasureWidth(text)
}

func (in *TreeInstance) repaint() {
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
}

// Outer returns the render root.
func (in *TreeInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// updateProps swaps props and refreshes.
func (in *TreeInstance) updateProps(p TreeProps) {
	p = treeNormalizeRawData(p)
	in.props = p
	if p.ExpandedKeysSet {
		in.expanded = append([]string(nil), p.ExpandedKeys...)
	}
	if p.SelectedKeysSet {
		in.selected = append([]string(nil), p.SelectedKeys...)
	}
	if p.CheckedKeysSet {
		in.checked = append([]string(nil), p.CheckedKeys...)
	}
	in.refresh()
}

// ---- tree data helpers ----

func treeContainsStr(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func treeRemoveStr(s []string, v string) []string {
	out := make([]string, 0, len(s))
	for _, x := range s {
		if x != v {
			out = append(out, x)
		}
	}
	return out
}

func treeNodeSelectable(n TreeNode) bool {
	if n.SelectableSet {
		return n.Selectable
	}
	return true
}

// treeNodeKey / treeNodeKids / treeNodeCheckDisabled are TreeNode accessors
// feeding the shared generic tree algorithms (tree_algo.go).
func treeNodeKey(n TreeNode) string         { return n.Key }
func treeNodeKids(n TreeNode) []TreeNode    { return n.Children }
func treeNodeCheckDisabled(n TreeNode) bool { return n.DisableCheckbox }

// treeAllKeys returns every expandable key (defaultExpandAll).
func treeAllKeys(nodes []TreeNode) []string {
	return treeAllExpandableKeys(nodes, treeNodeKey, treeNodeKids)
}

// treeWithAncestors adds every ancestor of the given keys (defaultExpandParent).
func treeWithAncestors(nodes []TreeNode, keys []string) []string {
	return treeWithAncestorsKeys(nodes, keys, treeNodeKey, treeNodeKids)
}

// treeComputeChecked applies parent/child linkage after toggling key.
func treeComputeChecked(data []TreeNode, cur []string, key string, check bool) []string {
	return treeCheckedAfterToggle(data, cur, key, check, treeNodeKey, treeNodeKids, treeNodeCheckDisabled)
}

// treeFlattenKeys lists all keys in stable pre-order.
func treeFlattenKeys(nodes []TreeNode) []string {
	return treePreorderKeys(nodes, treeNodeKey, treeNodeKids)
}
