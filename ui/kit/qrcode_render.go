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

// qrcode_render.go — QRCode 实例模式（Button/Switch 同款：base paint 面读活态，
// 矩阵/边框/圆角/icon excavate 全在 paint 闭包里算——状态切换只 MarkNeedsPaint
// 零重建；cover 层由声明式 widget 用 Stack 叠加，statusRender 天然可组合；
// loading 转圈走 host ticker 推 spin 角）。

import (
	"github.com/energye/gpui/render"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// Painting stays in prim when F0-2 lands; this file only computes rects.
const (
	// QRCodeDefaultSize is the outer edge (160).
	QRCodeDefaultSize = 160.0
	// QRCodePad is the bordered inner padding (paddingSM = 12).
	QRCodePad = 12.0
	// QRCodeRadius is the outer corner radius (borderRadiusLG = 8,
	// not the generic radius 6).
	QRCodeRadius = 8.0
	// QRCodeLineWidth is the border width (1).
	QRCodeLineWidth = 1.0
	// QRCodeDefaultIcon is the default center icon edge (40).
	QRCodeDefaultIcon = 40.0
)

// QRCodeRect is one QR part rect in logical pixels.
type QRCodeRect struct {
	X, Y, W, H float64
}

// QRCodeLayout carries the outer/content/icon rects.
type QRCodeLayout struct {
	Outer   QRCodeRect
	Content QRCodeRect
	Icon    QRCodeRect
	HasIcon bool
	Pad     float64
	Radius  float64
}

// ResolveQRCodePadding returns 12 bordered else 0 (borderless；默认主题值).
func ResolveQRCodePadding(bordered bool) float64 {
	if bordered {
		return QRCodePad
	}
	return 0
}

// ComputeQRCodeLayout returns outer/content/icon rects for an edge.
// pad = bordered inner padding（官方 paddingSM：default 12 / compact 8）；
// Icon is centered in content; empty icon source hides it.
func ComputeQRCodeLayout(edge, pad float64, bordered bool, iconW, iconH float64, hasIcon bool) QRCodeLayout {
	if edge <= 0 {
		edge = QRCodeDefaultSize
	}
	radius := QRCodeRadius
	border := 0.0
	if !bordered {
		radius = 0
	} else {
		border = 1.0 // 官方 border-box：1px 边框占内，content = edge-2·pad-2·border（160→134）
	}
	content := QRCodeRect{X: pad + border, Y: pad + border, W: edge - pad*2 - border*2, H: edge - pad*2 - border*2}
	var icon QRCodeRect
	if hasIcon && iconW > 0 && iconH > 0 {
		if iconW > content.W {
			iconW = content.W
		}
		if iconH > content.H {
			iconH = content.H
		}
		icon = QRCodeRect{
			X: content.X + (content.W-iconW)/2,
			Y: content.Y + (content.H-iconH)/2,
			W: iconW,
			H: iconH,
		}
	}
	return QRCodeLayout{
		Outer:   QRCodeRect{X: 0, Y: 0, W: edge, H: edge},
		Content: content,
		Icon:    icon,
		HasIcon: hasIcon && iconW > 0 && iconH > 0,
		Pad:     pad,
		Radius:  radius,
	}
}

// QRCodeModuleSize returns the module edge for a matrix with margin.
func QRCodeModuleSize(contentEdge float64, modules, margin int) float64 {
	total := modules + margin*2
	if total <= 0 || contentEdge <= 0 {
		return 0
	}
	return contentEdge / float64(total)
}

// QRCodeModuleXY returns the top-left of module (r, c) with margin.
func QRCodeModuleXY(contentX, contentY, module float64, r, c, margin int) (x, y float64) {
	return contentX + (float64(c+margin))*module, contentY + (float64(r+margin))*module
}

// QRCodePaddedSize returns the padded matrix edge (modules + 2*margin).
func QRCodePaddedSize(modules, margin int) int {
	if margin < 0 {
		margin = 0
	}
	return modules + margin*2
}

// ExcavateQRCodeIcon clears the modules overlapped by the center icon.
// iconX/Y/W/H are content-relative logical pixels; module is the module
// edge from QRCodeModuleSize. Returns a copy; the input matrix is kept.
// Draw layers call this before rasterizing so the icon sits on white.
func ExcavateQRCodeIcon(matrix [][]bool, iconX, iconY, iconW, iconH, module float64) [][]bool {
	out := make([][]bool, len(matrix))
	for i, row := range matrix {
		out[i] = append([]bool(nil), row...)
	}
	if module <= 0 || iconW <= 0 || iconH <= 0 || len(matrix) == 0 {
		return out
	}
	n := len(matrix)
	c0 := int(iconX / module)
	r0 := int(iconY / module)
	c1 := int((iconX + iconW - 1) / module)
	r1 := int((iconY + iconH - 1) / module)
	if c0 < 0 {
		c0 = 0
	}
	if r0 < 0 {
		r0 = 0
	}
	if c1 >= n {
		c1 = n - 1
	}
	if r1 >= n {
		r1 = n - 1
	}
	for r := r0; r <= r1; r++ {
		for c := c0; c <= c1; c++ {
			out[r][c] = false
		}
	}
	return out
}

// ------------------------------------------------------------------ instance

// QRCodeInstance owns one mounted QRCode render tree（声明式包装下挂在
// qrcodeState）。实例只产 base paint 面（根框+矩阵+icon）+ 查询；cover 层由
// widget 层用 Stack 叠加（statusRender 天然可组合）。
type QRCodeInstance struct {
	props QRCodeProps
	ctx   ScopeCtx
	r     QRCodeResolved
	gen   QRCodeGenerateConfig

	values    []string
	matrix    [][]bool
	used      QRErrorLevel
	encodeErr error
	status    QRCodeStatus
	spin      float64 // loading 转圈角（度）

	iconBuf *render.ImageBuf

	base  *rendering.RenderBox // base paint 面（根框+矩阵+icon）
	outer rendering.RenderObject
}

// BuildQRCodeTree constructs one QRCode render subtree (declarative wrapper
// calls this once; the instance owns a stable base paint face).
func BuildQRCodeTree(ctx ScopeCtx, p QRCodeProps) *QRCodeInstance {
	c := ctx.Normalize()
	in := &QRCodeInstance{props: p, ctx: c, gen: DefaultQRCodeGenerateConfig()}
	in.r = ResolveQRCodeStyled(c.Theme, p)
	in.status = p.Status
	if in.status == "" {
		in.status = QRCodeStatusActive
	}
	in.iconBuf = p.IconBuf
	in.reencode()
	in.refresh()
	return in
}

// reencode re-encodes the matrix from current props.
func (in *QRCodeInstance) reencode() {
	in.values = ResolveQRCodeValues(in.props)
	in.matrix = nil
	in.encodeErr = nil
	in.used = in.props.ErrorLevel
	if in.used == "" {
		in.used = QRErrorLevelM
	}
	if len(in.values) == 0 {
		return
	}
	boost := true
	if in.props.BoostLevelSet {
		boost = in.props.BoostLevel
	}
	m, used, err := EncodeQRCodeValue(in.gen, in.values[0], in.used, boost)
	in.matrix, in.used, in.encodeErr = m, used, err
}

// edge returns the outer edge (size).
func (in *QRCodeInstance) edge() float64 { return ResolveQRCodeSize(in.props) }

// layout returns the resolved layout for the current props.
func (in *QRCodeInstance) layout() QRCodeLayout {
	iw, ih := ResolveQRCodeIconSize(in.props)
	hasIcon := in.hasIcon()
	return ComputeQRCodeLayout(in.edge(), QRCodePadSize(in.ctx.Theme, in.bordered()), in.bordered(), iw, ih, hasIcon)
}

func (in *QRCodeInstance) bordered() bool { return in.props.Bordered }

// hasIcon reports whether a center icon is configured (内存缓冲优先；官方
// icon 为图片地址，桌面禁图资产——窗内用 IconBuf 程序生成，字符串 src 仍算
// 配置了 icon，占位可见）。
func (in *QRCodeInstance) hasIcon() bool { return in.iconBuf != nil || in.props.Icon != "" }

// Status reports the live cover state.
func (in *QRCodeInstance) Status() QRCodeStatus {
	if in == nil {
		return QRCodeStatusActive
	}
	return in.status
}

// SetStatus flips the cover state (host-driven; the widget layer re-stacks).
func (in *QRCodeInstance) SetStatus(s QRCodeStatus) {
	if in == nil {
		return
	}
	in.status = s
}

// Modules reports the matrix edge (0 when empty). Always >= 21 live.
func (in *QRCodeInstance) Modules() int { return len(in.matrix) }

// Matrix returns a snapshot copy of the first-value matrix.
func (in *QRCodeInstance) Matrix() [][]bool {
	if len(in.matrix) == 0 {
		return nil
	}
	out := make([][]bool, len(in.matrix))
	for i, row := range in.matrix {
		out[i] = append([]bool(nil), row...)
	}
	return out
}

// UsedLevel reports the effective error level after boost.
func (in *QRCodeInstance) UsedLevel() QRErrorLevel { return in.used }

// HasCover reports whether a cover overlays the matrix.
func (in *QRCodeInstance) HasCover() bool { return in.status != QRCodeStatusActive }

// HasIcon reports whether a center icon is configured.
func (in *QRCodeInstance) HasIcon() bool { return in.hasIcon() }

// SpinAngle reports the loading spinner angle in degrees.
func (in *QRCodeInstance) SpinAngle() float64 { return in.spin }

// Tick advances the loading spinner (host drives the clock).
func (in *QRCodeInstance) Tick(dt float64) {
	if in == nil || dt <= 0 {
		return
	}
	in.spin += dt * 360
	for in.spin >= 360 {
		in.spin -= 360
	}
	if in.base != nil {
		in.base.MarkNeedsPaint()
	}
}

// RenderType reports the declared render backend label (canvas|svg). 桌面两端
// 同画模块矩阵，type 仅作语义/导出标签（qr-code.md §6.7）；宿主导出按此选
// PNG/SVG 序列化路径。消费 Type/TypeSet 字段。
func (in *QRCodeInstance) RenderType() QRCodeType {
	if in == nil {
		return QRCodeTypeCanvas
	}
	if in.props.TypeSet && in.props.Type != "" {
		return in.props.Type
	}
	if in.props.Type != "" {
		return in.props.Type
	}
	return QRCodeTypeCanvas
}

// Size reports the outer edge.
func (in *QRCodeInstance) Size() (float64, float64) {
	e := in.edge()
	return e, e
}

// Outer returns the base render root (chrome + modules + icon).
func (in *QRCodeInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// refresh rebuilds the base paint face（根链身份稳定，只内容重建）.
func (in *QRCodeInstance) refresh() {
	in.r = ResolveQRCodeStyled(in.ctx.Theme, in.props)
	e := in.edge()
	in.base = prim.NewCustomPaint(e, e, in.paintBase, true, nil)
	in.base.SetDebugName("qrcode-base-" + in.props.TrackID)

	outer := rendering.RenderObject(in.base)
	in.outer = outer
}

// paintBase draws the root chrome + modules + icon per live state.
func (in *QRCodeInstance) paintBase(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	lay := in.layout()
	edge := lay.Outer.W
	radius := lay.Radius

	// 根底（colorWhite / bgColor）。
	if r.RootBg.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, edge, edge, radius, r.RootBg.R, r.RootBg.G, r.RootBg.B, r.RootBg.A)
	}
	// 边框（colorSplit 1px；borderless 透明）。
	if in.bordered() && r.Border.A > 0 {
		rendering.StrokeRectBorder(pc, 0, 0, edge, edge, radius, QRCodeLineWidth,
			r.Border.R, r.Border.G, r.Border.B, r.Border.A)
	}

	// 矩阵（前景色 modules；背景透明，露出根底）。
	in.paintModules(pc, lay)

	// 中心 icon（excavate 后贴图；无内存缓冲时画占位框——禁图资产）。
	if lay.HasIcon {
		if in.iconBuf != nil {
			rendering.DrawImageBuf(pc, in.iconBuf, lay.Icon.X, lay.Icon.Y, lay.Icon.W, lay.Icon.H)
		} else {
			// 占位（icon src 已配置但无缓冲）：浅色底 + 边框，标明 icon 区。
			rendering.FillRect(pc, lay.Icon.X, lay.Icon.Y, lay.Icon.W, lay.Icon.H,
				r.RootBg.R, r.RootBg.G, r.RootBg.B, 1)
			rendering.StrokeRectBorder(pc, lay.Icon.X, lay.Icon.Y, lay.Icon.W, lay.Icon.H, 0, 1,
				r.Border.R, r.Border.G, r.Border.B, r.Border.A)
		}
	}
}

