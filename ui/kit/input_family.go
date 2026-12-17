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

// 实现模式（按组件）：InputTextArea=INSTANCE；InputSearch=INSTANCE；InputPassword=INSTANCE；InputOTP=STATE-COMPOSE；InputGroup=STATE-COMPOSE。

// input_family.go — Input 家族子组件：TextArea / Search / Password / OTP / Group
// （复用 Input 外壳 + textinput 内核）。

import (
	"strconv"
	"strings"
)

// InputTextArea builds one Input.TextArea.
// 模式：INSTANCE（State 持 *Instance，Build 返回 renderObjectWidget{ro: inst.Outer()}）.
func InputTextArea(props InputTextAreaProps) Widget { return inputTextAreaWidget{props: props} }

type inputTextAreaWidget struct{ props InputTextAreaProps }

func (w inputTextAreaWidget) CreateState() State { return &inputTextAreaState{props: w.props} }

type inputTextAreaState struct {
	StateBase
	props InputTextAreaProps
	inst  *InputInstance
}

func (s *inputTextAreaState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(inputTextAreaWidget); ok {
		s.props = w.props
	}
}

func (s *inputTextAreaState) Build(ctx BuildContext) Widget {
	p := s.props
	// TextArea 复用 Input 外壳，多行 + 高度由 rows 决定。
	ip := DefaultInputProps()
	ip.Value = p.Value
	ip.ValueSet = p.ValueSet
	ip.DefaultValue = p.DefaultValue
	ip.Placeholder = p.Placeholder
	ip.Disabled = p.Disabled
	ip.Width = p.Width
	ip.ShowCount = p.ShowCount
	ip.MaxLength = p.MaxLength
	ip.AllowClear = p.AllowClear
	ip.OnClear = p.OnClear
	ip.Multiline = true
	ip.OnChange = p.OnChange
	ip.TrackID = p.TrackID
	// ConfigProvider ctx：TextArea 无 size/variant 旋钮，尺寸/外观一律随 ctx；
	// 显式 disabled 仍与 ctx 或。DefaultInputProps 烘焙的 medium 由 ctx 覆盖。
	ip.Size, ip.Variant, ip.VariantSet, ip.Disabled = inputScope(ctx, "", "", false, p.Disabled)
	if s.inst == nil {
		s.inst = BuildInput(ctx.ScopeCtx(), ip)
	} else {
		s.inst.updateProps(ip)
	}
	// 高度：显式 Height 优先；否则 autoSize 按 min/max rows 钳制，再否则 rows × 行高。
	r := s.inst.r
	h := p.Height
	if h <= 0 {
		rows := p.Rows
		if p.AutoSize {
			rows = p.MinRows
			if rows <= 0 {
				rows = 2
			}
			// autoSize 上限 maxRows（内容超出时滚动）。
			if p.MaxRows > 0 && rows > p.MaxRows {
				rows = p.MaxRows
			}
		}
		if rows <= 0 {
			rows = 3
		}
		h = float64(rows)*r.FontSize*ctx.Theme().LineHeight + r.PadBlock*2
	}
	w := p.Width
	if w <= 0 {
		w = 240
	}
	return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
}

func (s *inputTextAreaState) Dispose() { s.inst = nil }

// InputSearch builds one Input.Search.
// 模式：INSTANCE（State 持 *Instance，Build 返回 renderObjectWidget{ro: inst.Outer()}）.
func InputSearch(props InputSearchProps) Widget { return inputSearchWidget{props: props} }

type inputSearchWidget struct{ props InputSearchProps }

func (w inputSearchWidget) CreateState() State { return &inputSearchState{props: w.props} }

type inputSearchState struct {
	StateBase
	props InputSearchProps
	inst  *InputInstance
	// liveSearch mirrors the input text for the enterButton tap/Enter (the
	// declarative Input widget has no instance handle to read).
	liveSearch string
	// spin ticker drives the loading spinner rotation (no-enterButton loading).
	spinTicker *searchSpinTicker
	spinPhase  float64
}

func (s *inputSearchState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(inputSearchWidget); ok {
		s.props = w.props
	}
}

