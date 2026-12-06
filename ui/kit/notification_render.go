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

// notification_render.go — Notification 声明式渲染（复用 G2 NoticeQueueInstance
// 通知语义：角落卡片 title/description/icon/actions + 进度条）。
// 几何按官方 6.5.1 读数：卡宽 384、内距 20/24（compact 16/16）、标题 16/24、
// 描述 14/22、图标 24 + 间距 12、关闭按钮 22、操作小按钮 24（内距 7/圆角 4/间距 8）。

import (
	"strings"

	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// NotificationHostInstance owns one mounted Notification host render tree.
type NotificationHostInstance struct {
	core      *NoticeQueueInstance
	props     NoticeQueueProps
	ctx       ScopeCtx
	face      *rendering.RenderBox
	outer     rendering.RenderObject
	region    *behavior.InteractiveRegion
	chrome    NotificationChrome
	cards     []notificationCardLayout
	canvasH   float64
	hoverKey  string
	onChanged func()

	// 进入/离开 fade + placement 位移（官方 notification-fade / motionOffset 64）。
	phases map[uint64]float64
	live   map[uint64]notificationCardLayout
	order  []uint64
	ghosts []notificationGhost
}

// notificationGhost is one leaving card fading/sliding at its old slot.
type notificationGhost struct {
	lay    notificationCardLayout
	k      int
	phase  float64
	startA float64
}

type notificationCardLayout struct {
	entry       *NoticeQueueNotificationEntry
	title       []string
	desc        []string
	height      float64
	iconOn      bool
	closeRect   rendering.Rect   // card-local
	actionRects []rendering.Rect // card-local, in action order
}

// BuildNotificationHost constructs one Notification host render subtree.
func BuildNotificationHost(ctx ScopeCtx, p NoticeQueueProps) *NotificationHostInstance {
	c := ctx.Normalize()
	in := &NotificationHostInstance{props: p, ctx: c, phases: map[uint64]float64{}, live: map[uint64]notificationCardLayout{}}
	in.core = BuildNoticeQueue(c, p)
	in.refresh()
	return in
}

// Core exposes the G2 semantic kernel.
func (in *NotificationHostInstance) Core() *NoticeQueueInstance { return in.core }

// Count reports the live notification count.
func (in *NotificationHostInstance) Count() int { return len(in.core.Notifications()) }

// HasTimed reports whether any card still needs the duration clock.
func (in *NotificationHostInstance) HasTimed() bool {
	if in == nil {
		return false
	}
	for _, n := range in.core.Notifications() {
		if n.Duration > 0 {
			return true
		}
	}
	return false
}

// HasProgress reports whether any live card paints the duration progress bar.
func (in *NotificationHostInstance) HasProgress() bool {
	if in == nil {
		return false
	}
	for _, n := range in.core.Notifications() {
		if n.ShowProgress {
			return true
		}
	}
	return false
}

// MarkProgressPaint repaints the host face so Remaining-driven progress moves.
func (in *NotificationHostInstance) MarkProgressPaint() {
	if in != nil && in.face != nil {
		in.face.MarkNeedsPaint()
	}
}

// OpenCard enqueues one notification from NotificationProps (consumes fields).
func (in *NotificationHostInstance) OpenCard(p NotificationProps) *NoticeQueueNotificationHandle {
	cfg := NoticeQueueNotificationConfig{
		Title:           p.Title,
		Description:     p.Description,
		Type:            p.Type,
		Duration:        p.Duration,
		DurationSet:     p.DurationSet,
		Key:             p.Key,
		Placement:       p.Placement,
		PlacementSet:    p.PlacementSet,
		Closable:        p.Closable,
		ClosableSet:     p.ClosableSet,
		ShowProgress:    p.ShowProgress,
		PauseOnHover:    p.PauseOnHover,
		PauseOnHoverSet: p.PauseOnHoverSet,
		IconName:        p.IconName,
		Actions:         p.Actions,
	}
	if p.OnClose != nil {
		cfg.OnClose = p.OnClose
	}
	if p.OnClick != nil {
		cfg.OnClick = p.OnClick
	}
	h := in.core.OpenNotification(cfg)
	in.refresh()
	return h
}

// CardHeights reports each card height (oldest-first, matching Notifications).
func (in *NotificationHostInstance) CardHeights() []float64 {
	out := make([]float64, len(in.cards))
	for i, c := range in.cards {
		out[i] = c.height
	}
	return out
}

// CanvasWidth reports the host width.
func (in *NotificationHostInstance) CanvasWidth() float64 { return in.chrome.Width }

// StackGap reports the gap between cards.
func (in *NotificationHostInstance) StackGap() float64 { return in.chrome.StackGap }

func (in *NotificationHostInstance) measure(text string, size float64, weight int) float64 {
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: size, Weight: prim.FontWeight(weight)}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	return probe.MeasureWidth(text)
}

