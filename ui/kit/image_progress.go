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

// image_progress.go — 官方 Image「水彩墨水」渐进加载占位动画
// （placeholder={{progress:true|{percent,render}}}）。墨水层 150% 画布、
// 5 个径向渐变墨团按 inkFlow1/2/3 循环（3s 基频、负延迟错相），外层
// blur 近似官方 blur(35–45px)；进度轨为 6px 渐变条 + 3s 流光。

import (
	"math"
	"strconv"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

type imageInkBlob struct {
	Cx, Cy       float64 // center fractions of the 150% ink box
	Rx, Ry       float64 // ellipse radii fractions of the 150% ink box
	Color        theme.Color
	Duration     float64 // seconds
	Delay        float64 // negative-style phase offset in seconds
	StartScale   float64
	MidScale     float64
	StartAlpha   float64
	MidAlpha     float64
	MidTx, MidTy float64 // mid transform percentages of the ink box
	Flow         int     // 1/2/3 selects start transform defaults
}

type imageProgressWidget struct {
	Props   ImageProgressConfig
	W, H    float64
	TrackID string
}

func (w imageProgressWidget) CreateState() State { return &imageProgressState{props: w} }

type imageProgressState struct {
	StateBase
	props   imageProgressWidget
	scope   ScopeCtx
	seed    theme.Tokens
	ink     *rendering.RenderBox
	content *rendering.RenderBox
	motion  bool
	elapsed float64
	ticker  *kitMotionTicker
}

func inkRGBA(r, g, b, a float64) theme.Color {
	return theme.Color{R: r / 255, G: g / 255, B: b / 255, A: a}
}

func (s *imageProgressState) motionOn() bool {
	m := s.scope.Motion
	return m.MotionEnabled() && !m.ReducedMotion
}

func (s *imageProgressState) Build(ctx BuildContext) Widget {
	s.scope = ctx.ScopeCtx()
	s.seed = s.scope.Theme
	s.motion = s.motionOn()
	w, h := s.props.W, s.props.H
	if w <= 0 {
		w = 200
	}
	if h <= 0 {
		h = 200
	}
	if s.ink == nil {
		s.ink = prim.NewCustomPaint(w, h, s.paintInk, true, nil)
		s.ink.SetDebugName("image-progress-ink-" + s.props.TrackID)
	}
	if s.content == nil {
		s.content = prim.NewCustomPaint(w, h, s.paintContent, true, nil)
		s.content.SetDebugName("image-progress-content-" + s.props.TrackID)
	}
	syncKitMotionTicker(ctx, &s.ticker, s.motion, s.advance)
	filter := rendering.NewRenderImageFilter(40, s.ink)
	stack := prim.NewStackBox([]prim.StackChild{
		{Child: filter},
		{Child: s.content},
	})
	return renderObjectWidget{ro: stack}
}

func (s *imageProgressState) advance(dt float64) bool {
	if !s.motion {
		return false
	}
	s.elapsed += dt
	if s.ink != nil {
		s.ink.MarkNeedsPaint()
	}
	if s.content != nil {
		s.content.MarkNeedsPaint()
	}
	return true
}

func (s *imageProgressState) Dispose() {
	if s.ticker != nil {
		removeStateTicker(s.Context(), s.ticker)
		s.ticker = nil
	}
	s.ink, s.content = nil, nil
}

// imageInkBlobs returns the five official ink layers.
func imageInkBlobs() []imageInkBlob {
	return []imageInkBlob{
		{Cx: 0.25, Cy: 0.30, Rx: 0.65, Ry: 0.55, Color: inkRGBA(100, 180, 255, 0.98),
			Duration: 3, Delay: 0, StartScale: 1, MidScale: 1.25, StartAlpha: 0.8, MidAlpha: 0.5, MidTx: 0.15, MidTy: -0.20, Flow: 1},
		{Cx: 0.75, Cy: 0.45, Rx: 0.60, Ry: 0.65, Color: inkRGBA(180, 140, 255, 0.95),
			Duration: 5, Delay: -1, StartScale: 1.1, MidScale: 0.85, StartAlpha: 0.7, MidAlpha: 0.9, MidTx: -0.18, MidTy: 0.15, Flow: 2},
		{Cx: 0.50, Cy: 0.70, Rx: 0.55, Ry: 0.50, Color: inkRGBA(100, 220, 220, 0.90),
			Duration: 3.5, Delay: -2, StartScale: 0.85, MidScale: 1.15, StartAlpha: 0.65, MidAlpha: 0.8, MidTx: 0.08, MidTy: 0.10, Flow: 3},
		{Cx: 0.60, Cy: 0.20, Rx: 0.45, Ry: 0.40, Color: inkRGBA(255, 150, 200, 0.88),
			Duration: 4.5, Delay: -3, StartScale: 0.85, MidScale: 1.15, StartAlpha: 0.65, MidAlpha: 0.8, MidTx: 0.08, MidTy: 0.10, Flow: 3},
		{Cx: 0.20, Cy: 0.75, Rx: 0.50, Ry: 0.55, Color: inkRGBA(160, 190, 255, 0.88),
			Duration: 5.5, Delay: -2.5, StartScale: 1, MidScale: 1.25, StartAlpha: 0.8, MidAlpha: 0.5, MidTx: 0.15, MidTy: -0.20, Flow: 1},
	}
}

// inkFlowPhase maps elapsed seconds to the 0→1→0 keyframe factor.
func inkFlowPhase(elapsed, duration, delay float64) float64 {
	if duration <= 0 {
		return 0
	}
	p := math.Mod(elapsed/duration+delay/duration, 1)
	if p < 0 {
		p += 1
	}
	v := 0.5 - 0.5*math.Cos(2*math.Pi*p)
	return motionEase(v)
}

func (s *imageProgressState) paintInk(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	bg := s.seed.ColorBgBase
	if bg.A <= 0 {
		bg = theme.Hex("#ffffff")
	}
	pc.PushClipRect(0, 0, size.Width, size.Height)
	rendering.FillRect(pc, 0, 0, size.Width, size.Height, bg.R, bg.G, bg.B, bg.A)
	bw, bh := 1.5*size.Width, 1.5*size.Height
	ox, oy := -0.25*size.Width, -0.25*size.Height
	for _, b := range imageInkBlobs() {
		f := inkFlowPhase(s.elapsed, b.Duration, b.Delay)
		scale := b.StartScale + (b.MidScale-b.StartScale)*f
		alpha := b.StartAlpha + (b.MidAlpha-b.StartAlpha)*f
		tx := b.MidTx * bw * f
		ty := b.MidTy * bh * f
		cx := ox + b.Cx*bw + tx
		cy := oy + b.Cy*bh + ty
		rx := b.Rx * bw * scale
		ry := b.Ry * bh * scale
		if rx <= 0 || ry <= 0 {
			continue
		}
		c := b.Color
		pc.Save()
		pc.Translate(cx, cy)
		pc.ScaleXY(1, ry/rx)
		rendering.FillRadialGradient(pc, -rx, -rx, 2*rx, 2*rx, 0, 0, 0, rx,
			c.R, c.G, c.B, c.A*alpha, 0, 0, 0, 0)
		pc.RestoreCanvas()
	}
	pc.PopClip()
}

func (s *imageProgressState) paintContent(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	p := s.props.Props
	pad := s.seed.PaddingLG
	font := s.seed.FontSize
	lineH := font * s.seed.LineHeight
	railH := 6.0
	gap := s.seed.MarginXS
	blockH := lineH
	if p.PercentSet {
		blockH = railH + gap + lineH
	}
	top := (size.Height - blockH) / 2
	railW := size.Width - 2*pad
	if railW <= 0 {
		railW = size.Width
	}
	y := top
	if p.PercentSet {
		rail := theme.Hex("#ffffff")
		rail.A = 0.5
		radius := s.seed.RadiusXS
		rendering.FillRoundRect(pc, pad, y, railW, railH, radius, rail.R, rail.G, rail.B, rail.A)
		pct := p.Percent
		if pct < 0 {
			pct = 0
		} else if pct > 100 {
			pct = 100
		}
		fw := railW * pct / 100
		if fw > 0 {
			stops := []progressGradientStop{
				{Pos: 0, Col: inkRGBA(120, 170, 255, 0.85)},
				{Pos: 40, Col: inkRGBA(160, 150, 245, 0.85)},
				{Pos: 60, Col: inkRGBA(130, 200, 220, 0.85)},
				{Pos: 100, Col: inkRGBA(120, 170, 255, 0.85)},
			}
			paintLineGradient(pc, pad, y, fw, railH, radius, stops, "to right")
			// 官方 progressActive 流光（3s，背景位置 200%→-200%）。
			phase := math.Mod(s.elapsed/3, 1)
			bandW := fw * 0.35
			bandX := pad - bandW + (fw+bandW)*2*phase
			pc.PushClipRRect(pad, y, fw, railH, radius)
			band := theme.Hex("#ffffff")
			band.A = 0.18
			rendering.FillRect(pc, bandX, y, bandW, railH, band.R, band.G, band.B, band.A)
			pc.PopClip()
		}
		y += railH + gap
	}
	text := p.Text
	if text == "" && p.PercentSet {
		text = strconv.Itoa(int(math.Round(p.Percent))) + "%"
	}
	if text != "" {
		tw := measureKitText(s.scope, text, font, 400)
		paintKitText(pc, s.scope, text, (size.Width-tw)/2, y+(lineH-font*s.seed.LineHeight)/2, font, s.seed.ColorTextSecondary)
	}
}
