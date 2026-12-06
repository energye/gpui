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

import "github.com/energye/gpui/ui/theme"

// Result status 面（官方 status：success/error/info/warning + 404/403/500
// 插画态；official Icon ReactNode 桌面类型化为内置图标名/插画）。
const (
	ResultStatusSuccess = "success"
	ResultStatusError   = "error"
	ResultStatusInfo    = "info"
	ResultStatusWarning = "warning"
	ResultStatus404     = "404"
	ResultStatus403     = "403"
	ResultStatus500     = "500"
)

// ResultProps configures one antd Result（官方 API 7 行）.
type ResultProps struct {
	Status   string // success | error | info | warning | 404 | 500 | 403
	Icon     string // 自定义图标名（覆盖 status 默认图标；outlined 语义随名）
	Title    string
	SubTitle string
	Extra    Widget // 操作区（Button 形态待 F2 挂账，语义面保真）
	Children Widget // body 内容区（bg colorFillAlter）
	Styles   ResultStyles
	TrackID  string
}

// ResultStyles typed semantic overrides（C11 styles 类型化最小面）.
type ResultStyles struct {
	IconColor *theme.Color
	// 官方 component token 等价面（componentToken demo）：标题/副标题/图标
	// 字号与 extra 外间距。
	TitleFontSize    *float64
	SubTitleFontSize *float64
	IconFontSize     *float64
	ExtraMarginTop   *float64
}

// DefaultResultProps returns official defaults (status info).
func DefaultResultProps() ResultProps { return ResultProps{Status: ResultStatusInfo} }
