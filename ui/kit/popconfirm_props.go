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
	OkText      string
	CancelText  string
	OkType      string // primary（默认）
	ShowCancel  bool
	ShowCancelSet bool
	Icon        string // 图标名（禁图资产）
	Disabled    bool
	Placement   TooltipPlacement
	Open        bool
	OpenSet     bool
	DefaultOpen bool
	Trigger     string
	Child       Widget
	OnConfirm   func()
	OnCancel    func()
	OnOpenChange func(bool)
	TrackID     string
}

// DefaultPopconfirmProps returns antd 6.5.1 aligned defaults.
func DefaultPopconfirmProps() PopconfirmProps {
	return PopconfirmProps{
		OkText:     "OK",
		CancelText: "Cancel",
		OkType:     "primary",
		ShowCancel: true,
		Icon:       "exclamation-circle",
		Placement:  TooltipTop,
		Trigger:    "click",
	}
}

// PopconfirmShowCancel resolves whether the cancel button shows.
func PopconfirmShowCancel(p PopconfirmProps) bool {
	if p.ShowCancelSet {
		return p.ShowCancel
	}
	return true
}
