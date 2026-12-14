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
	"fmt"
	"strconv"
	"strings"

	"github.com/energye/gpui/ui/rendering"
)

// motionSeconds parses an antd motion duration token ("0.2s" → 0.2).
func motionSeconds(s string) float64 {
	v, _ := strconv.ParseFloat(strings.TrimSuffix(s, "s"), 64)
	if v <= 0 {
		return 0.2
	}
	return v
}

// ---- Tag state（close/entrance 动画 + icon spin，State 拥有相位 W3） ----

type tagState struct {
	StateBase
	props     TagProps
	inst      *TagInstance
	visible   bool
	closing   bool
	entering  bool
	phase     float64
	spinPhase float64
	ticker    *tagTicker
}

// DidUpdateWidget refreshes props on host rebuild（受控/演示数据流）.
func (s *tagState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(tagWidget); ok {
		s.props = w.props
	}
}

func (s *tagState) Build(ctx BuildContext) Widget {
	if !s.visible {
		return nil // official -hidden: display none（TrackedRect 注销→absent）
	}
	if s.inst == nil {
		s.inst = BuildTag(ctx.ScopeCtx(), s.props)
		s.inst.onCloseRequest = s.startClose
		if s.props.MotionEntrance && ctx.ScopeCtx().Motion.MotionEnabled() {
			s.entering = true
			s.phase = 0
			s.inst.SetAnim(0, false)
		}
	} else {
		s.inst.updateProps(s.props)
	}
	s.syncTicker(ctx)
	if s.closing {
		// 官方退出：width→0 + scale→0（0.2s）。外层 SizedBox 收缩驱动兄弟回流，
		// 组件内部 clip 裁掉右缘内容。
		w, h := s.inst.Size()
		w *= 1 - s.phase
		if w < 0 {
			w = 0
		}
		return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *tagState) startClose() {
	if s.closing || !s.visible {
		return
	}
	s.closing = true
	s.phase = 0
	if ctx := s.Context(); ctx != nil {
		s.syncTicker(ctx)
	}
}

func (s *tagState) syncTicker(ctx BuildContext) {
	want := s.closing || s.entering || (s.props.IconSpin && ctx.ScopeCtx().Motion.MotionEnabled() && !ctx.ScopeCtx().Motion.ReducedMotion)
	if want && s.ticker == nil {
		s.ticker = &tagTicker{state: s}
		ctx.Window().AddTicker(s.ticker)
	}
	if !want && s.ticker != nil {
		ctx.Window().RemoveTicker(s.ticker)
		s.ticker = nil
	}
}

func (s *tagState) Dispose() {
	if s.props.TrackID != "" {
		UntrackNode(s.props.TrackID)
	}
	if s.ticker != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			ctx.Window().RemoveTicker(s.ticker)
		}
		s.ticker = nil
	}
	s.inst = nil
}

// tagTicker drives close/entrance phase + icon spin (shared frame scheduler).
type tagTicker struct{ state *tagState }

func (t *tagTicker) Tick(dt float64) bool {
	s := t.state
	if s == nil || s.inst == nil {
		return false
	}
	active := false
	if s.closing || s.entering {
		dur := motionSeconds(s.inst.ctx.Theme.MotionDurationMid)
		if s.entering {
			dur = motionSeconds(s.inst.ctx.Theme.MotionDurationFast)
		}
		s.phase += dt / dur
		if s.phase >= 1 {
			s.phase = 1
			if s.closing {
				s.inst.SetAnim(1, true)
				s.closing = false
				s.visible = false
				s.SetState(func() {}) // rebuild → hidden
				return false
			}
			s.entering = false
			s.inst.SetAnim(1, false)
		} else {
			s.inst.SetAnim(s.phase, s.closing)
			if s.closing {
				s.SetState(func() {}) // 宽度折叠走布局：每帧重建收缩盒
			}
			active = true
		}
	}
	if s.props.IconSpin {
		s.spinPhase = IconPhaseAfter(s.spinPhase, dt)
		s.inst.SyncIconSpin(s.spinPhase)
		active = true
	}
	return active
}

