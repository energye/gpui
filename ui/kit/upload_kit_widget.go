//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// upload_widget.go — Upload 声明式组件（复用 G6 UploadInstance 文件语义）。
// 几何对齐 antd 6.5.1 官方 DOM：触发按钮高 32（pad 16 + 图标 14 + 间距 8）、
// 文本列表行距 30（行内容 22 + 4/4）、照片墙单元 102（缩略 84、gap 8）、
// 拖拽区高 187（pad 16、图标 48、标题 16、提示 14）；禁图资产缩略图色块占位。

import (
	"math"
	"strings"

	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// UploadInstanceWidget owns one mounted Upload render tree (G6 语义 + 组件油漆).
type UploadInstanceWidget struct {
	core   *UploadInstance
	props  UploadProps
	ctx    ScopeCtx
	r      UploadPaintResolved
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	canvas *rendering.AbsoluteBox
	outer  rendering.RenderObject
	// hover 是当前悬停的文件/卡片下标（-1 = 无）；动作图标仅悬停可见。
	hover int

	// onChanged rebuilds the owning widget state after file add/remove so the
	// declarative host re-renders the new list size.
	onChanged func()
	// 拖拽排序活态（文本列表）。
	dragFrom, dragRow int
	dragging          bool
}

// rowAt maps a list-local y to a file row index (-1 = none).
func (in *UploadInstanceWidget) rowAt(y float64) int {
	files := in.core.FileList()
	if in.isCardList() || in.props.Type == UploadTypeDrag {
		return -1
	}
	row := int((y - in.r.Height) / in.r.RowPitch)
	if row < 0 || row >= len(files) {
		return -1
	}
	return row
}

// onDragMove tracks a drag-sorting row translation.
func (in *UploadInstanceWidget) onDragMove(x, y float64) {
	if !in.props.DragSorting || !in.props.ShowUploadList {
		return
	}
	if !in.dragging {
		in.dragFrom = in.rowAt(y)
		in.dragging = true
	}
	in.dragRow = in.rowAt(y)
}

// onDragEnd commits the drag-sorting reorder.
func (in *UploadInstanceWidget) onDragEnd() {
	if in.dragging && in.props.DragSorting && in.dragFrom >= 0 && in.dragRow >= 0 && in.dragFrom != in.dragRow {
		if in.core.ReorderFiles(in.dragFrom, in.dragRow) {
			in.refresh()
			in.notifyChanged()
		}
		if in.props.OnReorder != nil {
			in.props.OnReorder(in.dragFrom, in.dragRow)
		}
	}
	in.dragging = false
	in.dragFrom, in.dragRow = -1, -1
}

// UploadPaintResolved carries Upload paint geometry (官方 6.5.1 DOM 读数).
type UploadPaintResolved struct {
	InputResolved
	TriggerIcon  float64 // 14（按钮内上传图标）
	ButtonPadX   float64 // 16
	ButtonGap    float64 // 8（图标→文案）
	RowPitch     float64 // 30（列表行距）
	ItemHeight   float64 // 22（行内容高）
	ItemPadX     float64 // 14（行内左内边距）
	ActionSize   float64 // 24（动作区）
	CardSize     float64 // 102（照片墙单元）
	CardGap      float64 // 8
	CardInset    float64 // 9（缩略图内缩）
	CardThumb    float64 // 84（缩略图边长）
	ThumbSize    float64 // 48（picture 列表缩略）
	ProgressLine float64 // 2
	DragPad      float64 // 16
	DragRadius   float64 // 8（拖拽区圆角）
	DragIcon     float64 // 48
	DragHeight   float64 // 187（拖拽区外高）
	DragTitle    float64 // 16
	DragHint     float64 // 14
	SpanPad      float64 // 拖拽区外层内边距（16/8）
	InnerPad     float64 // 拖拽区内容内边距（14/12）
	GapIconText  float64 // 图标→标题间距（16/9）
	GapTextHint  float64 // 标题→提示间距（14/12）
	TitleLine    float64 // 标题行高（16×1.5714 / 14×1.6667）
	HintLine     float64 // 提示行高（14×1.5714 / 12×1.6667）
	Primary      theme.Color
	FillTertiary theme.Color
	TextDesc     theme.Color
	ThumbBg      theme.Color
	RadiusLGx    float64
}

// ResolveUploadPaint resolves Upload paint geometry.
func ResolveUploadPaint(seed theme.Tokens, p UploadProps) UploadPaintResolved {
	base := ResolveInput(seed, InputProps{Disabled: p.Disabled})
	compact := seed.ControlHeight < 30
	cardSize := math.Round(seed.ControlHeightLG*2.55*100) / 100
	r := UploadPaintResolved{
		InputResolved: base,
		TriggerIcon:   seed.FontSizeIcon,
		ButtonGap:     8,
		ActionSize:    24,
		CardSize:      cardSize,
		ThumbSize:     48,
		ProgressLine:  2,
		DragRadius:    8,
		DragTitle:     seed.FontSizeLG,
		DragHint:      seed.FontSize,
		TitleLine:     seed.FontSizeLG * seed.LineHeight,
		HintLine:      seed.FontSize * seed.LineHeight,
		Primary:       seed.ColorPrimary,
		FillTertiary:  seed.ColorFillTertiary,
		TextDesc:      seed.ColorTextDescription,
		ThumbBg:       seed.ColorBgElevated,
		RadiusLGx:     seed.RadiusLG,
	}
	if compact {
		r.ButtonPadX = 8
		r.RowPitch = 24
		r.ItemHeight = 20
		r.ItemPadX = 12
		r.CardGap = 4
		r.CardInset = 5
		r.DragPad = 8
		r.InnerPad = 12
		r.GapIconText = 9
		r.GapTextHint = 12
		r.DragIcon = 40
		r.SpanPad = seed.Padding
	} else {
		r.ButtonPadX = 16
		r.RowPitch = 30
		r.ItemHeight = 22
		r.ItemPadX = 14
		r.CardGap = 8
		r.CardInset = 9
		r.DragPad = 16
		r.InnerPad = 14
		r.GapIconText = 16
		r.GapTextHint = 14
		r.DragIcon = 48
		r.SpanPad = seed.Padding
	}
	r.CardThumb = r.CardSize - 2*r.CardInset
	r.DragHeight = 2*seed.LineWidth + 2*r.SpanPad + 2*r.InnerPad +
		r.DragIcon + r.GapIconText + r.TitleLine + r.GapTextHint + r.HintLine
	return r
}

// BuildUploadWidget constructs one Upload render subtree.
func BuildUploadWidget(ctx ScopeCtx, p UploadProps) *UploadInstanceWidget {
	c := ctx.Normalize()
	in := &UploadInstanceWidget{props: p, ctx: c, r: ResolveUploadPaint(c.Theme, p), hover: -1}
	in.core = newUploadInstance(c, p)
	in.refresh()
	return in
}

// Core exposes the G6 semantic kernel.
func (in *UploadInstanceWidget) Core() *UploadInstance { return in.core }

func (in *UploadInstanceWidget) isCardList() bool {
	return in.props.ListType == UploadListPictureCard || in.props.ListType == UploadListPictureCircle
}

func (in *UploadInstanceWidget) isAvatar() bool {
	return in.isCardList() && in.props.MaxCount == 1 && in.props.ListType == UploadListPictureCircle
}

func (in *UploadInstanceWidget) width() float64 {
	if in.isCardList() {
		if in.isAvatar() {
			return in.r.CardSize
		}
		return in.r.CardSize*float64(in.cardCols()) + in.r.CardGap*float64(in.cardCols()-1)
	}
	return 360
}

// cardCols is the card-grid column count (avatar 1；照片墙/圆形墙 7 列 = 官方
// 单行可容纳的 102+8 单元数，卡片数超出才换行).
func (in *UploadInstanceWidget) cardCols() int {
	if in.isAvatar() {
		return 1
	}
	return 7
}

func (in *UploadInstanceWidget) cardRows(n int) int {
	if n <= 0 {
		return 1
	}
	cols := in.cardCols()
	return (n + cols - 1) / cols
}

func (in *UploadInstanceWidget) rowsHeight(n int) float64 {
	if !in.showList() {
		return 0
	}
	return float64(n) * in.r.RowPitch
}

func (in *UploadInstanceWidget) showList() bool {
	return in.props.ShowUploadList || !in.props.ShowUploadSet
}

func (in *UploadInstanceWidget) heightFor(files []UploadFile) float64 {
	if in.isCardList() {
		n := len(files)
		if UploadTriggerVisible(n, in.props.MaxCount) {
			n++
		}
		rows := in.cardRows(n)
		return float64(rows)*in.r.CardSize + float64(rows-1)*in.r.CardGap
	}
	if in.props.Type == UploadTypeDrag {
		return in.r.DragHeight + in.rowsHeight(len(files))
	}
	return in.r.Height + in.rowsHeight(len(files))
}

// refresh rebuilds the render tree.
func (in *UploadInstanceWidget) refresh() {
	in.r = ResolveUploadPaint(in.ctx.Theme, in.props)
	files := in.core.FileList()
	w := in.width()
	h := in.heightFor(files)

	in.face = prim.NewCustomPaint(w, h, in.paint, true, nil)
	in.face.SetDebugName("upload-" + in.props.AriaLabel)

	in.canvas = rendering.NewAbsoluteBox(w, h)
	in.canvas.Place(in.face, 0, 0)

	outer := rendering.RenderObject(in.canvas)
	in.region = nil
	if !in.props.Disabled {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Label:        in.props.AriaLabel,
			OnHoverPoint: in.onHoverPoint,
		}, in.canvas)
		reg.SetDebugName("upload-" + in.props.AriaLabel)
		reg.OnTapAt = in.onTapAt
		reg.OnDragMove = in.onDragMove
		reg.OnDragEnd = in.onDragEnd
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// ---------- RTL ----------

func (in *UploadInstanceWidget) rtl() bool { return in.ctx.Dir == ScopeDirRTL }

func (in *UploadInstanceWidget) mx(x, w float64) float64 {
	if in.rtl() {
		return in.width() - x - w
	}
	return x
}

func (in *UploadInstanceWidget) mxc(c float64) float64 {
	if in.rtl() {
		return in.width() - c
	}
	return c
}

func (in *UploadInstanceWidget) ltrX(x float64) float64 {
	if in.rtl() {
		return in.width() - x
	}
	return x
}

// ---------- locale ----------

// ResolveUploadLocale resolves built-in copy through the locale tables
// (关键：props 为空时走 locale，非硬编码)。
func ResolveUploadLocale(lang string) (trigger, dragText, dragHint, upload string) {
	return LocaleText(lang, "Upload.trigger"), LocaleText(lang, "Upload.dragText"),
		LocaleText(lang, "Upload.dragHint"), LocaleText(lang, "Upload.uploadButton")
}

func (in *UploadInstanceWidget) labels() (trigger, dragText, dragHint, upload string) {
	trigger, dragText, dragHint, upload = ResolveUploadLocale(in.ctx.Locale)
	if in.props.TriggerLabel != "" {
		trigger = in.props.TriggerLabel
	}
	if in.props.DragText != "" {
		dragText = in.props.DragText
	}
	if in.props.DragHint != "" {
		dragHint = in.props.DragHint
	}
	return
}

// ---------- hit routing ----------

func (in *UploadInstanceWidget) onHoverPoint(x, y float64) {
	x = in.ltrX(x)
	idx := in.hitIndex(x, y)
	if idx != in.hover {
		in.hover = idx
		if in.face != nil {
			in.face.MarkNeedsPaint()
		}
	}
}

// hitIndex maps a point to a list row / card index (-1 = none / trigger).
func (in *UploadInstanceWidget) hitIndex(x, y float64) int {
	files := in.core.FileList()
	if in.isCardList() {
		cols := in.cardCols()
		col := int(x / (in.r.CardSize + in.r.CardGap))
		row := int(y / (in.r.CardSize + in.r.CardGap))
		if col < 0 || col >= cols || row < 0 {
			return -1
		}
		idx := row*cols + col
		if idx < 0 || idx >= len(files) {
			return -1
		}
		return idx
	}
	if in.props.Type == UploadTypeDrag {
		return -1
	}
	if y < in.r.Height {
		return -1
	}
	row := int((y - in.r.Height) / in.r.RowPitch)
	if row < 0 || row >= len(files) {
		return -1
	}
	return row
}

func (in *UploadInstanceWidget) onTapAt(x, y float64) {
	x = in.ltrX(x)
	files := in.core.FileList()
	w := in.width()

	if in.isCardList() {
		triggerIdx := len(files)
		cols := in.cardCols()
		col := int(x / (in.r.CardSize + in.r.CardGap))
		row := int(y / (in.r.CardSize + in.r.CardGap))
		if col >= 0 && col < cols && row >= 0 {
			idx := row*cols + col
			if idx < len(files) {
				// 卡片：悬停动作（预览/删除）；卡片体点击=预览。
				cardX := float64(idx%cols) * (in.r.CardSize + in.r.CardGap)
				cardY := float64(idx/cols) * (in.r.CardSize + in.r.CardGap)
				actionY := cardY + in.r.CardSize - 32
				if in.hover == idx {
					if x >= cardX+12 && x <= cardX+36 && y >= actionY && y <= actionY+24 {
						in.core.Preview(files[idx].UID)
						return
					}
					if x >= cardX+in.r.CardSize-36 && x <= cardX+in.r.CardSize-12 && y >= actionY && y <= actionY+24 {
						in.core.Remove(files[idx].UID)
						in.refresh()
						in.notifyChanged()
						return
					}
				}
				in.core.Preview(files[idx].UID)
				return
			}
			if idx == triggerIdx && UploadTriggerVisible(len(files), in.props.MaxCount) {
				in.pick()
			}
		}
		return
	}

	if in.props.Type == UploadTypeDrag {
		if y < in.r.DragHeight {
			in.pick()
		}
		return
	}
	if y < in.r.Height {
		in.pick()
		return
	}
	row := int((y - in.r.Height) / in.r.RowPitch)
	if row < 0 || row >= len(files) {
		return
	}
	if in.hover == row {
		if x >= w-58 && x <= w-38 {
			in.core.Preview(files[row].UID)
			return
		}
		if x >= w-30 && x <= w-10 {
			in.core.Remove(files[row].UID)
			in.refresh()
			in.notifyChanged()
			return
		}
	}
	in.core.Preview(files[row].UID)
}

func (in *UploadInstanceWidget) pick() {
	// 单选模式：取新文件前清空旧列表（官方 single 语义）。
	files := in.core.FileList()
	if !in.props.Multiple {
		for _, f := range files {
			in.core.Remove(f.UID)
		}
	}
	in.core.PickFromHost()
	in.refresh()
	in.notifyChanged()
}

func (in *UploadInstanceWidget) notifyChanged() {
	if in.onChanged != nil {
		in.onChanged()
	}
}

// ---------- paint ----------

func (in *UploadInstanceWidget) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	files := in.core.FileList()
	if in.isCardList() {
		in.paintCards(pc, size.Width, files)
		return
	}
	if in.props.Type == UploadTypeDrag {
		in.paintDragger(pc, size.Width, files)
		return
	}
	in.paintTextList(pc, size.Width, files)
}

