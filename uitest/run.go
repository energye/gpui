//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package uitest

// Generic audit entry (COMPONENT_DEV_MODE §9): one case file + one Controller
// (example-supplied, 组件公开 API 的事实/摆盘面) → dual-lane verdict. The
// example window wires: build tree closure (headless) or live window (real);
// everything else — rects/texts/counts/scroll/frames/injection — is generic.

import (
	"encoding/json"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest/audit"
	"github.com/energye/gpui/uitest/specprobe"
)

// Controller is the example-supplied surface (全部经组件公开 API + TrackedRect 登记).
// 实现方: examples/internal/doc.Controller。注入走窗口层(input 归一化同构)。
type Controller interface {
	// Facts: 组件 resolve 事实（"divider#N.margin_block"）——组件公开 API 读数。
	Facts() map[string]any
	// ScrollY: 页面级滚动偏移真值（窗口层）。
	ScrollY() float64
	// InjectPointer/InjectKey: 窗口层注入（headless 控制器为 no-op）。
	InjectPointer(ev input.PointerEvent)
	InjectKey(ev input.KeyEvent)
}

// ThemeTokens 解析主题车道名 → token 集（四套主题算法，ui/theme 派生）。
// ""/default = 默认；dark/compact/dark-compact = 派生主题。
func ThemeTokens(name string) theme.Tokens {
	switch name {
	case "dark":
		return theme.DarkTokens()
	case "compact":
		return theme.CompactTokens()
	case "dark-compact":
		return theme.DarkCompactTokens()
	default:
		return theme.DefaultTokens()
	}
}

// RunHeadless: headless lane — buildTree closure builds+lays out the page
// (kit.HeadlessTree); exit code = case failures. themeName = 车道主题
// （""=default；case.Theme 门控非本主题用例）。
func RunHeadless(controller Controller, buildTree func() (rendering.RenderObject, func()), specPath, themeName string, out io.Writer) int {
	caseFile, err := loadCaseFile(specPath)
	if err != nil {
		fmt.Fprintf(out, "case load: %v\n", err)
		return 2
	}
	root, release := buildTree()
	defer release()
	if root == nil {
		fmt.Fprintln(out, "headless tree nil")
		return 2
	}
	driver := &genericDriver{controller: controller, root: root, tokens: ThemeTokens(themeName)}
	runner := audit.Runner{Component: caseFileID(caseFile), File: caseFile, Driver: driver, Mode: "headless", Theme: themeName}
	rep := runner.Run()
	writeReport(out, rep)
	if !rep.Pass {
		return 1
	}
	return 0
}

