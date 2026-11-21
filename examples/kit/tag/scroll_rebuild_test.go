package main

// 回归守卫：close 触发子树重建后，页面 scroll 状态存活、命中链正确
// （viewport 持久化修复2026-11-22：旧实现祖先 refreshRender 重建 viewport
// → scroll 归零 + 命中失同步 + Scrollable 泄漏）。
import (
	"fmt"
	"testing"
	"time"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
)

func TestTagScrollSurvivesRebuild(t *testing.T) {
	registerCustomSVGs()
	cfg := kit.AppConfig{Name: "tag-scroll-rebuild"}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{Title: "scroll-rebuild", Width: 1200, Height: 800}, tagPage{})
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for i := 0; i < 100; i++ {
			if win.RootNode() != nil && win.FrameStats().Presents >= 1 {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		time.Sleep(300 * time.Millisecond)
		root := win.RootNode()
		rects := kit.TrackedRects(root)
		r := rects["chk#4"]
		fmt.Printf("chk#4 page rect: %+v\n", r)
		win.ScrollToRect(r, 24)
		time.Sleep(200 * time.Millisecond)
		scrollY := win.PageScrollY()
		cx := (r.Min.X + r.Max.X) / 2
		cy := (r.Min.Y+r.Max.Y)/2 - scrollY
		fmt.Printf("scrollY=%.1f click viewport point=(%.1f,%.1f)\n", scrollY, cx, cy)
		// 直接 hit-test
		hit := root.HitTest(rendering.Point{X: cx, Y: cy})
		fmt.Printf("root.HitTest → %T\n", hit)
		if hit != nil {
			fmt.Printf("hit type: %T\n", hit)
		}
		// 审计序列：先 preventDefault close#2，再 close#3
		if cr2, ok := rects["close#2"]; ok {
			c2x := (cr2.Min.X + cr2.Max.X) / 2
			c2y := (cr2.Min.Y+cr2.Max.Y)/2 - win.PageScrollY()
			win.InjectPointer(input.PointerEvent{Kind: input.PointerMove, X: c2x, Y: c2y})
			time.Sleep(50 * time.Millisecond)
			win.InjectPointer(input.PointerEvent{Kind: input.PointerDown, X: c2x, Y: c2y, Button: 1, Buttons: 1})
			time.Sleep(50 * time.Millisecond)
			win.InjectPointer(input.PointerEvent{Kind: input.PointerUp, X: c2x, Y: c2y, Button: 1})
			time.Sleep(100 * time.Millisecond)
		}
		if cr, ok := rects["close#3"]; ok {
			ccx := (cr.Min.X + cr.Max.X) / 2
			ccy := (cr.Min.Y+cr.Max.Y)/2 - win.PageScrollY()
			win.InjectPointer(input.PointerEvent{Kind: input.PointerMove, X: ccx, Y: ccy})
			time.Sleep(50 * time.Millisecond)
			win.InjectPointer(input.PointerEvent{Kind: input.PointerDown, X: ccx, Y: ccy, Button: 1, Buttons: 1})
			time.Sleep(50 * time.Millisecond)
			win.InjectPointer(input.PointerEvent{Kind: input.PointerUp, X: ccx, Y: ccy, Button: 1})
			time.Sleep(400 * time.Millisecond)
			fmt.Printf("after close#3: demoCloseCount=%d\n", demoCloseCount)
			// 重新 scroll 到 chk#4（审计 given行为）
			root2 := win.RootNode()
			r2 := kit.TrackedRects(root2)["chk#4"]
			win.ScrollToRect(kit.TrackedRects(win.RootNode())["tag#0"], 24) // 强制真滚动再回目标
			time.Sleep(150 * time.Millisecond)
			win.ScrollToRect(r2, 24)
			time.Sleep(200 * time.Millisecond)
			scrollY = win.PageScrollY()
			cx = (r2.Min.X + r2.Max.X) / 2
			cy = (r2.Min.Y+r2.Max.Y)/2 - scrollY
			fmt.Printf("re-scroll: scrollY=%.1f point=(%.1f,%.1f)\n", scrollY, cx, cy)
			fmt.Printf("post-close rects: chk#4=%+v tag#66(Twitter)=%+v\n", kit.TrackedRects(win.RootNode())["chk#4"], kit.TrackedRects(win.RootNode())["tag#66"])
			hit2 := win.RootNode().HitTest(rendering.Point{X: cx, Y: cy})
			name := ""
			if dn, ok := hit2.(interface{ DebugName() string }); ok {
				name = dn.DebugName()
			}
			fmt.Printf("post-close hitTest → %T name=%q\n", hit2, name)
		}
		before := demoCheckCount
		win.InjectPointer(input.PointerEvent{Kind: input.PointerMove, X: cx, Y: cy})
		time.Sleep(100 * time.Millisecond)
		win.InjectPointer(input.PointerEvent{Kind: input.PointerDown, X: cx, Y: cy, Button: 1, Buttons: 1})
		time.Sleep(100 * time.Millisecond)
		win.InjectPointer(input.PointerEvent{Kind: input.PointerUp, X: cx, Y: cy, Button: 1})
		time.Sleep(300 * time.Millisecond)
		// close 的 tag#3 应已注销（hidden→nil→TrackedRect  deregister）
		if _, ok := kit.TrackedRects(win.RootNode())["tag#3"]; ok {
			t.Errorf("close 后 tag#3 仍注册（hidden 注销链断）")
		}
		if demoCheckCount != before+1 || demoYes {
			t.Errorf("close重建后 checkable 点击失效: count %d→%d demoYes=%v（scroll/命中失同步回归）", before, demoCheckCount, demoYes)
		}
		app.Quit()
	}()
	if err := app.Run(); err != nil {
		t.Fatal(err)
	}
}
