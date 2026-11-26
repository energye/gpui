//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package uitest

// visual_lint.go — 视觉不变式扫描（正确性机器门 v0 通用面）。
//
// 不依赖具体用例：直接遍历真窗渲染树 + 当前帧，检查"任何窗口都必须成立"
// 的法则，发现问题以数值报告列出。v0 法则：
//  1. text-invisible：非空、未透明、可见面积未被裁掉大半的文本节点，其可见
//     区域内必须存在墨迹行（相对本地底色偏离 >24 的像素行占比 ≥2%）。
//     文字被底/边框盖住、颜色与底相同、节点被裁没都会命中。
//  2. rect-zero：TrackedRect 登记元素尺寸 <=0（布局塌陷）。
//
// 覆盖边界（如实标注）：只扫描渲染树内的文本节点；kit 里"脱离树、由 chrome
// 在 OnPaint 中直接画的标签"不在此面（retained 录制不经过 Paint 钩子），
// 归第二阶段绘制归属（provenance）门。报告给出 walked/seen/checked 计数，
// 覆盖率可见，不静默放大。
//
// 坐标系：渲染树 Offset 是页面坐标；Snapshot 是视口帧。Viewport 节点按自身
// ScrollOffset 平移内容并裁剪，页滚动由此天然统一，无需外部再减 ScrollY。

import (
	"fmt"
	"image"
	"strings"

	"github.com/energye/gpui/render"
	"github.com/energye/gpui/render/recording"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/uitest/audit"
)

// ScanVisual runs the window-level invariants. Returns nil when no frame is
// available (headless lane). 页面滚动由根视口自身 ScrollOffset 表达（实测
// input/audit 坐标一致）；不要再用 Controller.ScrollY 二次平移（会双算）。
func ScanVisual(root rendering.RenderObject, img image.Image) *audit.LintReport {
	if root == nil || img == nil {
		return nil
	}
	b := img.Bounds()
	s := &visualScan{
		img: img,
		bounds: rendering.Rect{
			Min: rendering.Point{X: 0, Y: 0},
			Max: rendering.Point{X: float64(b.Dx()), Y: float64(b.Dy())},
		},
		rep:  &audit.LintReport{},
		seen: map[rendering.RenderObject]bool{},
	}
	// L0 归属 v0：对带 OnPaint 的节点做一次"探针绘制"（录制到一次性 Recorder），
	// 让 chrome 直画的分离标签经过 PaintChildAt 观测钩子，进入同一可见性判定。
	rec := recording.NewRecorder(int(s.bounds.Max.X), int(s.bounds.Max.Y))
	type obs struct {
		t              *rendering.RenderText
		x, y, w, h     float64
	}
	var observed []obs
	prev := rendering.SetPaintedTextObserver(func(n *rendering.RenderText, x, y, w, h float64) {
		observed = append(observed, obs{t: n, x: x, y: y, w: w, h: h})
	})
	s.probe = &renderProbe{dc: rec}
	s.walk(root, 0, 0, s.bounds)
	s.probe = nil
	rendering.SetPaintedTextObserver(prev)
	seenObs := map[rendering.RenderObject]bool{}
	for _, o := range observed {
		if o.t == nil || seenObs[o.t] || s.seen[o.t] {
			continue
		}
		seenObs[o.t] = true
		s.rep.ObservedLabels++
		// 只判"完整在窗口内"的观测标签：分离标签的裁剪信息不可得，半截入界
		// 时判不可见会误报（裁边属正常）。
		if o.x < s.bounds.Min.X || o.y < s.bounds.Min.Y || o.x+o.w > s.bounds.Max.X || o.y+o.h > s.bounds.Max.Y {
			continue
		}
		s.checkText(o.t, o.x, o.y, s.bounds)
	}
	for id, r := range kit.TrackedRects(root) {
		w, h := r.Max.X-r.Min.X, r.Max.Y-r.Min.Y
		if w <= 0.5 || h <= 0.5 {
			s.rep.ZeroRects = append(s.rep.ZeroRects, id)
		}
	}
	// 洪泛哨兵：绝大多数文本同时"无墨迹"不可能是逐条文字缺陷，更可能是
	// 快照与渲染树不同帧/不同坐标系（保留面黑帧、滚动未落地等，K1 类）。
	// 归并为一条 frame-suspect，避免把帧疑云当逐条 red 上报。
	if s.rep.CheckedTexts >= 8 && len(s.rep.Findings) > int(0.6*float64(s.rep.CheckedTexts)) {
		s.rep.Findings = []audit.LintFinding{{
			Kind:   "frame-suspect",
			Detail: fmt.Sprintf("%d/%d judged texts show no ink — snapshot/tree likely mismatched (retained frame, scroll or timing), investigate frame, not each text", len(s.rep.Findings), s.rep.CheckedTexts),
		}}
	}
	return s.rep
}

