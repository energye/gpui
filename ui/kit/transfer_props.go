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

// transfer_props.go — Transfer 配置面（官方 TransferProps + TransferItem +
// 渲染 props 的类型化面）。

// TransferItem is one transfer record（官方 TransferItem/RecordType）.
type TransferItem struct {
	Key         string
	Title       string
	Description string
	Disabled    bool
	Data        any
	// Children 树形数据（tree-transfer；面板渲染由 PanelRender 决定）.
	Children []TransferItem
}

// TransferLocale carries官方 locale 文案（默认 zh）.
type TransferLocale struct {
	ItemUnit          string
	ItemsUnit         string
	SearchPlaceholder string
	NotFoundContent   string
}

// TransferPanelState is handed to PanelRender（官方 children render props）.
type TransferPanelState struct {
	Direction       string // left | right
	Items           []TransferItem
	Selected        []string
	Disabled        bool
	OnItemSelect    func(key string, selected bool)
	OnItemSelectAll func(keys []string, selected bool)
}

// TransferProps configures one antd Transfer.
type TransferProps struct {
	DataSource []TransferItem
	// TargetKeys 受控右侧键（Set=true 时受控）.
	TargetKeys        []string
	TargetKeysSet     bool
	DefaultTargetKeys []string
	// SelectedKeys 受控选中键（两侧合并集合）.
	SelectedKeys    []string
	SelectedKeysSet bool
	// Actions 操作按钮文案（默认 [">","<"]）.
	Actions []string
	// Operations is the deprecated alias for Actions（官方 operations）.
	Operations []string
	Disabled   bool
	// Titles 两栏标题（默认空）.
	Titles [2]string
	// ShowSearch 搜索框；SearchPlaceholder 自定义占位.
	ShowSearch        bool
	SearchPlaceholder string
	// FilterOption 自定义筛选（direction=left|right）.
	FilterOption func(input string, item TransferItem, direction string) bool
	// Render 行内容（默认 Title）.
	Render func(item TransferItem) Widget
	// PanelRender 自定义面板（官方 children render props；Table/Tree 组合）.
	PanelRender func(state TransferPanelState) Widget
	// ShowSelectAll 顶部全选（默认 true）.
	ShowSelectAll *bool
	// SelectAllLabels 自定义全选标题文案（左/右；空=默认文案）.
	SelectAllLabels [2]string
	// SelectionsIcon 自定义全选下拉图标（官方 selectionsIcon）.
	SelectionsIcon Widget
	// OneWay 单向样式（仅左→右）.
	OneWay bool
	// Status error | warning（面板边框语义色）.
	Status string
	// Pagination 分页面板（列表宽 listWidthLG）.
	Pagination      bool
	PageSize        int
	ShowSizeChanger bool
	// Footer 面板底部自定义（direction=left|right）.
	Footer func(direction string) Widget
	// Width/Height 整体显式尺寸（PanelRender 自定义面板必需；默认列表宽）.
	Width, Height float64
	// Locale 文案覆盖.
	Locale TransferLocale
	// OnChange/OnSelectChange/OnSearch 回调.
	OnChange       func(nextTargetKeys []string, direction string, moveKeys []string)
	OnSelectChange func(leftSelected, rightSelected []string)
	OnSearch       func(direction, value string)
	// OnScroll fires when one panel list scrolls（official onScroll；offset 为
	// 逻辑像素滚动偏移）.
	OnScroll func(direction string, offset float64)
	// Controller 事实面.
	Controller *TransferController
	TrackID    string
}

// DefaultTransferProps returns antd 6.5.1 aligned defaults.
func DefaultTransferProps() TransferProps {
	// 官方 index.tsx `mergedActions = actions || operations || []`：未指定时为空 →
	// 操作钮渲染箭头图标（icon-only 24×24），非 ">" 文本。
	return TransferProps{ShowSelectAll: boolTrue(), PageSize: 10}
}

func boolTrue() *bool { v := true; return &v }

// TransferActions resolves Actions with the deprecated operations alias.
func TransferActions(p TransferProps) []string {
	if len(p.Actions) > 0 {
		return p.Actions
	}
	return p.Operations
}

// TransferShowSelectAll resolves showSelectAll（default true）.
func TransferShowSelectAll(p TransferProps) bool {
	return p.ShowSelectAll == nil || *p.ShowSelectAll
}

// TransferLocaleResolved merges locale defaults: explicit Locale fields win,
// else the locale table (Transfer.*) for the given language tag.
func TransferLocaleResolved(p TransferProps, lang string) TransferLocale {
	l := p.Locale
	if l.ItemUnit == "" {
		l.ItemUnit = LocaleText(lang, "Transfer.itemUnit")
	}
	if l.ItemsUnit == "" {
		l.ItemsUnit = LocaleText(lang, "Transfer.itemsUnit")
	}
	if l.SearchPlaceholder == "" {
		l.SearchPlaceholder = LocaleText(lang, "Transfer.searchPlaceholder")
	}
	if l.NotFoundContent == "" {
		l.NotFoundContent = LocaleText(lang, "Transfer.notFoundContent")
	}
	return l
}

// TransferController exposes read state + control verbs for facts/demos.
type TransferController struct{ state *transferState }

// TargetKeys returns the current right side keys.
func (c *TransferController) TargetKeys() []string {
	if c == nil || c.state == nil {
		return nil
	}
	return c.state.targetKeys()
}

// SelectedKeys returns the combined selection.
func (c *TransferController) SelectedKeys() []string {
	if c == nil || c.state == nil {
		return nil
	}
	return c.state.allSelected()
}

// MoveCount returns how many move actions ran.
func (c *TransferController) MoveCount() int {
	if c == nil || c.state == nil {
		return 0
	}
	return c.state.moveCount
}

// LastDirection returns the last move direction.
func (c *TransferController) LastDirection() string {
	if c == nil || c.state == nil {
		return ""
	}
	return c.state.lastDir
}

// LeftCount / RightCount report side item counts（target membership）.
func (c *TransferController) LeftCount() int {
	if c == nil || c.state == nil {
		return 0
	}
	s := map[string]bool{}
	for _, k := range c.state.targetKeys() {
		s[k] = true
	}
	n := 0
	for _, it := range c.state.props.DataSource {
		if !s[it.Key] {
			n++
		}
	}
	return n
}

func (c *TransferController) RightCount() int { return len(c.TargetKeys()) }

// SearchValue returns the panel search text.
func (c *TransferController) SearchValue(dir string) string {
	if c == nil || c.state == nil {
		return ""
	}
	if dir == "right" {
		return c.state.rightSearch
	}
	return c.state.leftSearch
}

// MountedRows reports mounted virtual rows of one panel.
func (c *TransferController) MountedRows(dir string) int {
	if c == nil || c.state == nil {
		return 0
	}
	win := c.state.leftWin
	items := c.state.visibleItems(dir)
	if dir == "right" {
		win = c.state.rightWin
	}
	if win == nil {
		return len(items)
	}
	return win.Mounted(len(items))
}