// RunReal: real-window lane — live window + injection + frames; report lands
// at reportPath. Call from a driver goroutine while the window pumps.
// **首呈门禁（L0）**：窗口必须在就绪超时内真实上屏（presents≥1）——一个从未
// 显示的窗口在强制重绘快照下能骗过所有其他断言，本门禁专堵这个洞
// （2026-11-21 用户实查 divider 窗不显示而门禁全绿暴露）。
func RunReal(win *kit.Window, controller Controller, specPath, reportPath, themeName string) (*audit.Report, error) {
	caseFile, err := loadCaseFile(specPath)
	if err != nil {
		return nil, err
	}
	// 首呈门禁：在驱动泵帧之前，窗口必须已自行完成首呈。
	deadline := time.Now().Add(5 * time.Second)
	for {
		if win.FrameStats().Presents >= 1 {
			break
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("L0 首呈门禁失败: 窗口 %d 帧完成但 0 次呈现——内容从未上屏（呈现通道洞,见 PROGRESS K1）", win.FrameStats().Frames)
		}
		time.Sleep(50 * time.Millisecond)
	}
	driver := &genericRealDriver{controller: controller, win: win, tokens: ThemeTokens(themeName)}
	runner := audit.Runner{Component: caseFileID(caseFile), File: caseFile, Driver: driver, Mode: "real-window", Theme: themeName}
	rep := runner.Run()
	// 视觉不变式扫描（正确性机器门 L1/L2 通用面）：与用例并行，查"任何窗口
	// 都必须成立"的法则（文字可见性/零尺寸）。v0 默认报告面；GPUI_LINT_STRICT=1
	// 时参与 Pass/退出码（逐组件清账后开启）。
	// 取帧前泵一帧：retained 下最后一次注入/滚动可能尚未合成到
	// 快照面（陈旧帧会把"帧差"误报成逐条文字缺陷，丢给洪泛哨兵只会掩盖）。
	_ = driver.waitFreshFrame(2 * time.Second)
	lintRootCh := make(chan rendering.RenderObject, 1)
	_ = driver.onUI(func() { lintRootCh <- win.RootNode() })
	lintRoot := <-lintRootCh
	if lint := ScanVisual(lintRoot, driver.captureFrame()); lint != nil {
		rep.Lint = lint
		fmt.Printf("visual-lint: walked=%d texts=%d labels=%d judged=%d findings=%d zero_rects=%d skipped_transforms=%d\n",
			lint.Walked, lint.TextsSeen, lint.ObservedLabels, lint.CheckedTexts, len(lint.Findings), len(lint.ZeroRects), lint.SkippedTransforms)
		for i, f := range lint.Findings {
			if i >= 10 {
				fmt.Printf("  … %d more findings (see report json)\n", len(lint.Findings)-i)
				break
			}
			fmt.Printf("  [%s] %q rect=[%.0f,%.0f %.0fx%.0f] %s\n",
				f.Kind, f.Text, f.Rect[0], f.Rect[1], f.Rect[2]-f.Rect[0], f.Rect[3]-f.Rect[1], f.Detail)
		}
		if os.Getenv("GPUI_LINT_STRICT") == "1" && !lint.OK() {
			rep.Pass = false
			var fails []string
			for _, f := range lint.Findings {
				fails = append(fails, fmt.Sprintf("%s %q rect=[%.0f,%.0f %.0fx%.0f] %s",
					f.Kind, f.Text, f.Rect[0], f.Rect[1], f.Rect[2]-f.Rect[0], f.Rect[3]-f.Rect[1], f.Detail))
			}
			for _, id := range lint.ZeroRects {
				fails = append(fails, "rect-zero "+id)
			}
			rep.Failed += len(fails)
			rep.Cases = append(rep.Cases, audit.CaseReport{
				Section: "视觉不变式", Name: "VL-1 窗口法则", Status: "fail", Failures: fails,
			})
		}
	}
	// TrackedRect 读数落盘（页面坐标 + 文本）：officialrect 自动对账输入。
	if lintRoot != nil {
		rep.Rects = map[string]audit.RectsDump{}
		nodes := kit.TrackedNodes()
		for id, r := range kit.TrackedRects(lintRoot) {
			d := audit.RectsDump{X: r.Min.X, Y: r.Min.Y, W: r.Max.X - r.Min.X, H: r.Max.Y - r.Min.Y}
			if n := nodes[id]; n != nil {
				d.Text = strings.TrimSpace(specprobe.CollectText(n))
			}
			rep.Rects[id] = d
		}
	}
	if data, err := json.MarshalIndent(rep, "", "  "); err == nil {
		_ = os.WriteFile(reportPath, append(data, '\n'), 0o644)
	}
	return rep, nil
}

// ---- generic headless driver ----

type genericDriver struct {
	controller Controller
	root       rendering.RenderObject
	tokens     theme.Tokens
}

func (d *genericDriver) surface() *specprobe.EvalContext {
	rects := kit.TrackedRects(d.root)
	texts := map[string]string{}
	for id, node := range kit.TrackedNodes() {
		if node != nil {
			texts[id] = specprobe.CollectText(node)
		}
	}
	facts := map[string]any{}
	if d.controller != nil {
		for k, v := range d.controller.Facts() {
			facts[k] = v
		}
	}
	counts := map[string]int{}
	return &specprobe.EvalContext{
		Rects:    rects,
		Texts:    texts,
		Counts:   counts,
		Tokens:   d.tokens,
		Facts:    facts,
		Overlays: map[string]int{},
	}
}