// paintModules draws the QR modules into the content box with margin quiet zone.
func (in *QRCodeInstance) paintModules(pc *rendering.PaintContext, lay QRCodeLayout) {
	n := len(in.matrix)
	if n == 0 {
		return
	}
	margin := in.props.MarginSize
	if margin < 0 {
		margin = 0
	}
	mod := QRCodeModuleSize(lay.Content.W, n, margin)
	if mod <= 0 {
		return
	}
	fg := in.r.Module
	// excavate icon area from the modules so the icon sits on root bg.
	matrix := in.matrix
	if lay.HasIcon && in.iconBuf != nil {
		matrix = ExcavateQRCodeIcon(matrix,
			lay.Icon.X-lay.Content.X, lay.Icon.Y-lay.Content.Y, lay.Icon.W, lay.Icon.H, mod)
	}
	for rr := 0; rr < n; rr++ {
		for cc := 0; cc < n; cc++ {
			if !matrix[rr][cc] {
				continue
			}
			x, y := QRCodeModuleXY(lay.Content.X, lay.Content.Y, mod, rr, cc, margin)
			rendering.FillRect(pc, x, y, mod, mod, fg.R, fg.G, fg.B, fg.A)
		}
	}
}

// updateProps swaps props and refreshes (re-encode only when inputs change).
func (in *QRCodeInstance) updateProps(p QRCodeProps) {
	changed := !sameQRCodeEncodeInput(in.props, p)
	in.props = p
	in.r = ResolveQRCodeStyled(in.ctx.Theme, p)
	in.iconBuf = p.IconBuf
	if changed {
		in.reencode()
	}
	in.status = p.Status
	if in.status == "" {
		in.status = QRCodeStatusActive
	}
	in.refresh()
}

