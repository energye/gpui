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
	"sort"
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
	sortable             behavior.Sortable
	dragging             bool
	dragKey              string
	dropRow              int
	dropPos              int // -1 前 / 0 内 / 1 后
	scrollY              float64
	loadingKey           string
	lastDown             time.Time
	lastDownX, lastDownY float64
	// 展开/收起过渡（官方 CSSMotion height+opacity）。
	motionOn      bool
	motionDur     float64
	motionSeeded  bool
	phases        map[string]float64
	ghosts        map[string]*treeGhostRow
	ghostRows     []treeRow
	prevRows      []treeRow
	onMotionStart func()
}

type treeRow struct {
	node   TreeNode
	y, h   float64
	level  int
	hasKid bool
	alpha  float64
}

// treeGhostRow is one leaving row kept for the collapse transition（官方
// CSSMotion height+opacity motionDurationMid）.
type treeGhostRow struct {
	row    treeRow
	phase  float64
	seq    int
	anchor string // 前一个仍可见的节点 key；"" = 列表头
}

// BuildTree constructs one Tree render subtree.
func BuildTree(ctx ScopeCtx, p TreeProps) *TreeInstance {
	p = treeNormalizeRawData(p)
	c := ctx.Normalize()
	in := &TreeInstance{props: p, ctx: c, r: ResolveTree(c.Theme),
		phases: map[string]float64{}, ghosts: map[string]*treeGhostRow{}}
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
			in.rows = append(in.rows, treeRow{node: n, y: y, h: rh, level: level, hasKid: hasKid, alpha: 1})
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
	in.syncMotion()
	in.layoutMotionRows()
	in.face = prim.NewCustomPaint(in.width(), in.h, in.paint, true, nil)
	in.face.SetDebugName("tree-" + in.props.TrackID)
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID, Disabled: in.props.Disabled, OnWheel: in.onWheel}, in.face)
	reg.OnTapAt = in.onTapAt
	reg.OnPointerForward = in.onPointerForward
	reg.OnDragMove = in.onDragMove
	reg.OnDragEnd = in.onDragEnd
	in.region = reg
	in.outer = reg
	if in.motionRunning() && in.onMotionStart != nil {
		in.onMotionStart()
	}
}

// syncMotion diffs the new visible rows against the previous frame and seeds
// enter/leave phases（官方 CSSMotion collapse：height+opacity, appear 关闭）.
func (in *TreeInstance) syncMotion() {
	motion := in.ctx.Motion.MotionEnabled() && !in.ctx.Motion.ReducedMotion
	if in.props.Motion != nil && !*in.props.Motion {
		motion = false
	}
	dur := motionSeconds(in.ctx.Theme.MotionDurationMid)
	if dur <= 0 {
		dur = 0.2
	}
	in.motionOn, in.motionDur = motion, dur
	if !in.motionSeeded {
		in.motionSeeded = true
		in.phases = map[string]float64{}
		in.ghosts = map[string]*treeGhostRow{}
		in.prevRows = append([]treeRow(nil), in.rows...)
		return
	}
	cur := make(map[string]bool, len(in.rows))
	for _, r := range in.rows {
		cur[r.node.Key] = true
	}
	if !motion {
		in.phases = map[string]float64{}
		in.ghosts = map[string]*treeGhostRow{}
		in.prevRows = append([]treeRow(nil), in.rows...)
		return
	}
	// 先撤掉已重新出现的离场行，再为本次消失的可见行建相位。
	for k := range in.ghosts {
		if cur[k] {
			delete(in.ghosts, k)
		}
	}
	prev := make(map[string]bool, len(in.prevRows))
	for i, old := range in.prevRows {
		prev[old.node.Key] = true
		if cur[old.node.Key] {
			continue
		}
		if _, ok := in.ghosts[old.node.Key]; ok {
			continue
		}
		anchor := ""
		for j := i - 1; j >= 0; j-- {
			k := in.prevRows[j].node.Key
			if cur[k] {
				anchor = k
				break
			}
		}
		in.ghosts[old.node.Key] = &treeGhostRow{row: old, phase: 0, seq: i, anchor: anchor}
	}
	for k := range in.phases {
		if !cur[k] {
			delete(in.phases, k)
		}
	}
	for _, r := range in.rows {
		if !prev[r.node.Key] {
			if _, ok := in.phases[r.node.Key]; !ok {
				in.phases[r.node.Key] = 0
			}
		}
	}
	in.prevRows = append([]treeRow(nil), in.rows...)
}