func (in *UploadInstanceWidget) buttonWidth() float64 {
	trigger, _, _, upload := in.labels()
	label := trigger
	if in.isCardList() {
		label = upload
	}
	if label == "" {
		return in.r.Height
	}
	return in.r.ButtonPadX*2 + in.r.TriggerIcon + in.r.ButtonGap + measureLabel(in.ctx, label, in.r.FontSize, in.r.TextColor)
}

func (in *UploadInstanceWidget) paintTriggerButton(pc *rendering.PaintContext, w float64) {
	r := in.r
	bw := in.buttonWidth()
	trigger, _, _, upload := in.labels()
	label := trigger
	if in.isCardList() {
		label = upload
	}
	rendering.FillRoundRect(pc, in.mx(0, bw), 0, bw, r.Height, r.Radius, r.Bg.R, r.Bg.G, r.Bg.B, 1)
	rendering.StrokeRectBorder(pc, in.mx(0, bw), 0, bw, r.Height, r.Radius, 1, r.Border.R, r.Border.G, r.Border.B, r.Border.A)
	iconX := r.ButtonPadX
	textX := r.ButtonPadX + r.TriggerIcon + r.ButtonGap
	if in.rtl() {
		tw := measureLabel(in.ctx, label, r.FontSize, r.TextColor)
		iconX = bw - r.ButtonPadX - r.TriggerIcon
		textX = iconX - r.ButtonGap - tw
	}
	paintIconAt(pc, "upload", in.mx(iconX, r.TriggerIcon), r.Height/2, r.TriggerIcon, r.TextColor)
	if label != "" {
		in.paintText(pc, label, textX, r.Height/2, r.FontSize, r.TextColor)
	}
}

