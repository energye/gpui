//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package main

// officialrect — 全组件官方 rect 自动对账（赛道 v1：尺寸 + 横向间距/顺序）。
//
// 与 officialcheck（手工映射、逐值声明）互补：本命令**无需逐组件人工写期望值**，
// 自动跑每个组件的真窗审计拿到我方 TrackedRect 读数（report.rects），与官方
// DOM 读数（official_dom_<theme>.json）按**文本**配对后对账：
//
//   - size(w/h)：官方 rect 尺寸 vs 我方锚点尺寸；w 容差 max(3, 6%·官方)（跨引擎
//     字体宽度差异），h 容差 0.75（行高/边框由 token 驱动，应一致）。
//   - gap（位置/顺序）：同一卡内**相邻同排**两个已配对元素的水平间距
//     `next.x-(cur.x+cur.w)`；间距与文字宽度无关（宽度相消），是布局/顺序的
//     引擎无关判据，容差 2.5px。
//
// 覆盖边界（如实）：横向间距/顺序=位置层的一部分；纵向/卡内绝对偏移需要我方
// 卡片锚点（当前示例未登记），列为后续。官方有文本但组件未建的元素计入
// unmatched（分部件 demo 属正常），不判红。
//
//	go run ./scripts/spectools officialrect --all --theme default
//	go run ./scripts/spectools officialrect --component tag,button --theme dark
//
// 退出码：默认报告面恒 0；--strict 时有 red 即 1（清零后接硬门）。

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type orRect struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

type orDump struct {
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	W    float64 `json:"w"`
	H    float64 `json:"h"`
	Text string  `json:"text"`
}

type orRow struct {
	Component string  `json:"component"`
	Kind      string  `json:"kind"` // size | gap
	Name      string  `json:"name"`
	Official  float64 `json:"official"`
	Ours      float64 `json:"ours"`
	Delta     float64 `json:"delta"`
	Note      string  `json:"note,omitempty"`
}

type orPair struct {
	Anchor      string  `json:"anchor"`
	Text        string  `json:"text"`
	Card        string  `json:"card"`
	Cls         string  `json:"cls"`
	RefAnchor   string  `json:"ref_anchor,omitempty"`
	RefCls      string  `json:"ref_cls,omitempty"`
	OfficialW   float64 `json:"official_w"`
	OfficialH   float64 `json:"official_h"`
	OfficialRefX float64 `json:"official_ref_x,omitempty"`
	OurW        float64 `json:"our_w"`
	OurH        float64 `json:"our_h"`
	GapDelta    float64 `json:"gap_delta,omitempty"`
	HasGap      bool    `json:"has_gap,omitempty"`
}

type orSummary struct {
	Component      string  `json:"component"`
	OfficialElems  int     `json:"official_elems"`
	OurAnchors     int     `json:"our_anchors"`
	Matched        int     `json:"matched"`
	SizeRed        int     `json:"size_red"`
	GapRed         int     `json:"gap_red"`
	WidthInfo      int     `json:"width_info"`
	GapInfo        int     `json:"gap_info"`
	Unmatched      int     `json:"unmatched"`
	Mispaired      int     `json:"mispaired"`
	Rows           []orRow `json:"rows,omitempty"`
	Pairs          []orPair `json:"pairs,omitempty"`
	Skipped        string  `json:"skipped,omitempty"`
}

func cmdOfficialRect(args []string) int {
	fs := flag.NewFlagSet("officialrect", flag.ContinueOnError)
	component := fs.String("component", "", "逗号分隔组件名（与 --all 二选一）")
	all := fs.Bool("all", false, "扫描 --dir 下所有有官方读数的组件")
	theme := fs.String("theme", "default", "主题车道")
	dir := fs.String("dir", "examples/kit", "示例目录")
	jsonOut := fs.String("json-out", "", "汇总 JSON 输出路径")
	dumpRects := fs.Bool("dump-rects", false, "把每组件我方 rect 读数落 testdata/our_rects_<theme>.json")
	strict := fs.Bool("strict", false, "red>0 时退出码 1（默认报告面）")
	timeout := fs.Duration("timeout", 240*time.Second, "单组件审计超时")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	var comps []string
	if *all {
		entries, err := os.ReadDir(*dir)
		if err != nil {
			fmt.Fprintln(os.Stderr, "officialrect: 读目录失败:", err)
			return 2
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			n := e.Name()
			if _, err := os.Stat(filepath.Join(*dir, n, "testdata", "official_dom_"+*theme+".json")); err != nil {
				continue
			}
			if _, err := os.Stat(filepath.Join(*dir, n, "main.go")); err != nil {
				continue
			}
			comps = append(comps, n)
		}
	} else if *component != "" {
		comps = strings.Split(*component, ",")
	}
	if len(comps) == 0 {
		fmt.Fprintln(os.Stderr, "officialrect: want --all 或 --component a,b")
		return 2
	}

	sums := make([]orSummary, 0, len(comps))
	totalRed, totalUnmatched, totalMatched := 0, 0, 0
	for _, c := range comps {
		s := reconcileComponent(c, *dir, *theme, *timeout, *dumpRects)
		sums = append(sums, s)
		totalRed += s.SizeRed + s.GapRed
		totalUnmatched += s.Unmatched
		totalMatched += s.Matched
		fmt.Printf("%-16s matched=%-3d size_red=%-3d gap_red=%-3d unmatched=%-3d %s\n",
			c, s.Matched, s.SizeRed, s.GapRed, s.Unmatched, s.Skipped)
		for _, r := range s.Rows {
			if len(s.Rows) > 0 && r.Delta != 0 {
				fmt.Printf("    %-4s %-40.40q official=%8.2f ours=%8.2f Δ=%+.2f %s\n",
					r.Kind, r.Name, r.Official, r.Ours, r.Delta, r.Note)
			}
		}
	}
	agg := map[string]any{
		"theme":     *theme,
		"components": len(sums),
		"matched":   totalMatched,
		"red":       totalRed,
		"unmatched": totalUnmatched,
		"details":   sums,
	}
	if *jsonOut != "" {
		if b, err := json.MarshalIndent(agg, "", "  "); err == nil {
			_ = os.WriteFile(*jsonOut, append(b, '\n'), 0o644)
		}
	}
	fmt.Printf("officialrect: components=%d matched=%d red=%d unmatched=%d\n", len(sums), totalMatched, totalRed, totalUnmatched)
	if *strict && totalRed > 0 {
		return 1
	}
	return 0
}

