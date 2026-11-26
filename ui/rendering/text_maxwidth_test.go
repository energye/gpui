package rendering_test

import (
	"testing"

	"github.com/energye/gpui/ui/rendering"
)

// TestMeasureSize_MaxWidthShrinkToFit 锁死 CSS/Flutter max-width 语义：短文本
// 配 Ellipsis/MaxLines 时盒子收缩到内容宽（不得撑满 cap）；超长/换行/截断才
// 填满 cap。Form label 冒号被挤入控件列即此回归。
func TestMeasureSize_MaxWidthShrinkToFit(t *testing.T) {
	lay := func(text string, maxW float64, maxLines int, ellipsis bool) float64 {
		rt := rendering.NewRenderText(text)
		rt.FontSize = 14
		rt.SetMaxWidth(maxW)
		if maxLines > 0 {
			rt.SetMaxLines(maxLines)
		}
		if ellipsis {
			rt.SetOverflow(rendering.TextOverflowEllipsis)
		}
		return rt.Layout(rendering.Constraints{MaxWidth: 1000, MaxHeight: 1000}).Width
	}

	const cap = 120.0
	shortNoEllipsis := lay("Top coders", cap, 0, false)
	shortEllipsis := lay("Top coders", cap, 1, true)
	if shortEllipsis != shortNoEllipsis {
		t.Fatalf("短文本 + Ellipsis/MaxLines 宽度应等于自然宽：got %v want %v", shortEllipsis, shortNoEllipsis)
	}
	if shortEllipsis >= cap {
		t.Fatalf("短文本不得撑满 cap：got %v cap %v", shortEllipsis, cap)
	}

	long := lay("A very long label that definitely exceeds the width cap", cap, 1, true)
	if long != cap {
		t.Fatalf("超长截断文本应填满 cap：got %v want %v", long, cap)
	}

	wrapped := lay("wrap this text across several lines please", cap, 0, false)
	if wrapped != cap {
		t.Fatalf("换行多行文本应填满 cap：got %v want %v", wrapped, cap)
	}
}