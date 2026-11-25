package kit

import (
	"testing"

	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/theme"
)

type cpSeen struct {
	loc, size, dir string
	disabled       bool
	variant        string
	theme          theme.Tokens
	seen           bool
}

type cpProbe struct{ out *cpSeen }

func (p cpProbe) Build(ctx BuildContext) Widget {
	sc := ctx.ScopeCtx()
	p.out.loc = string(ctx.Locale())
	p.out.size = string(ctx.Size())
	p.out.dir = string(ctx.Dir())
	p.out.disabled = ctx.Disabled()
	p.out.variant = string(sc.Variant)
	p.out.theme = ctx.Theme()
	p.out.seen = true
	return SizedBox(0, 0, nil)
}

func TestConfigProviderSubtreeAndNesting(t *testing.T) {
	base := scope.DefaultCtx()
	dark := theme.DarkTokens()
	disabled := true

	innerSeen := &cpSeen{}
	// Outer: theme + size + disabled + variant; Inner: locale + direction (layered).
	inner := ConfigProvider(ConfigProviderProps{
		Child:      cpProbe{out: innerSeen},
		Locale:     "en", LocaleSet: true,
		Direction: scope.DirRTL, DirectionSet: true,
	})
	outer := ConfigProvider(ConfigProviderProps{
		Child:             inner,
		Theme:             &dark,
		Size:              scope.SizeSmall, SizeSet: true,
		ComponentDisabled: &disabled,
		Variant:           scope.VariantFilled, VariantSet: true,
	})
	sibSeen := &cpSeen{}
	sibling := ConfigProvider(ConfigProviderProps{
		Child:  cpProbe{out: sibSeen},
		Locale: "ja", LocaleSet: true,
	})
	_ = newElementTree(base, Column(outer, sibling))

	if !innerSeen.seen || !sibSeen.seen {
		t.Fatal("probes not built")
	}
	// Layered: outer(theme/size/disabled/variant) + inner(locale/direction) both land.
	if innerSeen.loc != "en" || innerSeen.size != string(scope.SizeSmall) || innerSeen.dir != string(scope.DirRTL) {
		t.Fatalf("inner layered = loc%q size%q dir%q", innerSeen.loc, innerSeen.size, innerSeen.dir)
	}
	if !innerSeen.disabled || innerSeen.variant != string(scope.VariantFilled) {
		t.Fatalf("inner disabled=%v variant=%q", innerSeen.disabled, innerSeen.variant)
	}
	if innerSeen.theme.ColorPrimary != dark.ColorPrimary {
		t.Fatal("inner theme override not applied")
	}
	// Sibling: only its own locale; outer overrides must not leak.
	if sibSeen.loc != "ja" || sibSeen.size != string(base.Size) || sibSeen.dir != string(base.Dir) {
		t.Fatalf("sibling leaked = loc%q size%q dir%q", sibSeen.loc, sibSeen.size, sibSeen.dir)
	}
	if sibSeen.disabled || sibSeen.variant != string(base.Variant) {
		t.Fatalf("sibling disabled/variant leaked = %v/%q", sibSeen.disabled, sibSeen.variant)
	}
	if sibSeen.theme.ColorPrimary == dark.ColorPrimary {
		t.Fatal("dark theme leaked into sibling")
	}
}