//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// steps_render.go — Steps 实例（水平/垂直步骤条：图标圆 + 连接线 + 标题/描述）。
// 状态：finish（勾/主色底）/ process（数字/主色环）/ wait（灰底）/ error（红）；
// dot 类型用圆点代替图标。点击项命中区切步（onChange）。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// StepsInstance owns one mounted Steps render tree.
type StepsInstance struct {
	props     StepsProps
	ctx       ScopeCtx
	r         StepsResolved
	region    *behavior.InteractiveRegion
	face      *rendering.RenderBox
	outer     rendering.RenderObject
	itemRects []rendering.Rect
	items     []StepsItem
	origin    []int
	w, h      float64
}

// BuildSteps constructs one Steps render subtree.
func BuildSteps(ctx ScopeCtx, p StepsProps) *StepsInstance {
	c := ctx.Normalize()
	in := &StepsInstance{props: p, ctx: c, r: ResolveSteps(c.Theme)}
	in.refresh()
	return in
}

// StepCount reports the original item count (facts).
func (in *StepsInstance) StepCount() int { return len(in.props.Items) }

// DisplayCount reports the rendered item count after maxCount collapse.
func (in *StepsInstance) DisplayCount() int { return len(in.items) }

// OriginIndex maps one displayed item to its original step index (-1=ellipsis).
func (in *StepsInstance) OriginIndex(i int) int {
	if i < 0 || i >= len(in.origin) {
		return -1
	}
	return in.origin[i]
}

// ItemStatus resolves one displayed item's status.
func (in *StepsInstance) ItemStatus(i int) StepsStatus {
	if i < 0 || i >= len(in.items) {
		return StepsWait
	}
	it := in.items[i]
	if it.StatusSet {
		return it.Status
	}
	orig := in.origin[i]
	if orig < 0 {
		return StepsWait
	}
	cur := in.props.Current
	if orig < cur {
		return StepsFinish
	}
	if orig == cur {
		if in.props.StatusSet {
			return in.props.Status
		}
		return StepsProcess
	}
	return StepsWait
}

// IconRect returns one step icon rect in steps-local coordinates.
func (in *StepsInstance) IconRect(index int) (x, y, w, h float64) {
	if index < 0 || index >= len(in.itemRects) {
		return 0, 0, 0, 0
	}
	iconSize := in.r.IconSize
	if in.props.Size == "small" {
		iconSize = in.r.IconSizeSM
	}
	rc := in.itemRects[index]
	if StepsIsVertical(in.props) || (in.props.Responsive && in.props.Width > 0 && in.props.Width < 532) {
		return 0, rc.Min.Y, iconSize, iconSize
	}
	return rc.Min.X, 0, iconSize, iconSize
}

// Current reports the live current step.
func (in *StepsInstance) Current() int { return in.props.Current }

// Size reports the steps edges.
func (in *StepsInstance) Size() (float64, float64) { return in.w, in.h }

