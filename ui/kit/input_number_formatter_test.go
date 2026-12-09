package kit

import (
	"strconv"
	"testing"

	"github.com/energye/gpui/ui/theme"
)

// 官方 bordered 弃用别名：显式 false → borderless（显式 variant 优先）。
func TestInputNumberBorderedAlias(t *testing.T) {
	p := DefaultInputNumberProps()
	p.Bordered = false
	p.BorderedSet = true
	r := ResolveInputNumber(theme.DefaultTokens(), p)
	if r.InputResolved.Bg.A != 0 {
		t.Fatalf("bordered=false bg alpha = %v want 0", r.InputResolved.Bg.A)
	}
	if got := InputResolveVariant(InputProps{Bordered: false, BorderedSet: true}); got != InputVariantBorderless {
		t.Fatalf("bordered=false variant = %v want borderless", got)
	}
	// 显式 variant 优先于 bordered 别名。
	p.Variant = InputVariantFilled
	p.VariantSet = true
	if got := InputResolveVariant(InputProps{Variant: p.Variant, VariantSet: true, Bordered: false, BorderedSet: true}); got != InputVariantFilled {
		t.Fatalf("explicit variant = %v want filled", got)
	}
}

// 官方 formatter(value, {userTyping,input})：两个 info 字段必须到达 formatter。
func TestInputNumberFormatterInfo(t *testing.T) {
	p := DefaultInputNumberProps()
	p.Formatter = func(v float64, info InputNumberFormatterInfo) string {
		if info.UserTyping {
			return "T:" + info.Input
		}
		return "F:" + strconv.Itoa(int(v))
	}
	if got := FormatInputNumberInfo(p, 12, InputNumberFormatterInfo{UserTyping: true, Input: "12."}); got != "T:12." {
		t.Fatalf("typing formatter = %q want T:12.", got)
	}
	if got := FormatInputNumberInfo(p, 12, InputNumberFormatterInfo{}); got != "F:12" {
		t.Fatalf("idle formatter = %q want F:12", got)
	}
	if got := FormatInputNumber(p, 12); got != "F:12" {
		t.Fatalf("default info formatter = %q want F:12", got)
	}
}
