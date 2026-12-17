//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// HbShaper — HarfBuzz Go 移植（go-text/typesetting/harfbuzz）驱动的 shaper。
//
// 分工对照（用户确认）：
//   - A 类（换用 HarfBuzz）：GSUB/GPOS 引擎、Indic/Arabic 复杂脚本、NFC、AAT…
//   - B 类（自研保留）：tt_*.go（TT 指令引擎）、autohint_*.go、光栅化、缓存层
//
// 缩放约定：Font.XScale/YScale = size<<12（16.12 定点，Position 单位为
// 1/4096 像素），输出像素 = Position >> hbScaleBits。高精度定点使 HbShaper
// 与自研 float64 全精度的 advance 误差趋近于零（÷4096 ≤ 0.0003px）。
package text

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"sync"

	"github.com/go-text/typesetting/font"
	ot "github.com/go-text/typesetting/font/opentype"
	hb "github.com/go-text/typesetting/harfbuzz"
	"github.com/go-text/typesetting/language"
)

// hbScaleBits is the fixed-point fraction bits for HarfBuzz positions
// (16.12: units of 1/4096 px, error ≤ 0.0003px vs float64).
const hbScaleBits = 12

// hbFont bundles the typesetting font.Face and its HarfBuzz wrapper.
type hbFont struct {
	face *font.Face
	hbf  *hb.Font
}

// hbFontKey identifies one parsed HarfBuzz face. A variable FontSource is
// shared by every weight; the variation hash keeps each instance's metrics,
// GSUB/GPOS FeatureVariations and advances separate.
type hbFontKey struct {
	source  *FontSource
	varHash uint64
}

// HbShaper implements the Shaper interface with the HarfBuzz Go port.
// It caches parsed fonts per FontSource + variation instance. Safe for
// concurrent use.
type HbShaper struct {
	mu    sync.RWMutex
	faces map[hbFontKey]*hbFont
	// buf 和 runesScratch 是 Shape 的工作缓冲，由 mu 保护复用（Shape 全程
	// 持锁）。Skia SkShaper_harfbuzz.cpp 同款：`HBBuffer fBuffer` 挂 shaper
	// 成员跨调用复用，Clear() 保留底层容量——滚动场景每行新行的整形不再
	// 逐次分配 Buffer 与 Info/Pos 扩容（hitch 分配削减专项）。
	buf          *hb.Buffer
	runesScratch []rune
}

// NewHbShaper creates a new HarfBuzz-backed shaper.
func NewHbShaper() *HbShaper {
	return &HbShaper{faces: make(map[hbFontKey]*hbFont)}
}

// Shape implements the Shaper interface.
func (s *HbShaper) Shape(text string, face Face) []ShapedGlyph {
	if text == "" || face == nil {
		return nil
	}
	// MultiFace has no single FontSource for HarfBuzz hbFont — fall through
	// to the builtin per-rune walk (the same rune→component resolution
	// DrawString uses). Hb shaping of the covering component faces is a
	// registered follow-up (complex-script runs on MultiFace).
	if mf, isMulti := face.(*MultiFace); isMulti {
		bs := &BuiltinShaper{}
		return bs.Shape(text, mf)
	}
	source := face.Source()
	if source == nil {
		return nil
	}
	// D2: the cached hbFont is SHARED per (source, variations); Shape sets its
	// scale for the current face size and then shapes with it. HarfBuzz treats
	// property mutation + use as two calls, so concurrent Shape calls on the
	// same source at different sizes race on XScale/YScale. Serialize the
	// whole shape (the external shape-result cache front-runs this in
	// production, so the critical section is cold).
	s.mu.Lock()
	defer s.mu.Unlock()
	hbf, err := s.getOrCreateHbFontLocked(source, face.Variations())
	if err != nil || hbf == nil {
		return nil
	}

	size := face.Size()
	// 16.12 定点缩放：Position 单位为 1/4096 像素（远高于 26.6，逼近
	// 自研 float64 全精度）。渲染层拿到像素后自行取整。
	hbf.hbf.XScale = int32(math.Round(size * (1 << hbScaleBits)))
	hbf.hbf.YScale = hbf.hbf.XScale

	runes := s.runesScratch[:0]
	for _, r := range text {
		runes = append(runes, r)
	}
	s.runesScratch = runes

	// Buffer 填充：跳过控制字符（与 OwnShaper runeToGlyphs 一致），
	// tab 映射为 space（advance 在输出阶段按 tab-stop 放大）。
	if s.buf == nil {
		s.buf = hb.NewBuffer()
	}
	buf := s.buf
	buf.Clear()
	buf.Flags = hb.Bot | hb.Eot
	buf.ClusterLevel = hb.MonotoneGraphemes
	buf.Props.Direction = hbDirection(face.Direction())
	buf.Props.Script = detectHBScript(runes)
	buf.Props.Language = language.NewLanguage(face.Language())

	var tabClusters []int
	for i, r := range runes {
		switch {
		case r == '\t':
			buf.AddRune(' ', i)
			tabClusters = append(tabClusters, i)
		case r < 0x20:
			continue // control chars dropped
		default:
			buf.AddRune(r, i)
		}
	}

	buf.Shape(hbf.hbf, hbFeatures(face.Features(), !face.Direction().IsHorizontal()))

	return hbToShapedGlyphs(buf, runes, size, tabClusters)
}