func (in *NotificationHostInstance) refresh() {
	in.chrome = ResolveNotificationChrome(in.ctx.Theme)
	ch := in.chrome
	entries := in.core.Notifications()
	in.cards = make([]notificationCardLayout, len(entries))
	for i, n := range entries {
		iconW := 0.0
		iconOn := n.IconName != "" || n.Type != NoticeQueueNotificationOpen
		if iconOn {
			iconW = ch.IconSize + ch.IconGap
		}
		sectionW := ch.Width - ch.PadH*2 - iconW
		titleW := sectionW
		if n.Closable {
			titleW -= ch.PadH
		}
		lay := notificationCardLayout{entry: n, iconOn: iconOn}
		lay.title = wrapNotificationText(in.measure, n.Title, titleW, ch.TitleFont, 600)
		lay.desc = wrapNotificationText(in.measure, n.Description, sectionW, ch.DescFont, 400)
		h := ch.PadV*2 + float64(len(lay.title))*ch.TitleLine
		if len(lay.desc) > 0 && len(lay.title) > 0 {
			h += ch.SectionGap
		}
		h += float64(len(lay.desc)) * ch.DescLine
		if len(n.Actions) > 0 {
			h += ch.SectionGap + ch.ActionH
		}
		lay.height = h
		if len(n.Actions) > 0 {
			sectionRight := ch.Width - ch.PadH
			ay := h - ch.PadV - ch.ActionH
			total := 0.0
			widths := make([]float64, len(n.Actions))
			for ai, a := range n.Actions {
				widths[ai] = in.measure(a.Label, ch.ActionFont, 400) + ch.ActionPad*2
				total += widths[ai]
			}
			total += float64(len(n.Actions)-1) * ch.ActionGap
			ax := sectionRight - total
			lay.actionRects = make([]rendering.Rect, len(n.Actions))
			for ai, w := range widths {
				lay.actionRects[ai] = rendering.NewRect(ax, ay, w, ch.ActionH)
				ax += w + ch.ActionGap
			}
		}
		if n.Closable {
			lay.closeRect = rendering.NewRect(ch.Width-ch.PadH-ch.CloseSize, ch.PadV, ch.CloseSize, ch.CloseSize)
		}
		in.cards[i] = lay
	}
	// 进入/离开相位同步：新卡 phase=0；消失卡转 ghost 淡出（placement 位移）。
	newLive := make(map[uint64]notificationCardLayout, len(in.cards))
	newOrder := make([]uint64, len(in.cards))
	for i := range in.cards {
		lay := in.cards[i]
		id := lay.entry.ID
		newOrder[i] = id
		newLive[id] = lay
		if _, ok := in.phases[id]; !ok {
			in.phases[id] = 0
		}
	}
	if len(in.live) > 0 {
		for i, id := range in.order {
			if _, ok := newLive[id]; ok {
				continue
			}
			if lay, ok := in.live[id]; ok {
				alpha := in.phases[id]
				if alpha <= 0 {
					alpha = 1
				}
				in.ghosts = append(in.ghosts, notificationGhost{lay: lay,
					k: len(in.order) - 1 - i, phase: 0, startA: alpha})
			}
			delete(in.phases, id)
		}
	}
	in.live = newLive
	in.order = newOrder
	in.canvasH = 1
	if len(in.cards) > 0 {
		in.canvasH = 0
		for _, c := range in.cards {
			in.canvasH += c.height
		}
		in.canvasH += float64(len(in.cards)-1) * ch.StackGap
	}
	in.face = prim.NewCustomPaint(ch.Width, in.canvasH, in.paint, true, nil)
	in.face.SetDebugName("notification-host")
	in.region = behavior.NewInteractiveRegion(behavior.InteractiveConfig{
		Label:        "notification-host",
		OnHoverPoint: in.onHoverPoint,
	}, in.face)
	in.region.SetDebugName("notification-host-region")
	in.region.OnTapAt = in.onTapAt
	in.region.OnStateChange = func() {
		if !in.region.States().Has(scope.StateHover) {
			in.clearHover()
		}
	}
	in.outer = in.region
}