func (t *tagTicker) WantsFrame() bool {
	s := t.state
	return s != nil && (s.closing || s.entering || s.props.IconSpin)
}

// ---- CheckableTag state（完全受控，实例跨重建稳定） ----

type checkableTagState struct {
	StateBase
	props CheckableTagProps
	inst  *CheckableTagInstance
}

func (s *checkableTagState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(checkableTagWidget); ok {
		s.props = w.props
	}
}

func (s *checkableTagState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildCheckableTag(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *checkableTagState) Dispose() { s.inst = nil }

// ---- CheckableTagGroup state（单选/多选 × 受控/非受控） ----

type groupState struct {
	StateBase
	props CheckableTagGroupProps
	value []string // uncontrolled 内部值（W3）
	insts []*CheckableTagInstance
	box   *rendering.AbsoluteBox
}

func (s *groupState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(groupWidget); ok {
		s.props = w.props
	}
}

func (s *groupState) Build(ctx BuildContext) Widget {
	c := ctx.ScopeCtx()
	values := ResolveGroupValues(s.props, s.value)
	if !s.props.ValueSet && s.value == nil {
		s.value = append([]string{}, s.props.DefaultValue...)
		values = ResolveGroupValues(s.props, s.value)
	}
	gap := c.Theme.PaddingXS // official group gap = paddingXS (8)
	h := c.Theme.LineHeightSM * c.Theme.FontSizeSM

	// 实例池跨重建持有（C1）：options 不变时复用，checked 翻指针只 repaint。
	if len(s.insts) != len(s.props.Options) {
		s.insts = make([]*CheckableTagInstance, len(s.props.Options))
		s.box = nil
	}
	var totalW float64
	for i, opt := range s.props.Options {
		checked := GroupChecked(values, opt.Value)
		cp := CheckableTagProps{
			Checked:  checked,
			Children: opt.Label,
			Disabled: opt.Disabled || s.props.Disabled,
			OnChange: func(nc bool) { s.toggle(opt.Value, nc) },
		}
		if s.insts[i] == nil {
			s.insts[i] = BuildCheckableTag(c, cp)
		} else {
			s.insts[i].updateProps(cp)
		}
		if s.props.TrackID != "" {
			TrackNode(fmt.Sprintf("%s#%d", s.props.TrackID, i), s.insts[i].Outer())
		}
		w, _ := s.insts[i].Size()
		totalW += w
		if i > 0 {
			totalW += gap
		}
	}
	if s.props.Wrap && s.props.MaxWidth > 0 {
		box := rendering.NewAbsoluteBox(s.props.MaxWidth, h)
		x, y := 0.0, 0.0
		for _, in := range s.insts {
			w, hh := in.Size()
			if x > 0 && x+w > s.props.MaxWidth {
				x, y = 0, y+hh+gap
			}
			box.Place(in.Outer(), x, y)
			x += w + gap
		}
		box.FixedWidth, box.FixedHeight = s.props.MaxWidth, y+h
		return renderObjectWidget{ro: box}
	}
	if s.box == nil {
		s.box = rendering.NewAbsoluteBox(totalW, h)
		x := 0.0
		for _, in := range s.insts {
			s.box.Place(in.Outer(), x, 0)
			w, _ := in.Size()
			x += w + gap
		}
	}
	return renderObjectWidget{ro: s.box}
}

// toggle ports handleChange: 更新值面（非受控内部翻 + 受控只回调）→ OnChange。
func (s *groupState) toggle(option string, checked bool) {
	cur := ResolveGroupValues(s.props, s.value)
	next := GroupToggle(cur, s.props.Multiple, option, checked)
	if !s.props.ValueSet {
		s.value = next
		s.SetState(func() {})
	}
	if s.props.OnChange != nil {
		s.props.OnChange(next)
	}
}

func (s *groupState) Dispose() {
	if s.props.TrackID != "" {
		for i := range s.insts {
			UntrackNode(fmt.Sprintf("%s#%d", s.props.TrackID, i))
		}
	}
	s.insts = nil
	s.box = nil
}
