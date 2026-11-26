//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package audit

// lint.go — 视觉不变式报告类型（扫描实现见 uitest.ScanVisual）。
// lint 与用例断言平行：用例查"已知点"，lint 查"任何窗口都必须成立的法则"，
// 发现的问题按 Kind 分类，供正确性台账（docs/antd/CORRECTNESS_GATES.md）消费。

// LintFinding is one violated window-level invariant.
type LintFinding struct {
	Kind string `json:"kind"` // text-invisible | rect-zero | ...
	// Text 命中的文本内容（截断），便于定位是哪个元素。
	Text   string     `json:"text,omitempty"`
	Rect   [4]float64 `json:"rect"` // 可见区域快照坐标 min_x,min_y,max_x,max_y
	Detail string     `json:"detail,omitempty"`
}

// RectsDump is one tracked element's snapshot-space rect + collected text
// (official-check auto reconciliation input; see spectools officialrect).
type RectsDump struct {
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	W    float64 `json:"w"`
	H    float64 `json:"h"`
	Text string  `json:"text,omitempty"`
}

// LintText is one judged text node's evidence row.
type LintText struct {
	Text string     `json:"text"`
	Rect [4]float64 `json:"rect"`
}

// LintReport aggregates one frame's invariant scan.
type LintReport struct {
	// Walked/TextsSeen/CheckedTexts 是覆盖率证据：扫描过的节点、带文本节点、
	// 真正落像素判定的文本（被裁掉大半的跳过）。覆盖率低即口径要收紧。
	Walked            int           `json:"walked_nodes"`
	TextsSeen         int           `json:"text_nodes_seen"`
	ObservedLabels    int           `json:"observed_labels"`
	CheckedTexts      int           `json:"checked_texts"`
	// Texts 已判文本明细（文本 + 快照可见矩形），证据面：用于逐像素/几何定位。
	Texts             []LintText    `json:"texts,omitempty"`
	// AllTexts 全量文本节点矩形（含屏外；页面坐标经视口换算），测量/对账用。
	AllTexts          []LintText    `json:"all_texts,omitempty"`
	Findings          []LintFinding `json:"findings,omitempty"`
	ZeroRects         []string      `json:"zero_rects,omitempty"`
	SkippedTransforms int           `json:"skipped_transforms,omitempty"`
}

// OK reports whether the scan found no violations.
func (r *LintReport) OK() bool {
	return r == nil || (len(r.Findings) == 0 && len(r.ZeroRects) == 0)
}