// refresh rebuilds the paint face + item rects.
func (in *StepsInstance) refresh() {
	in.r = ResolveSteps(in.ctx.Theme)
	in.items, in.origin = StepsDisplayItems(in.props)
	n := len(in.items)
	vertical := StepsIsVertical(in.props)
	// responsive：小宽度（<532）自动转垂直。
	if in.props.Responsive && in.props.Width > 0 && in.props.Width < 532 {
		vertical = true
	}
	iconSize := in.r.IconSize
	if in.props.Size == "small" {
		iconSize = in.r.IconSizeSM
	}
	titleVert := in.props.TitlePlacement == "vertical"
	in.itemRects = in.itemRects[:0]
	if vertical {
		itemH := in.r.TitleLineHeight + 8
		if in.hasDesc() {
			itemH += in.r.IconFontSize * 2
		}
		in.w = 240
		in.h = float64(n) * itemH
		for i := 0; i < n; i++ {
			in.itemRects = append(in.itemRects, rendering.Rect{
				Min: rendering.Point{X: 0, Y: float64(i) * itemH},
				Max: rendering.Point{X: in.w, Y: float64(i+1) * itemH},
			})
		}
	} else {
		itemW := in.itemWidth()
		if in.props.Width > 0 && n > 0 {
			itemW = in.props.Width / float64(n)
		}
		in.w = float64(n) * itemW
		// 官方：图标 32（small 24）+（有描述时）正文行 22；标题行 24 居中在图标行内。
		switch in.props.Type {
		case "inline":
			seed := in.ctx.Theme
			in.h = seed.FontSizeSM*seed.LineHeightSM + 2*(seed.PaddingXS+seed.LineWidth)
		case "navigation":
			seed := in.ctx.Theme
			in.h = 2*seed.PaddingSM + in.r.TitleLine
		case "panel":
			seed := in.ctx.Theme
			in.h = 2*seed.PaddingSM + in.r.TitleLine
			if in.hasDesc() {
				in.h += in.r.ContentLine
			}
		default:
			in.h = iconSize
			if in.hasDesc() {
				in.h = iconSize + in.r.ContentLine
			}
			if titleVert {
				in.h = iconSize + in.r.TitleLine + in.r.ContentLine
				if in.hasDesc() {
					in.h += in.r.ContentLine
				}
			}
		}
		for i := 0; i < n; i++ {
			in.itemRects = append(in.itemRects, rendering.Rect{
				Min: rendering.Point{X: float64(i) * itemW, Y: 0},
				Max: rendering.Point{X: float64(i+1) * itemW, Y: in.h},
			})
		}
	}
	in.face = prim.NewCustomPaint(in.w, in.h, in.paint, true, nil)
	in.face.SetDebugName("steps-" + in.props.TrackID)
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.face)
	reg.OnTapAt = in.onTapAt
	in.region = reg
	in.outer = reg
}

func (in *StepsInstance) hasDesc() bool {
	for _, it := range in.items {
		if it.Description != "" {
			return true
		}
	}
	return false
}

func (in *StepsInstance) itemWidth() float64 {
	if in.props.Width > 0 && len(in.items) > 0 {
		return in.props.Width / float64(len(in.items))
	}
	w := 160.0
	if in.props.Type == "navigation" || in.props.Type == "inline" {
		w = 120
	}
	return w
}

// onTapAt routes a click to the step under the point (clickable onChange).
func (in *StepsInstance) onTapAt(x, y float64) {
	for i, rc := range in.itemRects {
		if rectContains(rc, x, y) {
			if i < len(in.items) && in.items[i].Disabled {
				return
			}
			if orig := in.OriginIndex(i); orig >= 0 && in.props.OnChange != nil {
				in.props.OnChange(orig)
			}
			return
		}
	}
}

// paint draws the steps.
func (in *StepsInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	if StepsIsVertical(in.props) {
		in.paintVertical(pc, size)
		return
	}
	switch in.props.Type {
	case "inline":
		in.paintInline(pc, size)
	case "navigation":
		in.paintNavigation(pc, size)
	case "panel":
		in.paintPanel(pc, size)
	default:
		in.paintHorizontal(pc, size)
	}
}

func (in *StepsInstance) paintHorizontal(pc *rendering.PaintContext, size rendering.Size) {
	r := in.r
	iconSize := r.IconSize
	if in.props.Size == "small" {
		iconSize = r.IconSizeSM
	}
	itemW := in.itemWidth()
	titleVert := in.props.TitlePlacement == "vertical"
	n := len(in.items)
	cy := iconSize / 2
	titleY := (iconSize - r.TitleLine) / 2
	for i, it := range in.items {
		st := in.ItemStatus(i)
		itemX := float64(i) * itemW
		iconCX := itemX + iconSize/2
		// 连接线（官方 rail：1px，图标右侧到下一图标）。
		if i < n-1 {
			railCol := r.RailColor
			nextSt := in.ItemStatus(i + 1)
			if st == StepsFinish && nextSt != StepsWait {
				railCol = r.FinishBorder
			}
			rendering.FillRect(pc, itemX+iconSize, cy-r.RailWidth/2, itemW-iconSize, r.RailWidth, railCol.R, railCol.G, railCol.B, railCol.A)
		}
		if in.props.IconRender == nil {
			in.paintIcon(pc, iconCX, cy, iconSize, i, st, it)
		}
		if titleVert {
			in.paintText(pc, it.Title, itemX, iconSize+2, r.TitleFontSize, in.titleColor(st))
			y := iconSize + 2 + r.TitleLine
			if it.SubTitle != "" {
				in.paintText(pc, it.SubTitle, itemX, y, r.ContentFont, r.DescColor)
				y += r.ContentLine
			}
			if it.Description != "" {
				in.paintText(pc, it.Description, itemX, y, r.ContentFont, in.contentColor(st))
			}
			continue
		}
		tx := itemX + iconSize + 8
		in.paintText(pc, it.Title, tx, titleY, r.TitleFontSize, in.titleColor(st))
		if it.SubTitle != "" {
			sw := in.measureTitle(it.Title, r.TitleFontSize)
			in.paintText(pc, it.SubTitle, tx+sw+8, (iconSize-r.ContentLine)/2, r.ContentFont, r.DescColor)
		}
		if it.Description != "" || it.Content != "" {
			txt := it.Description
			if txt == "" {
				txt = it.Content
			}
			in.paintText(pc, txt, tx, iconSize, r.ContentFont, in.contentColor(st))
		}
		if st == StepsProcess && in.props.PercentSet {
			bw := itemW - iconSize - 8
			by := iconSize + r.ContentLine
			rendering.FillRect(pc, itemX, by, bw, 2, r.RailColor.R, r.RailColor.G, r.RailColor.B, r.RailColor.A)
			pw := bw * in.props.Percent / 100
			rendering.FillRect(pc, itemX, by, pw, 2, r.ProcessColor.R, r.ProcessColor.G, r.ProcessColor.B, r.ProcessColor.A)
		}
	}
}

