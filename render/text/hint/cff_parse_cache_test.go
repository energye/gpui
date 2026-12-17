package hint

import (
	"runtime"
	"testing"
)

// TestCFFParseCachedReusesPerFont verifies the CFF table-parse cache: the
// same font raw parses once and subsequent calls return the identical parse
// (single parse — this is what makes LightHintVar glyph rasterization cheap
// instead of re-parsing the whole CFF table per glyph).
func TestCFFParseCachedReusesPerFont(t *testing.T) {
	f := openTestFont(t, "/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc")
	raw := f.raw

	a1, err := cffParseCached(raw, 0)
	if err != nil {
		t.Fatal(err)
	}
	a2, err := cffParseCached(raw, 0)
	if err != nil {
		t.Fatal(err)
	}
	if a1 != a2 {
		t.Fatal("cffParseCached returned a different parse for the same font (cache miss)")
	}

	// Cached result must match the direct full-table parse.
	start, ln, err := cffTableData(raw, 0)
	if err != nil {
		t.Fatal(err)
	}
	upem := hintFontUpem(raw, 0)
	if upem <= 0 {
		upem = 1000
	}
	direct, err := cffParseAll(raw[start:start+ln], upem)
	if err != nil {
		t.Fatal(err)
	}
	if a1.charStrings.len() != direct.charStrings.len() {
		t.Fatalf("cached charStrings=%d direct=%d", a1.charStrings.len(), direct.charStrings.len())
	}
	if len(a1.fds) != len(direct.fds) {
		t.Fatalf("cached fds=%d direct=%d", len(a1.fds), len(direct.fds))
	}
}

// TestCFFParseCachedErrNotCached ensures parse errors are not cached (a bad
// table does not poison later calls).
func TestCFFParseCachedErrNotCached(t *testing.T) {
	if _, err := cffParseCached([]byte{0x01, 0x02, 0x03}, 0); err == nil {
		t.Fatal("expected parse error for garbage CFF data")
	}
}

// TestCFFIndexAtMatchesReadIndex verifies the compact cffIndex view returns
// the same entry bytes as the materialized [][]byte readIndex for every glyph.
func TestCFFIndexAtMatchesReadIndex(t *testing.T) {
	f := openTestFont(t, "/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc")
	raw := f.raw
	start, ln, err := cffTableData(raw, 0)
	if err != nil {
		t.Fatal(err)
	}
	cff := raw[start : start+ln]
	cd, err := cffParseAll(cff, f.unitsPerEm)
	if err != nil {
		t.Fatal(err)
	}
	// Locate the CharStrings INDEX the old way (materialized) and compare.
	p, err := skipIndex(cff, int(cff[2]))
	if err != nil {
		t.Fatal(err)
	}
	topDicts, next, err := readIndex(cff, p)
	if err != nil {
		t.Fatal(err)
	}
	p = next
	if p, err = skipIndex(cff, p); err != nil {
		t.Fatal(err)
	}
	csOff, ok := dictOpOffset(dictOps(topDicts[0]), 17)
	if !ok {
		t.Fatal("no charstrings offset")
	}
	items, _, err := readIndex(cff, csOff)
	if err != nil {
		t.Fatal(err)
	}
	if cd.charStrings.len() != len(items) {
		t.Fatalf("charStrings len %d != %d", cd.charStrings.len(), len(items))
	}
	for i := range items {
		if got := cd.charStrings.at(i); string(got) != string(items[i]) {
			t.Fatalf("glyph %d charstring mismatch: compact %d bytes vs readIndex %d bytes", i, len(got), len(items[i]))
		}
	}
}

// TestCFFParseCacheDoesNotMaterializePerGlyphSlices pins the heap bound of
// the hint CFF parse cache: the compact cffIndex keeps only the table bytes
// and offset positions, so parsing a CJK CFF (65k glyphs) must not retain
// ~1.5MB of per-glyph []byte slice headers.
func TestCFFParseCacheDoesNotMaterializePerGlyphSlices(t *testing.T) {
	if testing.Short() {
		t.Skip("short: heap measurement")
	}
	f := openTestFont(t, "/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc")
	raw := f.raw
	start, ln, err := cffTableData(raw, 0)
	if err != nil {
		t.Fatal(err)
	}
	upem := hintFontUpem(raw, 0)
	if upem <= 0 {
		upem = 1000
	}
	cd, err := cffParseAll(raw[start:start+ln], upem)
	if err != nil {
		t.Fatal(err)
	}
	runtime.GC()
	var before runtime.MemStats
	runtime.ReadMemStats(&before)
	cd2, err := cffParseAll(raw[start:start+ln], upem)
	if err != nil {
		t.Fatal(err)
	}
	runtime.GC()
	var after runtime.MemStats
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(cd)
	runtime.KeepAlive(cd2)
	var delta int64
	if after.HeapAlloc > before.HeapAlloc {
		delta = int64(after.HeapAlloc - before.HeapAlloc)
	}
	const maxRetained = 512 << 10
	if delta > maxRetained {
		t.Fatalf("cffParseAll retained %d bytes (%.2fMB); want <= %dKB (compact cffIndex should not allocate per-glyph slices)",
			delta, float64(delta)/(1<<20), maxRetained>>10)
	}
	t.Logf("cffParseAll retained heap: %d bytes", delta)
}
