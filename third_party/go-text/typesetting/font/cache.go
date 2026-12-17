package font

// extentsCache is a sparse GID -> GlyphExtents cache. It used to be a dense
// slice sized to the font's glyph count (nGlyphs × ~20B), which cost ~1.3MB
// per CJK face even though only fallback mark positioning ever queries it.
// Only valid extents are stored, so map presence implies validity.
type extentsCache map[GID]GlyphExtents

func (ec *extentsCache) get(gid GID) (GlyphExtents, bool) {
	e, ok := (*ec)[gid]
	return e, ok
}

func (ec *extentsCache) set(gid GID, extents GlyphExtents) {
	if *ec == nil {
		*ec = make(extentsCache, 16)
	}
	(*ec)[gid] = extents
}

func (ec *extentsCache) reset() {
	*ec = nil
}

func (f *Face) GlyphExtents(glyph GID) (GlyphExtents, bool) {
	if e, ok := f.extentsCache.get(glyph); ok {
		return e, ok
	}
	e, ok := f.glyphExtentsRaw(glyph)
	if ok {
		f.extentsCache.set(glyph, e)
	}
	return e, ok
}