func (d *genericDriver) EvalContext() *specprobe.EvalContext { return d.surface() }

func (d *genericDriver) Apply(op audit.Op) error {
	return nil // headless: 无注入; 真窗专用用例由 case.mode 显式跳过
}

func (d *genericDriver) SaveEvidence(dir, name string) (string, error) {
	return "", os.ErrInvalid
}

// ---- generic real driver ----

type genericRealDriver struct {
	lastHover  bool // 指针曾在交互件上（MoveOut 等呈现帧判据，V13）
	controller Controller
	win        *kit.Window
	tokens     theme.Tokens
}

func (d *genericRealDriver) onUI(fn func()) error {
	done := make(chan struct{})
	d.win.Post(func() { fn(); close(done) })
	select {
	case <-done:
		return nil
	case <-time.After(3 * time.Second):
		return fmt.Errorf("ui marshal timeout")
	}
}

func (d *genericRealDriver) waitForFrames(n int64, timeout time.Duration) error {
	if n <= 0 {
		return nil
	}
	var built uint64
	if err := d.onUI(func() { built = d.win.FrameStats().Built }); err != nil {
		return err
	}
	// 从当前构建号起数 n 帧（只认本次之后构建并完成的帧，在途旧帧不计）。
	return d.waitForFrameAfter(built+uint64(n)-1, timeout)
}

// ensureLaid detects a ScrollView content subtree that exists but has zero
// size (built/replaced but never laid), then lays the whole tree synchronously.
// It reports whether a repair happened (caller should wait one present).
func (d *genericRealDriver) ensureLaid(root rendering.RenderObject) bool {
	unlaid := false
	var check func(n rendering.RenderObject)
	check = func(n rendering.RenderObject) {
		if n == nil || unlaid {
			return
		}
		if vp, ok := n.(*rendering.RenderViewport); ok {
			if c := vp.Content(); c != nil && len(c.Children()) > 0 {
				sz := c.Size()
				if sz.Width <= 0 || sz.Height <= 0 {
					unlaid = true
					return
				}
			}
		}
		for _, ch := range n.Children() {
			check(ch)
		}
	}
	check(root)
	if !unlaid {
		return false
	}
	var mark func(n rendering.RenderObject)
	mark = func(n rendering.RenderObject) {
		if n == nil {
			return
		}
		n.MarkNeedsLayout()
		for _, c := range n.Children() {
			mark(c)
		}
	}
	mark(root)
	if wd, ht := d.win.Size(); wd > 0 && ht > 0 {
		_ = root.Layout(rendering.Tight(float64(wd), float64(ht)))
	}
	root.MarkNeedsPaint()
	return true
}

// waitForCausalFrame 轮询直到「builtID 之后构建的帧」完成栅格（D5 回执）。
// 判定只看 Completed >= builtID+1：操作前已在途/排队的旧帧（ID <= builtID）
// 即使完成也不能满足条件，避免快照重放到旧包。
func waitForCausalFrame(stats func() kit.FrameStats, invalidate func(), builtID uint64, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		st := stats()
		if st.Completed >= builtID+1 {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("causal frame wait timeout (built=%d completed=%d want>=%d)", st.Built, st.Completed, builtID+1)
		}
		if invalidate != nil {
			invalidate()
		}
		time.Sleep(16 * time.Millisecond)
	}
}

// waitForFrameAfter 等「builtID 之后构建的帧」完成栅格，保证 SnapshotImage
// 重放的是包含本次状态变更的包。仅数呈现次数（旧 waitForPresents）会被
// 变更前已在途/排队的旧帧满足，快照重放仍是旧包（K31 TAG-d2/a1 偶发根因）。
func (d *genericRealDriver) waitForFrameAfter(builtID uint64, timeout time.Duration) error {
	return waitForCausalFrame(d.win.FrameStats, d.win.Invalidate, builtID, timeout)
}

