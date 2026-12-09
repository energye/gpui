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

// steps_props.go — Steps 配置面（官方 StepsProps + StepItem）。

// StepsStatus is one step state (wait/process/finish/error).
type StepsStatus string

const (
	StepsWait    StepsStatus = "wait"
	StepsProcess StepsStatus = "process"
	StepsFinish  StepsStatus = "finish"
	StepsError   StepsStatus = "error"
)

// StepsItem is one step (official StepItem: title/subTitle/description/content/icon/disabled/status).
type StepsItem struct {
	Title       string
	SubTitle    string
	Description string
	Content     string
	Icon        bool // desktop: reserve icon band
	Disabled    bool
	Status      StepsStatus
	StatusSet   bool
}

// StepsProps configures one Steps (official StepsProps).
type StepsProps struct {
	Items          []StepsItem
	Current        int
	CurrentSet     bool
	Initial        int
	Status         StepsStatus
	StatusSet      bool
	Orientation    string // horizontal | vertical
	Type           string // default | dot | inline | navigation | panel
	Size           string // medium | small
	TitlePlacement string // horizontal | vertical
	Percent        float64
	PercentSet     bool
	MaxCount       int
	Responsive     bool
	Width          float64 // 宿主宽度（responsive <532 转垂直）
	// IconRender renders one step icon（official iconRender；nil=内置编号/勾/圆圈）.
	IconRender func(item StepsItem, index int, status StepsStatus) Widget
	OnChange   func(current int)
	TrackID    string
}

// DefaultStepsProps returns antd 6.5.1 aligned defaults.
func DefaultStepsProps() StepsProps {
	return StepsProps{
		Orientation:    "horizontal",
		Type:           "default",
		Size:           "medium",
		TitlePlacement: "horizontal",
		Status:         StepsProcess,
	}
}

// StepsIsVertical resolves the orientation.
func StepsIsVertical(p StepsProps) bool { return p.Orientation == "vertical" }

// StepsItemStatus resolves the status for the step at index i.
func StepsItemStatus(p StepsProps, i int) StepsStatus {
	if i < len(p.Items) && p.Items[i].StatusSet {
		return p.Items[i].Status
	}
	cur := p.Current
	if i < cur {
		return StepsFinish
	}
	if i == cur {
		if p.StatusSet {
			return p.Status
		}
		return StepsProcess
	}
	return StepsWait
}
