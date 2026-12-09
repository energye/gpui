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

// pagination_props.go — Pagination 配置面（官方 PaginationProps）。

// PaginationItemType identifies one item passed to ItemRender.
type PaginationItemType string

const (
	PaginationItemPage PaginationItemType = "page"
	PaginationItemPrev PaginationItemType = "prev"
	PaginationItemNext PaginationItemType = "next"
)

// PaginationItemRender customizes one pagination item（official itemRender:
// (page, type, originalElement) => ReactNode）. Returning nil keeps the
// built-in item (desktop typed convention; official null hides it).
type PaginationItemRender func(page int, itemType PaginationItemType, original Widget) Widget

// PaginationProps configures one Pagination (official PaginationProps).
type PaginationProps struct {
	Total           int
	Current         int
	CurrentSet      bool
	DefaultCurrent  int
	PageSize        int
	PageSizeSet     bool
	DefaultPageSize int
	Size            string // large | medium | small
	SizeSet         bool   // 显式尺寸（区分默认 sentinel medium）
	// Responsive 在 xs 断点且未显式尺寸时切 small（官方 responsive）。
	Responsive bool
	// Screens 视口断点图（Window.Screens 或 ScreensOf(width)）。
	Screens         ScreenMap
	Simple          bool
	ShowSizeChanger bool
	// TotalBoundaryShowSizeChanger >0 时：Total 超过该值自动显示 size changer
	// （官方 totalBoundaryShowSizeChanger；0=仅显式 ShowSizeChanger 开启）。
	TotalBoundaryShowSizeChanger int
	ShowQuickJumper              bool
	ShowTotal                    bool
	ShowLessItems                bool
	HideOnSinglePage             bool
	Disabled                     bool
	PageSizeOptions              []int
	Align                        string // start | center | end
	// ItemRender customizes page/prev/next item content（Widget slot）.
	ItemRender       PaginationItemRender
	OnChange         func(page, pageSize int)
	OnShowSizeChange func(current, size int)
	TrackID          string
}

// DefaultPaginationProps returns antd 6.5.1 aligned defaults.
func DefaultPaginationProps() PaginationProps {
	return PaginationProps{
		Size:            "medium",
		DefaultCurrent:  1,
		DefaultPageSize: 10,
		PageSizeOptions: []int{10, 20, 50, 100},
	}
}

// PaginationShowSizeChanger reports whether the size changer shows.
func PaginationShowSizeChanger(p PaginationProps) bool {
	if p.ShowSizeChanger {
		return true
	}
	return p.TotalBoundaryShowSizeChanger > 0 && p.Total > p.TotalBoundaryShowSizeChanger
}

// PaginationCurrent resolves the current page (controlled wins).
func PaginationCurrent(p PaginationProps) int {
	cur := p.DefaultCurrent
	if p.CurrentSet {
		cur = p.Current
	}
	if cur < 1 {
		cur = 1
	}
	return cur
}

// PaginationPageSize resolves the page size (controlled wins).
func PaginationPageSize(p PaginationProps) int {
	ps := p.DefaultPageSize
	if p.PageSizeSet {
		ps = p.PageSize
	}
	if ps < 1 {
		ps = 10
	}
	return ps
}

// PaginationPageCount returns the total number of pages.
func PaginationPageCount(p PaginationProps) int {
	ps := PaginationPageSize(p)
	if ps <= 0 {
		return 0
	}
	n := (p.Total + ps - 1) / ps
	if n < 0 {
		n = 0
	}
	return n
}

// PaginationSize resolves the effective size tier. DefaultPaginationProps
// stores "medium" as a sentinel; unless the caller passed a size explicitly,
// responsive + xs resolves small (official isSmall rule).
func PaginationSize(p PaginationProps) string {
	size := p.Size
	if size == "" || (size == "medium" && !p.SizeSet) {
		if p.Responsive && p.Screens["xs"] {
			return "small"
		}
		return "medium"
	}
	if size == "small" {
		return "small"
	}
	if size == "large" {
		return "large"
	}
	return "medium"
}

// PaginationItemSize resolves the item edge (itemSize=controlHeight etc).
func PaginationItemSize(p PaginationProps, medium, small, large float64) float64 {
	switch PaginationSize(p) {
	case "small":
		return small
	case "large":
		return large
	default:
		return medium
	}
}
