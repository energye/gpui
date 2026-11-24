package rendering

import "testing"

// linkProbe is a stub leaf that records the paint origin and hit points.
type linkProbe struct {
	Base
	paintX, paintY float64
	painted        bool
}

func newLinkProbe() *linkProbe {
	p := &linkProbe{}
	p.Init(p)
	return p
}

func (p *linkProbe) Layout(c Constraints) Size {
	p.setSize(Size{Width: 40, Height: 20})
	return p.size
}

func (p *linkProbe) Paint(pc *PaintContext) {
	p.paintX, p.paintY, p.painted = pc.OriginX, pc.OriginY, true
}

func (p *linkProbe) HitTest(pt Point) RenderObject {
	if pt.X >= 0 && pt.Y >= 0 && pt.X < 40 && pt.Y < 20 {
		return p
	}
	return nil
}

func TestScrollLink_FollowX(t *testing.T) {
	probe := newLinkProbe()
	link := NewRenderScrollLink(probe, true, false, 0)
	link.Layout(Constraints{MaxWidth: 100, MaxHeight: 100})
	link.Paint(&PaintContext{OriginX: 5, OriginY: 7, Scale: 1, ScrollChainX: 40})
	if probe.paintX != 45 || probe.paintY != 7 {
		t.Fatalf("paint origin = (%v,%v), want (45,7)", probe.paintX, probe.paintY)
	}
	if hit := link.HitTest(Point{X: 40, Y: 10}); hit != probe {
		t.Fatalf("hit = %T, want probe through FollowX inverse", hit)
	}
	if hit := link.HitTest(Point{X: -10, Y: 10}); hit != nil {
		t.Fatalf("hit outside shifted bounds = %T, want nil", hit)
	}
}

func TestScrollLink_PinYClamp(t *testing.T) {
	probe := newLinkProbe()
	link := NewRenderScrollLink(probe, false, true, 100)
	link.Layout(Constraints{MaxWidth: 100, MaxHeight: 100})
	link.Paint(&PaintContext{OriginX: 0, OriginY: 20, Scale: 1, ScrollChainY: 50})
	if probe.paintY != 50 {
		t.Fatalf("pinned y = %v, want 50 (shift 30)", probe.paintY)
	}
	if hit := link.HitTest(Point{X: 5, Y: 45}); hit != probe {
		t.Fatalf("pinned hit = %T, want probe", hit)
	}
	// MaxShift 小：位移钳制在 15。
	link2 := NewRenderScrollLink(newLinkProbe(), false, true, 15)
	link2.Layout(Constraints{MaxWidth: 100, MaxHeight: 100})
	link2.Paint(&PaintContext{OriginX: 0, OriginY: 20, Scale: 1, ScrollChainY: 50})
	if got := link2.child.(*linkProbe).paintY; got != 35 {
		t.Fatalf("clamped pin y = %v, want 35", got)
	}
	// 未滚过自身位置：不位移。
	link.Paint(&PaintContext{OriginX: 0, OriginY: 20, Scale: 1, ScrollChainY: 10})
	if probe.paintY != 20 {
		t.Fatalf("unpinned y = %v, want 20", probe.paintY)
	}
}