// injectSynced 在 UI 线程执行一次状态注入，再等到注入之后构建的帧完成栅格。
func (d *genericRealDriver) injectSynced(inject func()) error {
	var built uint64
	if err := d.onUI(func() {
		inject()
		built = d.win.FrameStats().Built
	}); err != nil {
		return err
	}
	return d.waitForFrameAfter(built, 2*time.Second)
}

// waitFreshFrame 等一个当前时刻之后构建的帧完成（无状态变更的取帧前泵帧）。
func (d *genericRealDriver) waitFreshFrame(timeout time.Duration) error {
	var built uint64
	if err := d.onUI(func() { built = d.win.FrameStats().Built }); err != nil {
		return err
	}
	return d.waitForFrameAfter(built, timeout)
}

// settleInjectionLayout repairs a half-installed content subtree before a
// synthetic press: a hover-driven rebuild can swap ScrollView content and
// leave the fresh subtree at size 0 until the next layout pass. Injections
// run between frames, so a Down landing in that window hit-tests the bare
// RenderViewport and the gesture never starts (K26 Table TB-drag-first). The
// measurement path already guards via ensureLaid (K21); injection needs the
// same guarantee.
func (d *genericRealDriver) settleInjectionLayout() error {
	repaired := false
	var built uint64
	if err := d.onUI(func() {
		root := d.win.RootNode()
		if root != nil {
			repaired = d.ensureLaid(root)
		}
		built = d.win.FrameStats().Built
	}); err != nil {
		return err
	}
	if repaired {
		return d.waitForFrameAfter(built, 2*time.Second)
	}
	return nil
}

func (d *genericRealDriver) EvalContext() *specprobe.EvalContext {
	// 布局树只在 UI 线程内稳定：测量（TrackedRects/CollectText）必须在同一次
	// onUI 里与 RootNode 读取原子完成，否则会读到重排中的半量子树（K21：
	// ac#0 x0/y49.7 而后续同进程读到 x24/y245.8）。
	var root rendering.RenderObject
	rects := map[string]rendering.Rect{}
	texts := map[string]string{}
	repaired := false
	_ = d.onUI(func() {
		root = d.win.RootNode()
		if root == nil {
			return
		}
		repaired = d.ensureLaid(root)
		rects = kit.TrackedRects(root)
		for id, node := range kit.TrackedNodes() {
			if node != nil {
				texts[id] = specprobe.CollectText(node)
			}
		}
	})
	if repaired {
		// 同步补布局后让合成面跟上，快照扫描与 rect 断言同帧。
		_ = d.waitFreshFrame(2 * time.Second)
	}
	if root == nil {
		return &specprobe.EvalContext{Tokens: d.tokens, Overlays: d.win.OverlayCounts()}
	}
	// 视口换算: 布局树 Offset 是页面坐标（viewport 滚动走绘制平移，不改
	// 布局），Snapshot 是当前帧（视口）——滚动后快照扫描断言（inkBand/
	// colorRatio/…）必须同一坐标系。执行器统一换算，用例层免写偏移。
	// （2026-11-21 typography TY-r4 滚动后墨带 skip 暴露；headless 车道
	// ScrollY=0 不受影响；scroll 类断言走 ctx.ScrollY 值通道，不经 rects。）
	if sy := d.controller.ScrollY(); sy != 0 {
		for id, r := range rects {
			if kit.TrackedWindowSpace(id) {
				continue // 弹层节点已是窗口坐标（PopupHost 层），二次换算会错位
			}
			rects[id] = rendering.Rect{
				Min: rendering.Point{X: r.Min.X, Y: r.Min.Y - sy},
				Max: rendering.Point{X: r.Max.X, Y: r.Max.Y - sy},
			}
		}
	}
	facts := map[string]any{}
	if d.controller != nil {
		for k, v := range d.controller.Facts() {
			facts[k] = v
		}
	}
	return &specprobe.EvalContext{
		Rects:    rects,
		Texts:    texts,
		Snapshot: d.captureFrame(),
		Tokens:   d.tokens,
		Facts:    facts,
		Overlays: d.win.OverlayCounts(),
		ScrollY:  d.controller.ScrollY(),
	}
}