// wrapNotificationText breaks text into measured lines at maxW (std wrap).
func wrapNotificationText(measure func(string, float64, int) float64, text string, maxW, size float64, weight int) []string {
	if text == "" {
		return nil
	}
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	cur := words[0]
	for _, w := range words[1:] {
		cand := cur + " " + w
		if measure(cand, size, weight) <= maxW {
			cur = cand
			continue
		}
		lines = append(lines, cur)
		cur = w
	}
	return append(lines, cur)
}

// paint draws the corner notification cards (newest on top).
func (in *NotificationHostInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	ch := in.chrome
	// Canvas top is the first (topmost/newest) card: iterate reversed entries.
	y := 0.0
	for k := 0; k < len(in.cards); k++ {
		lay := in.cards[len(in.cards)-1-k]
		in.paintCard(pc, lay, y, ch, in.fadeAlpha(lay.entry.ID))
		y += lay.height + ch.StackGap
	}
	for _, g := range in.ghosts {
		y := float64(g.k) * (ch.StackGap + g.lay.height)
		alpha := g.startA * (1 - g.phase)
		if alpha < 0 {
			alpha = 0
		}
		in.paintCard(pc, g.lay, y, ch, alpha)
	}
}

func (in *NotificationHostInstance) paintCard(pc *rendering.PaintContext, lay notificationCardLayout, y float64, ch NotificationChrome, alpha float64) {
	if alpha <= 0 {
		return
	}
	n := lay.entry
	// 官方 notificationMotionOffset=64：右/左出，上/下入（离场反向）。
	if alpha < 1 {
		dx, dy := notificationMotionOffset(n.Placement, 1-alpha)
		if dx != 0 || dy != 0 {
			pc.DC.Push()
			pc.DC.Translate(dx, dy)
			defer pc.DC.Pop()
		}
	}
	rendering.FillRoundRect(pc, 0, y, ch.Width, lay.height, ch.Radius, ch.Bg.R, ch.Bg.G, ch.Bg.B, ch.Bg.A*alpha)
	closable := n.Closable
	contentX := ch.PadH
	if lay.iconOn {
		col := NoticeQueueNotificationIconBg(in.ctx.Theme, n.Type)
		name := notificationIconName(n)
		if !prim.PaintAntdIcon(pc, ch.IconSize, name, "outlined", col, col, false) {
			rendering.FillCircle(pc, contentX+ch.IconSize/2, y+ch.PadV+ch.IconSize/2, ch.IconSize/2, col.R, col.G, col.B, col.A*alpha)
		}
		contentX += ch.IconSize + ch.IconGap
	}
	cy := y + ch.PadV
	for _, line := range lay.title {
		in.paintText(pc, line, contentX, cy, ch.TitleFont, ch.TitleLine, ch.Title, 600, alpha)
		cy += ch.TitleLine
	}
	if len(lay.desc) > 0 {
		if len(lay.title) > 0 {
			cy += ch.SectionGap
		}
		for _, line := range lay.desc {
			in.paintText(pc, line, contentX, cy, ch.DescFont, ch.DescLine, ch.Desc, 400, alpha)
			cy += ch.DescLine
		}
	}
	if len(n.Actions) > 0 {
		for i, a := range n.Actions {
			rc := lay.actionRects[i]
			ay := y + rc.Min.Y
			if a.Primary {
				rendering.FillRoundRect(pc, rc.Min.X, ay, rc.Max.X-rc.Min.X, rc.Max.Y-rc.Min.Y, ch.ActionR, ch.Primary.R, ch.Primary.G, ch.Primary.B, ch.Primary.A*alpha)
				in.paintText(pc, a.Label, rc.Min.X+ch.ActionPad, ay+(ch.ActionH-ch.ActionFont*in.ctx.Theme.LineHeight)/2, ch.ActionFont, ch.ActionFont*in.ctx.Theme.LineHeight, ch.OnPrimary, 400, alpha)
			} else {
				in.paintText(pc, a.Label, rc.Min.X+ch.ActionPad, ay+(ch.ActionH-ch.ActionFont*in.ctx.Theme.LineHeight)/2, ch.ActionFont, ch.ActionFont*in.ctx.Theme.LineHeight, ch.Primary, 400, alpha)
			}
		}
	}
	if closable {
		rc := lay.closeRect
		rc.Min.Y += y
		rc.Max.Y += y
		in.paintClose(pc, rc, ch, alpha)
	}
	if n.ShowProgress {
		ratio := 1.0
		if n.Duration > 0 {
			ratio = n.Remaining / n.Duration
			if ratio < 0 {
				ratio = 0
			} else if ratio > 1 {
				ratio = 1
			}
		}
		inset := ch.Radius
		w := (ch.Width - inset*2) * ratio
		col := ch.Progress
		rendering.FillRect(pc, inset, y+lay.height-ch.ProgressH, w, ch.ProgressH, col.R, col.G, col.B, col.A*alpha)
	}
}

