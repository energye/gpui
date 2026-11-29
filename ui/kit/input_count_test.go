package kit

import (
	"fmt"
	"strings"
	"testing"
)

func TestInputCountStrategyFormatterExceed(t *testing.T) {
	// default: count runes; no max → bare count.
	p := DefaultInputProps()
	p.ShowCount = true
	if got := inputCountText(p, "abc"); got != "3" {
		t.Fatalf("count = %q want 3", got)
	}
	// MaxLength ceiling → "count / max".
	p.MaxLength = 5
	if got := inputCountText(p, "abc"); got != "3 / 5" {
		t.Fatalf("count = %q want 3 / 5", got)
	}
	if inputCountExceeded(p, "abcdef") != true {
		t.Fatalf("exceed should be true (6>5)")
	}
	if inputCountExceeded(p, "ab") != false {
		t.Fatalf("exceed should be false (2<=5)")
	}

	// custom strategy: count by whitespace-separated words.
	p2 := DefaultInputProps()
	p2.Count = &InputCountConfig{Max: 3, Strategy: func(v string) int { return len(strings.Fields(v)) }}
	if got := inputCountText(p2, "a b c d"); got != "4 / 3" {
		t.Fatalf("word count = %q want 4 / 3", got)
	}
	if !inputCountExceeded(p2, "a b c d") {
		t.Fatalf("word count 4>3 should exceed")
	}

	// custom formatter.
	p3 := DefaultInputProps()
	p3.Count = &InputCountConfig{Max: 10, Formatter: func(n, m int) string { return fmt.Sprintf("%d/%d", n, m) }}
	if got := inputCountText(p3, "ab"); got != "2/10" {
		t.Fatalf("formatted count = %q want 2/10", got)
	}
}
