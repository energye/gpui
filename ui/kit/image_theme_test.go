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

import (
	"testing"

	"github.com/energye/gpui/render"
	"github.com/energye/gpui/ui/theme"
)

func testImageBuf(w, h int) *render.ImageBuf {
	buf, err := render.NewImageBuf(w, h, render.FormatRGBA8)
	if err != nil {
		return nil
	}
	return buf
}

func TestResolveImage_Sizes(t *testing.T) {
	seed := theme.DefaultTokens()
	// 缓冲原始尺寸兜底。
	r := ResolveImage(seed, ImageProps{SrcBuf: testImageBuf(200, 135)})
	if r.W != 200 || r.H != 135 {
		t.Fatalf("native size = %v×%v", r.W, r.H)
	}
	// 显式覆盖。
	r = ResolveImage(seed, ImageProps{SrcBuf: testImageBuf(200, 135), Width: 100})
	if r.W != 100 || r.H != 135 {
		t.Fatalf("width override = %v×%v", r.W, r.H)
	}
	// 无图 error 面。
	r = ResolveImage(seed, ImageProps{})
	if r.HasImage {
		t.Fatalf("empty props has image")
	}
	if r.W != 0 || r.H != 0 {
		t.Fatalf("empty size = %v×%v", r.W, r.H)
	}
}

func TestResolveImage_FallbackAndRadius(t *testing.T) {
	seed := theme.DefaultTokens()
	// fallback 尺寸兜底。
	r := ResolveImage(seed, ImageProps{FallbackBuf: testImageBuf(120, 90)})
	if r.W != 120 || r.H != 90 || !r.HasImage {
		t.Fatalf("fallback size = %v×%v has=%v", r.W, r.H, r.HasImage)
	}
	// radius 覆盖。
	rad := 8.0
	r = ResolveImage(seed, ImageProps{SrcBuf: testImageBuf(10, 10), Styles: ImageStyles{Radius: &rad}})
	if r.Radius != 8 {
		t.Fatalf("radius override = %v", r.Radius)
	}
	// 默认直角（官方基础面）。
	r = ResolveImage(seed, ImageProps{SrcBuf: testImageBuf(10, 10)})
	if r.Radius != 0 {
		t.Fatalf("default radius = %v", r.Radius)
	}
}

// preview 控制：打开/关闭、缩放步进与钳制、旋转 90°。
func TestImagePreviewControls(t *testing.T) {
	s := &imageState{props: ImageProps{Preview: true}}
	s.scale = 1
	s.openPreview()
	if !s.open {
		t.Fatal("openPreview must open")
	}
	s.zoomBy(1)
	if s.scale != 1.5 {
		t.Fatalf("zoom in scale = %v want 1.5", s.scale)
	}
	s.rotateBy(90)
	if s.rotate != 90 {
		t.Fatalf("rotate = %v want 90", s.rotate)
	}
	s.closePreview()
	if s.open {
		t.Fatal("closePreview must close")
	}
	// 缩放钳制 [min,max]。
	s2 := &imageState{props: ImageProps{Preview: true, PreviewCfg: ImagePreviewConfig{ScaleStep: 0.5, MinScale: 1, MaxScale: 2}}}
	s2.scale = 1
	for i := 0; i < 10; i++ {
		s2.zoomBy(1)
	}
	if s2.scale != 2 {
		t.Fatalf("maxScale clamp = %v want 2", s2.scale)
	}
	for i := 0; i < 10; i++ {
		s2.zoomBy(-1)
	}
	if s2.scale != 1 {
		t.Fatalf("minScale clamp = %v want 1", s2.scale)
	}
}