// captureFrame reads the current frame IN MEMORY (V1 数字证据通道:
// 禁止产生任何图片文件, 2026-11-21 用户裁决).
func (d *genericRealDriver) captureFrame() image.Image {
	// K12：快照偶发取到"未绘制"的均匀帧（retained 时序）；检测均匀帧时强制
	// 一帧并等呈现后重取（最多 3 次），避免把空帧当真实画面判色。
	for attempt := 0; attempt < 3; attempt++ {
		img, ok := d.win.SnapshotImage()
		if !ok {
			return nil
		}
		if attempt == 2 || !frameIsUniform(img) {
			return img
		}
		_ = d.onUI(func() { d.win.Invalidate() })
		_ = d.waitFreshFrame(time.Second)
	}
	return nil
}

// frameIsUniform reports a single-color frame (likely an unpainted retained buffer).
func frameIsUniform(img image.Image) bool {
	if img == nil {
		return true
	}
	b := img.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return true
	}
	r0, g0, b0, a0 := img.At(b.Min.X, b.Min.Y).RGBA()
	stx, sty := b.Dx()/16, b.Dy()/16
	if stx < 1 {
		stx = 1
	}
	if sty < 1 {
		sty = 1
	}
	for y := b.Min.Y; y < b.Max.Y; y += sty {
		for x := b.Min.X; x < b.Max.X; x += stx {
			r, g, bb, a := img.At(x, y).RGBA()
			if r != r0 || g != g0 || bb != b0 || a != a0 {
				return false
			}
		}
	}
	return true
}