// ClearCache removes all cached font data.
func (s *HbShaper) ClearCache() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.faces = make(map[hbFontKey]*hbFont)
}

// RemoveSource removes cached data for a specific FontSource.
func (s *HbShaper) RemoveSource(source *FontSource) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key := range s.faces {
		if key.source == source {
			delete(s.faces, key)
		}
	}
}

// getOrCreateHbFontLocked parses a FontSource's raw data once per source and
// variation instance. Caller must hold s.mu (Shape serializes the shared
// hbFont scale mutation + shaping under the same lock).
func (s *HbShaper) getOrCreateHbFontLocked(source *FontSource, variations []FontVariation) (*hbFont, error) {
	key := hbFontKey{source: source, varHash: HashFontVariations(variations)}
	if e, ok := s.faces[key]; ok {
		return e, nil
	}
	e, err := buildHbFont(source, variations)
	if err != nil {
		return nil, err
	}
	s.faces[key] = e
	return e, nil
}

// byteSliceResource adapts the FontSource's backing bytes (mmap pages) to the
// typesetting Resource interfaces, including the optional zero-copy Bytes view.
type byteSliceResource struct {
	*bytes.Reader
	data []byte
}

func (r *byteSliceResource) Bytes() []byte { return r.data }

// buildHbFont parses raw font bytes with typesetting (TTF/OTF, TTC fallback).
func buildHbFont(source *FontSource, variations []FontVariation) (*hbFont, error) {
	if source == nil || len(source.data) == 0 {
		return nil, errors.New("text: empty font data")
	}
	// NewLoaders returns one cheap table-directory loader per face; NewFont
	// parses only the selected face. ParseTTC parsed every face in a
	// collection (a 10-face CJK TTC allocated ~220MB) while a FontSource
	// addresses exactly one collectionIndex. byteSliceResource lets the table
	// reader view the mmap'd bytes in place instead of copying a ~15MB CFF
	// table into the Go heap.
	res := &byteSliceResource{Reader: bytes.NewReader(source.data), data: source.data}
	loaders, err := ot.NewLoaders(res)
	if err != nil {
		return nil, err
	}
	if len(loaders) == 0 {
		return nil, errors.New("text: empty font collection")
	}
	idx := source.config.collectionIndex
	if idx < 0 || idx >= len(loaders) {
		idx = 0
	}
	loaders[idx].ViewTables()
	ft, err := font.NewFont(loaders[idx])
	if err != nil {
		return nil, err
	}
	f := font.NewFace(ft)
	if len(variations) > 0 {
		// hb.NewFont copies the face, and the shaper may run concurrently for
		// different weights. Build a private face with its own caches instead
		// of mutating the shared default face.
		vf := font.NewFace(f.Font)
		hbfVars := make([]font.Variation, len(variations))
		for i, v := range variations {
			hbfVars[i] = font.Variation{
				Tag:   font.Tag(binary.BigEndian.Uint32(v.Tag[:])),
				Value: v.Value,
			}
		}
		vf.SetVariations(hbfVars)
		f = vf
	}
	return &hbFont{face: f, hbf: hb.NewFont(f)}, nil
}

