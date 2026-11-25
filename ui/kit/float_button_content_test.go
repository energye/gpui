package kit

import "testing"

func TestFloatButtonResolve(t *testing.T) {
	seed := DefaultScopeCtx().Theme
	r := ResolveFloatButton(seed, DefaultFloatButtonProps())
	if r.Size != 40 || r.IconSize != 18 || r.BorderWidth != 1 || r.BorderColor.A == 0 || r.ContentLineHeight != 14 {
		t.Fatalf("default resolve = size %v icon %v border %v/%v line %v", r.Size, r.IconSize, r.BorderWidth, r.BorderColor.A, r.ContentLineHeight)
	}
	p := DefaultFloatButtonProps()
	p.Content = "HELP INFO"
	if got := ResolveFloatButton(seed, p).IconSize; got != 14 {
		t.Fatalf("content icon size = %v want 14", got)
	}
	p.Type = FloatButtonTypePrimary
	if a := ResolveFloatButton(seed, p).BorderColor.A; a != 0 {
		t.Fatalf("primary border alpha = %v want 0", a)
	}
}

func TestFloatButtonContentHeight(t *testing.T) {
	ctx := DefaultScopeCtx()
	height := func(icon, content string) float64 {
		p := DefaultFloatButtonProps()
		p.Shape = FloatButtonShapeSquare
		p.Icon = icon
		p.Content = content
		_, h := BuildFloatButton(ctx, p).Size()
		return h
	}
	cases := []struct {
		icon, content string
		want          float64
	}{
		{"FileTextOutlined", "HELP INFO", 54},
		{"", "HELP INFO", 40},
		{"FileTextOutlined", "HELP", 40},
	}
	for _, c := range cases {
		if got := height(c.icon, c.content); got != c.want {
			t.Errorf("height(icon=%q content=%q) = %v want %v", c.icon, c.content, got, c.want)
		}
	}
}
