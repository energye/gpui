//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

import (
	"testing"

	"github.com/energye/gpui/ui/theme"
)

func TestScreensOfBreakpoints(t *testing.T) {
	small := ScreensOf(500)
	if !small["xs"] || small["sm"] || small["md"] {
		t.Fatalf("width 500 screens = %v, want xs only", small)
	}
	large := ScreensOf(1000)
	if large["xs"] || !large["sm"] || !large["md"] || !large["lg"] || large["xl"] {
		t.Fatalf("width 1000 screens = %v, want sm+md+lg", large)
	}
	if got := BreakpointOf(1000); got != BreakpointLG {
		t.Fatalf("BreakpointOf(1000) = %q, want lg", got)
	}
	if got := BreakpointOf(0); got != BreakpointXS {
		t.Fatalf("BreakpointOf(0) = %q, want xs", got)
	}
}

func TestMatchScreenLargestWins(t *testing.T) {
	sizes := ScreenSizeMap{"xs": 24, "sm": 32, "md": 40}
	if v, ok := MatchScreen(ScreensOf(500), sizes); !ok || v != 24 {
		t.Fatalf("500 match = %v/%v, want 24", v, ok)
	}
	if v, ok := MatchScreen(ScreensOf(800), sizes); !ok || v != 40 {
		t.Fatalf("800 match = %v/%v, want 40", v, ok)
	}
	// largest active breakpoint without its own entry falls to the next active.
	if v, ok := MatchScreen(ScreensOf(800), ScreenSizeMap{"sm": 32}); !ok || v != 32 {
		t.Fatalf("fallback match = %v/%v, want 32", v, ok)
	}
	if _, ok := MatchScreen(nil, sizes); ok {
		t.Fatal("nil screens must not match")
	}
}

func TestBreakpointBelow(t *testing.T) {
	if !BreakpointBelow(500, BreakpointSM) || BreakpointBelow(576, BreakpointSM) {
		t.Fatal("sm boundary must be 576")
	}
	if !BreakpointBelow(500, BreakpointXS) || BreakpointBelow(600, BreakpointXS) {
		t.Fatal("xs boundary must be 575")
	}
}

func TestAvatarSizeMapResponsive(t *testing.T) {
	seed := theme.DefaultTokens()
	p := AvatarProps{SizeMap: ScreenSizeMap{"xs": 24, "md": 40}, Screens: ScreensOf(800)}
	r := ResolveAvatar(seed, p)
	if r.Size != 40 || r.IconSize != 20 || r.FontSize != 20 {
		t.Fatalf("avatar = size %.0f icon %.0f font %.0f, want 40/20/20", r.Size, r.IconSize, r.FontSize)
	}
	p.Screens = ScreensOf(500)
	if r = ResolveAvatar(seed, p); r.Size != 24 {
		t.Fatalf("narrow avatar size = %.0f, want 24", r.Size)
	}
	// explicit numeric wins over the responsive map.
	p.SizeNum = 64
	if r = ResolveAvatar(seed, p); r.Size != 64 {
		t.Fatalf("SizeNum must win, got %.0f", r.Size)
	}
}

func TestDescriptionsColumnResponsive(t *testing.T) {
	p := DescriptionsProps{ColumnMap: map[string]int{"xs": 1, "lg": 4}, Screens: ScreensOf(1000)}
	if got := DescriptionsColumn(p); got != 4 {
		t.Fatalf("wide column = %d, want 4", got)
	}
	p.Screens = ScreensOf(500)
	if got := DescriptionsColumn(p); got != 1 {
		t.Fatalf("narrow column = %d, want 1", got)
	}
	// official default map applies when the custom map has no active entry.
	p.ColumnMap = nil
	if got := DescriptionsColumn(p); got != 1 {
		t.Fatalf("default xs column = %d, want 1", got)
	}
	p.Screens = ScreensOf(800)
	if got := DescriptionsColumn(p); got != 3 {
		t.Fatalf("default md column = %d, want 3", got)
	}
	p.Column = 5
	if got := DescriptionsColumn(p); got != 5 {
		t.Fatalf("explicit column = %d, want 5", got)
	}
}

