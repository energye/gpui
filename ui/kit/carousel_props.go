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

// carousel_props.go — Carousel 配置面（官方 CarouselProps）。

// CarouselPanel is one slide (title + body text).
type CarouselPanel struct {
	Title string
	Body  string
}

// CarouselProps configures one Carousel (official CarouselProps).
type CarouselProps struct {
	Panels         []CarouselPanel
	Current        int
	CurrentSet     bool
	DefaultCurrent int
	Autoplay       bool
	AutoplaySpeed  int  // ms default 3000
	DotDuration    bool // official autoplay={{dotDuration:true}}: active dot progress fill
	Dots           bool
	DotsSet        bool
	DotPlacement   string // top | bottom | start | end
	Arrows         bool
	Fade           bool
	Effect         string // scrollx | fade
	Infinite       bool
	InfiniteSet    bool
	Draggable      bool
	Speed          int // ms default 500
	Easing         string
	AdaptiveHeight bool
	WaitForAnimate bool
	Width          float64
	Height         float64
	OnChange       func(current int)
	BeforeChange   func(current, next int)
	TrackID        string
}

// DefaultCarouselProps returns antd 6.5.1 aligned defaults.
func DefaultCarouselProps() CarouselProps {
	return CarouselProps{
		AutoplaySpeed: 3000,
		DotPlacement:  "bottom",
		Effect:        "scrollx",
		Speed:         500,
		Easing:        "linear",
		Width:         480,
		Height:        200,
	}
}

// CarouselDots reports whether dots show (default true).
func CarouselDots(p CarouselProps) bool {
	if p.DotsSet {
		return p.Dots
	}
	return true
}

// CarouselInfinite reports whether infinite (default true).
func CarouselInfinite(p CarouselProps) bool {
	if p.InfiniteSet {
		return p.Infinite
	}
	return true
}

// CarouselCurrent resolves the current slide.
func CarouselCurrent(p CarouselProps) int {
	cur := p.DefaultCurrent
	if p.CurrentSet {
		cur = p.Current
	}
	n := len(p.Panels)
	if n == 0 {
		return 0
	}
	if cur < 0 {
		cur = 0
	}
	if cur >= n {
		cur = n - 1
	}
	return cur
}