func (in *StepsInstance) paintInline(pc *rendering.PaintContext, size rendering.Size) {
	seed := in.ctx.Theme
	cell := size.Width / float64(stepsMaxInt(1, len(in.items)))
	filled := StepsVariant(in.props) != "outlined"
	for i, it := range in.items {
		x := float64(i) * cell
		st := in.ItemStatus(i)
		active := st == StepsProcess || st == StepsError
		bg := theme.Color{}
		border := theme.Color{}
		if filled {
			bg = in.r.WaitIconBg
			if active {
				bg = seed.ColorPrimaryBg
			}
		} else if active {
			border = in.r.ProcessColor
		} else {
			border = in.r.RailColor
		}
		rr := in.ctx.Theme.RadiusSM
		if bg.A > 0 {
			rendering.FillRoundRect(pc, x+2, 1, cell-4, size.Height-2, rr, bg.R, bg.G, bg.B, bg.A)
		}
		if border.A > 0 {
			rendering.StrokeRectBorder(pc, x+2, 1, cell-4, size.Height-2, rr, seed.LineWidth, border.R, border.G, border.B, border.A)
		}
		dot := 6.0
		dotX := x + seed.PaddingXS + 2
		dotY := size.Height/2 - dot/2
		col := in.r.RailColor
		if st == StepsFinish || st == StepsProcess {
			col = in.r.FinishBorder
		}
		if st == StepsError {
			col = in.r.ErrorColor
		}
		rendering.FillCircle(pc, dotX+dot/2, dotY+dot/2, dot/2, col.R, col.G, col.B, col.A)
		tcol := in.r.DescColor
		if active {
			tcol = in.r.TitleColor
		}
		in.paintText(pc, it.Title, dotX+dot+seed.PaddingXS, (size.Height-seed.FontSizeSM*seed.LineHeightSM)/2, seed.FontSizeSM, tcol)
		if i < len(in.items)-1 {
			railX := x + cell - 2
			rendering.FillRect(pc, railX, size.Height/2, 2, 1, in.r.RailColor.R, in.r.RailColor.G, in.r.RailColor.B, in.r.RailColor.A)
		}
	}
}

