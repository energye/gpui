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

// cascader_render.go — Cascader 实例模式（触发框 paint 面 + 多列级联下拉叠层）。
// 触发框复用 Input 几何；下拉每列一栏 controlItemWidth=111，选中列高亮，
// 点击有子节点→展开下一列，点击叶子→取值。

import (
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

// cascaderPath is one full leaf path (options chain + values + labels).
type cascaderPath struct {
	options  []CascaderOption
	values   []string
	labels   []string
	disabled bool
}

func cascaderPathKey(vals []string) string { return strings.Join(vals, "\x00") }

// CascaderInstance owns one mounted Cascader render tree.
type CascaderInstance struct {
	props  CascaderProps
	ctx    ScopeCtx
	r      CascaderResolved
	live   []string   // 单选活值（选中路径）
	multi  [][]string // 多选活值（多条选中路径）
	active []string   // 当前展开路径（非叶子）
	open   bool
	search string
	input  *textinput.Box
	// inputSyncing guards editor.SetTextSimple reflection so mirroring the
	// controlled search text during refresh does not re-enter onSearchText.
	inputSyncing bool
	// lazy loading state (official loadData): 正在等待某节点子级回填。
	loading     bool
	loadingPath []string
	region      *behavior.InteractiveRegion
	trigger     *rendering.RenderBox
	list        *rendering.RenderBox
	canvas      *rendering.AbsoluteBox
	outer       rendering.RenderObject
	// onChanged rebuilds the owning widget state after runtime interaction
	// (open/expand/select/clear) so the declarative host re-renders the new
	// column tree and popup size.
	onChanged func()
	// F4 out-of-flow popup: registry handle + id + trigger absolute anchor.
	popups     *PopupRegistry
	popupID    string
	triggerAbs rendering.Rect
}

// BuildCascader constructs one Cascader render subtree.
func BuildCascader(ctx ScopeCtx, p CascaderProps) *CascaderInstance {
	c := ctx.Normalize()
	in := &CascaderInstance{props: p, ctx: c, r: ResolveCascader(c.Theme, p), popupID: "ca-popup-" + p.TrackID}
	if p.ValueSet {
		in.live = append([]string(nil), p.Value...)
	} else {
		in.live = append([]string(nil), p.DefaultValue...)
	}
	if p.MultiValueSet {
		in.multi = cloneMulti(p.MultiValue)
	} else if len(p.DefaultMultiValue) > 0 {
		in.multi = cloneMulti(p.DefaultMultiValue)
	}
	if p.SearchValueSet {
		in.search = p.SearchValue
	}
	in.active = append([]string(nil), in.live...)
	if p.OpenSet {
		in.open = p.Open
	} else {
		in.open = p.DefaultOpen
	}
	in.refresh()
	return in
}

// Value reports the live selected path.
func (in *CascaderInstance) Value() []string { return append([]string(nil), in.live...) }

// MultiValue reports the live selected paths (multiple mode).
func (in *CascaderInstance) MultiValue() [][]string { return cloneMulti(in.multi) }

// SearchText reports the live search text.
func (in *CascaderInstance) SearchText() string { return in.search }

// SearchFocusNode exposes the search editor focus node for window registration
// (Box nodes are not in the focus registry by default).
func (in *CascaderInstance) SearchFocusNode() *focus.FocusNode {
	if in.input == nil {
		return nil
	}
	return in.input.FocusNode()
}

// IsOpen reports the popup state.
func (in *CascaderInstance) IsOpen() bool { return in.open }

func (in *CascaderInstance) isMultiple() bool { return in.props.Multiple }
func (in *CascaderInstance) searching() bool  { return in.search != "" }

func (in *CascaderInstance) hasValue() bool {
	if in.isMultiple() {
		return len(in.multi) > 0
	}
	return len(in.live) > 0
}

func cloneMulti(v [][]string) [][]string {
	if v == nil {
		return nil
	}
	out := make([][]string, len(v))
	for i := range v {
		out[i] = append([]string(nil), v[i]...)
	}
	return out
}

// labelsFor resolves the label chain for one value path.
func (in *CascaderInstance) labelsFor(vals []string) []string {
	var labels []string
	nodes := in.props.Options
	for _, v := range vals {
		found := false
		for _, n := range nodes {
			if n.Value == v {
				labels = append(labels, n.Label)
				nodes = n.Children
				found = true
				break
			}
		}
		if !found {
			break
		}
	}
	return labels
}

// nodeFor returns the option node at the value path (nil if absent).
func (in *CascaderInstance) nodeFor(vals []string) *CascaderOption {
	nodes := in.props.Options
	var cur *CascaderOption
	for _, v := range vals {
		found := false
		for i := range nodes {
			if nodes[i].Value == v {
				cur = &nodes[i]
				nodes = nodes[i].Children
				found = true
				break
			}
		}
		if !found {
			return nil
		}
	}
	return cur
}

// flatten returns every leaf path (used by showSearch results).
func (in *CascaderInstance) flatten() []cascaderPath {
	var out []cascaderPath
	var walk func(opts []CascaderOption, chain []CascaderOption, disabled bool)
	walk = func(opts []CascaderOption, chain []CascaderOption, disabled bool) {
		for _, o := range opts {
			c := append(append([]CascaderOption(nil), chain...), o)
			dis := disabled || o.Disabled
			if len(o.Children) == 0 && o.IsLeaf {
				out = append(out, cascaderPathFromChain(c, dis))
				continue
			}
			if len(o.Children) == 0 {
				// 叶子（loadData 语义下未标记 IsLeaf 的也作为可选叶子）
				out = append(out, cascaderPathFromChain(c, dis))
				continue
			}
			walk(o.Children, c, dis)
		}
	}
	walk(in.props.Options, nil, false)
	return out
}

func cascaderPathFromChain(chain []CascaderOption, disabled bool) cascaderPath {
	p := cascaderPath{options: chain, disabled: disabled}
	for _, o := range chain {
		p.values = append(p.values, o.Value)
		p.labels = append(p.labels, o.Label)
	}
	return p
}

// searchResults filters leaf paths by the live search text (official filter).
func (in *CascaderInstance) searchResults() []cascaderPath {
	if in.search == "" {
		return nil
	}
	var out []cascaderPath
	for _, p := range in.flatten() {
		if in.props.Filter != nil {
			if in.props.Filter(in.search, p.options) {
				out = append(out, p)
			}
			continue
		}
		if containsFold(CascaderResolveDisplay(in.props, p.labels), in.search) {
			out = append(out, p)
		}
	}
	return out
}

// isSelected reports whether one value path is currently selected.
func (in *CascaderInstance) isSelected(vals []string) bool {
	k := cascaderPathKey(vals)
	if in.isMultiple() {
		for _, p := range in.multi {
			if cascaderPathKey(p) == k {
				return true
			}
		}
		return false
	}
	return len(in.live) == len(vals) && cascaderPathKey(in.live) == k
}

// pathTo builds the full option/value chain ending at colIdx's option.
func (in *CascaderInstance) pathTo(colIdx int, opt CascaderOption) ([]CascaderOption, []string, bool) {
	var opts []CascaderOption
	var vals []string
	nodes := in.props.Options
	for i := 0; i < colIdx && i < len(in.active); i++ {
		v := in.active[i]
		found := false
		for _, n := range nodes {
			if n.Value == v {
				opts = append(opts, n)
				vals = append(vals, v)
				nodes = n.Children
				found = true
				break
			}
		}
		if !found {
			return nil, nil, false
		}
	}
	opts = append(opts, opt)
	vals = append(vals, opt.Value)
	return opts, vals, true
}

// SelectedLabels returns the selected path labels.
func (in *CascaderInstance) SelectedLabels() []string {
	var labels []string
	nodes := in.props.Options
	for _, v := range in.live {
		found := false
		for _, n := range nodes {
			if n.Value == v {
				labels = append(labels, n.Label)
				nodes = n.Children
				found = true
				break
			}
		}
		if !found {
			break
		}
	}
	return labels
}

func (in *CascaderInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return in.r.ControlWidth
}

// columns returns the visible columns (each a list of options at a depth).
func (in *CascaderInstance) columns() [][]CascaderOption {
	cols := [][]CascaderOption{in.props.Options}
	nodes := in.props.Options
	for _, v := range in.active {
		var next []CascaderOption
		for _, n := range nodes {
			if n.Value == v {
				next = n.Children
				break
			}
		}
		if len(next) == 0 {
			break
		}
		cols = append(cols, next)
		nodes = next
	}
	return cols
}

// contentX is the left content origin (after inline padding + optional prefix).
func (in *CascaderInstance) contentX() float64 {
	x := in.r.PadInline
	if in.props.Prefix != "" {
		x += in.r.ClearIconSize + in.r.AffixPadding
	}
	return x
}

// panelSize returns the out-of-flow panel size (search flat list or columns).
func (in *CascaderInstance) panelSize() (w, h float64, rows bool) {
	if in.searching() {
		n := len(in.searchResults())
		if n == 0 {
			n = 1
		}
		lh := float64(n) * in.r.OptionHeight
		if lh > in.r.DropdownHeight {
			lh = in.r.DropdownHeight
		}
		return in.width(), lh + in.r.MenuPadding*2, true
	}
	cols := in.columns()
	lw := float64(len(cols)) * in.r.ControlItemWidth
	lh := 0.0
	for _, col := range cols {
		ch := float64(len(col)) * in.r.OptionHeight
		if ch > lh {
			lh = ch
		}
	}
	if lh > in.r.DropdownHeight {
		lh = in.r.DropdownHeight
	}
	return lw, lh + in.r.MenuPadding*2, lh > 0
}

// refresh rebuilds the render tree.
func (in *CascaderInstance) refresh() {
	in.r = ResolveCascader(in.ctx.Theme, in.props)
	// loadData：子级已回填则退出 loading（宿主更新 Options 后经 updateProps 触发）。
	if in.loading {
		if n := in.nodeFor(in.loadingPath); n != nil && len(n.Children) > 0 {
			in.loading = false
			in.loadingPath = nil
		}
	}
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
	in.trigger.SetDebugName("cascader-trigger-" + in.props.TrackID)

	// showSearch：触发框内可编辑输入框（复用 Select 范式；chrome 由触发框自绘）。
	if in.props.ShowSearch {
		cx := in.contentX()
		reserve := in.r.ShowArrowPad + in.r.PadInline
		if in.hasValue() && CascaderAllowClear(in.props) && !in.props.Disabled {
			reserve += in.r.ClearIconSize + in.r.AffixPadding
		}
		iw := w - cx - reserve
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
	if in.open {
		lw, lh, rows := in.panelSize()
		if rows {
			in.list = prim.NewCustomPaint(lw, lh, in.paintList, true, nil)
			in.list.SetDebugName("cascader-list-" + in.props.TrackID)
		}
	}
	in.canvas = rendering.NewAbsoluteBox(w, h)
	in.canvas.Place(in.trigger, 0, 0)
	if in.input != nil && in.props.ShowSearch {
		in.canvas.Place(in.input, in.contentX(), in.r.PadBlock)
	}
	// 级联面板由窗口 PopupHost 出流渲染（不再放进本组件 canvas）。

	outer := rendering.RenderObject(in.canvas)
	in.region = nil
	if !in.props.Disabled {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.canvas)
		reg.SetDebugName("cascader-" + in.props.TrackID)
		reg.OnTapAt = in.onTapAt
		reg.OnStateChange = in.repaint
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// onTapAt routes trigger toggle / clear / search focus (column clicks come via PopupHost).
func (in *CascaderInstance) onTapAt(x, y float64) {
	h := in.r.Height
	if y >= h {
		return
	}
	w := in.width()
	if CascaderAllowClear(in.props) && in.hasValue() && x >= w-in.r.ClearIconSize-in.r.PadInline {
		in.clear()
		return
	}
	arrowX := w - in.r.PadInline - in.r.ShowArrowPad
	if in.props.ShowSearch && x < arrowX-in.r.AffixPadding {
		if in.input != nil && in.input.FocusNode() != nil {
			in.input.FocusNode().RequestFocus()
		}
		if !in.open {
			in.open = true
			if in.props.OnOpenChange != nil {
				in.props.OnOpenChange(true)
			}
			in.refresh()
			in.notifyChanged()
		}
		return
	}
	in.toggle()
}

// onPanelTapAt routes a click inside the popup (columns, or flat search list).
func (in *CascaderInstance) onPanelTapAt(x, y float64) {
	ly := y - in.r.MenuPadding
	if ly < 0 {
		return
	}
	if in.searching() {
		res := in.searchResults()
		idx := int(ly / in.r.OptionHeight)
		if idx >= 0 && idx < len(res) && !res[idx].disabled {
			in.choosePath(res[idx].values)
		}
		return
	}
	colIdx := int(x / in.r.ControlItemWidth)
	rowIdx := int(ly / in.r.OptionHeight)
	cols := in.columns()
	if colIdx < 0 || colIdx >= len(cols) {
		return
	}
	col := cols[colIdx]
	if rowIdx < 0 || rowIdx >= len(col) {
		return
	}
	opt := col[rowIdx]
	if opt.Disabled {
		return
	}
	_, vals, ok := in.pathTo(colIdx, opt)
	if !ok {
		return
	}
	// 有子节点且非 changeOnSelect：点击展开下一列（不取值）。
	if len(opt.Children) > 0 && !in.props.ChangeOnSelect {
		in.active = append([]string(nil), vals...)
		in.refresh()
		in.notifyChanged()
		return
	}
	// 异步加载：子级未到（非真叶）→ 请求 loadData 并显示 spinner。
	if len(opt.Children) == 0 && !opt.IsLeaf && in.props.LoadData != nil {
		in.beginLoad(vals, opt)
		return
	}
	in.choosePath(vals)
}

// beginLoad requests lazy children for one node and shows a loading spinner.
func (in *CascaderInstance) beginLoad(vals []string, opt CascaderOption) {
	in.active = append([]string(nil), vals...)
	in.loading = true
	in.loadingPath = append([]string(nil), vals...)
	if in.props.LoadData != nil {
		opts, _, _ := in.pathTo(len(vals)-1, opt)
		in.props.LoadData(append([]CascaderOption(nil), opts...))
	}
	in.refresh()
	in.notifyChanged()
}

func (in *CascaderInstance) notifyChanged() {
	in.syncPopup()
	if in.onChanged != nil {
		in.onChanged()
	}
}

// syncPopup registers/clears the out-of-flow popup panel.
func (in *CascaderInstance) syncPopup() {
	if in.popups == nil {
		return
	}
	if in.open && in.list != nil {
		lw, lh, _ := in.panelSize()
		in.popups.Set(in.popupID, PopupEntry{
			Anchor: in.triggerAbs, Width: lw, Height: lh,
			Motion:    "slide-up",
			Placement: overlay.Bottom, Overflow: in.ctx.PopupOverflow, Content: in.popupContent(),
			OnDismiss: in.dismiss,
		})
	} else {
		in.popups.Clear(in.popupID)
	}
}

func (in *CascaderInstance) popupContent() Widget {
	return GestureBox(renderObjectWidget{ro: in.list},
		GestureProps{Label: in.popupID, OnTapAt: in.onPanelTapAt})
}

// dismiss closes the dropdown on outside-click.
func (in *CascaderInstance) dismiss() {
	if !in.open {
		return
	}
	in.closePopup()
	in.refresh()
	in.notifyChanged()
}

// setInputText mirrors text into the search editor without re-entering
// onSearchText (used by close/toggle/controlled refresh).
func (in *CascaderInstance) setInputText(t string) {
	if in.input == nil {
		return
	}
	if ed := in.input.Editor(); ed != nil && ed.Text() != t {
		in.inputSyncing = true
		ed.SetTextSimple(t)
		in.inputSyncing = false
	}
}

func (in *CascaderInstance) closePopup() {
	in.open = false
	in.search = ""
	in.setInputText("")
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(false)
	}
}

// choosePath selects one full value path (single commit / multiple toggle).
func (in *CascaderInstance) choosePath(vals []string) {
	if in.isMultiple() {
		in.toggleMulti(vals)
		if in.props.OnChangeMulti != nil {
			in.props.OnChangeMulti(cloneMulti(in.multi))
		}
		// 多选保持弹层展开；清空搜索回到列面板。
		in.search = ""
		in.setInputText("")
		in.refresh()
		in.notifyChanged()
		return
	}
	if !in.props.ValueSet {
		in.live = append([]string(nil), vals...)
	}
	in.active = append([]string(nil), vals...)
	if in.props.OnChange != nil {
		in.props.OnChange(append([]string(nil), vals...))
	}
	in.closePopup()
	in.refresh()
	in.notifyChanged()
}

// toggleMulti adds/removes one path from the multiple selection.
func (in *CascaderInstance) toggleMulti(vals []string) {
	k := cascaderPathKey(vals)
	for i, p := range in.multi {
		if cascaderPathKey(p) == k {
			in.multi = append(in.multi[:i], in.multi[i+1:]...)
			return
		}
	}
	in.multi = append(in.multi, append([]string(nil), vals...))
}

// onSearchText applies live search filtering and opens the flat result list.
func (in *CascaderInstance) onSearchText(text string) {
	in.search = text
	in.open = true
	if in.props.OnSearch != nil {
		in.props.OnSearch(text)
	}
	in.refresh()
	in.notifyChanged()
}

// onSearchKey handles Esc/Enter while typing in the search box.
func (in *CascaderInstance) onSearchKey(ev input.KeyEvent) bool {
	switch ev.Key {
	case input.KeyEscape:
		in.closePopup()
		in.refresh()
		in.notifyChanged()
		return true
	case input.KeyEnter:
		if res := in.searchResults(); len(res) > 0 && !res[0].disabled {
			in.choosePath(res[0].values)
		}
		return true
	}
	return false
}

// toggle opens/closes the popup.
func (in *CascaderInstance) toggle() {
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

// clear empties the selection.
func (in *CascaderInstance) clear() {
	if !in.props.ValueSet {
		in.live = nil
	}
	in.multi = nil
	in.active = nil
	if in.isMultiple() {
		if in.props.OnChangeMulti != nil {
			in.props.OnChangeMulti(nil)
		}
	} else if in.props.OnChange != nil {
		in.props.OnChange(nil)
	}
	if in.props.OnClear != nil {
		in.props.OnClear()
	}
	in.refresh()
	in.notifyChanged()
}

// paintTrigger draws the trigger box (reuses Input border geometry).
func (in *CascaderInstance) paintTrigger(pc *rendering.PaintContext, size rendering.Size) {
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
	contentX := in.contentX()
	if in.props.Prefix != "" {
		in.paintGlyph(pc, r.PadInline, h/2, r.ClearIconSize, r.PlaceholderColor)
	}
	// 搜索时文本由弹层输入框显示，触发框不再画标签/选中文案。
	showText := !(in.props.ShowSearch && in.search != "")
	if showText {
		if in.isMultiple() {
			cx := contentX
			shown := in.multi
			truncated := false
			if in.props.MaxTagCount > 0 && len(shown) > in.props.MaxTagCount {
				shown = shown[:in.props.MaxTagCount]
				truncated = true
			}
			for _, p := range shown {
				label := CascaderResolveDisplay(in.props, in.labelsFor(p))
				tw := float64(len([]rune(label)))*r.FontSize*0.6 + r.AffixPadding*2
				if cx+tw > arrowX-r.AffixPadding {
					break
				}
				th := r.MultipleItemHeight
				ty := (h - th) / 2
				rendering.FillRoundRect(pc, cx, ty, tw, th, r.RadiusSM, r.MultipleItemBg.R, r.MultipleItemBg.G, r.MultipleItemBg.B, r.MultipleItemBg.A)
				in.paintText(pc, label, cx+r.AffixPadding, h/2, r.FontSize, r.TextColor)
				cx += tw + r.AffixPadding
			}
			if truncated {
				in.paintText(pc, "+"+strconv.Itoa(len(in.multi)-len(shown)), cx, h/2, r.FontSize, r.PlaceholderColor)
			}
			if len(in.multi) == 0 && in.props.Placeholder != "" {
				in.paintText(pc, in.props.Placeholder, contentX, h/2, r.FontSize, r.PlaceholderColor)
			}
		} else {
			labels := in.SelectedLabels()
			if len(labels) > 0 {
				in.paintText(pc, CascaderResolveDisplay(in.props, labels), contentX, h/2, r.FontSize, r.TextColor)
			} else if in.props.Placeholder != "" {
				in.paintText(pc, in.props.Placeholder, contentX, h/2, r.FontSize, r.PlaceholderColor)
			}
		}
	}
	if CascaderAllowClear(in.props) && in.hasValue() && !in.props.Disabled {
		in.paintGlyph(pc, arrowX-r.ClearIconSize-r.AffixPadding, h/2, r.ClearIconSize, r.PlaceholderColor)
	}
	in.paintGlyph(pc, arrowX, h/2, r.ClearIconSize, r.PlaceholderColor)
}

// paintList dispatches to the search flat list or the cascade columns.
func (in *CascaderInstance) paintList(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	if in.searching() {
		in.paintSearchList(pc, size)
		return
	}
	in.paintColumns(pc, size)
}

// emptyText resolves the empty-panel copy: explicit NotFoundContent wins over
// ConfigProvider renderEmpty('Cascader') and the builtin "No data".
func (in *CascaderInstance) emptyText() string {
	if in.props.NotFoundContentSet && in.props.NotFoundContent != "" {
		return in.props.NotFoundContent
	}
	if in.ctx.RenderEmptySet && in.ctx.RenderEmpty != nil {
		return in.ctx.RenderEmpty("Cascader")
	}
	return "No data"
}

// paintSearchList draws the flat filtered path rows (showSearch).
func (in *CascaderInstance) paintSearchList(pc *rendering.PaintContext, size rendering.Size) {
	r := in.r
	rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.Radius, r.SelectorBg.R, r.SelectorBg.G, r.SelectorBg.B, r.SelectorBg.A)
	res := in.searchResults()
	if len(res) == 0 {
		in.paintText(pc, in.emptyText(), r.OptionPadH, r.MenuPadding+r.OptionHeight/2, r.FontSize, r.PlaceholderColor)
		return
	}
	for i, p := range res {
		oy := r.MenuPadding + float64(i)*r.OptionHeight
		if oy+r.OptionHeight > size.Height+r.MenuPadding {
			break
		}
		if in.isSelected(p.values) {
			rendering.FillRect(pc, 0, oy, size.Width, r.OptionHeight, r.OptionSelectedBg.R, r.OptionSelectedBg.G, r.OptionSelectedBg.B, r.OptionSelectedBg.A)
		}
		col := r.OptionSelectedColor
		if p.disabled {
			col = r.DisabledColor
		}
		in.paintText(pc, CascaderResolveDisplay(in.props, p.labels), r.OptionPadH, oy+r.OptionHeight/2, r.FontSize, col)
	}
}

// paintColumns draws the multi-column cascade menu.
func (in *CascaderInstance) paintColumns(pc *rendering.PaintContext, size rendering.Size) {
	r := in.r
	// 下拉底（白底 + 圆角）。
	rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.Radius, r.SelectorBg.R, r.SelectorBg.G, r.SelectorBg.B, r.SelectorBg.A)
	cols := in.columns()
	for ci, col := range cols {
		cx := float64(ci) * r.ControlItemWidth
		for ri, opt := range col {
			oy := r.MenuPadding + float64(ri)*r.OptionHeight
			_, pv, _ := in.pathTo(ci, opt)
			selected := ci < len(in.active) && in.active[ci] == opt.Value
			if in.isMultiple() && in.isSelected(pv) {
				selected = true
			}
			if selected {
				rendering.FillRect(pc, cx, oy, r.ControlItemWidth, r.OptionHeight, r.OptionSelectedBg.R, r.OptionSelectedBg.G, r.OptionSelectedBg.B, r.OptionSelectedBg.A)
			}
			col2 := r.OptionSelectedColor
			weight := 400
			if selected {
				weight = 600
			}
			if opt.Disabled {
				col2 = r.DisabledColor
			}
			cy := oy + r.OptionHeight/2
			labelX := cx + r.OptionPadH
			if in.isMultiple() {
				in.paintCheckbox(pc, cx+r.OptionPadH, cy, in.isSelected(pv), opt.Disabled)
				labelX += cascaderCheckSize + r.AffixPadding
				weight = 400
			}
			in.paintTextW(pc, opt.Label, labelX, cy, r.OptionFontSize, col2, weight)
			// 右侧：异步加载中转圈 / 有子节点展开箭头。
			ax := cx + r.ControlItemWidth - r.OptionPadH - 6
			switch {
			case in.loading && cascaderPathKey(in.loadingPath) == cascaderPathKey(pv):
				in.paintSpinner(pc, ax, cy)
			case len(opt.Children) > 0:
				in.paintGlyph(pc, ax, cy, 8, r.PlaceholderColor)
			}
		}
		// 列分隔线。
		if ci < len(cols)-1 {
			rendering.FillRect(pc, cx+r.ControlItemWidth-1, 0, 1, size.Height, in.ctx.Theme.ColorSplit.R, in.ctx.Theme.ColorSplit.G, in.ctx.Theme.ColorSplit.B, in.ctx.Theme.ColorSplit.A)
		}
	}
}

func (in *CascaderInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
	in.paintTextW(pc, text, x, cy, fontSize, col, 400)
}

func (in *CascaderInstance) paintTextW(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color, weight int) {
	if text == "" {
		return
	}
	w := 400
	if weight > 400 {
		w = 600
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: prim.FontWeight(w)}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, x, cy-th/2)
}

