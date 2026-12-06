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
}

// BuildMessageHost constructs one Message host render subtree.
func BuildMessageHost(ctx ScopeCtx, p NoticeQueueProps) *MessageHostInstance {
	c := ctx.Normalize()
	in := &MessageHostInstance{props: p, ctx: c}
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
		w := in.widths[i]
		x := (size.Width - w) / 2
		rendering.FillRoundRect(pc, x, y, w, ch.RowH, ch.Radius, ch.Bg.R, ch.Bg.G, ch.Bg.B, ch.Bg.A)
		col := NoticeQueueMessageIconBg(in.ctx.Theme, m.Type)
		iconX := x + ch.PadH
		iconY := y + (ch.RowH-ch.IconSize)/2
		name := messageIconName(m)
		if !prim.PaintAntdIcon(pc, ch.IconSize, name, "outlined", col, col, false) {
			rendering.FillCircle(pc, iconX+ch.IconSize/2, iconY+ch.IconSize/2, ch.IconSize/2, col.R, col.G, col.B, col.A)
		}
		tx := iconX + ch.IconSize + ch.Gap
		in.paintText(pc, m.Content, tx, y+(ch.RowH-ch.LineH)/2)
	}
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

func (in *MessageHostInstance) paintText(pc *rendering.PaintContext, text string, x, y float64) {
	if text == "" {
		return
	}
	ch := in.chrome
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: ch.FontSize, Color: ch.Text, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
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
