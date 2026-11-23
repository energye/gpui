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

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// MessageHostInstance owns one mounted Message host render tree.
type MessageHostInstance struct {
	core   *NoticeQueueInstance
	props  NoticeQueueProps
	ctx    ScopeCtx
	face   *rendering.RenderBox
	outer  rendering.RenderObject
	rowH   float64
	width  float64
}

// BuildMessageHost constructs one Message host render subtree.
func BuildMessageHost(ctx ScopeCtx, p NoticeQueueProps) *MessageHostInstance {
	c := ctx.Normalize()
	in := &MessageHostInstance{props: p, ctx: c}
	in.core = BuildNoticeQueue(c, p)
	in.rowH = 40
	in.width = 360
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
	h := in.core.OpenMessage(cfg)
	in.refresh()
	return h
}

// RefreshForFacts rebuilds the paint face after Core mutations (test/facts).
func (in *MessageHostInstance) RefreshForFacts() { in.refresh() }

// Count reports the live message count.
func (in *MessageHostInstance) Count() int { return len(in.core.Messages()) }

func (in *MessageHostInstance) refresh() {
	n := in.Count()
	h := float64(n) * (in.rowH + 8)
	if h < 1 {
		h = 1
	}
	in.face = prim.NewCustomPaint(in.width, h, in.paint, true, nil)
	in.face.SetDebugName("message-host")
	in.outer = in.face
}

// paint draws the top-centered toast stack.
func (in *MessageHostInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	t := in.ctx.Theme
	msgs := in.core.Messages()
	for i, m := range msgs {
		y := float64(i) * (in.rowH + 8)
		bg := t.ColorBgElevated
		rendering.FillRoundRect(pc, 0, y, size.Width, in.rowH, t.RadiusLG, bg.R, bg.G, bg.B, bg.A)
		// 图标色（按类型）。
		iconCol := t.ColorPrimary
		switch m.Type {
		case NoticeQueueMessageSuccess:
			iconCol = t.ColorSuccess
		case NoticeQueueMessageError:
			iconCol = t.ColorError
		case NoticeQueueMessageWarning:
			iconCol = t.ColorWarning
		}
		rendering.FillCircle(pc, 20, y+in.rowH/2, 7, iconCol.R, iconCol.G, iconCol.B, iconCol.A)
		in.paintText(pc, m.Content, 36, y+in.rowH/2, t.FontSize, t.ColorText)
	}
}

func (in *MessageHostInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400}, Seed: in.ctx.Theme})
	th := fontSize * in.ctx.Theme.LineHeight
	lbl.SetOffset(rendering.Point{X: x, Y: cy - th/2})
	lbl.Paint(pc)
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
	n := in.Count()
	h := float64(n) * (in.rowH + 8)
	if h < 1 {
		h = 1
	}
	return in.width, h
}

// updateProps swaps props and refreshes.
func (in *MessageHostInstance) updateProps(p NoticeQueueProps) {
	in.props = p
	in.core.Update(in.ctx, p)
	in.refresh()
}
