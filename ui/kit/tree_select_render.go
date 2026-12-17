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
	"slices"
	"strconv"
	"strings"

	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/textinput"
	"github.com/energye/gpui/ui/theme"
)

// TreeSelectInstance owns one mounted TreeSelect render tree.
type TreeSelectInstance struct {
	props    TreeSelectProps
	ctx      ScopeCtx
	r        TreeSelectResolved
	live     []string
	expanded []string
	checked  []string
	open     bool
	search   string
	input    *textinput.Box
	// inputSyncing guards editor.SetTextSimple reflection so mirroring the
	// controlled search text during refresh does not re-enter onSearchText.
	inputSyncing bool
	// loadingKey is the node value whose children are being fetched (official
	// loadData). Cleared once the host appends children and updateProps runs.
	loadingKey  string
	scrollY     float64
	region      *behavior.InteractiveRegion
	trigger     *rendering.RenderBox
	list        *rendering.RenderBox
	listH       float64
	canvas      *rendering.AbsoluteBox
	outer       rendering.RenderObject
	rows        []tsRow
	nodeOverlay Widget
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
	if p.SearchValueSet {
		in.search = p.SearchValue
	}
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

// SearchText reports the live search text.
func (in *TreeSelectInstance) SearchText() string { return in.search }

// RowCount reports the visible popup row count (filtered when searching).
func (in *TreeSelectInstance) RowCount() int { return len(in.rows) }

// SearchFocusNode exposes the search editor's focus node so the state layer
// can register it with the window focus manager (else RequestFocus is a
// no-op: Box nodes are not in the focus registry by default).
func (in *TreeSelectInstance) SearchFocusNode() *focus.FocusNode {
	if in.input == nil {
		return nil
	}
	return in.input.FocusNode()
}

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

// popupWidth returns the dropdown width: trigger width by default, or the
// natural content width when the provider sets popupMatchWidth=false.
func (in *TreeSelectInstance) popupWidth() float64 {
	w := in.width()
	if !ScopePopupMatchWidth(in.ctx, true) {
		if cw := in.contentPopupWidth(); cw > 0 {
			w = cw
		}
	}
	return w
}

// contentPopupWidth measures the natural row width when popupMatchWidth=false.
func (in *TreeSelectInstance) contentPopupWidth() float64 {
	r := in.r.Tree
	maxW := 0.0
	for _, row := range in.rows {
		indent := float64(row.level) * r.IndentSize
		x := indent + r.SwitcherSize + r.SwitcherGap
		if in.props.TreeCheckable {
			x += r.CheckboxSize + r.SwitcherGap
		}
		tw := x + r.NodePadInline + measureKitText(in.ctx, row.node.Title, in.ctx.Theme.FontSize, 400) + r.NodePadInline
		if tw > maxW {
			maxW = tw
		}
	}
	if maxW < 120 {
		maxW = 120
	}
	return maxW
}

// refresh rebuilds rows + render tree.
func (in *TreeSelectInstance) refresh() {
	in.r = ResolveTreeSelect(in.ctx.Theme, in.props)
	// loadData：子级已回填则退出 loading（宿主更新 TreeData 后经 updateProps 触发）。
	if in.loadingKey != "" {
		if n := in.findNode(in.loadingKey); n != nil && len(n.Children) > 0 {
			in.loadingKey = ""
		}
	}
	in.buildRows()

	w := in.width()
	h := in.r.Height
	// 重建触发器前，从上一帧已布局的触发器捕获窗口绝对锚点（滚动正确）。
	if in.trigger != nil {
		if sz := in.trigger.Size(); sz.Width > 0 && sz.Height > 0 {
			if rect, ok := AbsRenderRectMounted(in.trigger); ok {
				in.triggerAbs = rect
			}
		}
	}

	in.trigger = prim.NewCustomPaint(w, h, in.paintTrigger, true, nil)
	in.trigger.SetDebugName("tree-select-trigger-" + in.props.TrackID)

	// showSearch：触发框内可编辑输入框（复用 Cascader/Select 范式；chrome 由触发框自绘）。
	inputX := in.inputOriginX(w)
	if TreeSelectShowSearch(in.props) {
		iw := w - inputX - in.inputReserve()
		if iw < 0 {
			iw = 0
		}
		ih := h - in.r.PadBlock*2
		if in.input == nil {
			ed := textinput.New()
			in.input = textinput.NewInputBox(ed, iw, ih, in.r.FontSize)
			in.input.SetOwnChrome(false)
			in.input.SetFace(in.ctx.Face)
			in.input.SetTextColor(in.r.TextColor.R, in.r.TextColor.G, in.r.TextColor.B, in.r.TextColor.A)
			in.input.SetDisabled(in.props.Disabled)
			boxSync := ed.OnChange
			ed.OnChange = func() {
				if boxSync != nil {
					boxSync()
				}
				if in.inputSyncing {
					return
				}
				in.onSearchText(ed.Text())
			}
			in.input.SetKeyHook(in.onSearchKey)
		} else {
			in.input.FixedWidth, in.input.FixedHeight = iw, ih
		}
		in.setInputText(in.search)
	}

	in.list = nil
	in.listH = 0
	if in.open {
		rowFull := in.r.Tree.TitleHeight + in.r.Tree.RowGap
		if len(in.rows) == 0 {
			// 空态：官方空面板一行高（titleHeight + 上下 rowGap）。
			in.listH = in.r.Tree.TitleHeight + in.r.Tree.RowGap*2
		} else {
			in.listH = float64(len(in.rows)) * rowFull
			if in.listH > in.r.ListHeight {
				in.listH = in.r.ListHeight
			}
		}
		vr := VirtualRange{Offset: in.scrollY, Viewport: in.listH, Extent: in.r.Tree.TitleHeight + in.r.Tree.RowGap, Count: len(in.rows)}
		in.scrollY = vr.ClampOffset()
		in.list = prim.NewCustomPaint(in.popupWidth(), in.listH, in.paintList, true, nil)
		in.list.SetDebugName("tree-select-list-" + in.props.TrackID)
	}
	in.canvas = rendering.NewAbsoluteBox(w, h)
	in.canvas.Place(in.trigger, 0, 0)
	if in.input != nil && TreeSelectShowSearch(in.props) {
		in.canvas.Place(in.input, inputX, in.r.PadBlock)
	}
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

// buildRows flattens the tree into visible rows. With a live search text the
// rows are the subtree of filtered matches (ancestors kept, official
// filterTreeNode); otherwise they follow the expanded-key set.
func (in *TreeSelectInstance) buildRows() {
	in.rows = nil
	rh := in.r.Tree.TitleHeight
	gap := in.r.Tree.RowGap
	rowFull := rh + gap
	if in.search != "" {
		var subMatch func(n TreeSelectNode) bool
		subMatch = func(n TreeSelectNode) bool {
			if in.matchNode(n) {
				return true
			}
			for _, c := range n.Children {
				if subMatch(c) {
					return true
				}
			}
			return false
		}
		var walk func(nodes []TreeSelectNode, level int)
		walk = func(nodes []TreeSelectNode, level int) {
			for _, n := range nodes {
				if !subMatch(n) {
					continue
				}
				y := float64(len(in.rows)) * rowFull
				in.rows = append(in.rows, tsRow{node: n, y: y, h: rh, level: level, hasKid: in.rowHasKid(n)})
				walk(n.Children, level+1)
			}
		}
		walk(in.props.TreeData, 0)
		return
	}
	var walk func(nodes []TreeSelectNode, level int)
	walk = func(nodes []TreeSelectNode, level int) {
		for _, n := range nodes {
			y := float64(len(in.rows)) * rowFull
			in.rows = append(in.rows, tsRow{node: n, y: y, h: rh, level: level, hasKid: in.rowHasKid(n)})
			if len(n.Children) > 0 && slices.Contains(in.expanded, n.Value) {
				walk(n.Children, level+1)
			}
		}
	}
	walk(in.props.TreeData, 0)
}

// rowHasKid reports whether a row shows a switcher (loaded children or an
// expandable loadData node).
func (in *TreeSelectInstance) rowHasKid(n TreeSelectNode) bool {
	return treeHasSwitcher(len(n.Children), n.IsLeaf, in.props.LoadData != nil)
}

// matchNode applies the live search text to one node (official
// filterTreeNode / treeNodeFilterProp, default prop = value).
func (in *TreeSelectInstance) matchNode(n TreeSelectNode) bool {
	if in.search == "" {
		return false
	}
	if in.props.Filter != nil {
		return in.props.Filter(in.search, n)
	}
	prop := n.Value
	if in.props.TreeNodeFilterProp == "title" {
		prop = n.Title
	}
	return containsFold(prop, in.search)
}

// findNode locates a node by value.
func (in *TreeSelectInstance) findNode(value string) *TreeSelectNode {
	var find func(nodes []TreeSelectNode) *TreeSelectNode
	find = func(nodes []TreeSelectNode) *TreeSelectNode {
		for i := range nodes {
			if nodes[i].Value == value {
				return &nodes[i]
			}
			if len(nodes[i].Children) > 0 {
				if r := find(nodes[i].Children); r != nil {
					return r
				}
			}
		}
		return nil
	}
	return find(in.props.TreeData)
}

// onTapAt routes trigger toggle / clear / search focus (tree row clicks come via PopupHost).
func (in *TreeSelectInstance) onTapAt(x, y float64) {
	h := in.r.Height
	if y >= h {
		return
	}
	w := in.width()
	arrowX := w - in.r.PadInline - in.ctx.Theme.FontSizeIcon
	clearX := arrowX - in.r.ClearIconSize - in.r.AffixPadding
	// 清除图标独立命中区（与箭头分开，箭头仍可开合）。
	if TreeSelectAllowClear(in.props) && len(in.live) > 0 && !in.props.Disabled &&
		x >= clearX && x < clearX+in.r.ClearIconSize {
		in.clear()
		return
	}
	if TreeSelectShowSearch(in.props) && x < arrowX-in.r.AffixPadding {
		if in.input != nil && in.input.FocusNode() != nil {
			in.input.FocusNode().RequestFocus()
		}
		if !in.open {
			in.openPopup()
		}
		return
	}
	in.toggle()
}

// onPanelTapAt routes a click inside the tree dropdown (panel rendered by the
// window PopupHost; receives local panel coords, origin = list top-left).
func (in *TreeSelectInstance) onPanelTapAt(x, y float64) {
	rowFull := in.r.Tree.TitleHeight + in.r.Tree.RowGap
	vr := VirtualRange{Offset: in.scrollY, Viewport: in.listH, Extent: rowFull, Count: len(in.rows)}
	idx := vr.IndexAt(y + in.scrollY)
	if idx < 0 || idx >= len(in.rows) {
		return
	}
	row := in.rows[idx]
	if row.node.Disabled {
		return
	}
	indent := float64(row.level) * in.r.Tree.IndentSize
	// switcher：展开/折叠，或未加载节点的异步加载。
	if x >= indent && x < indent+in.r.Tree.SwitcherSize && row.hasKid {
		if len(row.node.Children) > 0 {
			if slices.Contains(in.expanded, row.node.Value) {
				in.expanded = treeRemoveStr(in.expanded, row.node.Value)
			} else {
				in.expanded = append(in.expanded, row.node.Value)
			}
			in.refresh()
			in.notifyChanged()
		} else {
			in.beginLoad(row.node)
		}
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
	// treeExpandAction=click 时标题点击先展开/折叠。
	if in.props.TreeExpandAction == "click" && row.hasKid {
		if slices.Contains(in.expanded, row.node.Value) {
			in.expanded = treeRemoveStr(in.expanded, row.node.Value)
		} else {
			in.expanded = append(in.expanded, row.node.Value)
		}
		in.refresh()
		in.notifyChanged()
		return
	}
	// 选择节点。
	if tsNodeSelectable(row.node) {
		in.selectNode(row.node)
	}
}

// beginLoad requests lazy children for one node and shows a loading spinner.
func (in *TreeSelectInstance) beginLoad(n TreeSelectNode) {
	if in.loadingKey != "" || in.props.LoadData == nil || slices.Contains(in.props.LoadedKeys, n.Value) {
		return
	}
	in.loadingKey = n.Value
	if !slices.Contains(in.expanded, n.Value) {
		in.expanded = append(in.expanded, n.Value)
	}
	in.refresh()
	in.notifyChanged()
	in.props.LoadData(n)
	if in.props.OnLoad != nil {
		keys := append([]string(nil), in.props.LoadedKeys...)
		if !slices.Contains(keys, n.Value) {
			keys = append(keys, n.Value)
		}
		in.props.OnLoad(keys)
	}
}

func (in *TreeSelectInstance) toggleCheck(key string) {
	check := !slices.Contains(in.checked, key)
	if check && TreeSelectMaxCountActive(in.props) && len(in.checked) >= in.props.MaxCount {
		return
	}
	if in.props.TreeCheckStrictly {
		if check {
			in.checked = append(in.checked, key)
		} else {
			in.checked = treeRemoveStr(in.checked, key)
		}
	} else {
		next := tsComputeChecked(in.props.TreeData, in.checked, key, check)
		if check && TreeSelectMaxCountActive(in.props) && len(next) > in.props.MaxCount {
			return
		}
		in.checked = next
	}
	if !in.props.ValueSet {
		in.live = append([]string(nil), in.checked...)
	}
	if in.props.OnChange != nil {
		in.props.OnChange(append([]string(nil), in.checked...))
	}
	in.maybeClearSearch()
	in.refresh()
	in.notifyChanged()
}

func (in *TreeSelectInstance) selectNode(n TreeSelectNode) {
	if TreeSelectIsMultiple(in.props) {
		if slices.Contains(in.live, n.Value) {
			in.live = treeRemoveStr(in.live, n.Value)
		} else {
			if TreeSelectMaxCountActive(in.props) && len(in.live) >= in.props.MaxCount {
				return
			}
			in.live = append(in.live, n.Value)
		}
		if !in.props.ValueSet {
			in.checked = append([]string(nil), in.live...)
		}
		if in.props.OnChange != nil {
			in.props.OnChange(append([]string(nil), in.live...))
		}
		in.maybeClearSearch()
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
	in.closePopup()
	in.refresh()
	in.notifyChanged()
}

// maybeClearSearch applies autoClearSearchValue after a selection.
func (in *TreeSelectInstance) maybeClearSearch() {
	if in.search != "" && TreeSelectAutoClearSearch(in.props) {
		in.search = ""
		in.setInputText("")
	}
}

// openPopup opens the dropdown (from trigger click / typing).
func (in *TreeSelectInstance) openPopup() {
	if in.props.OpenSet {
		if in.props.OnOpenChange != nil {
			in.props.OnOpenChange(true)
		}
		return
	}
	in.open = true
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(true)
	}
	in.refresh()
	in.notifyChanged()
}

// closePopup closes the dropdown and clears the search text.
func (in *TreeSelectInstance) closePopup() {
	in.open = false
	in.search = ""
	in.setInputText("")
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(false)
	}
}

func (in *TreeSelectInstance) toggle() {
	if in.props.OpenSet {
		if in.props.OnOpenChange != nil {
			in.props.OnOpenChange(!in.props.Open)
		}
		return
	}
	in.open = !in.open
	if !in.open {
		in.search = ""
		in.setInputText("")
	}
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
	if in.props.OnClear != nil {
		in.props.OnClear()
	}
	in.refresh()
	in.notifyChanged()
}

// onSearchText applies live search filtering and opens the dropdown.
func (in *TreeSelectInstance) onSearchText(text string) {
	in.search = text
	if in.props.OnSearch != nil {
		in.props.OnSearch(text)
	}
	if !in.open {
		in.open = true
		if in.props.OnOpenChange != nil {
			in.props.OnOpenChange(true)
		}
	}
	in.refresh()
	in.notifyChanged()
}

// onSearchKey handles Esc/Enter while typing in the search box.
func (in *TreeSelectInstance) onSearchKey(ev input.KeyEvent) bool {
	switch ev.Key {
	case input.KeyEscape:
		in.closePopup()
		in.refresh()
		in.notifyChanged()
		return true
	case input.KeyEnter:
		for _, row := range in.rows {
			if !row.node.Disabled && tsNodeSelectable(row.node) {
				in.selectNode(row.node)
				break
			}
		}
		return true
	}
	return false
}

// setInputText mirrors text into the search editor without re-entering
// onSearchText (used by close/toggle/controlled refresh).
func (in *TreeSelectInstance) setInputText(t string) {
	if in.input == nil {
		return
	}
	if ed := in.input.Editor(); ed != nil && ed.Text() != t {
		in.inputSyncing = true
		ed.SetTextSimple(t)
		in.inputSyncing = false
	}
}

// labelFor returns the title for a value.
func (in *TreeSelectInstance) labelFor(v string) string {
	var find func(ns []TreeSelectNode) string
	find = func(ns []TreeSelectNode) string {
		for _, n := range ns {
			if n.Value == v {
				switch in.props.TreeNodeLabelProp {
				case "value":
					return n.Value
				case "icon":
					return n.Icon
				}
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

// displayKeys applies showCheckedStrategy to the checked values.
func (in *TreeSelectInstance) displayKeys() []string {
	if !in.props.TreeCheckable || len(in.live) == 0 {
		return append([]string(nil), in.live...)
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
	return out
}

// displayValues maps displayKeys to labels for the trigger.
func (in *TreeSelectInstance) displayValues() []string {
	keys := in.displayKeys()
	labels := make([]string, 0, len(keys))
	for _, v := range keys {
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
	arrowX := w - r.PadInline - in.ctx.Theme.FontSizeIcon
	contentX := in.contentX()
	if in.props.Prefix != "" {
		PaintAffix(pc, in.ctx.Theme, in.ctx.Face, in.props.Prefix, r.PadInline, h/2, r.FontSize, r.FontSize, r.PlaceholderColor, r.TextColor, true)
	}
	if TreeSelectIsMultiple(in.props) {
		// 多选：横向 tag 链（maxTagCount 截断 + "+N"），搜索输入框接在末 tag 之后。
		in.paintTags(pc, h, in.tagsMaxX(w))
		if len(in.live) == 0 && in.search == "" && in.props.Placeholder != "" {
			in.paintText(pc, in.props.Placeholder, contentX, h/2, r.FontSize, r.PlaceholderColor)
		}
	} else if in.search == "" {
		// 单选搜索时输入框显示查询词，触发框不再画选中文案。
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
	}
	if TreeSelectAllowClear(in.props) && len(in.live) > 0 && !in.props.Disabled {
		in.paintIcon(pc, "CloseCircleFilled", arrowX-r.ClearIconSize-r.AffixPadding, h/2, r.ClearIconSize-2, r.PlaceholderColor)
	}
	if TreeSelectShowArrow(in.props) {
		name := in.props.SuffixIcon
		if name == "" {
			name = "DownOutlined"
		}
		in.paintIcon(pc, name, arrowX, h/2, in.ctx.Theme.FontSizeIcon, r.PlaceholderColor)
	}
}

// contentX is the left content origin (after inline padding + optional prefix).
func (in *TreeSelectInstance) contentX() float64 {
	x := in.r.PadInline
	if in.props.Prefix != "" {
		x += AffixWidth(in.ctx.Theme, in.ctx.Face, in.props.Prefix, in.r.FontSize) + in.r.AffixPadding
	}
	return x
}

// tagsMaxX is the right edge available to the multiple-mode tag chain.
func (in *TreeSelectInstance) tagsMaxX(w float64) float64 {
	x := w - in.r.PadInline - in.ctx.Theme.FontSizeIcon - in.r.AffixPadding
	if TreeSelectAllowClear(in.props) && len(in.live) > 0 && !in.props.Disabled {
		x -= in.r.ClearIconSize + in.r.AffixPadding
	}
	return x
}

type tsTagBox struct {
	value, label string
	x, w         float64
}

// tagBoxes lays out the visible tags (maxTagCount) up to maxX.
func (in *TreeSelectInstance) tagBoxes(maxX float64) []tsTagBox {
	keys := in.displayKeys()
	if in.props.MaxTagCount > 0 && len(keys) > in.props.MaxTagCount {
		keys = keys[:in.props.MaxTagCount]
	}
	cx := in.contentX()
	var out []tsTagBox
	for _, v := range keys {
		l := in.labelFor(v)
		disp := l
		if in.props.MaxTagTextLength > 0 {
			rs := []rune(l)
			if len(rs) > in.props.MaxTagTextLength {
				disp = string(rs[:in.props.MaxTagTextLength]) + "..."
			}
		}
		tw := float64(len([]rune(disp)))*in.r.FontSize*0.6 + in.r.AffixPadding*2
		if cx+tw > maxX {
			break
		}
		out = append(out, tsTagBox{value: v, label: disp, x: cx, w: tw})
		cx += tw + in.r.AffixPadding
	}
	return out
}

// TagBoxes reports visible tag rects for custom TagRender overlays.
func (in *TreeSelectInstance) TagBoxes() []tsTagBox { return in.tagBoxes(in.tagsMaxX(in.width())) }

// TagBoxRect maps one tag box to trigger-local coordinates.
func (in *TreeSelectInstance) TagBoxRect(b tsTagBox) rendering.Rect {
	th := in.r.MultipleItemHeight
	ty := (in.r.Height - th) / 2
	return rendering.Rect{Min: rendering.Point{X: b.x, Y: ty}, Max: rendering.Point{X: b.x + b.w, Y: ty + th}}
}

// paintTags draws the multiple-mode tag chips + overflow counter.
func (in *TreeSelectInstance) paintTags(pc *rendering.PaintContext, h, maxX float64) {
	boxes := in.tagBoxes(maxX)
	th := in.r.MultipleItemHeight
	ty := (h - th) / 2
	for _, b := range boxes {
		bg := in.r.MultipleItemBg
		rendering.FillRoundRect(pc, b.x, ty, b.w, th, in.r.RadiusSM, bg.R, bg.G, bg.B, bg.A)
		if in.props.TagRender == nil {
			in.paintText(pc, b.label, b.x+in.r.AffixPadding, h/2, in.r.FontSize, in.r.TextColor)
		}
	}
	if total := len(in.displayValues()); total > len(boxes) {
		cx := in.contentX()
		if len(boxes) > 0 {
			last := boxes[len(boxes)-1]
			cx = last.x + last.w + in.r.AffixPadding
		}
		overflow := "+" + strconv.Itoa(total-len(boxes))
		if in.props.MaxTagPlaceholder != "" {
			overflow = strings.ReplaceAll(in.props.MaxTagPlaceholder, "${count}", strconv.Itoa(total-len(boxes)))
		}
		in.paintText(pc, overflow, cx, h/2, in.r.FontSize, in.r.PlaceholderColor)
	}
}

// inputOriginX is the search input's left origin (after tags in multiple mode).
func (in *TreeSelectInstance) inputOriginX(w float64) float64 {
	if !TreeSelectIsMultiple(in.props) {
		return in.contentX()
	}
	boxes := in.tagBoxes(in.tagsMaxX(w))
	if len(boxes) == 0 {
		return in.contentX()
	}
	last := boxes[len(boxes)-1]
	return last.x + last.w + in.r.AffixPadding
}

// inputReserve is the right-hand space kept for clear + arrow affixes.
func (in *TreeSelectInstance) inputReserve() float64 {
	reserve := in.r.PadInline
	if TreeSelectShowArrow(in.props) {
		reserve += in.ctx.Theme.FontSizeIcon
	}
	if TreeSelectAllowClear(in.props) && len(in.live) > 0 && !in.props.Disabled {
		reserve += in.r.ClearIconSize + in.r.AffixPadding
	}
	return reserve
}

// paintList draws the tree dropdown.
func (in *TreeSelectInstance) paintList(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r.Tree
	rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, in.ctx.Theme.Radius, in.r.SelectorBg.R, in.r.SelectorBg.G, in.r.SelectorBg.B, in.r.SelectorBg.A)
	if len(in.rows) == 0 {
		// 空态（官方 notFoundContent / locale 默认 "No data"；ConfigProvider renderEmpty('Select') 覆盖）。
		txt := in.emptyText()
		if txt != "" {
			in.paintText(pc, txt, r.NodePadInline+4, size.Height/2, in.ctx.Theme.FontSize, in.r.PlaceholderColor)
		}
		return
	}
	start, end := 0, len(in.rows)
	virtual := in.ctx.Virtual
	if in.props.VirtualSet {
		virtual = in.props.Virtual
	}
	if virtual {
		vr := VirtualRange{Offset: in.scrollY, Viewport: size.Height, Extent: r.TitleHeight + r.RowGap, Count: len(in.rows)}
		start, end = vr.Bounds(1)
	}
	for i := start; i < end; i++ {
		row := in.rows[i]
		rowY := row.y - in.scrollY
		if rowY >= size.Height || rowY+row.h <= 0 {
			continue
		}
		row.y = rowY
		indent := float64(row.level) * r.IndentSize
		if in.props.TreeLine && row.level > 0 {
			lineCol := in.ctx.Theme.ColorSplit
			for l := 1; l <= row.level; l++ {
				lx := float64(l-1)*r.IndentSize + r.SwitcherSize/2
				rendering.FillRect(pc, lx-0.5, row.y, 1, row.h+r.RowGap, lineCol.R, lineCol.G, lineCol.B, lineCol.A)
			}
			rendering.FillRect(pc, float64(row.level-1)*r.IndentSize+r.SwitcherSize/2, row.y+row.h/2, r.IndentSize-r.SwitcherSize/2, 1, lineCol.R, lineCol.G, lineCol.B, lineCol.A)
		}
		selected := slices.Contains(in.live, row.node.Value)
		if selected {
			rendering.FillRoundRect(pc, indent, row.y, size.Width-indent, row.h, r.Radius, r.NodeSelectBg.R, r.NodeSelectBg.G, r.NodeSelectBg.B, r.NodeSelectBg.A)
		}
		col := r.Text
		if row.node.Disabled {
			col = r.TextDisabled
		}
		// switcher：加载中转圈 / 展开折叠箭头。
		swX := indent + r.SwitcherSize/2
		swY := row.y + row.h/2
		switch {
		case in.loadingKey == row.node.Value:
			in.paintSpinner(pc, swX, swY)
		case row.hasKid:
			if in.props.SwitcherIcon != "" {
				in.paintText(pc, in.props.SwitcherIcon, swX-in.r.Tree.SwitcherSize/2, swY, in.ctx.Theme.FontSize, col)
			} else {
				in.paintSwitcher(pc, swX, swY, slices.Contains(in.expanded, row.node.Value), col)
			}
		}
		// checkbox。
		x := indent + r.SwitcherSize + r.SwitcherGap
		if in.props.TreeCheckable {
			checked := slices.Contains(in.checked, row.node.Value)
			half := !in.props.TreeCheckStrictly && tsIsHalfChecked(in.checked, row.node)
			in.paintCheckbox(pc, x, row.y+(row.h-r.CheckboxSize)/2, checked, half, row.node.Disabled || row.node.DisableCheckbox)
			x += r.CheckboxSize + r.SwitcherGap
		}
		if in.props.NodeRender == nil {
			tx := x + r.NodePadInline
			if in.props.TreeIcon && row.node.Icon != "" {
				in.paintText(pc, row.node.Icon, tx, row.y+row.h/2, in.ctx.Theme.FontSize, col)
				tx += in.ctx.Theme.FontSize + in.r.Tree.SwitcherGap
			}
			in.paintText(pc, row.node.Title, tx, row.y+row.h/2, in.ctx.Theme.FontSize, col)
		}
	}
}

// emptyText resolves the empty-panel copy: explicit NotFoundContent wins over
// ConfigProvider renderEmpty('Select') and the builtin "No data".
func (in *TreeSelectInstance) emptyText() string {
	if in.props.NotFoundContentSet {
		return in.props.NotFoundContent
	}
	if in.ctx.RenderEmptySet && in.ctx.RenderEmpty != nil {
		return in.ctx.RenderEmpty("Select")
	}
	return TreeSelectNotFound(in.props)
}

// paintSpinner draws a static loading arc (official loadData spinner).
func (in *TreeSelectInstance) paintSpinner(pc *rendering.PaintContext, cx, cy float64) {
	col := in.r.PlaceholderColor
	rendering.StrokeArc(pc, cx, cy, 5, 0.35, 5.4, 1.5, col.R, col.G, col.B, col.A)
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
	paintKitTextCentered(pc, in.ctx, text, x, cy, fontSize, col)
}

// paintIcon draws a named icon glyph centered vertically at cy, left at x.
func (in *TreeSelectInstance) paintIcon(pc *rendering.PaintContext, name string, x, cy, edge float64, col theme.Color) {
	paintKitGlyph(pc, name, x, cy, edge, iconPaintTheme(name), col)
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
		in.popups.Set(in.popupID, PopupEntry{
			Anchor: in.triggerAbs, Width: in.popupWidth(), Height: in.listH,
			Motion:    "slide-up",
			Placement: overlay.Bottom, Overflow: in.ctx.PopupOverflow, Content: in.popupContent(),
			OnDismiss: in.dismiss,
		})
	} else {
		in.popups.Clear(in.popupID)
	}
}

func (in *TreeSelectInstance) popupContent() Widget {
	base := GestureBox(renderObjectWidget{ro: in.list},
		GestureProps{Label: in.popupID, OnTapAt: in.onPanelTapAt, OnWheel: in.onListWheel})
	if in.nodeOverlay != nil {
		return Stack(base, in.nodeOverlay)
	}
	return base
}

// NodeOverlayRect is one treeTitleRender slot in popup coords.
type NodeOverlayRect struct {
	Node TreeSelectNode
	X, Y float64
	W, H float64
}

// NodeOverlayRects computes visible NodeRender slots.
func (in *TreeSelectInstance) NodeOverlayRects() []NodeOverlayRect {
	if in.props.NodeRender == nil || !in.open || len(in.rows) == 0 || in.listH <= 0 {
		return nil
	}
	w := in.popupWidth()
	out := make([]NodeOverlayRect, 0, len(in.rows))
	for _, row := range in.rows {
		y := row.y - in.scrollY
		if y+row.h <= 0 || y >= in.listH {
			continue
		}
		out = append(out, NodeOverlayRect{Node: row.node, X: 0, Y: y, W: w, H: row.h})
	}
	return out
}

// SetNodeOverlay installs the state-built treeTitleRender layer.
func (in *TreeSelectInstance) SetNodeOverlay(w Widget) { in.nodeOverlay = w }

// onListWheel scrolls the virtual tree list.
func (in *TreeSelectInstance) onListWheel(ev input.PointerEvent) bool {
	if !in.open || in.list == nil {
		return false
	}
	rowFull := in.r.Tree.TitleHeight + in.r.Tree.RowGap
	vr := VirtualRange{Offset: in.scrollY, Viewport: in.listH, Extent: rowFull, Count: len(in.rows)}
	if vr.ContentHeight() <= in.listH {
		return false
	}
	in.scrollY += ev.ScrollY
	vr.Offset = in.scrollY
	in.scrollY = vr.ClampOffset()
	if in.props.OnPopupScroll != nil {
		in.props.OnPopupScroll(in.scrollY)
	}
	in.refresh()
	in.notifyChanged()
	return true
}

// dismiss closes the dropdown on outside-click.
func (in *TreeSelectInstance) dismiss() {
	dismissPopupState(&in.open, in.props.OnOpenChange, in.refresh, in.notifyChanged)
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
	if p.SearchValueSet {
		in.search = p.SearchValue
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
func tsNodeKey(n TreeSelectNode) string            { return n.Value }
func tsNodeKids(n TreeSelectNode) []TreeSelectNode { return n.Children }
func tsNodeCheckDisabled(n TreeSelectNode) bool    { return n.DisableCheckbox }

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