func (in *UploadInstanceWidget) paintTextList(pc *rendering.PaintContext, w float64, files []UploadFile) {
	r := in.r
	in.paintTriggerButton(pc, w)
	if !in.showList() {
		return
	}
	for i, f := range files {
		ry := r.Height + float64(i)*r.RowPitch
		if i == in.hover {
			rendering.FillRect(pc, 0, ry, w, r.RowPitch, r.FillTertiary.R, r.FillTertiary.G, r.FillTertiary.B, r.FillTertiary.A)
		}
		nameX := r.ItemPadX
		if in.props.ListType == UploadListPicture {
			sz := r.RowPitch - 8
			rendering.FillRoundRect(pc, in.mx(r.ItemPadX, sz), ry+4, sz, sz, 2, r.FillTertiary.R, r.FillTertiary.G, r.FillTertiary.B, 1)
			paintIconAt(pc, uploadFileIcon(f), in.mx(r.ItemPadX, sz/2+sz/2), ry+4+sz/2, sz*0.6, r.PlaceholderColor)
			nameX = r.ItemPadX + sz + 8
		}
		nameCol := r.TextColor
		if f.Status == UploadStatusError {
			nameCol = r.ErrorBorder
		}
		ty := ry + r.RowPitch/2
		if in.rtl() {
			tw := measureLabel(in.ctx, f.Name, r.FontSize, nameCol)
			in.paintText(pc, f.Name, w-r.ItemPadX-tw, ty, r.FontSize, nameCol)
		} else {
			in.paintText(pc, f.Name, nameX, ty, r.FontSize, nameCol)
		}
		if f.Status == UploadStatusUploading {
			railX, railW := r.ItemPadX+8, w-r.ItemPadX*2-r.ActionSize
			rendering.FillRect(pc, in.mx(railX, railW), ry+r.RowPitch-4, railW, r.ProgressLine, r.FillTertiary.R, r.FillTertiary.G, r.FillTertiary.B, 1)
			tw := railW * clamp01(f.Percent/100)
			rendering.FillRect(pc, in.mx(railX, tw), ry+r.RowPitch-4, tw, r.ProgressLine, r.Primary.R, r.Primary.G, r.Primary.B, 1)
		}
		if i == in.hover {
			iconCol := r.PlaceholderColor
			deleteCol := iconCol
			if f.Status == UploadStatusError {
				deleteCol = r.ErrorBorder
			}
			paintIconAt(pc, "eye", in.mx(w-52, 16), ty, 16, iconCol)
			paintIconAt(pc, "delete", in.mx(w-28, 16), ty, 16, deleteCol)
		}
	}
}

