//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package audit

// Template library (DEV_MODE §6.4): a template expands one then[] item into a
// step sequence with operations and assertions interleaved. Templates are
// parameterized by anchors and token/hex colors (色期望优先 token 引用, V 纪律).

import (
	"fmt"

	"github.com/energye/gpui/uitest/specprobe"
)

// step is one linearized execution unit: an operation or an assertion.
type step struct {
	op        *Op
	assertion *specprobe.AssertionV2
	label     string // human label for the report line
}

// TemplateRef names a template with its parameters (from Then.Template/Params).
type TemplateRef struct {
	Name   string
	Params map[string]string
	Target *TargetRef // case 级 target 兜底
}

func param(p map[string]string, key, def string) string {
	if v, ok := p[key]; ok && v != "" {
		return v
	}
	return def
}

// expandTemplate expands one template into steps. Supported:
//
//	toggle          切换往返+指示物色互换 {target, indicator, color_on, color_off}
//	overlay-dismiss 出现→Esc→归零 {band}
//	disabled-no-op  禁用四重零变化(简化: 区域+全帧 colorDelta 双判据) {target}
//	select-open-close 开→Esc→归零→重开 {open, band} — 重开覆盖句柄复位(C5)
func expandTemplate(ref TemplateRef) ([]step, error) {
	switch ref.Name {
	case "toggle":
		return expandToggle(ref)
	case "overlay-dismiss":
		return expandOverlayDismiss(ref)
	case "disabled-no-op":
		return expandDisabledNoOp(ref)
	case "select-open-close":
		return expandSelectOpenClose(ref)
	case "scroll-roundtrip":
		return expandScrollRoundtrip(ref)
	case "overlay-countdown":
		return expandOverlayCountdown(ref)
	}
	return nil, fmt.Errorf("unknown template %q", ref.Name)
}

func expandToggle(ref TemplateRef) ([]step, error) {
	indicator := param(ref.Params, "indicator", "")
	colorOn := param(ref.Params, "color_on", "")
	colorOff := param(ref.Params, "color_off", "")
	if indicator == "" || colorOn == "" || colorOff == "" {
		return nil, fmt.Errorf("toggle needs {indicator,color_on,color_off}")
	}
	target := ref.Target
	if target == nil {
		target = &TargetRef{Anchor: param(ref.Params, "target", "")}
	}
	if target.Anchor == "" {
		return nil, fmt.Errorf("toggle needs a target anchor")
	}
	ratio := 0.5
	return []step{
		{op: &Op{Click: cloneTarget(target)}, label: "toggle: click"},
		{assertion: &specprobe.AssertionV2{Kind: "colorRatio", Anchor: indicator, Color: colorOn, Tolerance: 8, MinRatio: &ratio}, label: "toggle: on 色互换"},
		{op: &Op{Click: cloneTarget(target)}, label: "toggle: click back"},
		{assertion: &specprobe.AssertionV2{Kind: "colorRatio", Anchor: indicator, Color: colorOff, Tolerance: 8, MinRatio: &ratio}, label: "toggle: off 色互换"},
	}, nil
}

func expandOverlayDismiss(ref TemplateRef) ([]step, error) {
	band := param(ref.Params, "band", "popup")
	one, zero := 1, 0
	return []step{
		{assertion: &specprobe.AssertionV2{Kind: "overlay", Band: band, Count: &one}, label: "overlay-dismiss: 出现"},
		{op: &Op{Key: "Escape"}, label: "overlay-dismiss: Esc"},
		{assertion: &specprobe.AssertionV2{Kind: "overlay", Band: band, Count: &zero}, label: "overlay-dismiss: 归零"},
	}, nil
}

func expandDisabledNoOp(ref TemplateRef) ([]step, error) {
	target := ref.Target
	if target == nil {
		target = &TargetRef{Anchor: param(ref.Params, "target", "")}
	}
	if target.Anchor == "" {
		return nil, fmt.Errorf("disabled-no-op needs a target anchor")
	}
	max := 0.0
	return []step{
		{op: &Op{Click: cloneTarget(target)}, label: "disabled-no-op: click"},
		{op: &Op{WaitFor: "settled"}, label: "disabled-no-op: settle"},
		{assertion: &specprobe.AssertionV2{Kind: "colorDelta", Anchor: target.Anchor, MaxDelta: &max}, label: "disabled-no-op: 区域零变化"},
	}, nil
}

