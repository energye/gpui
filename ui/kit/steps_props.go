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

import "sort"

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
	ellipsis    bool // internal collapsed-range marker (maxCount)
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
	Variant        string // filled | outlined（inline/panel 样式）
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

// StepsCollapseIndexes returns the visible original indexes for maxCount,
// with -1 marking one collapsed ellipsis between non-contiguous neighbors
// (official getCollapsedIndexes algorithm).
func StepsCollapseIndexes(total, current, maxCount int) []int {
	if total <= 0 {
		return nil
	}
	safeCurrent := current
	if safeCurrent < 0 {
		safeCurrent = 0
	}
	if safeCurrent > total-1 {
		safeCurrent = total - 1
	}
	target := maxCount
	if target > total {
		target = total
	}
	set := map[int]bool{0: true, safeCurrent: true, total - 1: true}
	for distance := 1; len(set) < target && distance < total; distance++ {
		for _, idx := range []int{safeCurrent - distance, safeCurrent + distance, distance, total - 1 - distance} {
			if len(set) >= target {
				break
			}
			if idx >= 0 && idx < total {
				set[idx] = true
			}
		}
	}
	indexes := make([]int, 0, len(set))
	for idx := range set {
		indexes = append(indexes, idx)
	}
	sort.Ints(indexes)
	out := make([]int, 0, len(indexes)+2)
	for i, idx := range indexes {
		if i > 0 && idx-indexes[i-1] > 1 {
			out = append(out, -1)
		}
		out = append(out, idx)
	}
	return out
}

// StepsDisplayItems expands StepsCollapseIndexes into render items and
// original-index map; ellipsis items carry status/disabled per official.
func StepsDisplayItems(p StepsProps) ([]StepsItem, []int) {
	if p.MaxCount < 3 || len(p.Items) <= p.MaxCount {
		items := append([]StepsItem(nil), p.Items...)
		origin := make([]int, len(items))
		for i := range origin {
			origin[i] = i
		}
		return items, origin
	}
	indexes := StepsCollapseIndexes(len(p.Items), p.Current, p.MaxCount)
	items := make([]StepsItem, 0, len(indexes))
	origin := make([]int, 0, len(indexes))
	lastReal := -1
	for pos, idx := range indexes {
		if idx >= 0 {
			items = append(items, p.Items[idx])
			origin = append(origin, idx)
			lastReal = idx
			continue
		}
		nextReal := -1
		for j := pos + 1; j < len(indexes); j++ {
			if indexes[j] >= 0 {
				nextReal = indexes[j]
				break
			}
		}
		status := StepsWait
		if lastReal >= 0 && nextReal > lastReal {
			for _, it := range p.Items[lastReal+1 : nextReal] {
				if it.StatusSet && it.Status == StepsError {
					status = StepsError
					break
				}
			}
			if status != StepsError && nextReal-1 < p.Current {
				status = StepsFinish
			}
		}
		items = append(items, StepsItem{Status: status, StatusSet: true, Disabled: true, ellipsis: true})
		origin = append(origin, -1)
	}
	return items, origin
}

// StepsVariant resolves the style variant (default filled).
func StepsVariant(p StepsProps) string {
	if p.Variant == "" {
		return "filled"
	}
	return p.Variant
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