func (in *UploadInstanceWidget) paintDragger(pc *rendering.PaintContext, w float64, files []UploadFile) {
	r := in.r
	h := r.DragHeight
	rendering.FillRoundRect(pc, 0, 0, w, h, r.DragRadius, r.Bg.R, r.Bg.G, r.Bg.B, 1)
	drawDashedBorder(pc, 0, 0, w, h, r.DragRadius, r.Border)
	_, dragText, dragHint, _ := in.labels()
	top := r.SpanPad + r.InnerPad
	iconCy := top + r.DragIcon/2
	paintIconAt(pc, "inbox", in.mxc(w/2)-r.DragIcon/2, iconCy, r.DragIcon, r.TextColor)
	titleCy := top + r.DragIcon + r.GapIconText + r.TitleLine/2
	in.paintCentered(pc, dragText, w, titleCy, r.DragTitle, r.TextColor)
	hintCy := titleCy + r.TitleLine/2 + r.GapTextHint + r.HintLine/2
	in.paintCentered(pc, dragHint, w, hintCy, r.DragHint, r.TextDesc)
	if !in.showList() {
		return
	}
	for i, f := range files {
		ry := h + float64(i)*r.RowPitch
		if i == in.hover {
			rendering.FillRect(pc, 0, ry, w, r.RowPitch, r.FillTertiary.R, r.FillTertiary.G, r.FillTertiary.B, r.FillTertiary.A)
		}
		col := r.TextColor
		if f.Status == UploadStatusError {
			col = r.ErrorBorder
		}
		if in.rtl() {
			tw := measureLabel(in.ctx, f.Name, r.FontSize, col)
			in.paintText(pc, f.Name, w-r.ItemPadX-tw, ry+r.RowPitch/2, r.FontSize, col)
		} else {
			in.paintText(pc, f.Name, r.ItemPadX, ry+r.RowPitch/2, r.FontSize, col)
		}
	}
}

