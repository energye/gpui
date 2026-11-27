//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

// TrackedRect: the production element-measurement primitive (对标 Flutter
// GlobalKey 的 rect 查询面). A window section or component instance wrapped
// with TrackedRect(name, child) registers its laid-out render node under a
// stable id; consumers read rects via TrackedRects(root) — 滚动到可见、
// 元素测量、审计定位共用这一原语. 线程安全的注册表；unmount 自动注销。

import (
	"sync"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

var (
	trackMu    sync.RWMutex
	trackNodes = map[string]rendering.RenderObject{}
	// trackWindowSpace marks ids whose rects live in the window-space popup
	// layer (F4 PopupHost): page content rects are page coords, popup rects are
	// already window coords. Audit converts page→window by subtracting scroll;
	// it must not double-convert these (K9 同族坐标空间账).
	trackWindowSpace = map[string]bool{}
)

// MarkTrackedWindowSpace marks id as window-space (popup layer). TrackedRects
// returns its rect untouched; page-space rects need scroll conversion.
func MarkTrackedWindowSpace(id string) {
	if id == "" {
		return
	}
	trackMu.Lock()
	trackWindowSpace[id] = true
	trackMu.Unlock()
}

// TrackedWindowSpace reports whether id was registered in a window-space layer.
func TrackedWindowSpace(id string) bool {
	trackMu.RLock()
	defer trackMu.RUnlock()
	return trackWindowSpace[id]
}

type trackRectWidget struct {
	name  string
	child Widget
}

func (w trackRectWidget) childWidget() Widget { return w.child }

func (w trackRectWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	trackMu.Lock()
	if child == nil {
		delete(trackNodes, w.name)
		trackMu.Unlock()
		return nil
	}
	trackNodes[w.name] = child
	trackMu.Unlock()
	// 必须返回真包装节点（零内边距 PaddingBox）：若直接返回 child，渲染节点与
	// 元素树的父子归属错位（节点 Parent 越过子元素）→ 脏标记传播断链 →
	// 帧完成但 0 呈现（窗口不上屏）——2026-11-21 K1 同根因，实测修正。
	return prim.NewPaddingBox(prim.EdgeInsets{}, child)
}

// TrackedRect wraps child under a stable id; the laid-out node registers in
// the measurement registry (unmount deregisters).
func TrackedRect(name string, child Widget) Widget {
	if child == nil || name == "" {
		return child
	}
	return trackRectWidget{name: name, child: child}
}

// TrackedNode returns the registered render node for name (nil when absent).
func TrackedNode(name string) rendering.RenderObject {
	trackMu.RLock()
	defer trackMu.RUnlock()
	return trackNodes[name]
}

// TrackedNodes returns a copy of the registry (id → node).
func TrackedNodes() map[string]rendering.RenderObject {
	trackMu.RLock()
	defer trackMu.RUnlock()
	out := make(map[string]rendering.RenderObject, len(trackNodes))
	for k, v := range trackNodes {
		out[k] = v
	}
	return out
}

// TrackedIDs lists registered ids (prefix 过滤供 exists/count 语义).
func TrackedIDs() []string {
	trackMu.RLock()
	defer trackMu.RUnlock()
	out := make([]string, 0, len(trackNodes))
	for k := range trackNodes {
		out = append(out, k)
	}
	return out
}

// TrackedRects computes absolute rects for every registered node under the
// laid-out root (offset accumulation; unregistered/absent nodes omitted).
func TrackedRects(root rendering.RenderObject) map[string]rendering.Rect {
	trackMu.RLock()
	nodes := make(map[rendering.RenderObject]string, len(trackNodes))
	for id, n := range trackNodes {
		nodes[n] = id
	}
	trackMu.RUnlock()

	out := map[string]rendering.Rect{}
	var walk func(n rendering.RenderObject, ox, oy float64)
	walk = func(n rendering.RenderObject, ox, oy float64) {
		if n == nil {
			return
		}
		off := n.Offset()
		x, y := ox+off.X, oy+off.Y
		if id, ok := nodes[n]; ok {
			sz := n.Size()
			out[id] = rendering.Rect{
				Min: rendering.Point{X: x, Y: y},
				Max: rendering.Point{X: x + sz.Width, Y: y + sz.Height},
			}
		}
		for _, ch := range n.Children() {
			walk(ch, x, y)
		}
	}
	walk(root, 0, 0)
	return out
}

// TrackNode registers a render node directly under a stable id — the
// component-internal anchor face of the measurement primitive (e.g.
// CheckableTagGroup option hot zones). Callers own lifecycle: UntrackNode
// on dispose. Same registry as TrackedRect (TrackedRects/audit 共用).
func TrackNode(name string, node rendering.RenderObject) {
	if name == "" {
		return
	}
	trackMu.Lock()
	defer trackMu.Unlock()
	if node == nil {
		delete(trackNodes, name)
		return
	}
	trackNodes[name] = node
}

// UntrackNode deregisters a component-internal anchor.
func UntrackNode(name string) {
	trackMu.Lock()
	defer trackMu.Unlock()
	delete(trackNodes, name)
}