func expandSelectOpenClose(ref TemplateRef) ([]step, error) {
	open := param(ref.Params, "open", "")
	band := param(ref.Params, "band", "popup")
	if open == "" {
		return nil, fmt.Errorf("select-open-close needs {open}")
	}
	one, zero := 1, 0
	return []step{
		{op: &Op{Click: &TargetRef{Anchor: open}}, label: "select-open-close: 开"},
		{assertion: &specprobe.AssertionV2{Kind: "overlay", Band: band, Count: &one}, label: "select-open-close: 浮层出现"},
		{op: &Op{Key: "Escape"}, label: "select-open-close: Esc"},
		{assertion: &specprobe.AssertionV2{Kind: "overlay", Band: band, Count: &zero}, label: "select-open-close: 归零"},
		{op: &Op{Click: &TargetRef{Anchor: open}}, label: "select-open-close: 重开(句柄复位)"},
		{assertion: &specprobe.AssertionV2{Kind: "overlay", Band: band, Count: &one}, label: "select-open-close: 重开出现"},
	}, nil
}

// expandScrollRoundtrip: 下滚(偏移真实变化,过程断言)→上滚回顶归零(clamp 正确)
// — 滚轮注入的效果可观测验证: 注入失败/未送达时过程断言即红。
func expandScrollRoundtrip(ref TemplateRef) ([]step, error) {
	down := param(ref.Params, "dy_down", "120")
	up := param(ref.Params, "dy_up", "-100000") // 超大负步→回顶钳位,确定归零
	min := param(ref.Params, "min", "1")
	minI := 0
	fmt.Sscanf(min, "%d", &minI)
	return []step{
		{op: &Op{Wheel: &Wheel{Dy: parseFloat(down)}}, label: "scroll-roundtrip: 下滚注入"},
		{op: &Op{WaitFor: "frames:5"}, label: "scroll-roundtrip: settle"},
		{assertion: &specprobe.AssertionV2{Kind: "scroll", Min: minI}, label: "scroll-roundtrip: 偏移真实变化(注入送达证据)"},
		{assertion: &specprobe.AssertionV2{Kind: "colorDelta", MinDelta: minDeltaPtr(0.5)}, label: "scroll-roundtrip: 画面真实位移(全帧像素判定——渲染洞在此暴露)"},
		{op: &Op{Wheel: &Wheel{Dy: parseFloat(up)}}, label: "scroll-roundtrip: 上滚注入"},
		{op: &Op{WaitFor: "frames:5"}, label: "scroll-roundtrip: settle"},
		{assertion: &specprobe.AssertionV2{Kind: "scroll", Count: intPtr(0)}, label: "scroll-roundtrip: 回顶归零(clamp)"},
	}, nil
}

func minDeltaPtr(v float64) *float64 { return &v }

// expandOverlayCountdown: 浮层计数初始=N(出现证据)→等待 ms→归零（自动关闭
// 末端证据；duration/定时器未接线时第二步必红）。
func expandOverlayCountdown(ref TemplateRef) ([]step, error) {
	band := param(ref.Params, "band", "popup")
	ms := param(ref.Params, "ms", "300")
	count := 1
	fmt.Sscanf(param(ref.Params, "count", "1"), "%d", &count)
	zero := 0
	return []step{
		{assertion: &specprobe.AssertionV2{Kind: "overlay", Band: band, Count: &count}, label: "overlay-countdown: 出现"},
		{op: &Op{WaitFor: "ms:" + ms}, label: "overlay-countdown: 等待自动关闭"},
		{assertion: &specprobe.AssertionV2{Kind: "overlay", Band: band, Count: &zero}, label: "overlay-countdown: 归零"},
	}, nil
}

func parseFloat(s string) float64 {
	var v float64
	fmt.Sscanf(s, "%f", &v)
	return v
}

func intPtr(v int) *int { return &v }

func cloneTarget(t *TargetRef) *TargetRef {
	c := *t
	return &c
}

// linearize turns a case into an ordered step sequence: given/when ops, then
// items with templates expanded in place (template steps splice ops and
// assertions in execution order).
func linearize(c Case) ([]step, error) {
	var steps []step
	if c.Given != nil {
		if c.Given.CloseOverlays {
			steps = append(steps, step{op: &Op{CloseOverlays: true}, label: "given: closeOverlays"})
		}
		if c.Given.ScrollTo != "" {
			steps = append(steps, step{op: &Op{ScrollTo: c.Given.ScrollTo}, label: "given: scrollTo"})
		}
	}
	for i := range c.When {
		op := c.When[i]
		steps = append(steps, step{op: &op, label: "when"})
	}
	for i := range c.Then {
		th := c.Then[i]
		if th.Template == "" {
			a := th.AssertionV2
			steps = append(steps, step{assertion: &a, label: a.Kind})
			continue
		}
		ref := TemplateRef{Name: th.Template, Params: th.Params, Target: c.Target}
		sub, err := expandTemplate(ref)
		if err != nil {
			return nil, fmt.Errorf("case %q template %q: %w", c.Name, th.Template, err)
		}
		steps = append(steps, sub...)
	}
	return steps, nil
}
