//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package rendering

// 行盒语义数值断言(2026-11-21 行高语义切换的回归守卫):
//   - 显式乘数: 行高 = fontSize × multiplier(CSS 无单位 line-height 语义,
//     乘字号而非字体自身行高——旧实现 native×mult 双重计入字体自带行距,
//     墨迹在行盒内整体偏上 ~8.7px@16pt/1.5714,divider 骑线场景暴露);
//   - 未设(<=0): 字体原生行高(CSS normal / Flutter null height),
//     无 face 退 fs×1.25 估计。
// 墨迹居中的像素级断言在组件真窗扫描线层(divider spec),此处锁数值契约。

import (
	"os"
	"testing"

	"github.com/energye/gpui/render/text"
)

func lineMetricsDejaVuFace(t *testing.T) text.Face {
	t.Helper()
	b, err := os.ReadFile("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
	if err != nil {
		t.Skipf("need DejaVuSans system font: %v", err)
	}
	src, err := text.NewFontSource(b)
	if err != nil {
		t.Fatalf("open DejaVu: %v", err)
	}
	t.Cleanup(func() { _ = src.Close() })
	return src.Face(16)
}

func TestLineHeightExplicitMultiplier_CSSFontSize(t *testing.T) {
	// 14pt × 1.5714285714285714(antd lineHeight token) = 22.0(逐位)
	got := lineHeightFor(nil, 14, 1.5714285714285714)
	if got != 14*1.5714285714285714 {
		t.Fatalf("显式乘数行高=%.20f, want fontSize×mult=%.20f(旧 native×mult=%.4f)",
			got, 14*1.5714285714285714, 16.8*1.5714285714285714)
	}
}

func TestLineHeightUnset_NativeWithFace(t *testing.T) {
	face := lineMetricsDejaVuFace(t)
	want := face.Metrics().LineHeight()
	if want <= 0 {
		t.Fatalf("face native line height <= 0: %v", want)
	}
	if got := lineHeightFor(face, 16, 0); got != want {
		t.Fatalf("未设乘数行高=%.4f, want 字体原生=%.4f", got, want)
	}
}

func TestLineHeightUnset_EstimateWithoutFace(t *testing.T) {
	if got := lineHeightFor(nil, 14, 0); got != 14*1.25 {
		t.Fatalf("无 face 未设乘数行高=%.4f, want fs×1.25=17.5", got)
	}
}

func TestRenderTextLineHeightFollowsSemantics(t *testing.T) {
	face := lineMetricsDejaVuFace(t)
	rt := NewRenderText("hello")
	rt.SetFace(face)
	rt.SetFontSize(16)
	// 未设: 原生
	if rt.LineHeight() != face.Metrics().LineHeight() {
		t.Fatalf("未设 LineHeight=%.4f, want native=%.4f", rt.LineHeight(), face.Metrics().LineHeight())
	}
	// 显式 1.5714: fs×mult,不是 native×mult(回归守卫: 旧 native×1.5714≈30.17)
	rt.LineSpacing = 1.5714285714285714
	want := 16 * 1.5714285714285714
	if rt.LineHeight() != want {
		t.Fatalf("显式乘数 LineHeight=%.4f, want fs×mult=%.4f(旧 native×mult=%.4f)",
			rt.LineHeight(), want, face.Metrics().LineHeight()*1.5714285714285714)
	}
	// 与布局行高同源
	rt.MaxWidth = 0
	lay := rt.TextLayout()
	if lay == nil || lay.LineCount() != 1 {
		t.Fatalf("layout nil or lines=%d", lay.LineCount())
	}
	if lh := lay.LineHeight(0); lh != want {
		t.Fatalf("layout 行高=%.4f, want 与 lineHeightLogical 同源=%.4f", lh, want)
	}
}

func TestNewRenderTextDefaultSpacingUnset(t *testing.T) {
	rt := NewRenderText("x")
	if rt.LineSpacing != 0 {
		t.Fatalf("默认 LineSpacing=%v, want 0(CSS normal=字体原生)", rt.LineSpacing)
	}
}