// motionOn reports the global motion gate (reduced-motion = instant).
func (in *NotificationHostInstance) motionOn() bool {
	return in.ctx.Motion.MotionEnabled() && !in.ctx.Motion.ReducedMotion
}

// fadeAlpha returns the live card opacity (motion off = 1).
func (in *NotificationHostInstance) fadeAlpha(id uint64) float64 {
	if !in.motionOn() {
		return 1
	}
	if p, ok := in.phases[id]; ok {
		return p
	}
	return 1
}

// settleAnim marks all current cards as fully entered（种子初始栈不播入场）.
func (in *NotificationHostInstance) settleAnim() {
	for id := range in.phases {
		in.phases[id] = 1
	}
	in.ghosts = nil
}

// Animating reports whether any enter/leave fade is still in flight.
func (in *NotificationHostInstance) Animating() bool {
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

// advanceAnim steps enter/leave fades（官方 notification-fade motionDurationMid）.
func (in *NotificationHostInstance) advanceAnim(dt float64) bool {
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

// cardAt maps host-local y to a card index + card-local y offset.
func (in *NotificationHostInstance) cardAt(y float64) (int, float64) {
	yy := 0.0
	for k := 0; k < len(in.cards); k++ {
		idx := len(in.cards) - 1 - k
		h := in.cards[idx].height
		if y >= yy && y < yy+h {
			return idx, y - yy
		}
		yy += h + in.chrome.StackGap
	}
	return -1, 0
}

func pointInRect(r rendering.Rect, x, y float64) bool {
	return x >= r.Min.X && x < r.Max.X && y >= r.Min.Y && y < r.Max.Y
}

// onTapAt dispatches close/action/card clicks to Core.
func (in *NotificationHostInstance) onTapAt(x, y float64) {
	idx, cy := in.cardAt(y)
	if idx < 0 {
		return
	}
	lay := in.cards[idx]
	n := lay.entry
	if n.Closable && pointInRect(lay.closeRect, x, cy) {
		if in.core.ClickNotificationClose(n.ID) {
			in.refresh()
			if in.onChanged != nil {
				in.onChanged()
			}
		}
		return
	}
	for ai, rc := range lay.actionRects {
		if pointInRect(rc, x, cy) {
			in.core.ClickNotificationAction(n.ID, ai)
			return
		}
	}
	in.core.ClickNotification(n.ID)
}

// onHoverPoint freezes/resumes the hovered keyed card（pauseOnHover）.
func (in *NotificationHostInstance) onHoverPoint(x, y float64) {
	key := ""
	if idx, _ := in.cardAt(y); idx >= 0 {
		key = in.cards[idx].entry.Key
	}
	if key == in.hoverKey {
		return
	}
	in.clearHover()
	in.hoverKey = key
	if key != "" {
		in.core.SetNotificationHovered(key, true)
	}
}

// clearHover resumes the previously hovered card.
func (in *NotificationHostInstance) clearHover() {
	if in.hoverKey != "" {
		in.core.SetNotificationHovered(in.hoverKey, false)
		in.hoverKey = ""
	}
}

// notificationIconName maps a card type onto the official anticon glyph.
func notificationIconName(n *NoticeQueueNotificationEntry) string {
	if n.IconName != "" {
		return n.IconName
	}
	switch n.Type {
	case NoticeQueueNotificationSuccess:
		return "check-circle"
	case NoticeQueueNotificationError:
		return "close-circle"
	case NoticeQueueNotificationWarning:
		return "exclamation-circle"
	default:
		return "info-circle"
	}
}

// notificationMotionOffset maps placement onto the official enter/leave
// transform (motionOffset=64; t=0 fully entered, t=1 leave end).
func notificationMotionOffset(p NoticeQueuePlacement, t float64) (float64, float64) {
	d := 64 * t
	switch p {
	case NoticeQueuePlacementTopLeft, NoticeQueuePlacementBottomLeft:
		return -d, 0
	case NoticeQueuePlacementTop:
		return 0, -d
	case NoticeQueuePlacementBottom:
		return 0, d
	default: // topRight / bottomRight / 未设置
		return d, 0
	}
}

// paintText draws one text line with fade alpha.
func (in *NotificationHostInstance) paintText(pc *rendering.PaintContext, text string, x, y, fontSize, lineHeight float64, col theme.Color, weight int, alpha float64) {
	if text == "" {
		return
	}
	col.A *= alpha
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: prim.FontWeight(weight)}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	pc.PaintChildAt(lbl, x, y+(lineHeight-fontSize*in.ctx.Theme.LineHeight)/2)
}

func (in *NotificationHostInstance) paintClose(pc *rendering.PaintContext, rc rendering.Rect, ch NotificationChrome, alpha float64) {
	cx := (rc.Min.X + rc.Max.X) / 2
	cy := (rc.Min.Y + rc.Max.Y) / 2
	half := ch.CloseSize * 0.3
	col := ch.Icon
	col.A *= alpha
	rendering.StrokeLine(pc, cx-half, cy-half, cx+half, cy+half, 1, col.R, col.G, col.B, col.A)
	rendering.StrokeLine(pc, cx+half, cy-half, cx-half, cy+half, 1, col.R, col.G, col.B, col.A)
}

// Outer returns the render root.
func (in *NotificationHostInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the host edges.
func (in *NotificationHostInstance) Size() (float64, float64) {
	return in.chrome.Width, in.canvasH
}

// updateProps swaps props and refreshes.
func (in *NotificationHostInstance) updateProps(p NoticeQueueProps) {
	in.props = p
	in.core.Update(in.ctx, p)
	in.refresh()
}
