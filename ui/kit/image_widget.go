//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under the Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// 实现模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）。

import (
	"fmt"
	"github.com/energye/gpui/render"
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// image_widget.go — Image 基础显示面 + preview 浮层全家桶（DIFF-003：
// mask + 缩放/旋转/拖动工具栏 + PreviewGroup 前后切换/计数，经 F4 PopupHost
// 全窗出流）。

var errImageLoad = fmt.Errorf("image: no source buffer")

// popupRegistered reports whether id is present in the popup registry.
func popupRegistered(reg *PopupRegistry, id string) bool {
	if reg == nil {
		return false
	}
	for _, e := range reg.Entries() {
		if e.ID == id {
			return true
		}
	}
	return false
}

// Image builds one antd Image.
func Image(props ImageProps) Widget { return imageWidget{props: props} }

type imageWidget struct{ props ImageProps }

func (w imageWidget) CreateState() State { return &imageState{props: w.props} }

type imageState struct {
	StateBase
	props ImageProps
	// preview 活态。
	open      bool
	scale     float64
	rotate    int // 90° 步进
	tx, ty    float64
	current   int
	popups    *PopupRegistry
	popupID   string
	vw, vh    float64
	scroll    float64
	seed      theme.Tokens
	face      Face
	removeKey func()
}

func (s *imageState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(imageWidget); ok {
		s.props = w.props
	}
}

func (s *imageState) Build(ctx BuildContext) Widget {
	p := s.props
	seed := ctx.Theme()
	s.seed = seed
	s.face = ctx.Face()
	r := ResolveImage(seed, p)
	if p.PlaceholderProgress != nil {
		w, h := r.W, r.H
		if w <= 0 {
			w = 200
		}
		if h <= 0 {
			h = 200
		}
		return imageProgressWidget{Props: *p.PlaceholderProgress, W: w, H: h, TrackID: p.TrackID}
	}
	if s.popupID == "" {
		s.popupID = "image-preview-" + p.TrackID
	}
	if s.scale <= 0 {
		s.scale = 1
	}
	if p.PreviewCfg.OpenSet {
		s.open = p.PreviewCfg.Open
	}

	// 官方 img 层：SetImage（error 态走 fallback/占位）。
	im := rendering.NewRenderImage(r.W, r.H)
	if p.Alt != "" {
		im.SetDebugName("image-" + p.Alt)
	}
	switch {
	case p.SrcBuf != nil:
		im.SetImage(p.SrcBuf)
	case p.FallbackBuf != nil:
		im.SetImage(p.FallbackBuf) // error → fallback 链
		if p.OnError != nil {
			p.OnError(errImageLoad)
		}
	default:
		im.SetImage(nil)
		if p.OnError != nil {
			p.OnError(errImageLoad)
		}
	}
	ro := rendering.RenderObject(im)
	if r.Radius > 0 {
		clip := rendering.NewRenderClipRRect(ro)
		clip.FixedWidth, clip.FixedHeight = r.W, r.H
		clip.Radius = r.Radius
		ro = clip
	}
	imgW := renderObjectWidget{ro: ro}

	// placeholder 垫层（官方 placeholder 在 img 下层）：无图时直出垫层。
	var base Widget
	if p.SrcBuf == nil && p.Placeholder != nil {
		base = Stack(
			PositionedSize(0, 0, r.W, r.H, p.Placeholder),
			PositionedSize(0, 0, r.W, r.H, imgW),
		)
	} else {
		base = imgW
	}
	// 点击打开预览（官方 preview 默认 true）。
	if p.Preview && p.SrcBuf != nil {
		base = GestureBox(base, GestureProps{Label: "image-" + p.TrackID, OnTap: func() { s.openPreview() }})
	}

	// 窗口 popup 接线 + Esc 关闭。
	if w := ctx.Window(); w != nil {
		s.popups = w.Popups()
		if a, b := w.Size(); a > 0 && b > 0 {
			s.vw, s.vh = float64(a), float64(b)
		}
		s.scroll = w.PageScrollY()
		if s.open && !popupRegistered(s.popups, s.popupID) {
			s.open = false
		}
		s.syncPopup()
		if s.open && s.removeKey == nil {
			s.removeKey = w.AddKeyHandler(func(ev input.KeyEvent) bool {
				if ev.Key == input.KeyEscape && ev.Pressed {
					s.closePreview()
					return true
				}
				return false
			})
		}
		if !s.open && s.removeKey != nil {
			s.removeKey()
			s.removeKey = nil
		}
	}
	return base
}

func (s *imageState) Dispose() {
	if s.removeKey != nil {
		s.removeKey()
		s.removeKey = nil
	}
	if s.popups != nil {
		s.popups.Clear(s.popupID)
	}
}

// previewItems resolves the preview group images（空=单图）.
func (s *imageState) previewItems() []*render.ImageBuf {
	if len(s.props.PreviewItems) > 0 {
		return s.props.PreviewItems
	}
	if s.props.SrcBuf != nil {
		return []*render.ImageBuf{s.props.SrcBuf}
	}
	return nil
}

func (s *imageState) openPreview() {
	if s.open {
		return
	}
	if s.props.PreviewCurrentSet {
		s.current = s.props.PreviewCurrent
	}
	s.open = true
	s.scale = 1
	s.rotate = 0
	s.tx, s.ty = 0, 0
	if s.props.PreviewCfg.OnOpenChange != nil {
		s.props.PreviewCfg.OnOpenChange(true)
	}
	s.syncPopup()
	s.SetState(func() {})
}

func (s *imageState) closePreview() {
	if !s.open {
		return
	}
	s.open = false
	if s.props.PreviewCfg.OnOpenChange != nil {
		s.props.PreviewCfg.OnOpenChange(false)
	}
	if s.popups != nil {
		s.popups.Clear(s.popupID)
	}
	if s.removeKey != nil {
		s.removeKey()
		s.removeKey = nil
	}
	s.SetState(func() {})
}

// syncPopup registers the full-window preview overlay.
func (s *imageState) syncPopup() {
	if s.popups == nil {
		return
	}
	if !s.open {
		s.popups.Clear(s.popupID)
		return
	}
	vw, vh := s.vw, s.vh
	if vw <= 0 || vh <= 0 {
		vw, vh = 1200, 800
	}
	// 全窗锚（页面坐标 = 窗口坐标 + 滚动；PopupHost 会减回滚动）。
	anchor := rendering.NewRect(0, s.scroll, vw, s.scroll+vh)
	s.popups.Set(s.popupID, PopupEntry{
		Anchor: anchor, Width: vw, Height: vh,
		Placement: overlay.TopLeft,
		Content:   s.previewWidget(vw, vh),
		OnDismiss: s.closePreview,
	})
}

// previewWidget delegates the shared full-window overlay (A7 extraction);
// transform/open state stays in this Image instance.
func (s *imageState) previewWidget(vw, vh float64) Widget {
	items := s.previewItems()
	if s.props.SrcBuf == nil && len(items) == 0 {
		return SizedBox(vw, vh, nil)
	}
	if s.current < 0 {
		s.current = 0
	}
	if s.current >= len(items) {
		s.current = len(items) - 1
	}
	cfg := s.props.PreviewCfg
	return ImagePreviewOverlay(ImagePreviewOverlayProps{
		TrackID: s.props.TrackID, Width: vw, Height: vh,
		Images: items, Current: s.current, Scale: s.scale, Rotate: s.rotate,
		OffsetX: s.tx, OffsetY: s.ty,
		Mask: cfg.Mask, MaskSet: cfg.MaskSet,
		Movable: cfg.Movable, MovableSet: cfg.MovableSet,
		Cover: cfg.Cover, Actions: cfg.Actions, CloseIcon: cfg.CloseIcon, ImageRender: cfg.ImageRender,
		OnClose:  s.closePreview,
		OnZoom:   s.zoomBy,
		OnRotate: s.rotateBy,
		OnStep:   s.step,
		OnDrag: func(dx, dy float64) {
			s.tx += dx
			s.ty += dy
			s.emitTransform()
			s.syncPopup()
			s.SetState(func() {})
		},
	})
}

func (s *imageState) zoomBy(dir int) {
	step := s.props.PreviewCfg.ScaleStep
	if step <= 0 {
		step = 0.5
	}
	minScale := s.props.PreviewCfg.MinScale
	if minScale <= 0 {
		minScale = 1
	}
	maxScale := s.props.PreviewCfg.MaxScale
	if maxScale <= 0 {
		maxScale = 50
	}
	if dir > 0 {
		s.scale += step
	} else {
		s.scale -= step
	}
	if s.scale < minScale {
		s.scale = minScale
	}
	if s.scale > maxScale {
		s.scale = maxScale
	}
	s.emitTransform()
	s.syncPopup()
	s.SetState(func() {})
}

func (s *imageState) rotateBy(deg int) {
	s.rotate += deg
	s.emitTransform()
	s.syncPopup()
	s.SetState(func() {})
}

func (s *imageState) step(delta int) {
	n := s.current + delta
	if n < 0 || n >= len(s.previewItems()) {
		return
	}
	s.current = n
	s.scale = 1
	s.rotate = 0
	s.tx, s.ty = 0, 0
	if s.props.PreviewCfg.OnTransform != nil {
		s.props.PreviewCfg.OnTransform(ImageTransform{X: s.tx, Y: s.ty, Scale: s.scale, Rotate: float64(s.rotate)})
	}
	s.syncPopup()
	s.SetState(func() {})
}

func (s *imageState) emitTransform() {
	if s.props.PreviewCfg.OnTransform != nil {
		s.props.PreviewCfg.OnTransform(ImageTransform{X: s.tx, Y: s.ty, Scale: s.scale, Rotate: float64(s.rotate)})
	}
}
