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

// 实现模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）。

import "strconv"

// app_component.go — antd App（6.5.1）：外壳 + 子树级 message/notification/modal
// 宿主 + `App.useApp()` 等价控制器。App 自身无独立几何（wrapper），作用是把三个
// 通知类实例限定在 App 子树内并暴露控制接口；子内容复用 caller 提供 Widget。

// AppController is the App.useApp() equivalent：子树通过它触发 message/notification/modal。
type AppController struct {
	inst *AppInstance
}

func (c *AppController) bind(in *AppInstance) {
	if c != nil {
		c.inst = in
	}
}

// Message opens one toast through the App-scoped message host.
func (c *AppController) Message(p MessageProps) {
	if c != nil && c.inst != nil {
		c.inst.ShowMessage(p)
	}
}

// Notification opens one card through the App-scoped notification host.
func (c *AppController) Notification(p NotificationProps) {
	if c != nil && c.inst != nil {
		c.inst.ShowNotification(p)
	}
}

// Modal opens one confirm-family dialog through the App-scoped modal host.
func (c *AppController) Modal(cfg ModalHostConfirmConfig) {
	if c != nil && c.inst != nil {
		c.inst.ShowModal(cfg)
	}
}

// Success is sugar for a success toast (3s).
func (c *AppController) Success(content string) {
	c.Message(MessageProps{Content: content, Type: NoticeQueueMessageSuccess, Duration: 3, DurationSet: true})
}

// Info is sugar for an info notification (4.5s).
func (c *AppController) Info(title, desc string) {
	c.Notification(NotificationProps{Title: title, Description: desc, Type: NoticeQueueNotificationInfo, Duration: 4.5, DurationSet: true})
}

// Warning is sugar for a warning modal.
func (c *AppController) Warning(title, content string) {
	c.Modal(ModalHostConfirmConfig{Kind: ModalHostKindWarning, Title: title, Content: content})
}

// AppInstance owns the App-scoped message/notification/modal hosts (headless
// facts + widget both build on it).
type AppInstance struct {
	props  AppProps
	ctx    ScopeCtx
	msg    *MessageHostInstance
	notif  *NotificationHostInstance
	modals []ModalHostConfirmConfig
	seq    int
	wake   func()
}

// BuildApp constructs one App instance (headless or widget-backed).
func BuildApp(ctx ScopeCtx, p AppProps) *AppInstance {
	in := &AppInstance{props: p, ctx: ctx}
	mq := DefaultNoticeQueueProps()
	if p.MessageMaxSet {
		mq.MaxCount = p.MessageMax
	}
	in.msg = BuildMessageHost(ctx, mq)
	nq := DefaultNoticeQueueProps()
	if p.NotificationPlacementSet {
		nq.NotificationPlacement = p.NotificationPlacement
		nq.NotificationPlaceSet = true
	}
	in.notif = BuildNotificationHost(ctx, nq)
	if p.Controller != nil {
		p.Controller.bind(in)
	}
	return in
}

// ShowMessage opens one toast.
func (in *AppInstance) ShowMessage(p MessageProps) {
	if in == nil || in.msg == nil {
		return
	}
	in.msg.OpenToast(p)
	in.requestWake()
}

// ShowNotification opens one notification card.
func (in *AppInstance) ShowNotification(p NotificationProps) {
	if in == nil || in.notif == nil {
		return
	}
	key := p.Key
	if key == "" {
		in.seq++
		key = "app-notif-" + strconv.Itoa(in.seq)
		p.Key = key
	}
	in.notif.OpenCard(p)
	in.requestWake()
}

// ShowModal opens one confirm-family dialog.
func (in *AppInstance) ShowModal(cfg ModalHostConfirmConfig) {
	if in == nil {
		return
	}
	in.modals = append(in.modals, cfg)
	in.requestWake()
}

func (in *AppInstance) requestWake() {
	if in.wake != nil {
		in.wake()
	}
}

// MessageCount / NotificationCount / ModalCount report the open item counts (facts).
func (in *AppInstance) MessageCount() int      { return in.msg.Count() }
func (in *AppInstance) NotificationCount() int { return in.notif.Count() }
func (in *AppInstance) ModalCount() int        { return len(in.modals) }

func (in *AppInstance) closeModal(idx int) {
	if idx < 0 || idx >= len(in.modals) {
		return
	}
	in.modals = append(in.modals[:idx], in.modals[idx+1:]...)
	in.requestWake()
}

func (in *AppInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 360
}

func (in *AppInstance) height() float64 {
	if in.props.Height > 0 {
		return in.props.Height
	}
	return 220
}

// BuildWidget renders the wrapper: 子内容 + 顶部居中 message + 角位 notification + 居中 modal.
func (in *AppInstance) BuildWidget() Widget {
	W, H := in.width(), in.height()
	var layers []Widget
	if in.props.Child != nil {
		layers = append(layers, in.props.Child)
	}
	if in.msg.Count() > 0 {
		mw, mh := in.msg.Size()
		layers = append(layers, PositionedSize((W-mw)/2, 8, mw, mh, renderObjectWidget{ro: in.msg.Outer()}))
	}
	if in.notif.Count() > 0 {
		nw, nh := in.notif.Size()
		x, y := in.notifAnchor(W, H, nw, nh)
		layers = append(layers, PositionedSize(x, y, nw, nh, renderObjectWidget{ro: in.notif.Outer()}))
	}
	for i := range in.modals {
		idx, cfg := i, in.modals[i]
		layers = append(layers, Modal(ModalProps{
			Open: true, OpenSet: true,
			Title: cfg.Title, Content: cfg.Content, OkText: cfg.OkText, CancelText: cfg.CancelText,
			OnOk:     func() { in.closeModal(idx) },
			OnCancel: func() { in.closeModal(idx) },
		}))
	}
	return SizedBox(W, H, Stack(layers...))
}

// notifAnchor maps the notification placement to a top-left corner offset.
func (in *AppInstance) notifAnchor(W, H, nw, nh float64) (x, y float64) {
	const pad = 8.0
	switch in.props.NotificationPlacement {
	case NoticeQueuePlacementTopLeft:
		x, y = pad, pad
	case NoticeQueuePlacementBottomLeft:
		x, y = pad, H-nh-pad
	case NoticeQueuePlacementBottomRight:
		x, y = W-nw-pad, H-nh-pad
	case NoticeQueuePlacementBottom:
		x, y = (W-nw)/2, H-nh-pad
	case NoticeQueuePlacementTop:
		x, y = (W-nw)/2, pad
	default: // topRight
		x, y = W-nw-pad, pad
	}
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	return x, y
}

// AppShell builds one antd App wrapper (stateful: owns one AppInstance).
// antd 名 App 与 kit 运行时类型 App 冲突 → 组件名 AppShell（语义等价 antd <App>）。
func AppShell(props AppProps) Widget { return appShellWidget{props: props} }

type appShellWidget struct{ props AppProps }

func (w appShellWidget) CreateState() State { return &appShellState{props: w.props} }

func (w appShellWidget) childWidget() Widget { return w.props.Child }

type appShellState struct {
	StateBase
	props AppProps
	inst  *AppInstance
}

func (s *appShellState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(appShellWidget); ok {
		s.props = w.props
	}
}

func (s *appShellState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildApp(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.props = s.props
		if s.props.Controller != nil {
			s.props.Controller.bind(s.inst)
		}
	}
	s.inst.wake = func() { s.SetState(func() {}) }
	return s.inst.BuildWidget()
}

func (s *appShellState) Dispose() {
	if s.inst != nil {
		s.inst.wake = nil
	}
	s.inst = nil
}