func (in *UploadInstanceWidget) paintCards(pc *rendering.PaintContext, w float64, files []UploadFile) {
	r := in.r
	card := r.CardSize
	cols := in.cardCols()
	for i, f := range files {
		cx := float64(i%cols) * (card + r.CardGap)
		cy := float64(i/cols) * (card + r.CardGap)
		dx := in.mx(cx, card)
		if in.props.ListType == UploadListPictureCircle {
			rendering.FillCircle(pc, dx+card/2, cy+card/2, card/2, r.FillTertiary.R, r.FillTertiary.G, r.FillTertiary.B, 1)
			rendering.StrokeCircle(pc, dx+card/2, cy+card/2, card/2, 1, r.Border.R, r.Border.G, r.Border.B, r.Border.A)
		} else {
			rendering.FillRoundRect(pc, dx, cy, card, card, r.RadiusLGx, r.FillTertiary.R, r.FillTertiary.G, r.FillTertiary.B, 1)
			rendering.StrokeRectBorder(pc, dx, cy, card, card, r.RadiusLGx, 1, r.Border.R, r.Border.G, r.Border.B, r.Border.A)
		}
		// 缩略图占位（禁图）：内缩 9、边长 84；错误态居中渲染 picture 图标 + 底部文件名。
		thumbX := cx + r.CardInset
		thumbY := cy + r.CardInset
		if in.props.ListType == UploadListPictureCircle {
			rendering.FillCircle(pc, dx+card/2, cy+card/2, r.CardThumb/2, r.ThumbBg.R, r.ThumbBg.G, r.ThumbBg.B, 1)
		} else {
			rendering.FillRoundRect(pc, in.mx(thumbX, r.CardThumb), thumbY, r.CardThumb, r.CardThumb, r.RadiusSM, r.ThumbBg.R, r.ThumbBg.G, r.ThumbBg.B, 1)
		}
		if f.Status == UploadStatusError {
			iconCy := thumbY + r.CardThumb/2 - 6
			nameCy := thumbY + r.CardThumb - 11
			paintIconAt(pc, uploadFileIcon(f), in.mxc(thumbX+r.CardThumb/2)-15, iconCy, 30, r.PlaceholderColor)
			in.paintCenteredIn(pc, f.Name, thumbX, r.CardThumb, nameCy, r.FontSize, r.TextColor)
		} else {
			paintIconAt(pc, uploadFileIcon(f), in.mxc(thumbX+r.CardThumb/2)-12, thumbY+r.CardThumb/2, 24, r.PlaceholderColor)
		}
		if f.Status == UploadStatusUploading {
			railX := thumbX + 2
			railW := r.CardThumb - 4
			railY := thumbY + r.CardThumb - 3
			rendering.FillRect(pc, in.mx(railX, railW), railY, railW, r.ProgressLine, r.FillTertiary.R, r.FillTertiary.G, r.FillTertiary.B, 1)
			tw := railW * clamp01(f.Percent/100)
			rendering.FillRect(pc, in.mx(railX, tw), railY, tw, r.ProgressLine, r.Primary.R, r.Primary.G, r.Primary.B, 1)
		}
		if i == in.hover {
			overlay := theme.Color{R: 0, G: 0, B: 0, A: 0.15}
			if in.props.ListType == UploadListPictureCircle {
				rendering.FillCircle(pc, dx+card/2, cy+card/2, card/2, overlay.R, overlay.G, overlay.B, overlay.A)
			} else {
				rendering.FillRoundRect(pc, dx, cy, card, card, r.RadiusLGx, overlay.R, overlay.G, overlay.B, overlay.A)
			}
			actionCy := cy + card - 20
			paintIconAt(pc, "eye", in.mx(cx+16, 16), actionCy, 16, themeColorWhite)
			paintIconAt(pc, "delete", in.mx(cx+card-32, 16), actionCy, 16, themeColorWhite)
		}
	}
	if UploadTriggerVisible(len(files), in.props.MaxCount) {
		ti := len(files)
		cx := float64(ti%cols) * (card + r.CardGap)
		cy := float64(ti/cols) * (card + r.CardGap)
		dx := in.mx(cx, card)
		if in.props.ListType == UploadListPictureCircle {
			rendering.StrokeCircle(pc, dx+card/2, cy+card/2, card/2, 1, r.Border.R, r.Border.G, r.Border.B, r.Border.A)
		} else {
			drawDashedBorder(pc, dx, cy, card, card, r.RadiusLGx, r.Border)
		}
		paintIconAt(pc, "plus", in.mxc(cx+card/2)-r.TriggerIcon/2, cy+card/2, r.TriggerIcon, r.PlaceholderColor)
	}
}

