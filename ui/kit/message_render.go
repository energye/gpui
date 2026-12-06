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

// message_render.go — Message 声明式渲染（复用 G2 NoticeQueueInstance 消息语义：
// 顶部居中 toast 列表，success/error/info/warning/loading + duration）。
// 几何按官方 6.5.1 读数：宽 max-content、内距 9/12（compact 7.5/8）、
// 图标 fontSizeLG + marginXS 间距、相邻 toast 间距 margin（16/8）、新版在顶。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
)

// MessageHostInstance owns one mounted Message host render tree.
type MessageHostInstance struct {
	core     *NoticeQueueInstance
	props    NoticeQueueProps
	ctx      ScopeCtx
	face     *rendering.RenderBox
	outer    rendering.RenderObject
	region   *behavior.InteractiveRegion
	chrome   MessageChrome
	widths   []float64
	canvasW  float64
	canvasH  float64
	hoverKey string

	// 进入/离开 fade（官方 message-fade：opacity 0↔1，motionDurationMid）。
	phases map[uint64]float64
	live   map[uint64]msgSnap
	order  []uint64
	ghosts []msgGhost
}

// msgSnap is one live toast's paint data (ghost source at removal).
type msgSnap struct {
	entry NoticeQueueMessageEntry
	width float64
}

// msgGhost is one leaving toast fading out at its old stack slot.
type msgGhost struct {
	entry  NoticeQueueMessageEntry
	width  float64
	k      int
	phase  float64
	startA float64
}

// BuildMessageHost constructs one Message host render subtree.
func BuildMessageHost(ctx ScopeCtx, p NoticeQueueProps) *MessageHostInstance {
	c := ctx.Normalize()
	in := &MessageHostInstance{props: p, ctx: c, phases: map[uint64]float64{}, live: map[uint64]msgSnap{}}
	in.core = BuildNoticeQueue(c, p)
	in.refresh()
	return in
}

// Core exposes the G2 semantic kernel (OpenMessage/MessageSuccess/... ).
func (in *MessageHostInstance) Core() *NoticeQueueInstance { return in.core }

// OpenToast enqueues one toast from MessageProps (consumes all MessageProps
// fields → NoticeQueueMessageConfig), then refreshes the face.
func (in *MessageHostInstance) OpenToast(p MessageProps) *NoticeQueueMessageHandle {
	cfg := NoticeQueueMessageConfig{
		Content:         p.Content,
		Type:            p.Type,
		Duration:        p.Duration,
		DurationSet:     p.DurationSet,
		Key:             p.Key,
		PauseOnHover:    p.PauseOnHover,
		PauseOnHoverSet: p.PauseOnHoverSet,
		IconName:        p.IconName,
	}
	if p.OnClose != nil {
		cfg.OnClose = func() { p.OnClose(p.Content) }
	}
	if p.OnClick != nil {
		cfg.OnClick = p.OnClick
	}
	h := in.core.OpenMessage(cfg)
	in.refresh()
	return h
}

// RefreshForFacts rebuilds the paint face after Core mutations (test/facts).
func (in *MessageHostInstance) RefreshForFacts() { in.refresh() }

// Count reports the live message count.
func (in *MessageHostInstance) Count() int { return len(in.core.Messages()) }

// HasTimed reports whether any message still needs the duration clock.
func (in *MessageHostInstance) HasTimed() bool {
	if in == nil {
		return false
	}
	for _, m := range in.core.Messages() {
		if m.Duration > 0 {
			return true
		}
	}
	return false
}

// Widths reports each toast width (oldest-first, matching Messages order).
func (in *MessageHostInstance) Widths() []float64 {
	out := make([]float64, len(in.widths))
	copy(out, in.widths)
	return out
}

// RowHeight reports the toast height.
func (in *MessageHostInstance) RowHeight() float64 { return in.chrome.RowH }

// StackGap reports the gap between adjacent toasts.
func (in *MessageHostInstance) StackGap() float64 { return in.chrome.StackGap }

func (in *MessageHostInstance) measure(text string) float64 {
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.chrome.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	return probe.MeasureWidth(text)
}