// hbDirection maps the text.Direction to HarfBuzz direction.
func hbDirection(dir Direction) hb.Direction {
	switch dir {
	case DirectionRTL:
		return hb.RightToLeft
	case DirectionBTT: // bottom-to-top
		return hb.BottomToTop
	case DirectionTTB: // top-to-bottom
		return hb.TopToBottom
	default:
		return hb.LeftToRight
	}
}

// detectHBScript returns the HarfBuzz script for the dominant rune.
func detectHBScript(runes []rune) language.Script {
	for _, r := range runes {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			continue
		}
		return language.LookupScript(r)
	}
	latn, _ := language.ParseScript("Latn")
	return latn
}

// hbFeatures converts user + default features to HarfBuzz features.
//
// We intentionally do NOT pass OwnShaper's collectDesiredFeatures default set
// (ccmp/liga/rlig/clig/dlig/calt/locl/init/medi/fina/isol/…). HarfBuzz already
// enables its own proper default feature set internally, and the complex
// shapers (Arabic init/fina/medi/isol, Indic half/pref/rphf/…) manage those
// features with their own staged logic. Passing them here as "user" features
// overrides the shaper's staging and produces WRONG output (observed:
// Arabic `السلام` gave presentation-form glyphs instead of the font's GSUB
// forms; liga/rlig/kern go duplicated or skipped). Only pass:
//   - user-specified features (enable or disable: Value 0 disables),
//   - vert/vrt2 for vertical direction (HarfBuzz does not auto-enable them).
//
// vertical enables the vert/vrt2 vertical alternates for TTB/BTT direction.
func hbFeatures(userFeatures []FontFeature, vertical bool) []hb.Feature {
	features := make([]hb.Feature, 0, len(userFeatures)+2)
	enable := func(t [4]byte) {
		features = append(features, hb.Feature{
			Tag:   font.Tag(binary.BigEndian.Uint32(t[:])),
			Value: 1,
			Start: hb.FeatureGlobalStart,
			End:   hb.FeatureGlobalEnd,
		})
	}
	if vertical {
		enable([4]byte{'v', 'e', 'r', 't'})
		enable([4]byte{'v', 'r', 't', '2'})
	}
	// User-specified features: enable (Value 1) or disable (Value 0).
	for _, f := range userFeatures {
		features = append(features, hb.Feature{
			Tag:   font.Tag(binary.BigEndian.Uint32(f.Tag[:])),
			Value: f.Value,
			Start: hb.FeatureGlobalStart,
			End:   hb.FeatureGlobalEnd,
		})
	}
	return features
}

// hbToShapedGlyphs converts a HarfBuzz buffer result to ShapedGlyph output.
// Position units are 1/64 px (26.6). HarfBuzz emits visual order for RTL.
func hbToShapedGlyphs(buf *hb.Buffer, runes []rune, size float64, tabClusters []int) []ShapedGlyph {
	if len(buf.Info) == 0 {
		return nil
	}
	tabSet := make(map[int]bool, len(tabClusters))
	for _, c := range tabClusters {
		tabSet[c] = true
	}

	out := make([]ShapedGlyph, 0, len(buf.Info))
	var x, y float64
	for i := range buf.Info {
		info := &buf.Info[i]
		pos := &buf.Pos[i]
		xAdv := float64(pos.XAdvance) / (1 << hbScaleBits)
		yAdv := float64(pos.YAdvance) / (1 << hbScaleBits)
		xOff := float64(pos.XOffset) / (1 << hbScaleBits)
		yOff := float64(pos.YOffset) / (1 << hbScaleBits)

		if tabSet[info.Cluster] {
			xAdv *= float64(globalTabWidth)
		}

		var cjk bool
		if info.Cluster >= 0 && info.Cluster < len(runes) {
			cjk = IsCJKRune(runes[info.Cluster])
		}

		out = append(out, ShapedGlyph{
			GID:      GlyphID(info.Glyph),
			Cluster:  info.Cluster,
			IsCJK:    cjk,
			X:        x + xOff,
			Y:        y + yOff,
			XAdvance: xAdv,
			YAdvance: yAdv,
		})
		x += xAdv
		y += yAdv
	}
	return out
}