// sameQRCodeEncodeInput reports whether two prop sets encode identically.
func sameQRCodeEncodeInput(a, b QRCodeProps) bool {
	if a.ErrorLevel != b.ErrorLevel || a.BoostLevel != b.BoostLevel ||
		a.BoostLevelSet != b.BoostLevelSet || a.ValuesSet != b.ValuesSet ||
		a.Value != b.Value || len(a.Values) != len(b.Values) {
		return false
	}
	for i := range a.Values {
		if a.Values[i] != b.Values[i] {
			return false
		}
	}
	return true
}

// Update swaps props and refreshes the render tree (G7 能力窗/宿主查询门面;
// 声明式组件走 qrcodeState.Build 的 updateProps 路径，语义一致）。
func (in *QRCodeInstance) Update(ctx ScopeCtx, next QRCodeProps) {
	if in == nil {
		return
	}
	in.ctx = ctx.Normalize()
	in.updateProps(next)
}

// Values returns the resolved encode inputs.
func (in *QRCodeInstance) Values() []string {
	if in == nil {
		return nil
	}
	return append([]string(nil), in.values...)
}

// Generate returns the bound encode implementation.
func (in *QRCodeInstance) Generate() QRCodeGenerateConfig {
	if in == nil {
		return DefaultQRCodeGenerateConfig()
	}
	return in.gen
}

