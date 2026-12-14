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

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// Statistic builds one antd Statistic（纯静态布局组件，widget 组合）.
func Statistic(props StatisticProps) Widget { return statisticWidget{props: props} }

type statisticWidget struct{ props StatisticProps }

func (w statisticWidget) CreateState() State { return &statisticState{props: w.props} }

type statisticState struct {
	StateBase
	props StatisticProps
}

func (s *statisticState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(statisticWidget); ok {
		s.props = w.props
	}
}

func (s *statisticState) Build(ctx BuildContext) Widget {
	p := s.props
	seed := ctx.Theme()
	r := ResolveStatistic(seed, p)
	rtl := ctx.Dir() == ScopeDirRTL

	var items []Widget
	// header（title；paddingBottom marginXXS）
	if p.Title != "" {
		items = append(items, Padding(EdgeInsets{Bottom: r.HeaderPadBottom},
			Text(p.Title, TextSize(r.TitleFontSize), TextColor(r.TitleColor))))
	}
	// content（prefix + value + suffix；content fontSize fontSizeHeading3、
	// color colorTextHeading；prefix/suffix inline 语义 → Row cross-center）
	content := []Widget{}
	if p.Prefix != nil {
		content = append(content, Padding(statisticAffixPad(rtl, true, r.PrefixMarginEnd), p.Prefix))
	}
	if p.Loading {
		// 官方 Statistic loading：Skeleton paragraph=4 / title=false / active.
		content = append(content, Skeleton(SkeletonProps{
			Loading: true, Active: true,
			Title: false, TitleSet: true,
			Paragraph: true, ParagraphSet: true,
			ParagraphRows: 4, ParagraphRowsSet: true,
		}))
	} else {
		content = append(content, Text(FormatStatisticValue(seed, p, r),
			TextSize(r.ContentFontSize), TextColor(r.ValueColor)))
	}
	if p.Suffix != nil {
		content = append(content, Padding(statisticAffixPad(rtl, false, r.SuffixMarginStart), p.Suffix))
	}
	if len(content) > 0 {
		var row Widget
		if len(content) == 1 {
			row = content[0]
		} else {
			row = RowSpacing(0, content...)
		}
		items = append(items, row)
	}
	return statisticRootWidget{children: items}
}

// statisticAffixPad puts the prefix/suffix margin on the inline-end of the
// affix in reading order（RTL 下前后缀随 flex 反向）。
func statisticAffixPad(rtl, prefix bool, margin float64) EdgeInsets {
	if prefix {
		if rtl {
			return EdgeInsets{Left: margin}
		}
		return EdgeInsets{Right: margin}
	}
	if rtl {
		return EdgeInsets{Right: margin}
	}
	return EdgeInsets{Left: margin}
}

// statisticRootWidget is a shrink-height start-aligned column（官方块级堆叠
// 语义，私有不扩面）.
type statisticRootWidget struct{ children []Widget }

func (w statisticRootWidget) childWidgets() []Widget { return w.children }

func (w statisticRootWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	return prim.NewFlexBoxMin(false, 0, prim.CrossStart, ctx.Dir(), children)
}

// StatisticTimer builds Statistic.Timer（ticker 推进显示值，State 拥有相位
// 同 tag 模式；headless 无 dt 调用 = 显示静止 = facts 稳定）.
func StatisticTimer(props StatisticTimerProps) Widget {
	return statisticTimerWidget{props: props}
}

type statisticTimerWidget struct{ props StatisticTimerProps }

func (w statisticTimerWidget) CreateState() State {
	return &statisticTimerState{props: w.props, remainMs: w.props.ValueMs}
}

type statisticTimerState struct {
	StateBase
	props    StatisticTimerProps
	remainMs float64
	ticker   *statisticTicker
	finished bool
	lastSec  int
}

func (s *statisticTimerState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(statisticTimerWidget); ok {
		if w.props.ValueMs != s.props.ValueMs {
			s.remainMs = w.props.ValueMs
			s.finished = false
		}
		s.props = w.props
	}
}

func (s *statisticTimerState) Build(ctx BuildContext) Widget {
	p := s.props
	seed := ctx.Theme()
	r := ResolveStatistic(seed, StatisticProps{
		Styles: StatisticStyles{ValueColor: p.Styles.ValueColor, TitleColor: p.Styles.TitleColor},
	})
	rtl := ctx.Dir() == ScopeDirRTL

	if statisticTimerNeedsTicker(p, s.finished) {
		if s.ticker == nil {
			if w := ctx.Window(); w != nil {
				s.ticker = &statisticTicker{state: s}
				w.AddTicker(s.ticker)
			}
		}
	} else if s.ticker != nil {
		if w := ctx.Window(); w != nil {
			w.RemoveTicker(s.ticker)
		}
		s.ticker = nil
	}

	var items []Widget
	if p.Title != "" {
		items = append(items, Padding(EdgeInsets{Bottom: r.HeaderPadBottom},
			Text(p.Title, TextSize(r.TitleFontSize), TextColor(r.TitleColor))))
	}
	content := []Widget{}
	if p.Prefix != nil {
		content = append(content, Padding(statisticAffixPad(rtl, true, r.PrefixMarginEnd), p.Prefix))
	}
	content = append(content, Text(FormatStatisticTimer(s.remainMs, p.Format),
		TextSize(r.ContentFontSize), TextColor(r.ValueColor)))
	if p.Suffix != nil {
		content = append(content, Padding(statisticAffixPad(rtl, false, r.SuffixMarginStart), p.Suffix))
	}
	if len(content) == 1 {
		items = append(items, content[0])
	} else {
		items = append(items, RowSpacing(0, content...))
	}
	return statisticRootWidget{children: items}
}

func (s *statisticTimerState) Dispose() {
	if s.ticker != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			ctx.Window().RemoveTicker(s.ticker)
		}
		s.ticker = nil
	}
}

// statisticTimerNeedsTicker reports whether the wall progression runs:
// countdown/countup both need the ticker; RunningSet=false freezes; a finished
// countdown stops.
func statisticTimerNeedsTicker(p StatisticTimerProps, finished bool) bool {
	if p.RunningSet && !p.Running {
		return false
	}
	if p.Type != StatisticTypeCountup && finished {
		return false
	}
	return true
}

// statisticTicker drives the timer wall progression（dt 累计，1s 粒度回调）.
type statisticTicker struct{ state *statisticTimerState }

func (t *statisticTicker) Tick(dt float64) bool {
	s := t.state
	if s == nil || s.finished {
		return false
	}
	if s.props.Type == StatisticTypeCountup {
		s.remainMs += dt * 1000
	} else {
		s.remainMs -= dt * 1000
	}
	if s.props.Type == StatisticTypeCountdown && s.remainMs <= 0 {
		s.remainMs = 0
		s.finished = true
		if s.props.OnFinish != nil {
			s.props.OnFinish()
		}
		s.SetState(func() {})
		return false
	}
	sec := int(s.remainMs / 1000)
	if sec != s.lastSec {
		s.lastSec = sec
		if s.props.OnChange != nil {
			s.props.OnChange(s.remainMs)
		}
		s.SetState(func() {})
	}
	return true
}
