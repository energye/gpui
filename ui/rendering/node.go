//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package rendering

// RenderObject is the L1 layout/paint/hit unit (Flutter RenderObject subset).
type RenderObject interface {
	// Parent / Children form the tree.
	Parent() RenderObject
	Children() []RenderObject

	// Layout computes size under constraints; must set Size and clear needsLayout.
	Layout(c Constraints) Size
	// Paint draws this node and children using logical origin.
	Paint(pc *PaintContext)
	// HitTest returns the deepest object containing p in parent-local logical coords.
	HitTest(p Point) RenderObject

	// MarkNeedsLayout dirties layout and bubbles to relayout boundary / root.
	MarkNeedsLayout()
	// MarkNeedsPaint dirties paint.
	MarkNeedsPaint()

	NeedsLayout() bool
	NeedsPaint() bool
	Size() Size
	// Offset is position relative to parent (logical).
	Offset() Point
	SetOffset(p Point)

	// IsRelayoutBoundary stops markNeedsLayout bubbling past this node
	// after marking this node dirty (Flutter relayout boundary).
	IsRelayoutBoundary() bool
	IsRepaintBoundary() bool

	// attach/detach used by container helpers.
	setParent(p RenderObject)
	clearLayoutDirty()
	clearPaintDirty()
	setSize(s Size)
}

// Base implements shared tree/dirty state. Embed and set Self to the outer object.
type Base struct {
	Self RenderObject

	parent   RenderObject
	children []RenderObject

	offset Point
	size   Size

	needsLayout bool
	needsPaint  bool

	relayoutBoundary bool
	repaintBoundary  bool

	// manualLayout marks a child whose geometry is owner-managed (e.g. a
	// text selection highlight built from layout boxes): flow containers
	// must not resize or reposition it during Layout, only paint it.
	manualLayout bool

	// hitTransparent marks a paint-only decoration layer: it still lays out
	// and paints, but never wins hit testing (CSS pointer-events:none /
	// Flutter decoration-layer semantics; watermark marks, border beams).
	hitTransparent bool

	// shellBoundary marks this RepaintBoundary as part of the window shell
	// : shell boundaries are counted separately
	// in BoundaryCache so a scrolling body can prove the shell's rerecord
	// stays 0 (Flutter: the AppBar layer never re-records on body scroll).
	shellBoundary bool

	// Compositing bits (F04). alwaysNeedsCompositing forces needsCompositing.
	needsCompositing       bool
	alwaysNeedsCompositing bool

	// needsCompositingBitsUpdate marks this subtree for the R3b compositing-bits
	// flush (Flutter markNeedsCompositingBitsUpdate). Dirty structure/visibility
	// changes set it; PipelineOwner.UpdateCompositingBits clears it.
	needsCompositingBitsUpdate bool

	// cacheID is a stable BoundaryCache map key (assigned lazily).
	cacheID uint64

	// debugName is a stable hit-test identity tag; empty = unnamed.
	debugName string


	// lastConstraints for ShouldRelayout early-out.
	lastConstraints Constraints
	hasLast         bool

	// owner optional pipeline for dirty scheduling.
	owner *PipelineOwner
}

// Init sets Self identity (call from constructor).
func (b *Base) Init(self RenderObject) {
	b.Self = self
	b.needsLayout = true
	b.needsPaint = true
	// Fresh nodes have no computed compositing bits yet: the first
	// UpdateCompositingBits flush must recompute this subtree (R3b).
	b.needsCompositingBitsUpdate = true
}

// SetOwner attaches a pipeline owner (for metrics / future schedule).
func (b *Base) SetOwner(o *PipelineOwner) { b.owner = o }

// Owner returns the attached pipeline owner, or nil when the node is not
// attached to a tree (unit-built widgets).
func (b *Base) Owner() *PipelineOwner {
	if b == nil {
		return nil
	}
	return b.owner
}

// Parent implements RenderObject.
func (b *Base) Parent() RenderObject { return b.parent }

// Children implements RenderObject.
func (b *Base) Children() []RenderObject { return b.children }

func (b *Base) setParent(p RenderObject) { b.parent = p }

// base returns the embedded Base. Wrappers embedding *RenderBox promote it,
// so baseOf recognizes them without a type-list entry.
func (b *Base) base() *Base { return b }

// Size implements RenderObject.
func (b *Base) Size() Size { return b.size }