func (in *MessageHostInstance) refresh() {
	in.chrome = ResolveMessageChrome(in.ctx.Theme)
	msgs := in.core.Messages()
	in.widths = make([]float64, len(msgs))
	maxW := 1.0
	for i, m := range msgs {
		w := in.chrome.PadH*2 + in.chrome.IconSize + in.chrome.Gap + in.measure(m.Content)
		in.widths[i] = w
		if w > maxW {
			maxW = w
		}
	}
	// 进入/离开相位同步：新条目 phase=0；消失条目转 ghost 淡出。
	newLive := make(map[uint64]msgSnap, len(msgs))
	newOrder := make([]uint64, len(msgs))
	for i, m := range msgs {
		newOrder[i] = m.ID
		newLive[m.ID] = msgSnap{entry: *m, width: in.widths[i]}
		if _, ok := in.phases[m.ID]; !ok {
			in.phases[m.ID] = 0
		}
	}
	if len(in.live) > 0 {
		for i, id := range in.order {
			if _, ok := newLive[id]; ok {
				continue
			}
			if snap, ok := in.live[id]; ok {
				alpha := in.phases[id]
				if alpha <= 0 {
					alpha = 1
				}
				in.ghosts = append(in.ghosts, msgGhost{entry: snap.entry, width: snap.width,
					k: len(in.order) - 1 - i, phase: 0, startA: alpha})
			}
			delete(in.phases, id)
		}
	}
	in.live = newLive
	in.order = newOrder
	in.canvasW = maxW
	n := len(msgs)
	in.canvasH = 1
	if n > 0 {
		in.canvasH = float64(n)*in.chrome.RowH + float64(n-1)*in.chrome.StackGap
	}
	in.face = prim.NewCustomPaint(in.canvasW, in.canvasH, in.paint, true, nil)
	in.face.SetDebugName("message-host")
	in.region = behavior.NewInteractiveRegion(behavior.InteractiveConfig{
		Label:        "message-host",
		OnHoverPoint: in.onHoverPoint,
	}, in.face)
	in.region.SetDebugName("message-host-region")
	in.region.OnTapAt = in.onTapAt
	in.region.OnStateChange = func() {
		if !in.region.States().Has(scope.StateHover) {
			in.clearHover()
		}
	}
	in.outer = in.region
}

// paint draws the top-centered toast stack (newest on top, antd order).
func (in *MessageHostInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	ch := in.chrome
	msgs := in.core.Messages()
	for k := 0; k < len(msgs); k++ {
		i := len(msgs) - 1 - k
		m := msgs[i]
		y := float64(k) * (ch.RowH + ch.StackGap)
		in.paintRow(pc, m, in.widths[i], y, in.fadeAlpha(m.ID), size.Width)
	}
	for _, g := range in.ghosts {
		y := float64(g.k) * (ch.RowH + ch.StackGap)
		alpha := g.startA * (1 - g.phase)
		if alpha < 0 {
			alpha = 0
		}
		e := g.entry
		in.paintRow(pc, &e, g.width, y, alpha, size.Width)
	}
}

// paintRow draws one toast（含 ghost）with fade alpha.
func (in *MessageHostInstance) paintRow(pc *rendering.PaintContext, m *NoticeQueueMessageEntry, w, y, alpha, canvasW float64) {
	if alpha <= 0 {
		return
	}
	ch := in.chrome
	x := (canvasW - w) / 2
	rendering.FillRoundRect(pc, x, y, w, ch.RowH, ch.Radius, ch.Bg.R, ch.Bg.G, ch.Bg.B, ch.Bg.A*alpha)
	col := NoticeQueueMessageIconBg(in.ctx.Theme, m.Type)
	iconX := x + ch.PadH
	iconY := y + (ch.RowH-ch.IconSize)/2
	name := messageIconName(m)
	if !prim.PaintAntdIcon(pc, ch.IconSize, name, "outlined", col, col, false) {
		rendering.FillCircle(pc, iconX+ch.IconSize/2, iconY+ch.IconSize/2, ch.IconSize/2, col.R, col.G, col.B, col.A*alpha)
	}
	tx := iconX + ch.IconSize + ch.Gap
	in.paintText(pc, m.Content, tx, y+(ch.RowH-ch.LineH)/2, alpha)
}

// motionOn reports the global motion gate (reduced-motion = instant).
func (in *MessageHostInstance) motionOn() bool {
	return in.ctx.Motion.MotionEnabled() && !in.ctx.Motion.ReducedMotion
}

