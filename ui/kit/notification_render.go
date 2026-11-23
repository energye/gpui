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

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// NotificationHostInstance owns one mounted Notification host render tree.
type NotificationHostInstance struct {
	core  *NoticeQueueInstance
	props NoticeQueueProps
	ctx   ScopeCtx
	face  *rendering.RenderBox
	outer rendering.RenderObject
	width float64
}

// BuildNotificationHost constructs one Notification host render subtree.
func BuildNotificationHost(ctx ScopeCtx, p NoticeQueueProps) *NotificationHostInstance {
	c := ctx.Normalize()
	in := &NotificationHostInstance{props: p, ctx: c}
	in.core = BuildNoticeQueue(c, p)
	in.width = 384
	in.refresh()
	return in
}

// Core exposes the G2 semantic kernel.
func (in *NotificationHostInstance) Core() *NoticeQueueInstance { return in.core }

// Count reports the live notification count.
func (in *NotificationHostInstance) Count() int { return len(in.core.Notifications()) }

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
	h := in.core.OpenNotification(cfg)
	in.refresh()
	return h
}

// cardHeight estimates one card height (title+desc+actions).
func notificationCardHeight() float64 { return 88 }

func (in *NotificationHostInstance) refresh() {
	n := in.Count()
	h := float64(n) * (notificationCardHeight() + 16)
	if h < 1 {
		h = 1
	}
	in.face = prim.NewCustomPaint(in.width, h, in.paint, true, nil)
	in.face.SetDebugName("notification-host")
	in.outer = in.face
}

// paint draws the corner notification cards.
func (in *NotificationHostInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	t := in.ctx.Theme
	cards := in.core.Notifications()
	cardH := notificationCardHeight()
	for i, n := range cards {
		y := float64(i) * (cardH + 16)
		bg := t.ColorBgElevated
		rendering.FillRoundRect(pc, 0, y, size.Width, cardH, t.RadiusLG, bg.R, bg.G, bg.B, bg.A)
		// 图标。
		iconCol := t.ColorPrimary
		switch n.Type {
		case NoticeQueueNotificationSuccess:
			iconCol = t.ColorSuccess
		case NoticeQueueNotificationError:
			iconCol = t.ColorError
		case NoticeQueueNotificationWarning:
			iconCol = t.ColorWarning
		}
		rendering.FillCircle(pc, 24, y+24, 8, iconCol.R, iconCol.G, iconCol.B, iconCol.A)
		// title。
		in.paintText(pc, n.Title, 44, y+20, t.FontSizeLG, t.ColorTextHeading, 600)
		// description。
		in.paintText(pc, n.Description, 44, y+44, t.FontSize, t.ColorText, 400)
		// 关闭图标。
		if n.Closable {
			rendering.FillRect(pc, size.Width-28, y+16, 12, 12, t.ColorText.R, t.ColorText.G, t.ColorText.B, t.ColorText.A*0.6)
		}
		// 进度条（ShowProgress）。
		if n.ShowProgress {
			ratio := 0.6
			if n.Duration > 0 {
				ratio = n.Remaining / n.Duration
			}
			rendering.FillRect(pc, 0, y+cardH-3, size.Width*ratio, 3, t.ColorPrimary.R, t.ColorPrimary.G, t.ColorPrimary.B, t.ColorPrimary.A)
		}
	}
}

func (in *NotificationHostInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color, weight int) {
	if text == "" {
		return
	}
	w := 400
	if weight > 400 {
		w = 600
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: prim.FontWeight(w)}, Seed: in.ctx.Theme})
	th := fontSize * in.ctx.Theme.LineHeight
	lbl.SetOffset(rendering.Point{X: x, Y: cy - th/2})
	lbl.Paint(pc)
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
	n := in.Count()
	h := float64(n) * (notificationCardHeight() + 16)
	if h < 1 {
		h = 1
	}
	return in.width, h
}

// updateProps swaps props and refreshes.
func (in *NotificationHostInstance) updateProps(p NoticeQueueProps) {
	in.props = p
	in.core.Update(in.ctx, p)
	in.refresh()
}