func (in *StepsInstance) paintNavigation(pc *rendering.PaintContext, size rendering.Size) {
	n := stepsMaxInt(1, len(in.items))
	cell := size.Width / float64(n)
	for i, it := range in.items {
		x := float64(i) * cell
		st := in.ItemStatus(i)
		active := st == StepsProcess || st == StepsError
		col := in.r.TitleColor
		if active {
			col = in.r.ProcessColor
		} else if st == StepsWait {
			col = in.r.DescColor
		}
		if st == StepsError {
			col = in.r.ErrorColor
		}
		tw := in.measureTitle(it.Title, in.r.TitleFontSize)
		in.paintText(pc, it.Title, x+(cell-tw)/2, (size.Height-in.r.TitleLine)/2, in.r.TitleFontSize, col)
		if active {
			rendering.FillRect(pc, x, size.Height-2, cell, 2, col.R, col.G, col.B, col.A)
		} else {
			rendering.FillRect(pc, x, size.Height-1, cell, 1, in.r.RailColor.R, in.r.RailColor.G, in.r.RailColor.B, in.r.RailColor.A)
		}
		if i < len(in.items)-1 {
			cx := x + cell
			cy := size.Height / 2
			rendering.StrokeLine(pc, cx-3, cy-4, cx+2, cy, 1, in.r.RailColor.R, in.r.RailColor.G, in.r.RailColor.B, in.r.RailColor.A)
			rendering.StrokeLine(pc, cx+2, cy, cx-3, cy+4, 1, in.r.RailColor.R, in.r.RailColor.G, in.r.RailColor.B, in.r.RailColor.A)
		}
	}
}

func (in *StepsInstance) paintPanel(pc *rendering.PaintContext, size rendering.Size) {
	seed := in.ctx.Theme
	n := stepsMaxInt(1, len(in.items))
	cell := size.Width / float64(n)
	filled := StepsVariant(in.props) != "outlined"
	for i, it := range in.items {
		x := float64(i) * cell
		st := in.ItemStatus(i)
		active := st == StepsProcess || st == StepsError
		bg := theme.Color{}
		if active {
			bg = seed.ColorPrimaryBg
		} else if filled {
			bg = in.r.WaitIconBg
		}
		border := in.r.RailColor
		bw := seed.LineWidth
		if active {
			border = in.r.ProcessColor
			if st == StepsError {
				border = in.r.ErrorColor
			}
			bw = seed.LineWidthBold
		}
		rr := seed.Radius
		if i == 0 {
			rr = seed.Radius
		}
		if bg.A > 0 {
			rendering.FillRoundRect(pc, x+1, 1, cell-2, size.Height-2, rr, bg.R, bg.G, bg.B, bg.A)
		}
		rendering.StrokeRectBorder(pc, x+1, 1, cell-2, size.Height-2, rr, bw, border.R, border.G, border.B, border.A)
		col := in.r.TitleColor
		if active {
			col = border
		} else if st == StepsWait {
			col = in.r.DescColor
		}
		titleY := (size.Height - in.r.TitleLine) / 2
		if it.Description != "" || it.Content != "" {
			titleY = seed.PaddingSM
		}
		tw := in.measureTitle(it.Title, in.r.TitleFontSize)
		in.paintText(pc, it.Title, x+(cell-tw)/2, titleY, in.r.TitleFontSize, col)
		body := it.Description
		if body == "" {
			body = it.Content
		}
		if body != "" {
			bw2 := in.measureTitle(body, in.r.ContentFont)
			in.paintText(pc, body, x+(cell-bw2)/2, titleY+in.r.TitleLine, in.r.ContentFont, in.r.DescColor)
		}
	}
}

func stepsMaxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// titleColor resolves the official title color per step status.
func (in *StepsInstance) titleColor(st StepsStatus) theme.Color {
	if st == StepsWait {
		return in.r.DescColor
	}
	if st == StepsError {
		return in.r.ErrorColor
	}
	return in.r.TitleColor
}

// contentColor resolves the official description color per step status.
func (in *StepsInstance) contentColor(st StepsStatus) theme.Color {
	if st == StepsProcess {
		return in.r.TitleColor
	}
	return in.r.DescColor
}

// measureTitle measures a title at its rendered font size.
func (in *StepsInstance) measureTitle(text string, fs float64) float64 {
	if text == "" {
		return 0
	}
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: fs, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	return probe.MeasureWidth(text)
}