var themeColorWhite = theme.Color{R: 1, G: 1, B: 1, A: 1}

func uploadFileIcon(f UploadFile) string {
	name := strings.ToLower(f.Name)
	switch {
	case strings.HasSuffix(name, ".pdf"):
		return "file-pdf"
	case strings.HasSuffix(name, ".doc"), strings.HasSuffix(name, ".docx"):
		return "file-word"
	case strings.HasSuffix(name, ".xls"), strings.HasSuffix(name, ".xlsx"):
		return "file-excel"
	case strings.HasSuffix(name, ".zip"), strings.HasSuffix(name, ".rar"):
		return "file-zip"
	case IsUploadImage(f.Name, f.Type):
		return "picture"
	}
	return "file"
}

// drawDashedBorder draws a dashed rounded border with axis-aligned dashes.
func drawDashedBorder(pc *rendering.PaintContext, x, y, w, h, radius float64, col theme.Color) {
	dash, gap := 6.0, 4.0
	for dx := 0.0; dx < w; dx += dash + gap {
		segW := minF(dash, w-dx)
		rendering.FillRect(pc, x+dx, y, segW, 1, col.R, col.G, col.B, col.A)
		rendering.FillRect(pc, x+dx, y+h-1, segW, 1, col.R, col.G, col.B, col.A)
	}
	for dy := 0.0; dy < h; dy += dash + gap {
		segH := minF(dash, h-dy)
		rendering.FillRect(pc, x, y+dy, 1, segH, col.R, col.G, col.B, col.A)
		rendering.FillRect(pc, x+w-1, y+dy, 1, segH, col.R, col.G, col.B, col.A)
	}
}

