// SPDX-License-Identifier: Unlicense OR BSD-3-Clause

package font

import (
	"sync"

	"github.com/go-text/typesetting/font/cff"
	"github.com/go-text/typesetting/font/opentype/tables"
)

// lazyOutlineTables defers parsing the outline tables ('glyf', 'CFF ',
// 'CFF2', 'gvar') until a method actually needs glyph outlines or extents.
// Text shaping only needs 'cmap', 'hmtx', 'GSUB'/'GPOS'; eagerly parsing the
// outline tables allocated ~11MB of glyph points for a large TrueType CJK
// font and ~2.6MB of Charstring index headers for a CFF CJK font, none of
// which is read during shaping.
//
// It is only enabled when the loader views table bytes in place
// ([ot.Loader.ViewTables]): the raw slices alias the resource bytes, so
// keeping them costs no memory, and the resource must outlive the font
// (same contract as the view mode itself).
type lazyOutlineTables struct {
	head      tables.Head
	nGlyphs   int
	axisCount int

	glyfRaw, locaRaw []byte
	hasGlyf          bool
	cffRaw           []byte
	hasCFF           bool
	cff2Raw          []byte
	hasCFF2          bool
	gvarRaw          []byte
	hasGvar          bool
	hvarRaw          []byte
	hasHVAR          bool
	vvarRaw          []byte
	hasVVAR          bool

	glyfOnce sync.Once
	glyf     tables.Glyf

	cffOnce sync.Once
	cff     *cff.CFF

	cff2Once sync.Once
	cff2     *cff.CFF2

	gvarOnce sync.Once
	gvar     gvar

	hvarOnce sync.Once
	hvar     *tables.HVAR

	vvarOnce sync.Once
	vvar     *tables.VVAR
}

// glyfTable parses 'glyf' (with its 'loca' offsets) on first use. Errors are
// swallowed the same way NewFont's eager path did (a nil table).
func (l *lazyOutlineTables) glyfTable() tables.Glyf {
	l.glyfOnce.Do(func() {
		if !l.hasGlyf {
			return
		}
		loca, err := tables.ParseLoca(l.locaRaw, l.nGlyphs, l.head.IndexToLocFormat == 1)
		if err != nil || len(loca) == 0 {
			return
		}
		l.glyf, _ = tables.ParseGlyf(l.glyfRaw, loca)
	})
	return l.glyf
}

func (l *lazyOutlineTables) cffTable() *cff.CFF {
	l.cffOnce.Do(func() {
		if !l.hasCFF {
			return
		}
		c, err := cff.Parse(l.cffRaw)
		if err != nil {
			return
		}
		if len(c.Charstrings) != l.nGlyphs {
			return
		}
		l.cff = c
	})
	return l.cff
}

func (l *lazyOutlineTables) cff2Table() *cff.CFF2 {
	l.cff2Once.Do(func() {
		if !l.hasCFF2 {
			return
		}
		c2, err := cff.ParseCFF2(l.cff2Raw)
		if err != nil {
			return
		}
		if len(c2.Charstrings) != l.nGlyphs {
			return
		}
		if got := c2.VarStore.AxisCount(); got != -1 && got != l.axisCount {
			return
		}
		l.cff2 = c2
	})
	return l.cff2
}

// gvarTable parses 'gvar' on first use; it needs the parsed 'glyf' table to
// know each glyph's point count.
func (l *lazyOutlineTables) gvarTable() gvar {
	l.gvarOnce.Do(func() {
		if !l.hasGvar {
			return
		}
		glyf := l.glyfTable()
		gv, _, err := tables.ParseGvar(l.gvarRaw)
		if err != nil {
			return
		}
		l.gvar, _ = newGvar(gv, glyf)
	})
	return l.gvar
}

func (f *Font) glyfTable() tables.Glyf {
	if f.lazy != nil {
		return f.lazy.glyfTable()
	}
	return f.glyf
}

func (f *Font) cffTable() *cff.CFF {
	if f.lazy != nil {
		return f.lazy.cffTable()
	}
	return f.cff
}

func (f *Font) cff2Table() *cff.CFF2 {
	if f.lazy != nil {
		return f.lazy.cff2Table()
	}
	return f.cff2
}

func (f *Font) gvarTable() gvar {
	if f.lazy != nil {
		return f.lazy.gvarTable()
	}
	return f.gvar
}

// hvarTable parses 'HVAR' on first use. It is only consulted when variation
// coordinates are active (Face.isVar), so static shaping never pays for it.
func (l *lazyOutlineTables) hvarTable() *tables.HVAR {
	l.hvarOnce.Do(func() {
		if !l.hasHVAR {
			return
		}
		h, _, err := tables.ParseHVAR(l.hvarRaw)
		if err != nil {
			return
		}
		l.hvar = &h
	})
	return l.hvar
}

func (f *Font) hvarTable() *tables.HVAR {
	if f.lazy != nil {
		return f.lazy.hvarTable()
	}
	return f.hvar
}

// vvarTable parses 'VVAR' on first use (same rationale as hvarTable).
func (l *lazyOutlineTables) vvarTable() *tables.VVAR {
	l.vvarOnce.Do(func() {
		if !l.hasVVAR {
			return
		}
		v, _, err := tables.ParseVVAR(l.vvarRaw)
		if err != nil {
			return
		}
		l.vvar = &v
	})
	return l.vvar
}

func (f *Font) vvarTable() *tables.VVAR {
	if f.lazy != nil {
		return f.lazy.vvarTable()
	}
	return f.vvar
}

// hasGlyfTable reports whether a usable 'glyf' table is present without
// forcing the lazy parse. In lazy mode it mirrors the eager path's validity
// gate: the raw 'glyf' table exists and 'loca' is long enough to parse.
func (f *Font) hasGlyfTable() bool {
	if f.lazy != nil {
		if !f.lazy.hasGlyf {
			return false
		}
		size := (f.lazy.nGlyphs + 1) * 2
		if f.lazy.head.IndexToLocFormat == 1 {
			size = (f.lazy.nGlyphs + 1) * 4
		}
		return len(f.lazy.locaRaw) >= size
	}
	return f.glyf != nil
}