func (in *StepsInstance) paintVertical(pc *rendering.PaintContext, size rendering.Size) {
	r := in.r
	iconSize := r.IconSize
	if in.props.Size == "small" {
		iconSize = r.IconSizeSM
	}
	itemH := r.TitleLineHeight + 8
	if in.hasDesc() {
		itemH += r.IconFontSize * 2
	}
	n := len(in.items)
	iconCX := iconSize / 2
	for i, it := range in.items {
		st := in.ItemStatus(i)
		cy := float64(i)*itemH + iconSize/2
		// 竖直连接线（项之间）。
		if i < n-1 {
			railCol := r.RailColor
			if st == StepsFinish {
				railCol = r.FinishBorder
			}
			rendering.FillRect(pc, iconCX-1, cy+iconSize/2, 2, itemH-iconSize, railCol.R, railCol.G, railCol.B, railCol.A)
		}
		if in.props.IconRender == nil {
			in.paintIcon(pc, iconCX, cy, iconSize, i, st, it)
		}
		in.paintText(pc, it.Title, iconCX+iconSize/2+8, cy-r.IconFontSize/2, r.IconFontSize, r.TitleColor)
		if it.Description != "" {
			in.paintText(pc, it.Description, iconCX+iconSize/2+8, cy+r.IconFontSize/2, r.IconFontSize, r.DescColor)
		}
	}
}

// paintIcon draws one step icon (dot/circle/number/check/error).
func (in *StepsInstance) paintIcon(pc *rendering.PaintContext, cx, cy, iconSize float64, idx int, st StepsStatus, it StepsItem) {
	r := in.r
	if in.props.Type == "dot" {
		ds := r.DotSize
		col := r.WaitIconBg
		if st == StepsFinish {
			col = r.FinishBorder
		} else if st == StepsProcess {
			ds = r.DotCurrentSize
			col = r.ProcessColor
		} else if st == StepsError {
			col = r.ErrorColor
		}
		rendering.FillCircle(pc, cx, cy, ds/2, col.R, col.G, col.B, col.A)
		return
	}
	// 官方 default 变体：圆形底无描边。
	var bg, fg theme.Color
	switch st {
	case StepsFinish:
		bg, fg = r.FinishIconBg, r.FinishBorder
	case StepsProcess:
		bg, fg = r.ProcessColor, theme.Hex("#ffffff")
	case StepsError:
		bg, fg = in.ctx.Theme.ColorErrorBg, r.ErrorColor
	default:
		bg, fg = r.WaitIconBg, r.WaitIconColor
	}
	rendering.FillCircle(pc, cx, cy, iconSize/2, bg.R, bg.G, bg.B, bg.A)
	gs := r.IconFontSize
	switch st {
	case StepsFinish:
		pc.Save()
		pc.Translate(cx-gs/2, cy-gs/2)
		if !prim.PaintAntdIcon(pc, gs, "check", "outlined", fg, fg, false) {
			rendering.StrokeLine(pc, cx-4, cy, cx+4, cy+1, 1.6, fg.R, fg.G, fg.B, fg.A)
		}
		pc.RestoreCanvas()
	case StepsError:
		rendering.StrokeLine(pc, cx-4, cy-4, cx+4, cy+4, 1.6, fg.R, fg.G, fg.B, fg.A)
		rendering.StrokeLine(pc, cx+4, cy-4, cx-4, cy+4, 1.6, fg.R, fg.G, fg.B, fg.A)
	default:
		if it.ellipsis {
			dot := gs * 0.11
			for _, dx := range []float64{-gs * 0.28, 0, gs * 0.28} {
				rendering.FillCircle(pc, cx+dx, cy, dot, fg.R, fg.G, fg.B, fg.A)
			}
			return
		}
		if it.Icon {
			rendering.FillRect(pc, cx-gs/2, cy-gs/2, gs, gs, fg.R, fg.G, fg.B, fg.A*0.85)
			return
		}
		orig := in.OriginIndex(idx)
		if orig < 0 {
			orig = idx
		}
		in.paintText(pc, itoaInt(orig+1+in.props.Initial), cx-gs/2, cy-gs*in.ctx.Theme.LineHeight/2, gs, fg)
	}
}

func (in *StepsInstance) paintText(pc *rendering.PaintContext, text string, x, y, fontSize float64, col theme.Color) {
	paintKitText(pc, in.ctx, text, x, y, fontSize, col)
}

// measure returns text width (for subtitle offset).
func (in *StepsInstance) measure(text string) float64 {
	if text == "" {
		return 0
	}
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.r.IconFontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	return probe.MeasureWidth(text)
}

// Outer returns the render root.
func (in *StepsInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// updateProps swaps props and refreshes.
func (in *StepsInstance) updateProps(p StepsProps) {
	in.props = p
	in.refresh()
}
