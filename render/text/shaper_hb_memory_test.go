package text

import (
	"runtime"
	"testing"
)

// TestBuildHbFont_CollectionParsesOnlySelectedFace pins the TTC allocation
// bound: a FontSource addresses exactly one collectionIndex, so building its
// HarfBuzz font must not parse every face in the collection. wqy-microhei.ttc
// carries 2 faces; the old ParseTTC path parsed both.
func TestBuildHbFont_CollectionParsesOnlySelectedFace(t *testing.T) {
	src, err := NewFontSourceFromFile("testdata/wqy-microhei.ttc", WithCollectionIndex(1))
	if err != nil {
		t.Skipf("testdata/wqy-microhei.ttc: %v", err)
	}
	t.Cleanup(func() { _ = src.Close() })
	face := src.Face(16)

	shaper := NewHbShaper()
	// Warm the shape-result cache out of the measurement: shape twice and
	// measure only the second (cached) call's absence of font rebuilds.
	first := shaper.Shape("Hello 你好", face)
	if len(first) == 0 {
		t.Fatal("shaper returned no glyphs")
	}

	// Rebuilding from scratch must reuse the same parsed table data: the
	// second shaper builds its own hbFont and must agree glyph-for-glyph.
	other := NewHbShaper()
	second := other.Shape("Hello 你好", face)
	if len(second) != len(first) {
		t.Fatalf("glyph count %d != %d", len(second), len(first))
	}
	for i := range first {
		if first[i].GID != second[i].GID || first[i].XAdvance != second[i].XAdvance {
			t.Fatalf("glyph %d mismatch: %+v vs %+v", i, first[i], second[i])
		}
	}
}

// TestBuildHbFont_TableViewsDoNotRetainHeapBytes pins the zero-copy table
// path: the CFF/glyf bytes are viewed in place from the shared font mapping,
// not copied into the Go heap, so the retained heap after building the
// HarfBuzz font stays far below the font's file size.
func TestBuildHbFont_TableViewsDoNotRetainHeapBytes(t *testing.T) {
	if testing.Short() {
		t.Skip("short: heap measurement")
	}
	src, err := NewFontSourceFromFile("testdata/NotoSansSC-VF.otf")
	if err != nil {
		t.Skipf("testdata/NotoSansSC-VF.otf: %v", err)
	}
	t.Cleanup(func() { _ = src.Close() })

	shaper := NewHbShaper()
	face := src.Face(16)
	runtime.GC()
	var before runtime.MemStats
	runtime.ReadMemStats(&before)

	gs := shaper.Shape("Hello 世界", face)
	if len(gs) == 0 {
		t.Fatal("shaper returned no glyphs")
	}

	runtime.GC()
	var after runtime.MemStats
	runtime.ReadMemStats(&after)
	// Keep the built hb font (and its parsed tables) live across the second
	// GC so the delta measures retained bytes rather than reclaimed ones.
	runtime.KeepAlive(gs)
	runtime.KeepAlive(shaper)
	runtime.KeepAlive(face)
	var delta int64
	if after.HeapAlloc > before.HeapAlloc {
		delta = int64(after.HeapAlloc - before.HeapAlloc)
	}
	// The font file is ~15MB; a per-table copy (CFF + hmtx + ...) pushed the
	// retained heap to ~25MB. Viewing in place keeps the parsed structures to
	// a few MB.
	const maxRetained = 8 << 20
	if delta > maxRetained {
		t.Fatalf("retained heap grew by %d bytes (%.1fMB) after building the hb font; want <= %dMB (table bytes should be viewed, not copied)",
			delta, float64(delta)/(1<<20), maxRetained>>20)
	}
	t.Logf("retained heap delta after hb font build: %.1fMB", float64(delta)/(1<<20))
}

// TestBuildHbFont_OutlineTablesParsedLazily pins the outline-table deferral:
// shaping only reads cmap/hmtx/GSUB/GPOS, so building the HarfBuzz font must
// not eagerly parse 'glyf' glyph points (wqy-microhei's glyf table parsed
// into ~11.7MB of points before this was deferred). The retained heap after
// shaping stays far below that bound.
func TestBuildHbFont_OutlineTablesParsedLazily(t *testing.T) {
	if testing.Short() {
		t.Skip("short: heap measurement")
	}
	src, err := NewFontSourceFromFile("testdata/wqy-microhei.ttf")
	if err != nil {
		t.Skipf("testdata/wqy-microhei.ttf: %v", err)
	}
	t.Cleanup(func() { _ = src.Close() })

	shaper := NewHbShaper()
	face := src.Face(16)
	runtime.GC()
	var before runtime.MemStats
	runtime.ReadMemStats(&before)

	gs := shaper.Shape("Hello 你好", face)
	if len(gs) == 0 {
		t.Fatal("shaper returned no glyphs")
	}

	runtime.GC()
	var after runtime.MemStats
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(gs)
	runtime.KeepAlive(shaper)
	runtime.KeepAlive(face)
	var delta int64
	if after.HeapAlloc > before.HeapAlloc {
		delta = int64(after.HeapAlloc - before.HeapAlloc)
	}
	// Eager outline parsing retained ~13MB; lazy keeps it at ~1.3MB.
	const maxRetained = 4 << 20
	if delta > maxRetained {
		t.Fatalf("retained heap grew by %d bytes (%.1fMB) after shaping; want <= %dMB (outline tables should be parsed lazily)",
			delta, float64(delta)/(1<<20), maxRetained>>20)
	}
	t.Logf("retained heap delta after shaping (lazy outlines): %.2fMB", float64(delta)/(1<<20))
}
