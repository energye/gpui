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

// ResolvedImage is the theme-resolved Image face（官方 image/style/index.ts
// 基础面：root 无圆角（img 直角）；width/height 显式或缓冲原始尺寸）.
type ResolvedImage struct {
	W, H     float64
	Radius   float64 // styles 覆盖（默认 0 直角，同官方基础面）
	HasImage bool
}

// ResolveImage merges props > theme seed.
func ResolveImage(seed theme.Tokens, p ImageProps) ResolvedImage {
	r := ResolvedImage{
		W:        p.Width,
		H:        p.Height,
		HasImage: p.SrcBuf != nil || p.FallbackBuf != nil,
	}
	if p.SrcBuf != nil {
		if r.W <= 0 {
			r.W = float64(p.SrcBuf.Width())
		}
		if r.H <= 0 {
			r.H = float64(p.SrcBuf.Height())
		}
	} else if p.FallbackBuf != nil {
		if r.W <= 0 {
			r.W = float64(p.FallbackBuf.Width())
		}
		if r.H <= 0 {
			r.H = float64(p.FallbackBuf.Height())
		}
	}
	if p.Styles.Radius != nil {
		r.Radius = *p.Styles.Radius
	}
	_ = seed
	return r
}
