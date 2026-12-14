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

// SkeletonTitleWidth is the official default title width per avatar/paragraph
// combination（官方 getTitleBasicProps）.
type SkeletonTitleWidth string

// Skeleton paragraph rows defaults（官方 getParagraphBasicProps）.
const (
	skeletonRowsWithAvatar    = 2
	skeletonRowsWithoutAvatar = 3
)

// SkeletonProps configures one antd Skeleton（官方 API：active/avatar/loading/
// paragraph/round/title；Avatar/Paragraph/Element 子组件面 DIFF-003）.
type SkeletonProps struct {
	// Loading gates the real content face（官方 loading：true=骨架 false=children）.
	Loading bool
	// Active enables the pulse gradient animation（默认 false 静态底）.
	Active bool
	// Avatar shows the avatar circle.
	Avatar bool
	// Title shows the title bar（默认 true）.
	Title    bool
	TitleSet bool
	// Paragraph shows the paragraph bars（默认 true）.
	Paragraph    bool
	ParagraphSet bool
	// Round rounds the block corners（blockRadius→borderRadius）.
	Round bool
	// TitleWidthPct overrides the title width percent（官方 title.width 百分比）.
	TitleWidthPct float64
	// ParagraphRows overrides the row count.
	ParagraphRows    int
	ParagraphRowsSet bool
	// ParagraphWidths overrides per-row widths（官方 paragraph.width 数组：
	// "61%" 百分比或 "120"/"120px" 固定像素；空项走默认行宽）.
	ParagraphWidths []string
	// Children is the real content face（loading=false 时直出）.
	Children Widget
	Styles   SkeletonStyles
	TrackID  string
	// element fields are set by the Skeleton.Element constructors.
	elementW      float64
	elementH      float64
	elementRadius float64
	elementCircle bool
}

// SkeletonElementProps configures one Skeleton element subcomponent
// (Avatar/Button/Input/Image/Node/Element).
type SkeletonElementProps struct {
	Active  bool
	Size    string // large | medium | small
	SizeNum float64
	Shape   string // circle | square | round | default
	Block   bool
	Width   float64
	Height  float64
	// Child renders inside Skeleton.Node（官方 children）.
	Child   Widget
	TrackID string
}

// SkeletonAvatar builds Skeleton.Avatar.
func SkeletonAvatar(p SkeletonElementProps) Widget { return skeletonElementWidget("avatar", p) }

// SkeletonButton builds Skeleton.Button.
func SkeletonButton(p SkeletonElementProps) Widget { return skeletonElementWidget("button", p) }

// SkeletonInput builds Skeleton.Input.
func SkeletonInput(p SkeletonElementProps) Widget { return skeletonElementWidget("input", p) }

// SkeletonImage builds Skeleton.Image.
func SkeletonImage(p SkeletonElementProps) Widget { return skeletonElementWidget("image", p) }

// SkeletonNode builds Skeleton.Node（children 居中覆盖）.
func SkeletonNode(p SkeletonElementProps) Widget { return skeletonElementWidget("node", p) }

// SkeletonElement builds the raw Skeleton.Element span.
func SkeletonElement(p SkeletonElementProps) Widget { return skeletonElementWidget("element", p) }

func skeletonElementWidget(kind string, p SkeletonElementProps) Widget {
	return skeletonElementSpec{kind: kind, props: p}
}

type skeletonElementSpec struct {
	kind  string
	props SkeletonElementProps
}

func (w skeletonElementSpec) CreateState() State { return &skeletonElementState{spec: w} }

type skeletonElementState struct {
	StateBase
	spec skeletonElementSpec
}

func (s *skeletonElementState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(skeletonElementSpec); ok {
		s.spec = w
	}
}

func (s *skeletonElementState) Build(ctx BuildContext) Widget {
	p := s.spec.props
	seed := ctx.Theme()
	size := seed.ControlHeight
	if p.SizeNum > 0 {
		size = p.SizeNum
	}
	switch p.Size {
	case "large":
		size = seed.ControlHeightLG
	case "small":
		size = seed.ControlHeightSM
	}
	shape := p.Shape
	if shape == "" {
		shape = "default"
	}
	wd, h := size, size
	radius := seed.RadiusSM
	circle := shape == "circle"
	switch s.spec.kind {
	case "button":
		wd = size * 2
		if circle {
			wd = size
		} else if shape == "round" {
			radius = size
		}
	case "input":
		wd = size * 5
	case "image", "node", "element":
		base := seed.ControlHeight * 3
		wd, h = base, base
	}
	if p.Width > 0 {
		wd = p.Width
	}
	if p.Height > 0 {
		h = p.Height
	}
	if p.Block {
		wd = 0 // FillParent
	}
	if circle {
		radius = h / 2
	}
	skel := skeletonWidget{props: SkeletonProps{
		Loading: true, Active: p.Active,
		Title: false, TitleSet: true, Paragraph: false, ParagraphSet: true,
		TrackID:  p.TrackID,
		elementW: wd, elementH: h, elementRadius: radius, elementCircle: circle,
	}}
	if s.spec.kind == "node" && p.Child != nil {
		return Stack(skel, Center(p.Child))
	}
	return skel
}

// SkeletonStyles typed semantic overrides（C11）.
type SkeletonStyles struct {
	Bg *theme.Color
}

// DefaultSkeletonProps returns official defaults (title+paragraph, no avatar).
func DefaultSkeletonProps() SkeletonProps {
	return SkeletonProps{Title: true, Paragraph: true}
}