type visualScan struct {
	img    image.Image
	bounds rendering.Rect
	rep    *audit.LintReport
	probe    *renderProbe
	seen     map[rendering.RenderObject]bool
	scrollAcc float64
}

// renderProbe carries the throwaway recorder used for chrome OnPaint probing.
type renderProbe struct {
	dc render.Canvas
}

func (p *renderProbe) paint(n *rendering.RenderBox, x, y float64) {
	defer func() { _ = recover() }()
	n.OnPaint(&rendering.PaintContext{DC: p.dc, OriginX: x, OriginY: y, Scale: 1}, n.Size())
}

func (s *visualScan) walk(n rendering.RenderObject, ox, oy float64, clip rendering.Rect) {
	if n == nil || clip.Max.X <= clip.Min.X || clip.Max.Y <= clip.Min.Y {
		return
	}
	s.rep.Walked++
	off := n.Offset()
	x, y := ox+off.X, oy+off.Y
	switch t := n.(type) {
	case *rendering.RenderOpacity:
		if t.Opacity <= 0 {
			return
		}
	case *rendering.RenderTransform:
		// 旋转/缩放的子树几何无法用轴对齐矩形表达，v0 跳过并计数。
		s.rep.SkippedTransforms++
		return
	case *rendering.RenderViewport:
		sz := n.Size()
		vp := rendering.Rect{
			Min: rendering.Point{X: x, Y: y},
			Max: rendering.Point{X: x + sz.Width, Y: y + sz.Height},
		}
		so := t.ScrollOffset()
		childClip := intersectRect(clip, vp)
		cx, cy := vp.Min.X-so.X, vp.Min.Y-so.Y
		savedAcc := s.scrollAcc
		s.scrollAcc += so.Y
		for _, c := range n.Children() {
			s.walk(c, cx, cy, childClip)
		}
		s.scrollAcc = savedAcc
		return
	case *rendering.RenderClipRRect:
		sz := n.Size()
		clip = intersectRect(clip, rendering.Rect{
			Min: rendering.Point{X: x, Y: y},
			Max: rendering.Point{X: x + sz.Width, Y: y + sz.Height},
		})
	case *rendering.RenderText:
		s.rep.TextsSeen++
		s.seen[t] = true
		s.checkText(t, x, y, clip)
	case *rendering.RenderBox:
		if s.probe != nil && t.OnPaint != nil {
			s.probe.paint(t, x, y)
		}
	}
	for _, c := range n.Children() {
		s.walk(c, x, y, clip)
	}
}