func (d *genericRealDriver) Apply(op audit.Op) error {
	switch {
	case op.Click != nil:
		return d.injectClick(*op.Click)
	case op.Drag != nil:
		return d.injectDrag(*op.Drag)
	case op.Hover != nil:
		return d.injectHover(*op.Hover)
	case op.Key != "":
		key := keyByName(op.Key)
		return d.injectSynced(func() {
			d.win.InjectKey(input.KeyEvent{Key: key, Pressed: true})
		})
	case op.WaitFor != "":
		// ms:N 墙钟等待（动画完成等时长场景）；frames:N 帧数等待；settled=3帧。
		if strings.HasPrefix(op.WaitFor, "ms:") {
			if ms, err := strconv.ParseInt(strings.TrimPrefix(op.WaitFor, "ms:"), 10, 64); err == nil {
				time.Sleep(time.Duration(ms) * time.Millisecond)
			}
			// 睡醒后再等一帧完成：动画末尾触发的重建/隐藏若还在途，
			// 快照重放会读到动画中的旧包（K31 同源陈旧帧）。
			return d.waitFreshFrame(2 * time.Second)
		}
		n := int64(3)
		if strings.HasPrefix(op.WaitFor, "frames:") {
			if v, err := strconv.ParseInt(strings.TrimPrefix(op.WaitFor, "frames:"), 10, 64); err == nil {
				n = v
			}
		}
		return d.waitForFrames(n, 15*time.Second)
	case op.ScrollTop:
		before := d.controller.ScrollY()
		var built uint64
		if err := d.onUI(func() {
			if d.win != nil {
				d.win.ScrollToTop(0)
			}
			built = d.win.FrameStats().Built
		}); err != nil {
			return err
		}
		if d.controller.ScrollY() != before {
			return d.waitForFrameAfter(built, 2*time.Second)
		}
		return nil
	case op.ScrollTo != "":
		var rect rendering.Rect
		found := false
		err := d.onUI(func() {
			root := d.win.RootNode()
			if root == nil {
				return
			}
			d.ensureLaid(root)
			r, ok := specprobe.ResolveRect(kit.TrackedRects(root), op.ScrollTo, -1)
			if ok {
				rect, found = r, true
			}
		})
		if err != nil {
			return err
		}
		if !found {
			return fmt.Errorf("scrollTo %q not found", op.ScrollTo)
		}
		before := d.controller.ScrollY()
		ok := false
		var built uint64
		if err := d.onUI(func() {
			ok = d.win.ScrollToRect(rect, 24)
			built = d.win.FrameStats().Built
		}); err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("scrollTo %q: no scrollable can reveal it", op.ScrollTo)
		}
		// V13：滚动位移=损伤帧，等滚动之后构建的帧完成再取基线/断言。
		// 已在视口=no-op 零损伤，不等（防超时）。
		if d.controller.ScrollY() != before {
			return d.waitForFrameAfter(built, 2*time.Second)
		}
		return nil
	case op.MoveOut:
		needWait := d.lastHover
		d.lastHover = false
		var built uint64
		if err := d.onUI(func() {
			d.win.InjectPointer(input.PointerEvent{Kind: input.PointerMove, X: 6, Y: 6})
			built = d.win.FrameStats().Built
		}); err != nil {
			return err
		}
		// V13：hover 清除=状态改变，等清除之后构建的帧完成再断言。
		// 无 hover 历史=零损伤，不等（防静态窗超时）。
		if needWait {
			return d.waitForFrameAfter(built, 2*time.Second)
		}
		return nil
	case op.CloseOverlays:
		if d.win != nil {
			d.win.DismissAllPopups()
		}
		return nil
	case op.Wheel != nil:
		ev := input.PointerEvent{Kind: input.PointerScroll, ScrollY: op.Wheel.Dy}
		if op.Wheel.Target != nil {
			pt, ok, err := d.resolvePointSettled(*op.Wheel.Target)
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("wheel anchor %q not found", op.Wheel.Target.Anchor)
			}
			ev.X, ev.Y = pt.X, pt.Y
		}
		before := d.controller.ScrollY()
		var built uint64
		if err := d.onUI(func() {
			d.win.InjectPointer(ev)
			built = d.win.FrameStats().Built
		}); err != nil {
			return err
		}
		// V13：滚轮位移等滚动之后构建的帧完成；边界零位移=no-op 不等。
		if d.controller.ScrollY() != before {
			return d.waitForFrameAfter(built, 2*time.Second)
		}
		return nil
	case op.TypeText != "":
		// 逐 rune 注入键盘事件（聚焦控件消费 Rune）；与宿主键盘同构。
		var built uint64
		for _, r := range op.TypeText {
			rr := r
			if err := d.onUI(func() {
				d.win.InjectKey(input.KeyEvent{Rune: rr, Pressed: true})
				d.win.InjectKey(input.KeyEvent{Rune: rr, Pressed: false})
				built = d.win.FrameStats().Built
			}); err != nil {
				return err
			}
			time.Sleep(2 * time.Millisecond)
		}
		// 键入状态改变：等键入之后构建的帧完成再交给后续等待/断言。
		return d.waitForFrameAfter(built, 2*time.Second)
	}
	return nil
}

// usableAnchorRect rejects zero-area tracked rects. A freshly opened popup
// registers its content anchor before layout; clicking the degenerate corner
// silently misses every handler (K29 select SEL-liv1 empty fact). The
// method below returns "not found" so resolvePointSettled keeps pumping
// frames until the subtree is laid out.
func usableAnchorRect(r rendering.Rect) bool {
	return r.Max.X > r.Min.X && r.Max.Y > r.Min.Y
}

func (d *genericRealDriver) resolvePoint(t audit.TargetRef) (rendering.Point, bool, error) {
	var (
		p     rendering.Point
		found bool
	)
	err := d.onUI(func() {
		root := d.win.RootNode()
		if root == nil {
			return
		}
		d.ensureLaid(root)
		r, ok := specprobe.ResolveRect(kit.TrackedRects(root), t.Anchor, t.Index)
		if !ok || !usableAnchorRect(r) {
			return
		}
		// 视口换算（与 EvalContext 同一规则）：指针注入是屏幕坐标，页面锚矩形
		// 是页面坐标；弹层锚已是窗口坐标，不换算。
		if sy := d.controller.ScrollY(); sy != 0 && !kit.TrackedWindowSpace(t.Anchor) {
			r.Min.Y -= sy
			r.Max.Y -= sy
		}
		fx, fy := 0.5, 0.5
		if t.Frac != nil {
			fx, fy = t.Frac[0], t.Frac[1]
		}
		p.X = r.Min.X + fx*(r.Max.X-r.Min.X)
		p.Y = r.Min.Y + fy*(r.Max.Y-r.Min.Y)
		found = true
	})
	return p, found, err
}

