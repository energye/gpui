// SPDX-License-Identifier: Unlicense OR BSD-3-Clause

package font

import (
	"bytes"
	"reflect"
	"sync"
	"testing"

	ot "github.com/go-text/typesetting/font/opentype"
	td "github.com/go-text/typesetting-utils/opentype"
	tu "github.com/go-text/typesetting/testutils"
)

// viewFont loads a font with ViewTables enabled (lazy outline path) and
// returns the parsed Font plus the backing resource kept alive by the caller.
func viewFont(t testing.TB, file []byte) *Font {
	t.Helper()
	res := &bytesResource{Reader: bytes.NewReader(file), data: file}
	ld, err := ot.NewLoader(res)
	tu.AssertNoErr(t, err)
	ld.ViewTables()
	ft, err := NewFont(ld)
	tu.AssertNoErr(t, err)
	return ft
}

type bytesResource struct {
	*bytes.Reader
	data []byte
}

func (r *bytesResource) Bytes() []byte { return r.data }

func TestLazyOutlineTablesNotParsedAtNewFont(t *testing.T) {
	file, err := td.Files.ReadFile("common/DejaVuSans.ttf")
	tu.AssertNoErr(t, err)
	ft := viewFont(t, file)

	tu.Assert(t, ft.lazy != nil)
	// No outline parse may have happened yet: both parsed caches are untouched.
	tu.Assert(t, ft.glyf == nil && ft.lazy.glyf == nil)
	tu.Assert(t, ft.cff == nil && ft.lazy.cff == nil)
	tu.Assert(t, ft.cff2 == nil && ft.lazy.cff2 == nil)

	// First outline access parses and caches the glyf table.
	face := NewFace(ft)
	_, ok := face.GlyphExtents(1)
	tu.Assert(t, ok)
	tu.Assert(t, ft.lazy.glyf != nil)
}

func TestLazyOutlineMatchesEager(t *testing.T) {
	files := []string{
		"common/DejaVuSans.ttf",     // glyf
		"toys/NamesCFF.ttf",             // CFF
		"common/NotoSansCJKjp-VF.otf",   // CFF2 + fvar
	}
	for _, path := range files {
		file, err := td.Files.ReadFile(path)
		tu.AssertNoErr(t, err)

		// Eager path: plain loader, no ViewTables.
		ldE, err := ot.NewLoader(bytes.NewReader(file))
		tu.AssertNoErr(t, err)
		ftE, err := NewFont(ldE)
		tu.AssertNoErr(t, err)
		faceE := NewFace(ftE)

		// Lazy path: ViewTables enabled.
		ftL := viewFont(t, file)
		faceL := NewFace(ftL)

		for gid := GID(0); gid < 64; gid++ {
			ge, okE := faceE.GlyphExtents(gid)
			gl, okL := faceL.GlyphExtents(gid)
			tu.Assert(t, okE == okL && ge == gl)
			tu.Assert(t, faceE.HorizontalAdvance(gid) == faceL.HorizontalAdvance(gid))
			tu.Assert(t, reflect.DeepEqual(faceE.GlyphData(gid), faceL.GlyphData(gid)))
		}
	}
}

// TestLazyOutlineConcurrentAccess exercises the first-use parse from many
// goroutines; run with -race.
func TestLazyOutlineConcurrentAccess(t *testing.T) {
	file, err := td.Files.ReadFile("common/DejaVuSans.ttf")
	tu.AssertNoErr(t, err)
	ft := viewFont(t, file)

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			face := NewFace(ft)
			for gid := GID(i); gid < 32; gid += 8 {
				face.GlyphExtents(gid)
				face.HorizontalAdvance(gid)
				face.GlyphData(gid)
			}
		}(i)
	}
	wg.Wait()
	tu.Assert(t, ft.lazy.glyf != nil)
}

// TestFaceExtentsCacheSparse pins the sparse extents cache: NewFace must not
// preallocate a dense per-glyph slice (a CJK face has ~65k glyphs and the
// dense cache cost ~1.3MB each, while shaping only queries it for fallback
// mark positioning).
func TestFaceExtentsCacheSparse(t *testing.T) {
	file, err := td.Files.ReadFile("common/NotoSansCJKjp-VF.otf")
	tu.AssertNoErr(t, err)
	ft := viewFont(t, file)
	face := NewFace(ft)

	tu.Assert(t, len(face.extentsCache) == 0)
	_, ok := face.GlyphExtents(1)
	tu.Assert(t, ok)
	tu.Assert(t, len(face.extentsCache) == 1)

	// Invalidation drops the cache.
	face.SetCoords(nil)
	tu.Assert(t, len(face.extentsCache) == 0)
}

// TestLazyHVARMatchesEager verifies the lazy HVAR/VVAR path produces the same
// advance deltas as the eager path when variation coordinates are active.
func TestLazyHVARMatchesEager(t *testing.T) {
	file, err := td.Files.ReadFile("common/SourceSans-VF-HVAR.ttf")
	tu.AssertNoErr(t, err)

	ldE, err := ot.NewLoader(bytes.NewReader(file))
	tu.AssertNoErr(t, err)
	ftE, err := NewFont(ldE)
	tu.AssertNoErr(t, err)
	faceE := NewFace(ftE)

	ftL := viewFont(t, file)
	tu.Assert(t, ftL.lazy != nil && ftL.lazy.hvar == nil) // not parsed yet
	faceL := NewFace(ftL)

	coords := []float32{0.5}
	faceE.SetVariations([]Variation{{Tag: ot.MustNewTag("wght"), Value: coords[0]}})
	faceL.SetVariations([]Variation{{Tag: ot.MustNewTag("wght"), Value: coords[0]}})
	for gid := GID(0); gid < 64; gid++ {
		tu.Assert(t, faceE.HorizontalAdvance(gid) == faceL.HorizontalAdvance(gid))
	}
	tu.Assert(t, ftL.lazy.hvar != nil) // parsed on first advance query
}