// checkText flags text nodes with no visible ink inside their visible region.
func (s *visualScan) checkText(t *rendering.RenderText, ox, oy float64, clip rendering.Rect) {
	txt := strings.TrimSpace(t.Text)
	if txt == "" || t.A == 0 {
		return
	}
	sz := t.Size()
	if sz.Width < 2 || sz.Height < 2 {
		return
	}
	r := rendering.Rect{
		Min: rendering.Point{X: ox, Y: oy},
		Max: rendering.Point{X: ox + sz.Width, Y: oy + sz.Height},
	}
	// all_texts 存页面坐标（屏幕坐标 + 累计视口滚动），与 TrackedRects/官方 DOM 同空间。
	s.rep.AllTexts = append(s.rep.AllTexts, audit.LintText{Text: truncateRunes(txt, 40), Rect: [4]float64{r.Min.X, r.Min.Y + s.scrollAcc, r.Max.X, r.Max.Y + s.scrollAcc}})
	vis := intersectRect(intersectRect(r, clip), s.bounds)
	vw, vh := vis.Max.X-vis.Min.X, vis.Max.Y-vis.Min.Y
	// 被视口/裁剪切掉大半的文字：可见条带里本来就可能不含字形，判"不可见"
	// 不成立（假阳性），跳过；完全裁掉同理。
	if vw < 0.6*sz.Width || vh < 0.6*sz.Height || vw < 3 || vh < 3 {
		return
	}
	x0, y0 := int(vis.Min.X+0.5), int(vis.Min.Y+0.5)
	x1, y1 := int(vis.Max.X+0.5), int(vis.Max.Y+0.5)
	if x1-x0 < 3 || y1-y0 < 3 {
		return
	}
	s.rep.CheckedTexts++
	s.rep.Texts = append(s.rep.Texts, audit.LintText{Text: truncateRunes(txt, 40), Rect: [4]float64{vis.Min.X, vis.Min.Y, vis.Max.X, vis.Max.Y}})
	// 背景基准 = 可见区域四角均值（文本抗锯齿不影响四角底色假设；复杂底图
	// 场景可能误判，v0 以报告为准，阈值在接入逐组件门时按主题校准）。
	var bg [3]float64
	corners := [4][2]int{{x0, y0}, {x1 - 1, y0}, {x0, y1 - 1}, {x1 - 1, y1 - 1}}
	for _, c := range corners {
		rr, gg, bb, _ := s.img.At(c[0], c[1]).RGBA()
		bg[0] += float64(rr >> 8)
		bg[1] += float64(gg >> 8)
		bg[2] += float64(bb >> 8)
	}
	for i := range bg {
		bg[i] /= float64(len(corners))
	}
	const inkTol = 24.0
	const minInk = 0.02
	rw := x1 - x0
	inkFound := false
	for yy := y0; yy < y1; yy++ {
		ink := 0
		for xx := x0; xx < x1; xx++ {
			rr, gg, bb, aa := s.img.At(xx, yy).RGBA()
			if aa == 0 {
				continue
			}
			if !nearRGB(float64(rr>>8), float64(gg>>8), float64(bb>>8), bg, inkTol) {
				ink++
			}
		}
		if float64(ink)/float64(rw) >= minInk {
			inkFound = true
			break
		}
	}
	if inkFound {
		return
	}
	cx, cy := (x0+x1)/2, (y0+y1)/2
	cr, cg, cb, _ := s.img.At(cx, cy).RGBA()
	// 邻域探测：同类墨迹若出现在附近（±80px），说明更像坐标位移/覆盖，
	// 而不是"完全没画"，便于分类（只诊断，不改变 red 判定）。
	near := ""
	if dx, dy, ok := s.nearbyInk(x0, y0, x1, y1, bg, 80); ok {
		near = fmt.Sprintf(" near_ink_offset=(%d,%d)", dx, dy)
	}
	s.rep.Findings = append(s.rep.Findings, audit.LintFinding{
		Kind: "text-invisible",
		Text: truncateRunes(txt, 40),
		Rect: [4]float64{vis.Min.X, vis.Min.Y, vis.Max.X, vis.Max.Y},
		Detail: fmt.Sprintf("no ink rows; bg=(%.0f,%.0f,%.0f) center=(%d,%d,%d)%s",
			bg[0], bg[1], bg[2], cr>>8, cg>>8, cb>>8, near),
	})
}

// nearbyInk scans an expanded band (±radius) around the rect for the first
// row with ink-density >=2%, returning the offset of its top-left region.
func (s *visualScan) nearbyInk(x0, y0, x1, y1 int, bg [3]float64, radius int) (int, int, bool) {
	b := s.img.Bounds()
	ex0, ey0 := maxInt(b.Min.X, x0-radius), maxInt(b.Min.Y, y0-radius)
	ex1, ey1 := minInt(b.Max.X, x1+radius), minInt(b.Max.Y, y1+radius)
	w := x1 - x0
	if w <= 0 {
		return 0, 0, false
	}
	for off := 0; off <= radius; off++ {
		for _, sign := range []int{1, -1} {
			for _, axis := range []int{0, 1} {
				var sx, sy int
				if axis == 0 {
					sx, sy = x0+sign*off, y0
				} else {
					sx, sy = x0+off/2, y0+sign*off
				}
				if sx < ex0 || sy < ey0 || sx+w > ex1 || sy+ (y1-y0) > ey1 {
					continue
				}
				ink := 0
				for yy := sy; yy < sy+(y1-y0); yy++ {
					for xx := sx; xx < sx+w; xx++ {
						rr, gg, bb, aa := s.img.At(xx, yy).RGBA()
						if aa == 0 {
							continue
						}
						if !nearRGB(float64(rr>>8), float64(gg>>8), float64(bb>>8), bg, 24) {
							ink++
						}
					}
				}
				if float64(ink)/float64(w*(y1-y0)) >= 0.02 {
					return sx - x0, sy - y0, true
				}
			}
		}
	}
	return 0, 0, false
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func nearRGB(r, g, b float64, want [3]float64, tol float64) bool {
	return absF(r-want[0]) <= tol && absF(g-want[1]) <= tol && absF(b-want[2]) <= tol
}

func absF(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func intersectRect(a, b rendering.Rect) rendering.Rect {
	return rendering.Rect{
		Min: rendering.Point{X: maxF(a.Min.X, b.Min.X), Y: maxF(a.Min.Y, b.Min.Y)},
		Max: rendering.Point{X: minF(a.Max.X, b.Max.X), Y: minF(a.Max.Y, b.Max.Y)},
	}
}

func maxF(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func minF(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func truncateRunes(s string, n int) string {
	rs := []rune(s)
	if len(rs) <= n {
		return s
	}
	return string(rs[:n]) + "…"
}