func (s *inputSearchState) Build(ctx BuildContext) Widget {
	p := s.props
	ip := p.InputProps
	ip.Size, ip.Variant, ip.VariantSet, ip.Disabled = inputScope(ctx, ip.Size, ip.Variant, ip.VariantSet, ip.Disabled)
	if ip.TrackID == "" {
		ip.TrackID = p.TrackID
	}
	// enterButton：真附加按钮，走 Space.Compact 拼（输入框 borderless，组外框+拼缝
	// 只一条边；loading 由按钮 spinner 承担）。
	if p.EnterButtonSet {
		s.stopSpin(ctx)
		return s.buildEnterButton(ip)
	}
	// 非 enterButton：单框 + 搜索图标后缀 + 回车搜索（沿用实例路径）。loading 时
	// 后缀换成旋转 spinner（ticker 驱动真实转圈）。
	if p.Loading {
		ip.Spin = true
		ip.Suffix = ""
		// 真转圈仅在有动效时；reduced-motion/静态车道保留静态 spinner（fp 稳定）。
		if ctx.Motion().MotionEnabled() {
			s.startSpin(ctx)
		} else {
			s.stopSpin(ctx)
		}
	} else {
		s.stopSpin(ctx)
		ip.Suffix = "SearchOutlined"
	}
	ip.OnPressEnter = func() {
		if p.OnSearch != nil {
			txt := ""
			if s.inst != nil {
				txt = s.inst.Text()
			}
			p.OnSearch(txt)
		}
	}
	if s.inst == nil {
		s.inst = BuildInput(ctx.ScopeCtx(), ip)
	} else {
		s.inst.updateProps(ip)
	}
	w, h := s.inst.Size()
	return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
}

func (s *inputSearchState) Dispose() {
	if s.spinTicker != nil {
		removeStateTicker(s.Context(), s.spinTicker)
		s.spinTicker = nil
	}
	s.inst = nil
}

// startSpin/stopSpin own the loading spinner rotation ticker.
func (s *inputSearchState) startSpin(ctx BuildContext) {
	if s.spinTicker != nil {
		return
	}
	w := ctx.Window()
	if w == nil {
		return
	}
	s.spinTicker = &searchSpinTicker{st: s}
	w.AddTicker(s.spinTicker)
}

func (s *inputSearchState) stopSpin(ctx BuildContext) {
	if s.spinTicker == nil {
		return
	}
	removeStateTicker(ctx, s.spinTicker)
	s.spinTicker = nil
}

// searchSpinTicker advances the search loading spinner (~0.83s per revolution).
type searchSpinTicker struct{ st *inputSearchState }

func (t *searchSpinTicker) Tick(dt float64) bool {
	s := t.st
	if s == nil || s.inst == nil {
		return false
	}
	s.spinPhase += dt * 1.2
	if s.spinPhase >= 1 {
		s.spinPhase -= float64(int(s.spinPhase))
	}
	s.inst.SetSpinPhase(s.spinPhase)
	return true
}

func (t *searchSpinTicker) WantsFrame() bool { return true }

// InputPassword builds one Input.Password.
// 模式：INSTANCE（State 持 *Instance，Build 返回 renderObjectWidget{ro: inst.Outer()}）.
func InputPassword(props InputPasswordProps) Widget { return inputPasswordWidget{props: props} }

type inputPasswordWidget struct{ props InputPasswordProps }

func (w inputPasswordWidget) CreateState() State { return &inputPasswordState{props: w.props} }

type inputPasswordState struct {
	StateBase
	props InputPasswordProps
	inst  *InputInstance
}

func (s *inputPasswordState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(inputPasswordWidget); ok {
		s.props = w.props
	}
}

func (s *inputPasswordState) Build(ctx BuildContext) Widget {
	p := s.props
	ip := p.InputProps
	ip.Size, ip.Variant, ip.VariantSet, ip.Disabled = inputScope(ctx, ip.Size, ip.Variant, ip.VariantSet, ip.Disabled)
	if ip.TrackID == "" {
		ip.TrackID = p.TrackID
	}
	// 密码：显隐切换后缀（eye / eye-invisible 图标名）。VisibilityToggle 控制是否显示切换图标。
	visible := p.VisibleSet && p.Visible
	if p.VisibilityToggle {
		if visible {
			ip.Suffix = "EyeOutlined"
		} else {
			ip.Suffix = "EyeInvisibleOutlined"
		}
		// 点后缀翻转显隐并回调 onVisibleChange（真消费）。
		ip.OnSuffixTap = func() {
			if p.OnVisibleChange != nil {
				p.OnVisibleChange(!visible)
			}
		}
	}
	if s.inst == nil {
		s.inst = BuildInput(ctx.ScopeCtx(), ip)
	} else {
		s.inst.updateProps(ip)
	}
	w, h := s.inst.Size()
	return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
}

func (s *inputPasswordState) Dispose() { s.inst = nil }

// InputOTP builds one Input.OTP.
// 模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）.
func InputOTP(props InputOTPProps) Widget { return inputOTPWidget{props: props} }