func TestPaginationResponsiveSize(t *testing.T) {
	p := PaginationProps{Responsive: true, Screens: ScreensOf(500)}
	if got := PaginationSize(p); got != "small" {
		t.Fatalf("narrow responsive size = %q, want small", got)
	}
	p.Screens = ScreensOf(1000)
	if got := PaginationSize(p); got != "medium" {
		t.Fatalf("wide responsive size = %q, want medium", got)
	}
	p.Screens = ScreensOf(500)
	p.Size, p.SizeSet = "large", true
	if got := PaginationSize(p); got != "large" {
		t.Fatalf("explicit large must win, got %q", got)
	}
}

func TestSiderBreakpointCollapsed(t *testing.T) {
	p := SiderProps{Breakpoint: "md", Screens: ScreensOf(700)}
	if !SiderBreakpointCollapsed(p) {
		t.Fatal("700 < md must collapse")
	}
	p.Screens = ScreensOf(800)
	if SiderBreakpointCollapsed(p) {
		t.Fatal("800 >= md must not collapse")
	}
	p.Breakpoint = "xs"
	p.Screens = ScreensOf(500)
	if !SiderBreakpointCollapsed(p) {
		t.Fatal("500 < sm means xs active must collapse")
	}
	p.Screens = ScreensOf(800)
	if SiderBreakpointCollapsed(p) {
		t.Fatal("xs should not collapse at 800")
	}
	p.Breakpoint = "nope"
	if SiderBreakpointCollapsed(p) {
		t.Fatal("unknown breakpoint must not collapse")
	}
}

func TestSiderOnBreakpointCallback(t *testing.T) {
	calls := 0
	p := SiderProps{Breakpoint: "md", Screens: ScreensOf(700), OnBreakpoint: func(broken bool) { calls++ }}
	in := BuildSider(DefaultScopeCtx(), p)
	if calls != 1 || !in.Collapsed() {
		t.Fatalf("initial onBreakpoint calls=%d collapsed=%v, want 1/true", calls, in.Collapsed())
	}
	in.Update(DefaultScopeCtx(), p, nil)
	if calls != 1 {
		t.Fatalf("same breakpoint must not re-fire, calls=%d", calls)
	}
	p.Screens = ScreensOf(800)
	in.Update(DefaultScopeCtx(), p, nil)
	if calls != 2 || in.Collapsed() {
		t.Fatalf("crossing calls=%d collapsed=%v, want 2/false", calls, in.Collapsed())
	}
}

// screenProbe records the ScreenMap the component read during Build.
type screenProbe struct {
	got    *ScreenMap
	builds *int
}

func (p screenProbe) Build(ctx BuildContext) Widget {
	*p.got = screensFor(ctx, nil)
	*p.builds++
	return boxWidget{1, 1}
}

// TestWindowResizeRebuildsOnBreakpointCrossing pins the observer dispatch
// equivalent: resize rebuilds the tree only when the breakpoint crosses, not
// on every pixel change.
func TestWindowResizeRebuildsOnBreakpointCrossing(t *testing.T) {
	app := NewApp(testAppConfig())
	defer app.Close()
	var got ScreenMap
	builds := 0
	win, err := app.NewWindow(WindowOptions{Title: "A", Width: 1200, Height: 800}, screenProbe{got: &got, builds: &builds})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	if got == nil || !got["xl"] {
		t.Fatalf("initial screens = %v, want xl", got)
	}
	base := builds
	win.handleResize(700, 800)
	if builds == base {
		t.Fatal("breakpoint crossing must rebuild the tree")
	}
	if !got["sm"] || got["md"] {
		t.Fatalf("screens after 700 = %v, want sm only", got)
	}
	base = builds
	win.handleResize(710, 800)
	if builds != base {
		t.Fatalf("same breakpoint must not rebuild, builds %d -> %d", base, builds)
	}
}
