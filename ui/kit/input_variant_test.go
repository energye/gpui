package kit

import "testing"

func TestInputVariantResolve(t *testing.T) {
	seed := DefaultScopeCtx().Theme
	base := DefaultInputProps()

	p := base
	p.Variant = InputVariantBorderless
	p.VariantSet = true
	if r := ResolveInput(seed, p); r.Bg.A != 0 {
		t.Fatalf("borderless bg alpha = %v want 0", r.Bg.A)
	}

	p = base
	p.Variant = InputVariantUnderlined
	p.VariantSet = true
	r := ResolveInput(seed, p)
	if r.Bg.A != 0 || r.Radius != 0 || r.PadBlock != 5 {
		t.Fatalf("underlined bg/radius/pad = %v/%v/%v want 0/0/5", r.Bg.A, r.Radius, r.PadBlock)
	}

	if got := iconPaintTheme("CloseCircleFilled"); got != "filled" {
		t.Fatalf("CloseCircleFilled theme = %q", got)
	}
	if got := iconPaintTheme("EyeOutlined"); got != "outlined" {
		t.Fatalf("EyeOutlined theme = %q", got)
	}
}

func TestOTPFormat(t *testing.T) {
	if got := otpFormat(InputOTPProps{}, "ab"); got != "ab" {
		t.Fatalf("identity formatter = %q", got)
	}
	if got := otpFormat(InputOTPProps{Formatter: func(s string) string { return "X" + s }}, "ab"); got != "Xab" {
		t.Fatalf("custom formatter = %q", got)
	}
}