// layoutMotionRows lays the visible rows + leaving ghosts out with eased
// heights/opacity and updates the content height.
func (in *TreeInstance) layoutMotionRows() {
	rh := in.r.TitleHeight
	gap := in.r.RowGap
	base := make(map[string]bool, len(in.rows))
	for _, r := range in.rows {
		base[r.node.Key] = true
	}
	ordered := make([]*treeGhostRow, 0, len(in.ghosts))
	for _, g := range in.ghosts {
		ordered = append(ordered, g)
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].seq < ordered[j].seq })
	groups := make(map[string][]*treeGhostRow, len(ordered)+1)
	for _, g := range ordered {
		anchor := g.anchor
		if anchor != "" && !base[anchor] {
			anchor = ""
		}
		groups[anchor] = append(groups[anchor], g)
	}
	in.ghostRows = in.ghostRows[:0]
	y := 0.0
	emitGhost := func(g *treeGhostRow) {
		p := 1.0
		if in.motionOn {
			p = segEaseInOut(g.phase)
		}
		row := g.row
		row.h = rh * (1 - p)
		row.alpha = 1 - p
		row.y = y
		if row.alpha > 0 {
			in.ghostRows = append(in.ghostRows, row)
		}
		y += row.h + gap
	}
	for _, g := range groups[""] {
		emitGhost(g)
	}
	for i := range in.rows {
		row := &in.rows[i]
		p := 1.0
		if in.motionOn {
			if ph, ok := in.phases[row.node.Key]; ok {
				p = segEaseInOut(ph)
			}
		}
		row.h = rh * p
		row.alpha = p
		row.y = y
		y += row.h + gap
		for _, g := range groups[row.node.Key] {
			emitGhost(g)
		}
	}
	if in.props.Height > 0 {
		in.h = in.props.Height
	} else {
		in.h = y
	}
	maxOff := y - in.h
	if maxOff < 0 {
		maxOff = 0
	}
	if in.scrollY > maxOff {
		in.scrollY = maxOff
	}
	if in.scrollY < 0 {
		in.scrollY = 0
	}
}

// motionRunning reports an active expand/collapse transition.
func (in *TreeInstance) motionRunning() bool {
	if in == nil || !in.motionOn {
		return false
	}
	for _, p := range in.phases {
		if p < 1 {
			return true
		}
	}
	return len(in.ghosts) > 0
}

// advanceMotion steps the expand/collapse transition（官方 motionDurationMid,
// motionEaseInOut）；返回是否仍需下一帧.
func (in *TreeInstance) advanceMotion(dt float64) bool {
	if in == nil {
		return false
	}
	if !in.motionOn {
		in.phases = map[string]float64{}
		in.ghosts = map[string]*treeGhostRow{}
		in.layoutMotionRows()
		in.applyFaceSize()
		return false
	}
	dur := in.motionDur
	if dur <= 0 {
		dur = 0.2
	}
	step := dt / dur
	for k, p := range in.phases {
		if p < 1 {
			p += step
			if p >= 1 {
				p = 1
			}
			in.phases[k] = p
		}
	}
	for k, g := range in.ghosts {
		g.phase += step
		if g.phase >= 1 {
			delete(in.ghosts, k)
		}
	}
	in.layoutMotionRows()
	in.applyFaceSize()
	return in.motionRunning()
}