// setSize records the laid-out size. When the size actually changes, the
// node needs to repaint (its pixels changed) — mark it so the layer tree
// rebuild re-records exactly the affected nodes (Flutter: performLayout
// signals paint via markNeedsPaint; without this, viewport changes repaint
// the whole tree because nothing marks paint except the root).
func (b *Base) setSize(s Size) {
	if s != b.size {
		b.size = s
		b.MarkNeedsPaint()
	}
}

// Offset implements RenderObject.
func (b *Base) Offset() Point { return b.offset }

// SetOffset implements RenderObject.
func (b *Base) SetOffset(p Point) { b.offset = p }

// NeedsLayout implements RenderObject.
func (b *Base) NeedsLayout() bool { return b.needsLayout }

// NeedsPaint implements RenderObject.
func (b *Base) NeedsPaint() bool { return b.needsPaint }

func (b *Base) clearLayoutDirty() { b.needsLayout = false }
func (b *Base) clearPaintDirty()  { b.needsPaint = false }

// IsRelayoutBoundary implements RenderObject.
func (b *Base) IsRelayoutBoundary() bool { return b.relayoutBoundary }

// IsRepaintBoundary implements RenderObject.
func (b *Base) IsRepaintBoundary() bool { return b.repaintBoundary }

// SetRelayoutBoundary marks layout isolation (F03).
func (b *Base) SetRelayoutBoundary(v bool) { b.relayoutBoundary = v }

// SetManualLayout marks owner-managed geometry: flow containers skip this
// child in Layout (no resize, no reposition, no auto-size measure) and only
// paint it. Default false — existing trees behave exactly as before.
func (b *Base) SetManualLayout(v bool) { b.manualLayout = v }

// ManualLayout reports the owner-managed geometry flag (false on nil).
func (b *Base) ManualLayout() bool { return b != nil && b.manualLayout }

// ManualLayoutOf reports whether n carries owner-managed geometry that flow
// containers must not resize or reposition during Layout (paint only).
// Single choke point for RenderBox/RenderClipRRect so the skip rule stays
// identical everywhere; false for nil and non-Base nodes.
func ManualLayoutOf(n RenderObject) bool {
	if b, ok := baseOf(n); ok {
		return b.ManualLayout()
	}
	return false
}

// SetHitTransparent toggles decoration-layer hit transparency: paint-only
// overlays stay visible but let input fall through to the content beneath.
func (b *Base) SetHitTransparent(v bool) { b.hitTransparent = v }

// HitTransparent reports the decoration-layer flag (false on nil).
func (b *Base) HitTransparent() bool { return b != nil && b.hitTransparent }

// SetRepaintBoundary marks paint isolation.
func (b *Base) SetRepaintBoundary(v bool) {
	if b.repaintBoundary == v {
		return
	}
	b.repaintBoundary = v
	b.MarkNeedsCompositingBitsUpdate()
}

// SetShellBoundary tags this RepaintBoundary as window-shell content.
// BoundaryCache then partitions rerecord/skip counters so a scrolling body can
// prove the shell Picture cache is never re-recorded (shell_rerecord == 0).
// The tag is only meaningful on a RepaintBoundary node; setting it on a
// non-boundary is a no-op for cache partitioning.
func (b *Base) SetShellBoundary(v bool) { b.shellBoundary = v }

// IsShellBoundary reports whether this node was tagged as shell content.
func (b *Base) IsShellBoundary() bool {
	if b == nil {
		return false
	}
	return b.shellBoundary
}

// DebugName returns the hit-test identity tag.
func (b *Base) DebugName() string {
	if b == nil {
		return ""
	}
	return b.debugName
}

// SetDebugName sets the hit-test identity tag.
func (b *Base) SetDebugName(name string) {
	if b == nil {
		return
	}
	b.debugName = name
}

// HitDebugName returns n.DebugName() when n embeds Base, else "".
func HitDebugName(n RenderObject) string {
	if n == nil {
		return ""
	}
	if b, ok := baseOf(n); ok && b != nil {
		return b.debugName
	}
	return ""
}

// NeedsCompositing reports whether this node or descendants require a compositing layer.
func (b *Base) NeedsCompositing() bool { return b.needsCompositing }

// SetAlwaysNeedsCompositing forces compositing (opacity/transform/filter style).
func (b *Base) SetAlwaysNeedsCompositing(v bool) {
	if b.alwaysNeedsCompositing == v {
		return
	}
	b.alwaysNeedsCompositing = v
	if v {
		b.needsCompositing = true
	}
	b.MarkNeedsCompositingBitsUpdate()
}