// CoverText renders the default cover copy for the current status
// (能力查询门面；声明式组件在 widget 层直接组合文案）。
func (in *QRCodeInstance) CoverText() string {
	if in == nil {
		return ""
	}
	locale := in.ctx.Locale
	if locale == "" {
		locale = "en-US"
	}
	expired, refresh, scanned := ResolveQRCodeLocale(locale)
	switch in.status {
	case QRCodeStatusExpired:
		if in.props.OnRefresh != nil {
			return expired + " " + refresh
		}
		return expired
	case QRCodeStatusScanned:
		return scanned
	default:
		return ""
	}
}

// ClickRefresh fires onRefresh exactly once per call (expired only).
func (in *QRCodeInstance) ClickRefresh() bool {
	if in == nil || in.status != QRCodeStatusExpired {
		return false
	}
	if in.props.OnRefresh == nil {
		return false
	}
	in.props.OnRefresh()
	return true
}

// SetOnRefresh registers the expired-refresh callback (能力门面).
func (in *QRCodeInstance) SetOnRefresh(fn func()) {
	if in == nil {
		return
	}
	in.props.OnRefresh = fn
}

// HolderContent renders static-call holder copy through Ctx.
func (in *QRCodeInstance) HolderContent() string {
	if in == nil {
		return ""
	}
	if in.ctx.HolderRender == nil {
		return "qrcode holder"
	}
	return in.ctx.HolderRender("qrcode")
}

