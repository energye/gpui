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
	props  StepsProps
	ctx    ScopeCtx
	r      StepsResolved
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	outer  rendering.RenderObject
	itemRects []rendering.Rect
	w, h   float64
}

// BuildSteps constructs one Steps render subtree.
func BuildSteps(ctx ScopeCtx, p StepsProps) *StepsInstance {
	c := ctx.Normalize()
	in := &StepsInstance{props: p, ctx: c, r: ResolveSteps(c.Theme)}
	in.refresh()
	return in
}

// StepCount reports the item count (facts).
func (in *StepsInstance) StepCount() int { return len(in.props.Items) }

// Current reports the live current step.
func (in *StepsInstance) Current() int { return in.props.Current }

// Size reports the steps edges.
func (in *StepsInstance) Size() (float64, float64) { return in.w, in.h }

// refresh rebuilds the paint face + item rects.
func (in *StepsInstance) refresh() {
	in.r = ResolveSteps(in.ctx.Theme)
	n := len(in.props.Items)
	vertical := StepsIsVertical(in.props)
	// responsive：小宽度（<532）自动转垂直。
	if in.props.Responsive && in.props.Width > 0 && in.props.Width < 532 {
		vertical = true
	}
	iconSize := in.r.IconSize
	if in.props.Size == "small" {
		iconSize = in.r.IconSizeSM
	}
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
		in.w = float64(n) * itemW
		in.h = iconSize + 8
		if in.props.TitlePlacement != "vertical" {
			in.h = in.r.TitleLineHeight
		} else {
			in.h = iconSize + 8 + in.r.IconFontSize*2
			if in.hasDesc() {
				in.h += in.r.IconFontSize * 2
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
	for _, it := range in.props.Items {
		if it.Description != "" {
			return true
		}
	}
	return false
}

func (in *StepsInstance) itemWidth() float64 {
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
			if i < len(in.props.Items) && in.props.Items[i].Disabled {
				return
			}
			if in.props.OnChange != nil {
				in.props.OnChange(i)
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
	in.paintHorizontal(pc, size)
}

func (in *StepsInstance) paintHorizontal(pc *rendering.PaintContext, size rendering.Size) {
	r := in.r
	iconSize := r.IconSize
	if in.props.Size == "small" {
		iconSize = r.IconSizeSM
	}
	itemW := in.itemWidth()
	titleVert := in.props.TitlePlacement == "vertical"
	cy := iconSize / 2
	if !titleVert {
		cy = size.Height / 2
	} else {
		cy = iconSize/2 + 4
	}
	n := len(in.props.Items)
	for i, it := range in.props.Items {
		st := StepsItemStatus(in.props, i)
		iconCX := float64(i)*itemW + iconSize/2
		// 连接线（项之间）。
		if i < n-1 {
			lx := float64(i)*itemW + iconSize
			railCol := r.RailColor
			nextSt := StepsItemStatus(in.props, i+1)
			if st == StepsFinish && nextSt != StepsWait {
				railCol = r.FinishBorder
			}
			rendering.FillRect(pc, lx, cy-1, itemW-iconSize, 2, railCol.R, railCol.G, railCol.B, railCol.A)
		}
		// 图标。
		in.paintIcon(pc, iconCX, cy, iconSize, i, st, it)
		// 标题（图标右侧或下方）。
		titleX := iconCX + iconSize/2 + 8
		titleY := cy
		if titleVert {
			titleX = iconCX
			titleY = iconSize + 8 + r.IconFontSize/2
		}
		in.paintText(pc, it.Title, titleX, titleY, r.IconFontSize, r.TitleColor)
		if titleVert && it.Description != "" {
			in.paintText(pc, it.Description, iconCX, titleY+r.IconFontSize*1.5, r.IconFontSize, r.DescColor)
		} else if !titleVert && it.SubTitle != "" {
			in.paintText(pc, it.SubTitle, titleX+in.measure(it.Title)+6, titleY, r.IconFontSize, r.DescColor)
		}
		// content：项详情（图标下方）。
		if titleVert && it.Content != "" {
			in.paintText(pc, it.Content, iconCX, titleY+r.IconFontSize*1.5, r.IconFontSize, r.DescColor)
		}
		// percent：当前 process 步骤进度条（图标下方横条）。
		if st == StepsProcess && in.props.PercentSet {
			bw := itemW - iconSize - 16
			by := cy + iconSize/2 + 6
			rendering.FillRect(pc, iconCX-iconSize/2, by, bw, 2, r.RailColor.R, r.RailColor.G, r.RailColor.B, r.RailColor.A)
			pw := bw * in.props.Percent / 100
			if pw > bw {
				pw = bw
			}
			rendering.FillRect(pc, iconCX-iconSize/2, by, pw, 2, r.ProcessColor.R, r.ProcessColor.G, r.ProcessColor.B, r.ProcessColor.A)
		}
	}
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
	n := len(in.props.Items)
	iconCX := iconSize / 2
	for i, it := range in.props.Items {
		st := StepsItemStatus(in.props, i)
		cy := float64(i)*itemH + iconSize/2
		// 竖直连接线（项之间）。
		if i < n-1 {
			railCol := r.RailColor
			if st == StepsFinish {
				railCol = r.FinishBorder
			}
			rendering.FillRect(pc, iconCX-1, cy+iconSize/2, 2, itemH-iconSize, railCol.R, railCol.G, railCol.B, railCol.A)
		}
		in.paintIcon(pc, iconCX, cy, iconSize, i, st, it)
		in.paintText(pc, it.Title, iconCX+iconSize/2+8, cy-r.IconFontSize/2, r.IconFontSize, r.TitleColor)
		if it.Description != "" {
			in.paintText(pc, it.Description, iconCX+iconSize/2+8, cy+r.IconFontSize/2, r.IconFontSize, r.DescColor)
		}
	}
}

// paintIcon draws one step icon (dot/circle/digit/check/error).
func (in *StepsInstance) paintIcon(pc *rendering.PaintContext, cx, cy, iconSize float64, idx int, st StepsStatus, it StepsItem) {
	r := in.r
	// dot 类型：小圆点。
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
	// 圆形底 + 边框。
	var bg, border theme.Color
	switch st {
	case StepsFinish:
		bg, border = r.FinishIconBg, r.FinishBorder
	case StepsProcess:
		bg, border = r.FinishIconBg, r.ProcessColor
	case StepsError:
		bg, border = r.WaitIconBg, r.ErrorColor
	default:
		bg, border = r.WaitIconBg, r.WaitIconBg
	}
	rendering.FillCircle(pc, cx, cy, iconSize/2, bg.R, bg.G, bg.B, bg.A)
	rendering.StrokeCircle(pc, cx, cy, iconSize/2, 1, border.R, border.G, border.B, border.A)
	// 内容：finish=勾 / error=× / 其余=序号。
	switch st {
	case StepsFinish:
		white := theme.Hex("#ffffff")
		if bg.R > 0.9 && bg.G > 0.9 && bg.B > 0.9 {
			white = r.FinishBorder
		}
		rendering.StrokeLine(pc, cx-4, cy, cx-1, cy+3, 1.6, white.R, white.G, white.B, white.A)
		rendering.StrokeLine(pc, cx-1, cy+3, cx+5, cy-4, 1.6, white.R, white.G, white.B, white.A)
	case StepsError:
		red := r.ErrorColor
		rendering.StrokeLine(pc, cx-4, cy-4, cx+4, cy+4, 1.6, red.R, red.G, red.B, red.A)
		rendering.StrokeLine(pc, cx+4, cy-4, cx-4, cy+4, 1.6, red.R, red.G, red.B, red.A)
	default:
		// 自定义图标（icon）：画一个实心方块占位代替序号。
		if it.Icon {
			col := r.WaitIconColor
			if st == StepsProcess {
				col = r.ProcessColor
			}
			rendering.FillRect(pc, cx-r.IconFontSize/2, cy-r.IconFontSize/2, r.IconFontSize, r.IconFontSize, col.R, col.G, col.B, col.A*0.85)
			return
		}
		col := r.WaitIconColor
		if st == StepsProcess {
			col = r.ProcessColor
		}
		// initial：序号从 initial 起计。
		in.paintText(pc, itoaInt(idx+1+in.props.Initial), cx, cy-r.IconFontSize/2, r.IconFontSize, col)
	}
}

func (in *StepsInstance) paintText(pc *rendering.PaintContext, text string, x, y, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	pc.PaintChildAt(lbl, x, y)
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
