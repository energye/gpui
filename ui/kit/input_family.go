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

// input_family.go — Input 家族子组件：TextArea / Search / Password / OTP / Group
// （声明式 Widget，复用 Input 外壳 + textinput 内核）。

// InputTextArea builds one Input.TextArea.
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
		if ctx.ScopeCtx().Motion.MotionEnabled() {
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
		if c := s.Context(); c != nil && c.Window() != nil {
			c.Window().RemoveTicker(s.spinTicker)
		}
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
	if w := ctx.Window(); w != nil {
		w.RemoveTicker(s.spinTicker)
	}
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
func InputOTP(props InputOTPProps) Widget { return inputOTPWidget{props: props} }

type inputOTPWidget struct{ props InputOTPProps }

func (w inputOTPWidget) CreateState() State { return &inputOTPState{props: w.props} }

type inputOTPState struct {
	StateBase
	props InputOTPProps
}

func (s *inputOTPState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(inputOTPWidget); ok {
		s.props = w.props
	}
}

func (s *inputOTPState) Build(ctx BuildContext) Widget {
	p := s.props
	n := p.Length
	if n <= 0 {
		n = 6
	}
	seed := ctx.Theme()
	// ConfigProvider ctx：OTP 有 Size/Variant（无 VariantSet 位），显式值优先，否则随 ctx；
	// 每格方形宽随解析后高度保持一致。
	sz, vr, _, dis := inputScope(ctx, p.Size, p.Variant, p.Variant != "", p.Disabled)
	r := ResolveInput(seed, InputProps{Size: sz, Variant: vr, Disabled: dis})
	// 每格一个单字符 Input；separator 在指定索引后插分隔文本。
	digits := make([]string, n)
	initial := p.Value
	if !p.ValueSet {
		initial = p.DefaultValue
	}
	initial = otpFormat(p, initial)
	for i := 0; i < n && i < len(initial); i++ {
		digits[i] = string(initial[i])
	}
	// mask：每格显示掩码字符（不改原始值）。
	display := func(i int) string {
		if p.Mask && digits[i] != "" {
			return "•"
		}
		return digits[i]
	}
	var boxes []Widget
	for i := 0; i < n; i++ {
		ip := DefaultInputProps()
		ip.Size = sz
		ip.Variant = vr
		ip.Disabled = dis
		ip.Width = r.Height // OTP 每格接近方形
		ip.TrackID = p.TrackID + "-" + itoaInt(i)
		ip.Value = display(i)
		ip.ValueSet = true
		idx := i
		ip.OnChange = func(v string) {
			if len([]rune(v)) > 1 {
				v = string([]rune(v)[:1])
			}
			v = otpFormat(p, v)
			digits[idx] = v
			if p.OnInput != nil {
				p.OnInput(append([]string(nil), digits...))
			}
			// 满格触发 onChange（官方语义）。
			full := ""
			for _, d := range digits {
				full += d
			}
			full = otpFormat(p, full)
			if len([]rune(full)) == n && p.OnChange != nil {
				p.OnChange(full)
			}
		}
		boxes = append(boxes, Input(ip))
		if p.Separator != "" && i < n-1 && (i+1)%3 == 0 {
			boxes = append(boxes, Text(p.Separator, TextSize(r.FontSize)))
		}
	}
	return RowSpacing(seed.PaddingXS, boxes...)
}

// otpFormat applies the official OTP formatter (identity when unset).
func otpFormat(p InputOTPProps, s string) string {
	if p.Formatter != nil {
		return p.Formatter(s)
	}
	return s
}

// InputGroup builds one Input.Group (legacy; Space.Compact 语义).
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

func itoaInt(i int) string {
	if i == 0 {
		return "0"
	}
	neg := i < 0
	if neg {
		i = -i
	}
	var b []byte
	for i > 0 {
		b = append([]byte{byte('0' + i%10)}, b...)
		i /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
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
	return SpaceCompact(Input(ip), Button(bp))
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
