package kit

import (
	"testing"

	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/theme"
)

type capturedScope struct {
	loc   string
	size  SizeType
	dir   Direction
	theme theme.Tokens
	seen  bool
}

type scopeProbeWidget struct{ cap *capturedScope }

func (w scopeProbeWidget) Build(ctx BuildContext) Widget {
	w.cap.loc = ctx.Locale()
	w.cap.size = ctx.Size()
	w.cap.dir = ctx.Dir()
	w.cap.theme = ctx.Theme()
	w.cap.seen = true
	return SizedBox(0, 0, nil)
}

// testScopeProvider mirrors ConfigProvider's override behavior for the test.
type testScopeProvider struct {
	child Widget
	loc   string
	size  SizeType
	dir   Direction
	theme *theme.Tokens
}

func (p testScopeProvider) Build(ctx BuildContext) Widget { return p.child }

func (p testScopeProvider) ProvideScope(parent scope.Ctx) scope.Ctx {
	if p.loc != "" {
		parent.Locale = p.loc
	}
	if p.size != "" {
		parent.Size = p.size
	}
	if p.dir != "" {
		parent.Dir = p.dir
	}
	if p.theme != nil {
		parent.Theme = *p.theme
	}
	return parent
}

func TestScopeProviderSubtreeOverride(t *testing.T) {
	base := scope.DefaultCtx()
	dark := theme.DarkTokens()

	inCap := &capturedScope{}
	outCap := &capturedScope{}
	inner := testScopeProvider{
		loc: "en", size: scope.SizeSmall, dir: scope.DirRTL, theme: &dark,
		child: scopeProbeWidget{cap: inCap},
	}
	outer := testScopeProvider{loc: "ja", child: scopeProbeWidget{cap: outCap}}
	root := Column(inner, outer)
	_ = newElementTree(base, root)

	if !inCap.seen || !outCap.seen {
		t.Fatalf("probes not built: in=%v out=%v", inCap.seen, outCap.seen)
	}
	if inCap.loc != "en" || inCap.size != scope.SizeSmall || inCap.dir != scope.DirRTL {
		t.Fatalf("inner scope = %q/%v/%v", inCap.loc, inCap.size, inCap.dir)
	}
	if inCap.theme.ColorPrimary != dark.ColorPrimary {
		t.Fatalf("theme override not applied")
	}
	// Sibling provider must not leak into the other branch.
	if outCap.loc != "ja" {
		t.Fatalf("outer loc = %q", outCap.loc)
	}
	if outCap.size != base.Size {
		t.Fatalf("outer size leaked = %v want base %v", outCap.size, base.Size)
	}
	if outCap.theme.ColorPrimary == dark.ColorPrimary {
		t.Fatalf("dark theme leaked into sibling")
	}
}