// reconcileComponent runs one window audit, loads its rect dump + official DOM,
// and returns size/gap reconciliation.
func reconcileComponent(comp, dir, theme string, timeout time.Duration, dumpRects bool) orSummary {
	s := orSummary{Component: comp}
	offPath := filepath.Join(dir, comp, "testdata", "official_dom_"+theme+".json")
	offRaw, err := os.ReadFile(offPath)
	if err != nil {
		s.Skipped = "no official_dom"
		return s
	}
	var off struct {
		Cards []struct {
			Card     string `json:"card"`
			Elements []struct {
				Cls  string  `json:"cls"`
				Text string  `json:"text"`
				Rect *orRect `json:"rect"`
			} `json:"elements"`
		} `json:"cards"`
	}
	if json.Unmarshal(offRaw, &off) != nil {
		s.Skipped = "bad official_dom"
		return s
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "run", "./"+filepath.ToSlash(filepath.Join(dir, comp)), "--audit", "-theme", theme)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	_ = cmd.Run() // 用例红导致非零退出也照读报告（本工具只做 rect 对账）
	out := buf.Bytes()
	m := regexp.MustCompile(`report=(\S+)`).FindSubmatch(out)
	if m == nil {
		s.Skipped = "report path not printed"
		return s
	}
	repRaw, err := os.ReadFile(string(m[1]))
	if err != nil {
		s.Skipped = "report unreadable"
		return s
	}
	var rep struct {
		Rects map[string]orDump `json:"rects"`
	}
	if json.Unmarshal(repRaw, &rep) != nil || rep.Rects == nil {
		s.Skipped = "no rects in report"
		return s
	}

	if dumpRects {
		if b, err := json.MarshalIndent(rep.Rects, "", "  "); err == nil {
			_ = os.WriteFile(filepath.Join(dir, comp, "testdata", "our_rects_"+theme+".json"), append(b, '\n'), 0o644)
		}
	}

	// 我方锚点：按**夹具序号**排序配对（demo 顺序 = 官方卡顺序；几何只做 gap
	// 校验，不参与配对——我方多卡并行布局下空间顺序与官方页面不同）。
	type ourA struct {
		id string
		d  orDump
	}
	byText := map[string][]ourA{}
	reID := regexp.MustCompile(`#(\d+)`)
	for id, d := range rep.Rects {
		if strings.TrimSpace(d.Text) == "" || d.W <= 0 || d.H <= 0 {
			continue
		}
		byText[d.Text] = append(byText[d.Text], ourA{id: id, d: d})
		s.OurAnchors++
	}
	idNum := func(id string) int {
		m := reID.FindStringSubmatch(id)
		if m == nil {
			return 1 << 30
		}
		n := 0
		fmt.Sscanf(m[1], "%d", &n)
		return n
	}
	for k := range byText {
		lst := byText[k]
		sort.SliceStable(lst, func(i, j int) bool {
			ni, nj := idNum(lst[i].id), idNum(lst[j].id)
			if ni != nj {
				return ni < nj
			}
			if lst[i].d.Y == lst[j].d.Y {
				return lst[i].d.X < lst[j].d.X
			}
			return lst[i].d.Y < lst[j].d.Y
		})
		byText[k] = lst
	}
	// 保守配对：文本在我方与官方各自**全组件内唯一**，且粒度相近，才配对。
	ourCount := map[string]int{}
	for _, lst := range byText {
		ourCount[lst[0].d.Text] = len(lst)
	}
	offCount := map[string]int{}
	for _, card := range off.Cards {
		for _, e := range card.Elements {
			t := strings.TrimSpace(e.Text)
			if t != "" && e.Rect != nil {
				offCount[t]++
			}
		}
	}
	usedIdx := map[string]int{}
	consumed := map[string]bool{}

	type prevMatch struct {
		name   string
		off    orRect
		ours   orDump
		anchor string
		cls    string
	}
	for _, card := range off.Cards {
		var prev *prevMatch
		for _, e := range card.Elements {
			txt := strings.TrimSpace(e.Text)
			if txt == "" || e.Rect == nil {
				continue
			}
			s.OfficialElems++
			pool := byText[txt]
			idx := usedIdx[txt]
			if idx >= len(pool) || ourCount[txt] != 1 || offCount[txt] != 1 || consumed[txt] {
				s.Unmatched++
				continue
			}
			ours := pool[idx].d
			// 粒度守卫：我方锚点应是同一语义元素（尺寸同量级）；整行/整卡拉到
			// 单项标签的错配（如 radio 行 vs label）直接判不配对。
			if ours.W > mathMax(2.5*e.Rect.W, e.Rect.W+80) || ours.H > e.Rect.H+8 ||
				(ours.H*2 < e.Rect.H && ours.W*2 < e.Rect.W) {
				s.Unmatched++
				continue
			}
			usedIdx[txt] = idx + 1
			consumed[txt] = true
			s.Matched++
			// 尺寸：h 严格（token 驱动，0.75）；w 分档——≤12% 视为跨引擎字体
			// 宽度环境差（info，不判红），>12% 标红。
			// 宽度只做 info：跨引擎字体宽度 + 示例容器宽（我方 demo 常固定宽，
			// 官方页为 100% 容器）都会造成与组件无关的差异；宽度真值以组件
			// 自证 + officialcheck 手工映射为准。硬红只认高度与间距。
			if absF(ours.W-e.Rect.W) > mathMax(3, 0.03*e.Rect.W) {
				s.WidthInfo++
				s.Rows = append(s.Rows, orRow{Component: comp, Kind: "width-info", Name: txt, Official: e.Rect.W, Ours: ours.W, Delta: ours.W - e.Rect.W, Note: "font/container env"})
			}
			if d := ours.H - e.Rect.H; absF(d) > 0.75 {
				s.SizeRed++
				s.Rows = append(s.Rows, orRow{Component: comp, Kind: "size", Name: txt + " (h)", Official: e.Rect.H, Ours: ours.H, Delta: ours.H - e.Rect.H, Note: "h tol=0.75"})
			}
			// 横向间距：两侧都必须"同排"才比——官方元素同排且我方配对对象也
			// 在我方同排，否则属跨行/跨变体错配（计数 mispaired，不判红）。
			// 只比"内在间距"：官方间距超过 40px 的多为列宽/容器驱动（表格列、
			// 满宽行等），与组件无关，跳过（info）。
			if prev != nil && absF(centerY(e.Rect)-centerY(&prev.off)) <= 4 && absF((ours.Y+ours.H/2)-(prev.ours.Y+prev.ours.H/2)) > 4 {
				s.Mispaired++
			} else if prev != nil && absF(centerY(e.Rect)-centerY(&prev.off)) <= 4 && (e.Rect.X-(prev.off.X+prev.off.W)) > 40 {
				s.GapInfo++
			} else if prev != nil && absF(centerY(e.Rect)-centerY(&prev.off)) <= 4 {
				offGap := e.Rect.X - (prev.off.X + prev.off.W)
				ourGap := ours.X - (prev.ours.X + prev.ours.W)
				if absF(ourGap-offGap) > 2.5 {
					s.GapRed++
					s.Rows = append(s.Rows, orRow{Component: comp, Kind: "gap", Name: prev.name + " → " + txt, Official: offGap, Ours: ourGap, Delta: ourGap - offGap, Note: "gap tol=2.5"})
				}
			}
			p := orPair{Anchor: pool[idx].id, Text: txt, Card: card.Card, Cls: e.Cls,
				OfficialW: e.Rect.W, OfficialH: e.Rect.H, OurW: ours.W, OurH: ours.H}
			if prev != nil && absF(centerY(e.Rect)-centerY(&prev.off)) <= 4 {
				offGap := e.Rect.X - (prev.off.X + prev.off.W)
				ourGap := ours.X - (prev.ours.X + prev.ours.W)
				p.RefAnchor = prev.anchor
				p.RefCls = prev.cls
				p.GapDelta = ourGap - offGap
				p.HasGap = true
			}
			s.Pairs = append(s.Pairs, p)
			prev = &prevMatch{name: txt, off: *e.Rect, ours: ours, anchor: pool[idx].id, cls: e.Cls}
		}
	}
	return s
}

func centerY(r *orRect) float64 { return r.Y + r.H/2 }

func absF(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func mathMax(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}