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

// qrcode_state.go — QRCode 声明式 Widget（Flutter 对齐 W1-W7：Widget 不可变
// 配置 + CreateState + Build 纯函数）。实例只产 base paint 面；cover 层在本
// Build 里用 Stack 组合（statusRender 天然可组合）。loading 转圈由 ticker 推
// spin 角（paint-only，零重建）。

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// QRCode builds one antd QRCode (声明式入口).
func QRCode(props QRCodeProps) Widget { return qrcodeWidget{props: props} }

type qrcodeWidget struct{ props QRCodeProps }

func (w qrcodeWidget) CreateState() State { return &qrcodeState{props: w.props} }

type qrcodeState struct {
	StateBase
	props  QRCodeProps
	inst   *QRCodeInstance
	ticker *qrcodeTicker
}

func (s *qrcodeState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(qrcodeWidget); ok {
		s.props = w.props
	}
}

func (s *qrcodeState) Build(ctx BuildContext) Widget {
	p := s.props

	// value 空 → antd 返回 null（不渲染）。
	if len(ResolveQRCodeValues(p)) == 0 {
		return nil
	}

	if s.inst == nil {
		s.inst = BuildQRCodeTree(ctx.ScopeCtx(), p)
	} else {
		s.inst.updateProps(p)
	}

	// loading 态需要 ticker 推转圈（跟随 motion 开关）。
	if s.inst.status == QRCodeStatusLoading && ctx.Motion().MotionEnabled() {
		if s.ticker == nil {
			s.ticker = &qrcodeTicker{state: s}
			if w := ctx.Window(); w != nil {
				w.AddTicker(s.ticker)
			}
		}
	} else if s.ticker != nil {
		if w := ctx.Window(); w != nil {
			w.RemoveTicker(s.ticker)
		}
		s.ticker = nil
	}

	base := renderObjectWidget{ro: s.inst.Outer()}

	// cover（status≠active）：在 base 上叠 cover 层。
	if s.inst.status != QRCodeStatusActive {
		lay := s.inst.layout()
		e := lay.Outer.W
		cover := s.buildCoverWidget(ctx, e)
		if cover != nil {
			stacked := Stack(
				base,
				PositionedSize(0, 0, e, e, cover),
			)
			// expired + onRefresh：整块可点刷新（官方 Refresh 按钮在 cover 内；
			// 这里包住整个 Stack，cover 挡不住命中）。
			if s.inst.status == QRCodeStatusExpired && s.props.OnRefresh != nil {
				return Interactive(stacked, s.props.OnRefresh, false, s.props.TrackID+"-refresh")
			}
			return stacked
		}
	}
	return base
}

// buildCoverWidget builds the cover overlay Widget (official cover semantics:
// full-fill translucent bg + centered content). statusRender replaces content.
func (s *qrcodeState) buildCoverWidget(ctx BuildContext, edge float64) Widget {
	t := ctx.Theme()
	r := s.inst.r
	locale := ctx.Locale()
	expired, refresh, scanned := ResolveQRCodeLocale(locale)

	// 自定义 statusRender：内容整体替换（官方 statusRender 返回 ReactNode）。
	var content Widget
	if s.props.StatusRender != nil {
		info := QRCodeStatusInfo{
			Status: s.inst.status, Expired: expired, Refresh: refresh,
			Scanned: scanned, OnRefresh: s.props.OnRefresh,
		}
		content = s.props.StatusRender(info)
	}

	// 默认内容。
	if content == nil {
		switch s.inst.status {
		case QRCodeStatusExpired:
			lines := []Widget{
				Text(expired, TextSize(t.FontSize), TextColor(r.CoverTxt)),
			}
			if s.props.OnRefresh != nil {
				lines = append(lines, Padding(EdgeInsets{Top: t.MarginXS},
					Text(refresh, TextSize(t.FontSize), TextColor(t.ColorPrimary))))
			}
			content = ColumnSpacing(0, lines...)
		case QRCodeStatusScanned:
			content = Text(scanned, TextSize(t.FontSize), TextColor(r.CoverTxt))
		case QRCodeStatusLoading:
			content = renderObjectWidget{ro: s.buildSpinner(ctx)}
		}
	}

	// cover 底色垫层 + 内容居中。
	coverBg := r.CoverBg
	bg := renderObjectWidget{ro: prim.NewCustomPaint(edge, edge, func(pc *rendering.PaintContext, sz rendering.Size) {
		if coverBg.A > 0 {
			rendering.FillRect(pc, 0, 0, sz.Width, sz.Height, coverBg.R, coverBg.G, coverBg.B, coverBg.A)
		}
	}, false, nil)}

	if content == nil {
		return bg
	}
	return Stack(
		bg,
		PositionedSize(0, 0, edge, edge, Center(content)),
	)
}

// buildSpinner builds the loading ring paint face (spin 相位随 tick 变).
func (s *qrcodeState) buildSpinner(ctx BuildContext) *rendering.RenderBox {
	size := ctx.Theme().FontSize * 3.2
	col := s.inst.r.CoverTxt
	return prim.NewCustomPaint(size, size, func(pc *rendering.PaintContext, sz rendering.Size) {
		cx, cy := sz.Width/2, sz.Height/2
		radius := sz.Width/2 - 1
		rendering.StrokeCircle(pc, cx, cy, radius, 2, col.R, col.G, col.B, 0.35*col.A)
	}, false, nil)
}

func (s *qrcodeState) Dispose() {
	if s.ticker != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			ctx.Window().RemoveTicker(s.ticker)
		}
		s.ticker = nil
	}
	s.inst = nil
}

// qrcodeTicker drives the loading spinner（paint-only，零重建）.
type qrcodeTicker struct{ state *qrcodeState }

func (t *qrcodeTicker) Tick(dt float64) bool {
	s := t.state
	if s == nil || s.inst == nil || s.inst.status != QRCodeStatusLoading {
		return false
	}
	s.inst.Tick(dt)
	return true
}

func (t *qrcodeTicker) WantsFrame() bool { return true }