// applyFaceSize resizes the paint face to the animated content height.
func (in *TreeInstance) applyFaceSize() {
	if in.face == nil {
		return
	}
	if in.face.FixedHeight != in.h {
		in.face.FixedHeight = in.h
		in.face.MarkNeedsLayout()
	}
	in.face.MarkNeedsPaint()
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
		in.sortable.Start(idx)
		in.dragKey = in.rows[idx].node.Key
		if in.props.OnDragStart != nil {
			in.props.OnDragStart(in.dragKey)
		}
	}
	in.sortable.Update(idx, len(in.rows))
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
	in.sortable.End()
	in.sortable.Cancel()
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
	drawRow := func(row treeRow) {
		row.y -= in.scrollY
		if row.h <= 0 || row.y >= size.Height || row.y+row.h <= 0 {
			return
		}
		in.paintRow(pc, row, size)
	}
	if in.motionRunning() {
		// 高度逐帧变化，窗口边界按实际布局扫描。
		for i := range in.rows {
			if in.rows[i].y-in.scrollY >= size.Height {
				break
			}
			drawRow(in.rows[i])
		}
		for _, g := range in.ghostRows {
			drawRow(g)
		}
	} else {
		start, end := 0, len(in.rows)
		virtual := in.ctx.Virtual
		if in.props.VirtualSet {
			virtual = in.props.Virtual
		}
		if in.props.Height > 0 && virtual {
			vr := VirtualRange{Offset: in.scrollY, Viewport: in.h, Extent: r.TitleHeight + r.RowGap, Count: len(in.rows)}
			start, end = vr.Bounds(1)
		}
		for i := start; i < end; i++ {
			drawRow(in.rows[i])
		}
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

// paintRow draws one row（含离开 ghost）at its animated height/opacity.
// 过渡中内容保持顶对齐并按行高裁剪（官方 CSSMotion overflow hidden）。
func (in *TreeInstance) paintRow(pc *rendering.PaintContext, row treeRow, size rendering.Size) {
	r := in.r
	rh := r.TitleHeight
	alpha := row.alpha
	if alpha <= 0 {
		return
	}
	if row.h < rh-0.01 && row.h > 0 {
		pc.PushClipRect(0, row.y, size.Width, row.h)
		defer pc.PopClip()
	}
	cy := row.y + rh/2
	indent := float64(row.level) * r.IndentSize
	selected := treeContainsStr(in.selected, row.node.Key)
	if selected {
		sx := indent + r.SwitcherSize + r.SwitcherGap
		if in.props.Checkable {
			sx += r.CheckboxSize + r.SwitcherGap
		}
		cw := r.NodePadInline*2 + in.measureTitle(in.titleOf(row.node))
		if in.props.BlockNode {
			cw = size.Width - sx
		}
		bg := r.NodeSelectBg
		rendering.FillRoundRect(pc, sx, row.y, cw, row.h, r.Radius, bg.R, bg.G, bg.B, bg.A*alpha)
	}
	if in.props.ShowLine {
		lineX := indent + r.SwitcherSize/2
		lineCol := in.ctx.Theme.ColorBorderSecondary
		rendering.StrokeLine(pc, lineX, row.y, lineX, row.y+row.h, 1, lineCol.R, lineCol.G, lineCol.B, lineCol.A*alpha)
		if row.level > 0 {
			rendering.StrokeLine(pc, lineX-r.IndentSize/2, cy, lineX, cy, 1, lineCol.R, lineCol.G, lineCol.B, lineCol.A*alpha)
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
	col.A *= alpha
	swX := indent + r.SwitcherSize/2
	if in.loadingKey == row.node.Key {
		name := in.props.SwitcherLoadingIcon
		if name == "" {
			name = "loading"
		}
		PaintAffix(pc, in.ctx.Theme, in.ctx.Face, name, swX-r.SwitcherSize/2, cy-r.SwitcherSize/2, r.SwitcherSize, r.SwitcherSize, col, col, true)
	} else if row.hasKid {
		in.paintSwitcher(pc, swX, cy, treeContainsStr(in.expanded, row.node.Key), col)
	}
	x := indent + r.SwitcherSize + r.SwitcherGap
	if in.props.Checkable {
		checked := treeContainsStr(in.checked, row.node.Key)
		half := !in.props.CheckStrictly && in.isHalfChecked(row.node)
		in.paintCheckbox(pc, x, row.y+(rh-r.CheckboxSize)/2, checked, half, row.node.Disabled || row.node.DisableCheckbox, alpha)
		x += r.CheckboxSize + r.SwitcherGap
	}
	if row.node.Icon && in.props.ShowIcon {
		rendering.FillRect(pc, x, cy-7, 14, 14, col.R, col.G, col.B, col.A*0.7)
		x += 14 + 6
	}
	in.paintText(pc, in.titleOf(row.node), x+r.NodePadInline, cy, in.ctx.Theme.FontSize, col, weight)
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
func (in *TreeInstance) paintCheckbox(pc *rendering.PaintContext, x, y float64, checked, half, disabled bool, alpha float64) {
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
	rendering.FillRoundRect(pc, x, y, sz, sz, in.ctx.Theme.RadiusXS, bg.R, bg.G, bg.B, bg.A*alpha)
	rendering.StrokeRoundRect(pc, x, y, sz, sz, in.ctx.Theme.RadiusXS, 1, border.R, border.G, border.B, border.A*alpha)
	if checked {
		white := theme.Hex("#ffffff")
		rendering.StrokeLine(pc, x+3.5, y+sz/2, x+sz/2-0.5, y+sz-4, 1.6, white.R, white.G, white.B, white.A*alpha)
		rendering.StrokeLine(pc, x+sz/2-0.5, y+sz-4, x+sz-3, y+3.5, 1.6, white.R, white.G, white.B, white.A*alpha)
	} else if half {
		white := theme.Hex("#ffffff")
		rendering.FillRect(pc, x+3, y+sz/2-1, sz-6, 2, white.R, white.G, white.B, white.A*alpha)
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
