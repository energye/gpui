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
	in := &NotificationHostInstance{props: p, ctx: c}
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
		in.paintCard(pc, lay, y, ch)
		y += lay.height + ch.StackGap
	}
}

func (in *NotificationHostInstance) paintCard(pc *rendering.PaintContext, lay notificationCardLayout, y float64, ch NotificationChrome) {
	n := lay.entry
	rendering.FillRoundRect(pc, 0, y, ch.Width, lay.height, ch.Radius, ch.Bg.R, ch.Bg.G, ch.Bg.B, ch.Bg.A)
	closable := n.Closable
	contentX := ch.PadH
	if lay.iconOn {
		col := NoticeQueueNotificationIconBg(in.ctx.Theme, n.Type)
		name := notificationIconName(n)
		if !prim.PaintAntdIcon(pc, ch.IconSize, name, "outlined", col, col, false) {
			rendering.FillCircle(pc, contentX+ch.IconSize/2, y+ch.PadV+ch.IconSize/2, ch.IconSize/2, col.R, col.G, col.B, col.A)
		}
		contentX += ch.IconSize + ch.IconGap
	}
	cy := y + ch.PadV
	for _, line := range lay.title {
		in.paintText(pc, line, contentX, cy, ch.TitleFont, ch.TitleLine, ch.Title, 600)
		cy += ch.TitleLine
	}
	if len(lay.desc) > 0 {
		if len(lay.title) > 0 {
			cy += ch.SectionGap
		}
		for _, line := range lay.desc {
			in.paintText(pc, line, contentX, cy, ch.DescFont, ch.DescLine, ch.Desc, 400)
			cy += ch.DescLine
		}
	}
	if len(n.Actions) > 0 {
		for i, a := range n.Actions {
			rc := lay.actionRects[i]
			ay := y + rc.Min.Y
			if a.Primary {
				rendering.FillRoundRect(pc, rc.Min.X, ay, rc.Max.X-rc.Min.X, rc.Max.Y-rc.Min.Y, ch.ActionR, ch.Primary.R, ch.Primary.G, ch.Primary.B, ch.Primary.A)
				in.paintText(pc, a.Label, rc.Min.X+ch.ActionPad, ay+(ch.ActionH-ch.ActionFont*in.ctx.Theme.LineHeight)/2, ch.ActionFont, ch.ActionFont*in.ctx.Theme.LineHeight, ch.OnPrimary, 400)
			} else {
				in.paintText(pc, a.Label, rc.Min.X+ch.ActionPad, ay+(ch.ActionH-ch.ActionFont*in.ctx.Theme.LineHeight)/2, ch.ActionFont, ch.ActionFont*in.ctx.Theme.LineHeight, ch.Primary, 400)
			}
		}
	}
	if closable {
		rc := lay.closeRect
		rc.Min.Y += y
		rc.Max.Y += y
		in.paintClose(pc, rc, ch)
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
		rendering.FillRect(pc, inset, y+lay.height-ch.ProgressH, w, ch.ProgressH, ch.Progress.R, ch.Progress.G, ch.Progress.B, ch.Progress.A)
	}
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

func (in *NotificationHostInstance) paintText(pc *rendering.PaintContext, text string, x, y, fontSize, lineHeight float64, col theme.Color, weight int) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: prim.FontWeight(weight)}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	pc.PaintChildAt(lbl, x, y+(lineHeight-fontSize*in.ctx.Theme.LineHeight)/2)
}

func (in *NotificationHostInstance) paintClose(pc *rendering.PaintContext, rc rendering.Rect, ch NotificationChrome) {
	cx := (rc.Min.X + rc.Max.X) / 2
	cy := (rc.Min.Y + rc.Max.Y) / 2
	half := ch.CloseSize * 0.3
	col := ch.Icon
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
