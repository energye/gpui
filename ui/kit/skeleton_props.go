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
	// Children is the real content face（loading=false 时直出）.
	Children Widget
	Styles   SkeletonStyles
	TrackID  string
}

// SkeletonStyles typed semantic overrides（C11）.
type SkeletonStyles struct {
	Bg *theme.Color
}

// DefaultSkeletonProps returns official defaults (title+paragraph, no avatar).
func DefaultSkeletonProps() SkeletonProps {
	return SkeletonProps{Title: true, Paragraph: true}
}