func (in *UploadInstanceWidget) paintCentered(pc *rendering.PaintContext, text string, w, cy, fontSize float64, col theme.Color) {
	tw := measureLabel(in.ctx, text, fontSize, col)
	in.paintText(pc, text, (w-tw)/2, cy, fontSize, col)
}

func (in *UploadInstanceWidget) paintCenteredIn(pc *rendering.PaintContext, text string, x, w, cy, fontSize float64, col theme.Color) {
	tw := measureLabel(in.ctx, text, fontSize, col)
	in.paintText(pc, text, x+(w-tw)/2, cy, fontSize, col)
}

func (in *UploadInstanceWidget) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{
		Text:  text,
		Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400},
		Seed:  in.ctx.Theme,
		Face:  in.ctx.Face,
	})
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, x, cy-th/2)
}

// Outer returns the render root.
func (in *UploadInstanceWidget) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the control edges.
func (in *UploadInstanceWidget) Size() (float64, float64) {
	return in.width(), in.heightFor(in.core.FileList())
}

// updateProps swaps props and refreshes.
func (in *UploadInstanceWidget) updateProps(p UploadProps) {
	in.props = p
	in.core.Update(in.ctx, p)
	in.refresh()
}

// truncName truncates a name to max runes with ellipsis.
func truncName(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}