// fadeAlpha returns the live toast opacity (motion off = 1).
func (in *MessageHostInstance) fadeAlpha(id uint64) float64 {
	if !in.motionOn() {
		return 1
	}
	if p, ok := in.phases[id]; ok {
		return p
	}
	return 1
}

// settleAnim marks all current entries as fully entered（种子初始栈不播入场）.
func (in *MessageHostInstance) settleAnim() {
	for id := range in.phases {
		in.phases[id] = 1
	}
	in.ghosts = nil
}

// Animating reports whether any enter/leave fade is still in flight.
func (in *MessageHostInstance) Animating() bool {
	if !in.motionOn() {
		return false
	}
	for _, p := range in.phases {
		if p < 1 {
			return true
		}
	}
	return len(in.ghosts) > 0
}

// advanceAnim steps enter/leave fades（官方 message-fade motionDurationMid）.
func (in *MessageHostInstance) advanceAnim(dt float64) bool {
	if !in.motionOn() {
		for id := range in.phases {
			in.phases[id] = 1
		}
		in.ghosts = nil
		return false
	}
	dur := motionSeconds(in.ctx.Theme.MotionDurationMid)
	if dur <= 0 {
		dur = 0.2
	}
	step := dt / dur
	active := false
	for id, p := range in.phases {
		if p < 1 {
			p += step
			if p >= 1 {
				p = 1
			}
			in.phases[id] = p
		}
		if p < 1 {
			active = true
		}
	}
	if len(in.ghosts) > 0 {
		kept := in.ghosts[:0]
		for _, g := range in.ghosts {
			g.phase += step
			if g.phase < 1 {
				kept = append(kept, g)
				active = true
			}
		}
		in.ghosts = kept
	}
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
	return active
}

// rowIndexAt maps a host-local y to a message index (-1 miss).
func (in *MessageHostInstance) rowIndexAt(y float64) int {
	step := in.chrome.RowH + in.chrome.StackGap
	if step <= 0 {
		return -1
	}
	k := int(y / step)
	if y-float64(k)*step > in.chrome.RowH {
		return -1
	}
	msgs := in.core.Messages()
	if k < 0 || k >= len(msgs) {
		return -1
	}
	return len(msgs) - 1 - k
}

// onTapAt dispatches a toast click to Core（官方 onClick：只回调不关闭）.
func (in *MessageHostInstance) onTapAt(x, y float64) {
	i := in.rowIndexAt(y)
	if i < 0 {
		return
	}
	in.core.ClickMessage(in.core.Messages()[i].ID)
}

// onHoverPoint freezes/resumes the hovered keyed toast（pauseOnHover）.
func (in *MessageHostInstance) onHoverPoint(x, y float64) {
	key := ""
	if i := in.rowIndexAt(y); i >= 0 {
		key = in.core.Messages()[i].Key
	}
	if key == in.hoverKey {
		return
	}
	in.clearHover()
	in.hoverKey = key
	if key != "" {
		in.core.SetMessageHovered(key, true)
	}
}

// clearHover resumes the previously hovered toast.
func (in *MessageHostInstance) clearHover() {
	if in.hoverKey != "" {
		in.core.SetMessageHovered(in.hoverKey, false)
		in.hoverKey = ""
	}
}

// messageIconName maps a toast type onto the official anticon glyph.
func messageIconName(m *NoticeQueueMessageEntry) string {
	if m.IconName != "" {
		return m.IconName
	}
	switch m.Type {
	case NoticeQueueMessageSuccess:
		return "check-circle"
	case NoticeQueueMessageError:
		return "close-circle"
	case NoticeQueueMessageWarning:
		return "exclamation-circle"
	case NoticeQueueMessageLoading:
		return "loading"
	default:
		return "info-circle"
	}
}

func (in *MessageHostInstance) paintText(pc *rendering.PaintContext, text string, x, y, alpha float64) {
	if text == "" {
		return
	}
	ch := in.chrome
	col := ch.Text
	col.A *= alpha
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: ch.FontSize, Color: col, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	pc.PaintChildAt(lbl, x, y)
}

// Outer returns the render root.
func (in *MessageHostInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the host edges.
func (in *MessageHostInstance) Size() (float64, float64) {
	return in.canvasW, in.canvasH
}

// updateProps swaps props and refreshes.
func (in *MessageHostInstance) updateProps(p NoticeQueueProps) {
	in.props = p
	in.core.Update(in.ctx, p)
	in.refresh()
}