type inputOTPWidget struct{ props InputOTPProps }

func (w inputOTPWidget) CreateState() State { return &inputOTPState{props: w.props} }

type inputOTPState struct {
	StateBase
	props InputOTPProps
	// cells is the live per-cell text (official valueCells): kept across
	// rebuilds so sequential edits and paste distribution share one store.
	cells           []string
	cellsInit       bool
	appliedValue    string
	appliedValueSet bool
	appliedLength   int
}

func (s *inputOTPState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(inputOTPWidget); ok {
		s.props = w.props
	}
}

func (s *inputOTPState) Build(ctx BuildContext) Widget {
	p := s.props
	n := otpLength(p)
	seed := ctx.Theme()
	// ConfigProvider ctx：OTP 有 Size/Variant（无 VariantSet 位），显式值优先，否则随 ctx；
	// 每格方形宽随解析后高度保持一致。
	sz, vr, _, dis := inputScope(ctx, p.Size, p.Variant, p.Variant != "", p.Disabled)
	r := ResolveInput(seed, InputProps{Size: sz, Variant: vr, Disabled: dis})
	initial := p.Value
	if !p.ValueSet {
		initial = p.DefaultValue
	}
	s.syncCells(p, n, initial)
	digits := s.cells
	// mask：每格显示掩码字符（不改原始值）。
	display := func(i int) string {
		if p.Mask && otpCellAt(digits, i) != "" {
			return "•"
		}
		return otpCellAt(digits, i)
	}
	var boxes []Widget
	for i := 0; i < n; i++ {
		ip := DefaultInputProps()
		ip.Size = sz
		ip.Variant = vr
		ip.Disabled = dis
		ip.Width = r.Height // OTP 每格接近方形
		ip.TrackID = p.TrackID + "-" + strconv.Itoa(i)
		ip.Value = display(i)
		ip.ValueSet = true
		idx := i
		ip.OnChange = func(v string) { s.applyOTPInput(idx, v) }
		boxes = append(boxes, Input(ip))
		if i < n-1 {
			if sep := otpSeparator(p, i, r.FontSize); sep != nil {
				boxes = append(boxes, sep)
			}
		}
	}
	return RowSpacing(seed.PaddingXS, boxes...)
}

// syncCells seeds the live store from props, re-seeding on controlled value,
// length, or first build changes; local edits survive same-prop rebuilds.
func (s *inputOTPState) syncCells(p InputOTPProps, n int, initial string) {
	if !s.cellsInit || s.appliedLength != n ||
		(p.ValueSet && (!s.appliedValueSet || s.appliedValue != p.Value)) {
		s.cells = otpCells(p, initial, n)
		s.cellsInit = true
		s.appliedLength = n
	}
	s.appliedValue = p.Value
	s.appliedValueSet = p.ValueSet
}

// applyOTPInput mirrors official patchValue: a multi-char input (paste)
// spreads across the following cells, then the joined value is formatted and
// cropped to length.
func (s *inputOTPState) applyOTPInput(index int, txt string) {
	p := s.props
	n := otpLength(p)
	before := append([]string(nil), s.cells...)
	next := otpPatchCells(p, s.cells, index, txt, n)
	s.cells = next
	s.SetState(func() {})
	if p.OnInput != nil {
		p.OnInput(otpTrimCells(next))
	}
	if otpCellsFull(next, n) && otpCellsChanged(before, next, n) && p.OnChange != nil {
		p.OnChange(strings.Join(next[:n], ""))
	}
}

// otpLength resolves the cell count (official length default 6).
func otpLength(p InputOTPProps) int {
	if p.Length > 0 {
		return p.Length
	}
	return 6
}

// otpCells formats and rune-crops an initial value into n cells.
func otpCells(p InputOTPProps, value string, n int) []string {
	runes := []rune(otpFormat(p, value))
	cells := make([]string, n)
	for i := 0; i < n && i < len(runes); i++ {
		cells[i] = string(runes[i])
	}
	return cells
}