func (in *CascaderInstance) paintGlyph(pc *rendering.PaintContext, x, cy, edge float64, col theme.Color) {
	rendering.FillRect(pc, x, cy-edge/2, edge, edge, col.R, col.G, col.B, col.A*0.7)
}

const cascaderCheckSize = 14.0

// paintCheckbox draws the multiple-selection checkbox (official Checkbox).
func (in *CascaderInstance) paintCheckbox(pc *rendering.PaintContext, x, cy float64, on, disabled bool) {
	size := cascaderCheckSize
	y := cy - size/2
	bc := in.r.PlaceholderColor
	if disabled {
		bc = in.r.DisabledColor
	}
	bw := in.ctx.Theme.LineWidth
	rendering.StrokeRectBorder(pc, x, y, size, size, 2, bw, bc.R, bc.G, bc.B, bc.A)
	if on {
		cc := in.r.OptionSelectedColor
		if disabled {
			cc = in.r.DisabledColor
		}
		ics := size - 5
		in.paintIcon(pc, "check", x+(size-ics)/2, cy, ics, cc)
	}
}

// paintSpinner draws a static loading arc (official loadData spinner).
func (in *CascaderInstance) paintSpinner(pc *rendering.PaintContext, cx, cy float64) {
	col := in.r.PlaceholderColor
	rendering.StrokeArc(pc, cx, cy, 5, 0.35, 5.4, 1.5, col.R, col.G, col.B, col.A)
}