// resolvePointSettled retries anchor resolution while pumping frames:新开
// 弹层的锚点在 rebuild/present 后才进入 TrackedRects，单次解析会随机 miss
// （K20 ColorPicker CP-i2 / Table 交互 flake）。
func (d *genericRealDriver) resolvePointSettled(t audit.TargetRef) (rendering.Point, bool, error) {
	var p rendering.Point
	var ok bool
	var err error
	for i := 0; i < 20; i++ {
		p, ok, err = d.resolvePoint(t)
		if err != nil || ok {
			return p, ok, err
		}
		if i < 19 {
			_ = d.waitForFrames(1, 2*time.Second)
		}
	}
	return p, ok, err
}

func (d *genericRealDriver) injectClick(t audit.TargetRef) error {
	d.lastHover = true
	p, ok, err := d.resolvePointSettled(t)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("anchor %q not found", t.Anchor)
	}
	if err := d.injectSynced(func() {
		d.win.InjectPointer(input.PointerEvent{Kind: input.PointerMove, X: p.X, Y: p.Y})
	}); err != nil {
		return err
	}
	if err := d.settleInjectionLayout(); err != nil {
		return err
	}
	// 目标可能在这段等待里移动（弹层入场动效/布局落定）：按下前重新取当
	// 前点位，保证 down/up 与画面同一位置。
	if p2, ok2, err2 := d.resolvePoint(t); err2 == nil && ok2 {
		p = p2
	}
	if err := d.injectSynced(func() {
		d.win.InjectPointer(input.PointerEvent{Kind: input.PointerDown, X: p.X, Y: p.Y, Button: 1, Buttons: 1})
	}); err != nil {
		return err
	}
	// K31: 点击可能触发状态重绘/动画；等「点击之后构建的帧」完成栅格再交给
	// 断言（旧只数呈现次数会被点击前在途/持续动画的帧满足，快照仍是旧包）。
	return d.injectSynced(func() {
		d.win.InjectPointer(input.PointerEvent{Kind: input.PointerUp, X: p.X, Y: p.Y, Button: 1})
	})
}

// injectDrag 一次 press-drag-release（from→to 帧间 8 步插值——每步等一帧
// present，拖动吸附语义按真实 move 序列驱动；up 走 down-time path）.
func (d *genericRealDriver) injectDrag(t audit.DragRef) error {
	from, ok, err := d.resolvePointSettled(t.From)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("drag from anchor %q not found", t.From.Anchor)
	}
	to, ok, err := d.resolvePointSettled(t.To)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("drag to anchor %q not found", t.To.Anchor)
	}
	if err := d.injectSynced(func() {
		d.win.InjectPointer(input.PointerEvent{Kind: input.PointerMove, X: from.X, Y: from.Y})
	}); err != nil {
		return err
	}
	if err := d.settleInjectionLayout(); err != nil {
		return err
	}
	if p2, ok2, err2 := d.resolvePoint(t.From); err2 == nil && ok2 {
		from = p2
	}
	if err := d.injectSynced(func() {
		d.win.InjectPointer(input.PointerEvent{Kind: input.PointerDown, X: from.X, Y: from.Y, Button: 1, Buttons: 1})
	}); err != nil {
		return err
	}
	const steps = 8
	for i := 1; i <= steps; i++ {
		x := from.X + (to.X-from.X)*float64(i)/steps
		y := from.Y + (to.Y-from.Y)*float64(i)/steps
		if err := d.injectSynced(func() {
			d.win.InjectPointer(input.PointerEvent{Kind: input.PointerMove, X: x, Y: y, Button: 1, Buttons: 1})
		}); err != nil {
			return err
		}
	}
	return d.injectSynced(func() {
		d.win.InjectPointer(input.PointerEvent{Kind: input.PointerUp, X: to.X, Y: to.Y, Button: 1})
	})
}