// UpdateCompositingBits recomputes needsCompositing from children (F04 / R3b).
// Flutter semantics: needsCompositing is a bottom-up union — a node needs a
// compositing layer if it always does (opacity/transform/filter/boundary) OR
// any descendant does. Propagation skips clean subtrees (no needsCompositingBitsUpdate
// marker) so the flush stays O(changed), not O(tree) every frame.
// Returns whether this node needs compositing.
func (b *Base) UpdateCompositingBits() bool {
	need := b.alwaysNeedsCompositing || b.repaintBoundary
	// Recompute only when this subtree was marked dirty (or always) to keep the
	// R3b flush proportional to structural changes.
	if !b.needsCompositingBitsUpdate {
		return b.needsCompositing
	}
	b.needsCompositingBitsUpdate = false
	for _, ch := range b.children {
		if pb, ok := baseOf(ch); ok {
			if pb.needsCompositingBitsUpdate || pb.alwaysNeedsCompositing || pb.repaintBoundary {
				if pb.UpdateCompositingBits() {
					need = true
				}
			} else {
				// Clean child: keep its previously computed bit.
				need = need || pb.needsCompositing
			}
		} else if ch.IsRepaintBoundary() {
			need = true
		}
	}
	b.needsCompositing = need
	return need
}

// MarkNeedsCompositingBitsUpdate dirties this node and all ancestors up to the
// root for the next UpdateCompositingBits flush (Flutter markNeedsCompositingBitsUpdate).
// Call after structural / visibility-affecting changes (opacity, transform,
// filter, clip, boundary add/remove).
func (b *Base) MarkNeedsCompositingBitsUpdate() {
	if b == nil {
		return
	}
	b.needsCompositingBitsUpdate = true
	for p := b.parent; p != nil; p = p.Parent() {
		if pb, ok := baseOf(p); ok {
			pb.needsCompositingBitsUpdate = true
		}
	}
}

// NeedsCompositingBitsUpdate reports whether this subtree is dirty for the
// compositing-bits flush (diagnostics / R3b).
func (b *Base) NeedsCompositingBitsUpdate() bool {
	if b == nil {
		return false
	}
	return b.needsCompositingBitsUpdate
}

// AddChild appends a child and dirties layout + compositing bits.
func (b *Base) AddChild(child RenderObject) {
	if child == nil {
		return
	}
	b.children = append(b.children, child)
	// Parent must be the outer RenderObject (Self), not *Base.
	if b.Self != nil {
		child.setParent(b.Self)
	}
	b.MarkNeedsLayout()
	b.MarkNeedsCompositingBitsUpdate()
	// Close the paint-dirty bubbling hole: a fresh subtree carries Init
	// needsPaint=true that never bubbled (MarkNeedsPaint early-returns on
	// already-dirty nodes), so without this mark the receiving chain's
	// boundary could stay clean while dirty leaves sit below it. The
	// invariant "a dirty leaf always has a dirty boundary ancestor" is what
	// the O(1) boundary-flag reads downstream rely on (layer build, cache
	// admission); ConsumeNeedsPaint deliberately does NOT cut at clean
	// boundaries (a clean boundary may hold dirty child boundaries — see
	// pipeline.go), so correctness rests on this mark, not on a walk cut.
	b.MarkNeedsPaint()
}

// RemoveChild detaches child if present.
func (b *Base) RemoveChild(child RenderObject) {
	if child == nil {
		return
	}
	for i, c := range b.children {
		if c == child {
			b.children = append(b.children[:i], b.children[i+1:]...)
			child.setParent(nil)
			b.MarkNeedsLayout()
			b.MarkNeedsCompositingBitsUpdate()
			return
		}
	}
}

func (b *Base) selfOr(fallback RenderObject) RenderObject {
	if b.Self != nil {
		return b.Self
	}
	return fallback
}

// MarkNeedsLayout dirties this node and ancestors until a relayout boundary
// (the boundary itself is marked, then stop). Always marks root path for owner.
func (b *Base) MarkNeedsLayout() {
	b.needsLayout = true
	b.needsPaint = true
	if b.owner != nil {
		b.owner.noteLayoutDirty()
	}
	// Bubble: always mark ancestors needsLayout; stop after marking a boundary parent chain.
	// Flutter: markNeedsLayout on a node inside a boundary dirties up to and including the boundary.
	for p := b.parent; p != nil; p = p.Parent() {
		// Access via interface — use type assert to Base when possible for flags.
		if pb, ok := baseOf(p); ok {
			pb.needsLayout = true
			pb.needsPaint = true
			if pb.owner != nil {
				pb.owner.noteLayoutDirty()
			}
			if pb.relayoutBoundary {
				break
			}
		} else {
			// Fallback: call MarkNeedsLayout would recurse infinitely; set via interface methods.
			break
		}
	}
}

