//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

// Package audit is the case-driven audit executor (COMPONENT_DEV_MODE §9):
// declarative case files (spec.json 用例块) drive a Driver (real window or
// fake) through operations, evaluating structured v2 assertions between
// steps. The report carries per-case pass/fail/evidence and the exit code
// equals the case-failure count — heuristic fallbacks are marked warn, not
// fail, so flaky sweeps never block the gate.
package audit

import (
	"fmt"

	"github.com/energye/gpui/uitest/specprobe"
)

// CaseFile is the spec.json 用例块 (DEV_MODE §6.1).
type CaseFile struct {
	ID         string      `json:"id"`
	Structure  Structure   `json:"structure"`
	Sections   []Section   `json:"sections"`
	Exemptions []Exemption `json:"exemptions"`
}

// Structure is the L1 structural contract (每窗必备).
type Structure struct {
	Sections    []string `json:"sections"`               // 必须与页面 demo 卡标题同源
	APIRows     int      `json:"apiRows,omitempty"`      // API 表行数下限（与 spec 字段名一致）
	MinElements int      `json:"min_elements,omitempty"` // 可交互元素枚举下限
}

// Section groups cases under one demo card; Name must match the window's
// demo card title (same-source rule; stale = fail).
type Section struct {
	Name  string `json:"name"`
	Cases []Case `json:"cases"`
}

// Case is one audit case. Mode "real-window" marks cases whose semantics
// need a live frame pump (注入/滚动/真帧) — headless lane skips them
// explicitly (不假绿不误红).
type Case struct {
	Name  string `json:"name"`
	Mode  string `json:"mode,omitempty"`  // ""=any | "real-window"
	Theme string `json:"theme,omitempty"` // ""=any | dark|compact|dark-compact（主题车道门控）
	// Dir 门控：""=LTR 车道用例；"rtl"=RTL 车道用例（由 GPUI_AUDIT_DIR 选择车道）。
	Dir    string     `json:"dir,omitempty"`
	Given  *Given     `json:"given,omitempty"`
	Target *TargetRef `json:"target,omitempty"` // case 级 target（断言级可覆盖）
	When   []Op       `json:"when,omitempty"`
	Then   []Then     `json:"then"`
}

// Given is the optional precondition.
type Given struct {
	ScrollTo      string `json:"scrollTo,omitempty"`
	CloseOverlays bool   `json:"closeOverlays,omitempty"`
}

// TargetRef resolves an interaction/assertion anchor. Frac is a pointer so an
// explicit corner (0,0) stays distinct from unset (center) — C6 discipline.
type TargetRef struct {
	Anchor string      `json:"anchor,omitempty"`
	Index  int         `json:"index,omitempty"` // -1 = 最后一个
	Frac   *[2]float64 `json:"frac,omitempty"`
	Text   string      `json:"text,omitempty"` // 子串过滤（锚缺省时按文本定位）
}

// ToSpec returns the target itself (self-form; text 过滤由驱动按节点解析).
func (t *TargetRef) ToSpec() TargetRef {
	if t == nil {
		return TargetRef{}
	}
	return *t
}

// Op is one when[] operation (JSON one-field union, mirroring DEV_MODE §6.2).
type Op struct {
	Click         *TargetRef `json:"click,omitempty"`
	TypeText      string     `json:"typeText,omitempty"`
	Key           string     `json:"key,omitempty"`
	Wheel         *Wheel     `json:"wheel,omitempty"`
	Hover         *TargetRef `json:"hover,omitempty"`
	Drag          *DragRef   `json:"drag,omitempty"`
	MoveOut       bool       `json:"moveOut,omitempty"`
	WaitFor       string     `json:"waitFor,omitempty"` // frames:n | settled | ms:n
	CloseOverlays bool       `json:"closeOverlays,omitempty"`
	ScrollTo      string     `json:"scrollTo,omitempty"`
	// ScrollTop resets the page scroll to the top (executor-builtin between
	// cases: 前一例 scrollTo 残留会让后一例锚点被换算到画外 → 区域空).
	ScrollTop bool `json:"scrollTop,omitempty"`
}

// DragRef is one press-drag-release operation（from→to 帧间步进插值——
// Slider 拖动吸附等组合面控件的拖动断言通道）.
type DragRef struct {
	From TargetRef `json:"from"`
	To   TargetRef `json:"to"`
}

// Wheel is a scroll operation at a target (nil target = page-level container,
// 嵌套滚动规则: 默认作用于面积最大的滚动节点).
type Wheel struct {
	Dy     float64    `json:"dy"`
	Target *TargetRef `json:"target,omitempty"`
}

// Then is one then[] item: either a template reference or a concrete v2
// assertion (fields flattened for JSON).
type Then struct {
	specprobe.AssertionV2
	Template string            `json:"template,omitempty"`
	Params   map[string]string `json:"params,omitempty"`
}

// Exemption records a 基准语义下正确但无变化 behavior (最小且有理; 组件缺陷禁止入豁免).
type Exemption struct {
	Case   string `json:"case"`
	Reason string `json:"reason"`
}

// Validate pins the case-file invariants beyond JSON shape.
func (f *CaseFile) Validate() []string {
	var errs []string
	// 同源铁律: structure.sections must equal the demo card section names.
	if len(f.Structure.Sections) != len(f.Sections) {
		errs = append(errs, fmt.Sprintf("structure.sections %d != demo sections %d (stale case file)",
			len(f.Structure.Sections), len(f.Sections)))
	}
	for i, s := range f.Structure.Sections {
		if i < len(f.Sections) && f.Sections[i].Name != s {
			errs = append(errs, fmt.Sprintf("section[%d] %q != structure %q (stale)", i, f.Sections[i].Name, s))
		}
	}
	seen := map[string]bool{}
	for _, sec := range f.Sections {
		for _, c := range sec.Cases {
			if c.Name == "" {
				errs = append(errs, fmt.Sprintf("section %q: unnamed case", sec.Name))
			}
			if seen[c.Name] {
				errs = append(errs, fmt.Sprintf("duplicate case name %q", c.Name))
			}
			seen[c.Name] = true
			if len(c.Then) == 0 {
				errs = append(errs, fmt.Sprintf("case %q has no then[]", c.Name))
			}
		}
	}
	return errs
}

// Exempted reports whether a case name carries an exemption (its failures
// downgrade to warn: 基准语义豁免，不计入退出码).
func (f *CaseFile) Exempted(caseName string) (*Exemption, bool) {
	for i := range f.Exemptions {
		if f.Exemptions[i].Case == caseName {
			return &f.Exemptions[i], true
		}
	}
	return nil, false
}