// otpPatchCells reproduces official patchValue: fill through index, append
// multi-char input, crop to length, trim trailing blanks, then apply the
// formatter over the space-padded joined value.
func otpPatchCells(p InputOTPProps, cells []string, index int, txt string, n int) []string {
	next := make([]string, n)
	copy(next, cells)
	runes := []rune(txt)
	if len(runes) <= 1 {
		if index < n {
			next[index] = txt
		}
	} else {
		head := append([]string(nil), next[:index]...)
		for _, r := range runes {
			head = append(head, string(r))
		}
		next = head
	}
	if len(next) > n {
		next = next[:n]
	}
	next = otpTrimCells(next)
	joined := make([]rune, 0, len(next))
	for _, c := range next {
		if c == "" {
			joined = append(joined, ' ')
			continue
		}
		joined = append(joined, []rune(c)...)
	}
	formatted := []rune(otpFormat(p, string(joined)))
	out := make([]string, 0, len(formatted))
	for i, c := range formatted {
		if c == ' ' && (i >= len(next) || next[i] == "") {
			if i < len(next) {
				out = append(out, next[i])
			} else {
				out = append(out, "")
			}
			continue
		}
		out = append(out, string(c))
	}
	if len(out) > n {
		out = out[:n]
	}
	return out
}

func otpCellAt(cells []string, i int) string {
	if i < 0 || i >= len(cells) {
		return ""
	}
	return cells[i]
}

func otpTrimCells(cells []string) []string {
	for len(cells) > 0 && cells[len(cells)-1] == "" {
		cells = cells[:len(cells)-1]
	}
	return cells
}

func otpCellsFull(cells []string, n int) bool {
	if len(cells) < n {
		return false
	}
	for i := 0; i < n; i++ {
		if cells[i] == "" {
			return false
		}
	}
	return true
}

func otpCellsChanged(before, after []string, n int) bool {
	for i := 0; i < n; i++ {
		if otpCellAt(before, i) != otpCellAt(after, i) {
			return true
		}
	}
	return false
}

// otpSeparator resolves the separator node after cell index (official
// ReactNode/function: function wins, then static Widget, then text).
func otpSeparator(p InputOTPProps, index int, fontSize float64) Widget {
	if p.SeparatorRender != nil {
		return p.SeparatorRender(index)
	}
	if p.SeparatorWidget != nil {
		return p.SeparatorWidget
	}
	if p.Separator != "" {
		return Text(p.Separator, TextSize(fontSize))
	}
	return nil
}

// otpFormat applies the official OTP formatter (identity when unset).
func otpFormat(p InputOTPProps, s string) string {
	if p.Formatter != nil {
		return p.Formatter(s)
	}
	return s
}

// InputGroup builds one Input.Group (legacy; Space.Compact 语义).
// 模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）.
func InputGroup(props InputGroupProps) Widget { return inputGroupWidget{props: props} }

type inputGroupWidget struct{ props InputGroupProps }

func (w inputGroupWidget) CreateState() State { return &inputGroupState{props: w.props} }

type inputGroupState struct {
	StateBase
	props InputGroupProps
}

func (s *inputGroupState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(inputGroupWidget); ok {
		s.props = w.props
	}
}

func (s *inputGroupState) Build(ctx BuildContext) Widget {
	p := s.props
	if p.Compact {
		return RowSpacing(0, p.Children...)
	}
	return RowSpacing(ctx.Theme().PaddingXS, p.Children...)
}

// buildEnterButton composes the Search input + a real attached button via
// Space.Compact: the input is borderless (the compact frame is the only border),
// the seam between input and button is a single shared edge. Loading rides the
// button's spinner.
func (s *inputSearchState) buildEnterButton(ip InputProps) Widget {
	ip.Variant = InputVariantBorderless
	ip.VariantSet = true
	ip.Suffix = ""
	if ip.Width <= 0 {
		ip.Width = 240
	}
	s.liveSearch = ""
	origChange := ip.OnChange
	ip.OnChange = func(v string) {
		s.liveSearch = v
		if origChange != nil {
			origChange(v)
		}
	}
	ip.OnPressEnter = func() {
		if s.props.OnSearch != nil {
			s.props.OnSearch(s.liveSearch)
		}
	}
	bp := ButtonProps{
		Color: "primary", Variant: "solid", Title: s.props.EnterButton,
		Size: enterButtonSize(ip.Size), Loading: s.props.Loading, Disabled: ip.Disabled,
	}
	if s.props.EnterButton == "" {
		bp.Icon = "SearchOutlined" // bool 形态=图标按钮
	}
	bp.OnTap = func() {
		if s.props.OnSearch != nil {
			s.props.OnSearch(s.liveSearch)
		}
	}
	return SpaceCompact(DefaultSpaceCompactProps(), Input(ip), Button(bp))
}

// enterButtonSize maps the input size tier to the button size tier.
func enterButtonSize(sz InputSize) string {
	switch sz {
	case InputSizeLarge:
		return "large"
	case InputSizeSmall:
		return "small"
	default:
		return "middle"
	}
}
