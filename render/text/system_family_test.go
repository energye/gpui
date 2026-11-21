//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package text

// 系统字体链装族集成黄金值(2026-11-21 字重链修复的回归守卫):
// loadFaceFromCandidates 收集同族字重档 → FontFamily.pick(CSS 匹配) →
// DeriveFace(w) 选择真切,而非 500≡400 no-op / ≥600 合成加粗。
// 系统字体缺失时按纪律 t.Skipf(不静默假绿);测试数据=系统字体,不入 testdata。

import (
	"os"
	"testing"
)

func requireSystemFont(t *testing.T, paths ...string) {
	t.Helper()
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return
		}
	}
	t.Skipf("system font missing: %v", paths)
}

func TestLoadMultiFace_WeightSelectsRealCuts(t *testing.T) {
	requireSystemFont(t,
		"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
		"/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf")
	requireSystemFont(t,
		"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc")

	face, desc, err := LoadMultiFace(16)
	if err != nil || face == nil {
		t.Fatalf("LoadMultiFace: %v", err)
	}
	t.Logf("chain: %s", desc)

	// 700 → DejaVu 真切 Bold(合成加粗禁令: Embolden 必须为 false;
	// 旧实现静态字体 700 走 outline embolden)
	bold := DeriveFace(face, 16, 700)
	if bold == nil {
		t.Fatal("nil bold face")
	}
	if bold.Embolden() {
		t.Fatalf("w=700 应选中真切 Bold,仍走合成加粗(装族未生效)")
	}
	var adv400, adv700 float64
	for g := range DeriveFace(face, 16, 400).Glyphs("Test") {
		adv400 += g.Advance
	}
	for g := range bold.Glyphs("Test") {
		adv700 += g.Advance
	}
	if adv400 == adv700 {
		t.Fatalf("w=700 advance 与 400 相同(%.4f): Bold 真切未生效", adv400)
	}

	// 500 → CJK 组件 Noto Sans CJK 真切 Medium(若系统装有 Medium ttc);
	// Latin 组件(DejaVu 无 Medium)按 CSS 匹配回 400——两行为都断言。
	medium := DeriveFace(face, 16, 500)
	if medium == nil {
		t.Fatal("nil medium face")
	}
	if medium.Embolden() {
		t.Fatalf("w=500 不应合成加粗(grade<600)")
	}
	if _, err := os.Stat("/usr/share/fonts/opentype/noto/NotoSansCJK-Medium.ttc"); err == nil {
		// CJK 汉字全角等宽,advance 不随字重变——真切判定用组件
		// Source 的 OS/2 WeightClass(Medium ttc=500),不是 advance。
		mf, ok := medium.(*MultiFace)
		if !ok {
			t.Fatalf("w=500 应仍为 MultiFace, got %T", medium)
		}
		found := false
		for _, comp := range mf.faces {
			if comp == nil || !comp.HasGlyph('测') {
				continue
			}
			found = true
			src := comp.Source()
			if src == nil || src.WeightClass() != 500 {
				wc := 0
				if src != nil {
					wc = int(src.WeightClass())
				}
				t.Fatalf("CJK 组件 w=500 应选中 Medium 真切(weightClass=500), got %d", wc)
			}
		}
		if !found {
			t.Fatal("MultiFace 无 CJK 组件")
		}
	} else {
		t.Log("system has no NotoSansCJK-Medium.ttc; 500 falls to 400 per CSS matching (asserted by embolden=false)")
	}
}

func TestLoadFontFamily_SystemCutsAssembly(t *testing.T) {
	requireSystemFont(t,
		"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
		"/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf")
	face, fam, desc, err := LoadFontFamily(16,
		FontRef{Path: "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"},
		FontRef{Path: "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"},
	)
	if err != nil || fam == nil {
		t.Fatalf("LoadFontFamily: %v", err)
	}
	if got := len(fam.Sources()); got != 2 {
		t.Fatalf("family cuts=%d, want 2 (desc=%s)", got, desc)
	}
	picked := fam.pick(700)
	if picked == nil || picked.WeightClass() != 700 {
		t.Fatalf("pick(700)=%v, want Bold cut", picked)
	}
	_ = face
}