func (d *genericRealDriver) injectHover(t audit.TargetRef) error {
	d.lastHover = true
	p, ok, err := d.resolvePoint(t)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("anchor %q not found", t.Anchor)
	}
	// K30/K31: hover 状态注入后等「注入之后构建的帧」完成栅格，确保快照面
	// 已包含本次 hover 重绘（只数呈现次数会被注入前在途帧满足）。
	return d.injectSynced(func() {
		d.win.InjectPointer(input.PointerEvent{Kind: input.PointerMove, X: p.X, Y: p.Y})
	})
}

// SaveEvidence writes the failed case's frame as a NUMERIC fingerprint JSON
// (dims + per-channel means + band ink counts) — V1 数字证据通道: 失败证据
// 不落任何图片文件, 2026-11-21 用户裁决.
func (d *genericRealDriver) SaveEvidence(dir, name string) (string, error) {
	img, ok := d.win.SnapshotImage()
	if !ok {
		return "", fmt.Errorf("snapshot failed")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	p := filepath.Join(dir, name+".evidence.json")
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	var mean [3]float64
	nonWhite, top, left, right, bottom := 0, 0, 0, 0, 0
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r0, g0, b0, _ := img.At(x, y).RGBA()
			r, g, bl := float64(r0>>8), float64(g0>>8), float64(b0>>8)
			mean[0] += r
			mean[1] += g
			mean[2] += bl
			n++
			nw := func() bool {
				return r < 245 || g < 245 || bl < 245
			}
			if nw() {
				nonWhite++
				if y < b.Min.Y+24 {
					top++
				}
				if x < b.Min.X+24 {
					left++
				}
				if x >= b.Max.X-24 {
					right++
				}
				if y >= b.Max.Y-24 {
					bottom++
				}
			}
		}
	}
	if n > 0 {
		mean[0] /= float64(n)
		mean[1] /= float64(n)
		mean[2] /= float64(n)
	}
	ev := map[string]any{
		"w": w, "h": h,
		"mean_rgb":    [3]float64{mean[0], mean[1], mean[2]},
		"non_white":   nonWhite,
		"band_top":    top,
		"band_left":   left,
		"band_right":  right,
		"band_bottom": bottom,
		"note":        "numeric evidence fingerprint (V1: no image files)",
	}
	raw, err := json.MarshalIndent(ev, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(p, raw, 0o644); err != nil {
		return "", err
	}
	return p, nil
}

// ---- helpers ----

func loadCaseFile(specPath string) (*audit.CaseFile, error) {
	raw, err := os.ReadFile(specPath)
	if err != nil {
		return nil, err
	}
	var spec struct {
		Component string         `json:"component"`
		Case      audit.CaseFile `json:"case"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		return nil, err
	}
	return &spec.Case, nil
}

func caseFileID(cf *audit.CaseFile) string { return cf.ID }

func writeReport(out io.Writer, rep *audit.Report) {
	data, _ := json.MarshalIndent(rep, "", "  ")
	fmt.Fprintln(out, string(data))
}

// keyByName maps spec key names to logical keys (ArrowUp, Enter, ...).
func keyByName(s string) input.Key {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "arrowup", "up":
		return input.KeyArrowUp
	case "arrowdown", "down":
		return input.KeyArrowDown
	case "arrowleft", "left":
		return input.KeyArrowLeft
	case "arrowright", "right":
		return input.KeyArrowRight
	case "enter", "return":
		return input.KeyEnter
	case "tab":
		return input.KeyTab
	case "escape", "esc":
		return input.KeyEscape
	case "backspace":
		return input.KeyBackspace
	case "delete":
		return input.KeyDelete
	case "home":
		return input.KeyHome
	case "end":
		return input.KeyEnd
	case "pageup":
		return input.KeyPageUp
	case "pagedown":
		return input.KeyPageDown
	case " ", "space":
		return input.KeySpace
	}
	if len(s) == 1 {
		return input.KeyNone
	}
	return input.KeyNone
}
