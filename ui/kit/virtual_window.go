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

// virtual_window.go — Widget 级可视窗口列表（虚拟滚动）：按滚动偏移只构建
// 可见行 widget（保留真实组件子树/文本节点/交互），行绝对定位在内容高度的
// Stack 里；控制器由外层双轴视口的 OnScroll/高度驱动。

// ScrollWindow carries the live window state for VirtualWindow.
type ScrollWindow struct {
	Offset float64
	Height float64
	Extent float64
	Over   int // overscan rows above/below the viewport
	wake   func()
}

// NewScrollWindow builds a window controller.
func NewScrollWindow(extent float64) *ScrollWindow {
	return &ScrollWindow{Extent: extent, Over: 2}
}

// SetOffset updates the scroll offset（OnScroll 接线）.
func (c *ScrollWindow) SetOffset(y float64) {
	if c == nil || c.Offset == y {
		return
	}
	c.Offset = y
	if c.wake != nil {
		c.wake()
	}
}

// SetHeight updates the viewport height.
func (c *ScrollWindow) SetHeight(h float64) {
	if c == nil || c.Height == h {
		return
	}
	c.Height = h
	if c.wake != nil {
		c.wake()
	}
}

// Range returns the first/last row indexes to mount.
func (c *ScrollWindow) Range(count int) (int, int) {
	if c == nil || c.Extent <= 0 || count <= 0 {
		return 0, 0
	}
	r := VirtualRange{Offset: c.Offset, Viewport: c.Height, Extent: c.Extent, Count: count}
	return r.Bounds(c.Over)
}

// Mounted reports the mounted row count（虚拟化证据）.
func (c *ScrollWindow) Mounted(count int) int {
	first, last := c.Range(count)
	if last < first {
		return 0
	}
	return last - first + 1
}

// VirtualRange is the pure geometry shared by custom-paint virtual lists and
// VirtualWindow/ScrollWindow (no rendering or row model assumptions).
type VirtualRange struct {
	Offset   float64
	Viewport float64
	Extent   float64
	Count    int
}

// ContentHeight returns Count*Extent (negative extents clamp to 0).
func (v VirtualRange) ContentHeight() float64 {
	if v.Extent <= 0 || v.Count <= 0 {
		return 0
	}
	return float64(v.Count) * v.Extent
}

// ClampOffset limits Offset to [0, contentHeight-viewport].
func (v VirtualRange) ClampOffset() float64 {
	max := v.ContentHeight() - v.Viewport
	if max < 0 {
		max = 0
	}
	if v.Offset < 0 {
		return 0
	}
	if v.Offset > max {
		return max
	}
	return v.Offset
}

// Bounds returns inclusive first/last indexes to render with overscan.
func (v VirtualRange) Bounds(overscan int) (int, int) {
	if v.Extent <= 0 || v.Count <= 0 {
		return 0, -1
	}
	if overscan < 0 {
		overscan = 0
	}
	first := int(v.Offset / v.Extent)
	last := first
	if v.Viewport > 0 {
		last = int((v.Offset + v.Viewport) / v.Extent)
	}
	first -= overscan
	last += overscan
	if first < 0 {
		first = 0
	}
	if last >= v.Count {
		last = v.Count - 1
	}
	if last < first {
		return 0, -1
	}
	return first, last
}

// IndexAt maps an absolute content-space y to a row index (-1 outside).
func (v VirtualRange) IndexAt(y float64) int {
	if v.Extent <= 0 || y < 0 {
		return -1
	}
	i := int(y / v.Extent)
	if i < 0 || i >= v.Count {
		return -1
	}
	return i
}

// VirtualWindow mounts only the visible rows of a fixed-extent list.
type VirtualWindow struct {
	Count   int
	Width   float64
	Extent  float64
	Builder func(index int) Widget
	Window  *ScrollWindow
	TrackID string
}

// Build implements StatelessWidget-style usage.
func (v VirtualWindow) Build(ctx BuildContext) Widget { return virtualWindowWidget{v} }

func (v VirtualWindow) ContentHeight() float64 { return float64(v.Count) * v.Extent }

type virtualWindowWidget struct{ v VirtualWindow }

func (w virtualWindowWidget) CreateState() State { return &virtualWindowState{v: w.v} }

type virtualWindowState struct {
	StateBase
	v VirtualWindow
}

func (s *virtualWindowState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(virtualWindowWidget); ok {
		s.v = w.v
	}
}

func (s *virtualWindowState) Build(ctx BuildContext) Widget {
	v := s.v
	if v.Window != nil {
		v.Window.Extent = v.Extent
		v.Window.wake = func() { s.SetState(func() {}) }
	}
	first, last := 0, v.Count-1
	if v.Window != nil {
		first, last = v.Window.Range(v.Count)
	}
	items := make([]Widget, 0, last-first+2)
	items = append(items, SizedBox(v.Width, v.ContentHeight(), nil))
	for i := first; i <= last; i++ {
		if v.Builder == nil {
			break
		}
		items = append(items, Positioned(0, float64(i)*v.Extent, v.Builder(i)))
	}
	return Stack(items...)
}

func (s *virtualWindowState) Dispose() {
	if s.v.Window != nil {
		s.v.Window.wake = nil
	}
}