// MarkNeedsPaint dirties paint. Flutter-aligned: a node's own paint dirt
// bubbles up through ancestors and STOPS at the nearest RepaintBoundary —
// the boundary itself is marked dirty (its subtree must re-record), but
// nothing above it is. A node that IS a repaint boundary only dirties itself.
//
// Rationale (Flutter PaintingContext): the RepaintBoundary is the isolation
// unit — repainting below it must not invalidate siblings or ancestors above.
// MarkNeedsPaint is idempotent: already-dirty nodes skip redundant marking.
func (b *Base) MarkNeedsPaint() {
	if b.needsPaint {
		return
	}
	b.needsPaint = true
	if b.owner != nil {
		b.owner.notePaintDirty()
	}
	if b.repaintBoundary {
		return
	}
	for p := b.parent; p != nil; p = p.Parent() {
		pb, ok := baseOf(p)
		if !ok {
			break
		}
		if pb.needsPaint {
			// Ancestor already dirty; if it is (or is above) a boundary the
			// remaining chain is already correct — stop walking.
			if pb.repaintBoundary {
				break
			}
			continue
		}
		pb.needsPaint = true
		if pb.owner != nil {
			pb.owner.notePaintDirty()
		}
		if pb.repaintBoundary {
			break
		}
	}
}

// NeedsCompositingOf reports the compositing bit of any render object (R3b
// diagnostics / real-window gates). False when the node has no Base.
func NeedsCompositingOf(n RenderObject) bool {
	if b, ok := baseOf(n); ok && b != nil {
		return b.needsCompositing
	}
	return false
}

func baseOf(n RenderObject) (*Base, bool) {
	type hasBase interface{ base() *Base }
	if h, ok := n.(hasBase); ok {
		if h == nil {
			return nil, false
		}
		if b := h.base(); b != nil {
			return b, true
		}
		return nil, false
	}
	// Fallback for node types that embed Base without promoting base().
	switch t := n.(type) {
	case *RenderBox:
		return &t.Base, true
	case *RenderColorBox:
		return &t.Base, true
	case *AbsoluteBox:
		return &t.Base, true
	case *RenderSpinner:
		return &t.Base, true
	case *RenderViewport:
		return &t.Base, true
	case *VirtualList:
		return &t.Base, true
	case *RenderText:
		return &t.Base, true
	case *RenderImage:
		return &t.Base, true
	case *RenderAlignBox:
		return &t.Base, true
	default:
		return nil, false
	}
}

// RememberConstraints stores constraints after layout for early-out.
func (b *Base) RememberConstraints(c Constraints) {
	b.lastConstraints = c
	b.hasLast = true
}

// ShouldRelayout is true if dirty or constraints changed.
func (b *Base) ShouldRelayout(c Constraints) bool {
	if b.needsLayout {
		return true
	}
	if !b.hasLast || !b.lastConstraints.Equal(c) {
		return true
	}
	return false
}

// SubtreeNeedsLayout reports whether n or any descendant needs layout.
// Relayout boundaries stop the MarkNeedsLayout bubble, so ancestors above
// them look clean while the bounded subtree is stale — callers must consult
// this (not just self dirt) before skipping a subtree.
func SubtreeNeedsLayout(n RenderObject) bool {
	if n == nil {
		return false
	}
	if n.NeedsLayout() {
		return true
	}
	for _, ch := range n.Children() {
		if SubtreeNeedsLayout(ch) {
			return true
		}
	}
	return false
}

// LayoutSkipIfClean returns previous size when layout can be skipped: self
// clean, constraints unchanged, and no descendant needs layout. A clean
// container above a relayout boundary still returns false so the caller runs
// its normal walk and reaches the dirty bounded subtree (clean parts skip
// per node inside that walk).
func (b *Base) LayoutSkipIfClean(c Constraints) (Size, bool) {
	if b.ShouldRelayout(c) {
		return Size{}, false
	}
	if b.Self != nil {
		for _, ch := range b.Self.Children() {
			if SubtreeNeedsLayout(ch) {
				return Size{}, false
			}
		}
	}
	return b.size, true
}
