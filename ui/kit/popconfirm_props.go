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

// popconfirm_props.go — Popconfirm 配置面（官方 PopconfirmProps = Tooltip 共享
// + title/description + 确认/取消按钮）。

// PopconfirmProps configures one Popconfirm.
type PopconfirmProps struct {
	Title       string
	Description string
	// ContentWidget replaces title/description message area（official
	// title/description ReactNode；桌面 Widget 槽）.
	ContentWidget Widget
	// IconWidget replaces the built-in icon（official icon ReactNode）.
	IconWidget         Widget
	OkText             string
	CancelText         string
	OkType             string // primary（默认）
	ShowCancel         bool
	ShowCancelSet      bool
	Icon               string // 图标名（antd 图标名，空=默认 ExclamationCircleFilled）
	IconColor          string // 图标色（空=colorWarning）
	NoIcon             bool   // 隐藏图标（官方 icon={null}）
	Disabled           bool
	Placement          TooltipPlacement
	Arrow              bool
	ArrowSet           bool
	ArrowPointAtCenter bool
	Open               bool
	OpenSet            bool
	DefaultOpen        bool
	Trigger            string
	Child              Widget
	OnConfirm          func()
	// OnConfirmAsync is the official promise form: while the channel is open
	// the OK button shows a loading spinner and the bubble stays open.
	OnConfirmAsync func() <-chan struct{}
	OnCancel       func()
	OnOpenChange       func(bool)
	TrackID            string
}

// DefaultPopconfirmProps returns antd 6.5.1 aligned defaults.
func DefaultPopconfirmProps() PopconfirmProps {
	return PopconfirmProps{
		// 文案留空 → 绘制时走 locale（Popconfirm.okText/cancelText），显式 props 覆盖仍优先。
		OkText:     "",
		CancelText: "",
		OkType:     "primary",
		ShowCancel: true,
		Icon:       "exclamation-circle",
		Placement:  TooltipTop,
		Arrow:      true,
		Trigger:    "click",
	}
}

// ResolvePopconfirmLocale resolves the default ok/cancel labels from locale.
func ResolvePopconfirmLocale(lang string) (ok, cancel string) {
	return LocaleText(lang, "Popconfirm.okText"), LocaleText(lang, "Popconfirm.cancelText")
}

// PopconfirmShowCancel resolves whether the cancel button shows.
// PopconfirmArrowVisible resolves whether the caret shows（arrow 默认 true）.
func PopconfirmArrowVisible(p PopconfirmProps) bool {
	if p.ArrowSet {
		return p.Arrow
	}
	return true
}

func PopconfirmShowCancel(p PopconfirmProps) bool {
	if p.ShowCancelSet {
		return p.ShowCancel
	}
	return true
}