// paintIcon draws a named icon glyph centered vertically at cy, left at x.
func (in *CascaderInstance) paintIcon(pc *rendering.PaintContext, name string, x, cy, edge float64, col theme.Color) {
	paintKitGlyph(pc, name, x, cy, edge, iconPaintTheme(name), col)
}

func (in *CascaderInstance) repaint() {
	if in.trigger != nil {
		in.trigger.MarkNeedsPaint()
	}
	if in.list != nil {
		in.list.MarkNeedsPaint()
	}
}

// Outer returns the render root.
func (in *CascaderInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the trigger edges (cascade columns are out-of-flow via PopupHost).
func (in *CascaderInstance) Size() (float64, float64) {
	return in.width(), in.r.Height
}

// updateProps swaps props and refreshes.
func (in *CascaderInstance) updateProps(p CascaderProps) {
	in.props = p
	if p.ValueSet {
		in.live = append([]string(nil), p.Value...)
		in.active = append([]string(nil), p.Value...)
	}
	if p.MultiValueSet {
		in.multi = cloneMulti(p.MultiValue)
	}
	if p.SearchValueSet {
		in.search = p.SearchValue
	}
	if p.OpenSet {
		in.open = p.Open
	}
	in.r = ResolveCascader(in.ctx.Theme, p)
	in.refresh()
}
