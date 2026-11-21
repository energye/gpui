//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

// typography_render.go — 实例组装根（rendering 层组合，Flutter 组合语义）：
//
//	操作符行(placement) [操作符…] [主视觉 chip|裸文本+suffix…]
//
// 装饰（mark/code/keyboard）走 DecoratedBox 收缩 chip（文本宽小块——
// Flutter Text + DecoratedBox 组合语义）；suffix 为独立尾段文本（antd
// 语义：suffix 不被省略截断，始终可见）；操作符（copy/edit/expand）=
// InteractiveRegion 包图标/文案（antd 操作栏 DOM 语义的桌面组合等价）；
// Link OnClick = InteractiveRegion 包主视觉。
//
// 绑定：scope.Attach 的 Root=本组装根（SetState relay 打根，容器标脏
// 全树重排/重画）；inst.node 仍指主 RenderText（内部直接操作）。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// typoOperator is one action button in the operator row.
type typoOperator struct {
	widget rendering.RenderObject
}

// buildTypographyRoot assembles the instance render root.
// in.node = 主 RenderText；返回值 = Attach 的 Root。
func buildTypographyRoot(in *TypographyInstance, disabled bool, p TypographyProps, res ResolvedTypography, label *rendering.RenderText) rendering.RenderObject {
	// ---- 主视觉：装饰 chip（Flutter Text+DecoratedBox 组合语义） ----
	var visual rendering.RenderObject = label
	switch {
	case p.Mark:
		visual = prim.NewDecoratedBox(0, 0, prim.DecorSpec{Bg: res.MarkBg}, label)
	case p.Code:
		// antd getResetStyles code: paddingInline 0.4em / paddingBlock 0.2em 0.1em,
		// bg rgba(150,150,150,0.1), border rgba(100,100,100,0.2), radius 3
		fs := res.FontSize
		if fs <= 0 {
			fs = 14
		}
		visual = prim.NewDecoratedBox(0, 0, prim.DecorSpec{
			Bg: res.ChipBg, Border: res.ChipBorder, BorderWidth: 1, Radius: res.ChipRadius,
		}, prim.NewPaddingBox(rendering.Insets{
			Left: fs * 0.4, Right: fs * 0.4, Top: fs * 0.2, Bottom: fs * 0.1,
		}, label))
	case p.Keyboard:
		// antd getResetStyles kbd: paddingBlock 0.15em 0.1em, bg rgba(150,150,150,0.06),
		// borderBottomWidth 2, radius 3
		fs := res.FontSize
		if fs <= 0 {
			fs = 14
		}
		visual = prim.NewDecoratedBox(0, 0, prim.DecorSpec{
			Bg: res.KbdBg, Border: res.ChipBorder, BorderWidth: 1,
			BorderBottomWidth: 2, Radius: res.ChipRadius,
		}, prim.NewPaddingBox(rendering.Insets{
			Left: fs * 0.4, Right: fs * 0.4, Top: fs * 0.15, Bottom: fs * 0.1,
		}, label))
	}

	// ---- 操作符行（copy/edit/expand；antd 操作栏组合语义） ----
	var ops []rendering.RenderObject
	if p.Copyable.On && !disabled {
		ops = append(ops, newTypoIconButton(in, p, res, "copy", func() { in.Copy() }))
	}
	// edit 操作符待回填（C12 分期）：编辑态渲染依赖 textarea 输入件（F3
	// 未建）——点了编辑框不出现=虚假交互，输入件回补后按 spec 开放。
	// if p.Editable.On && !disabled {
	// 	ops = append(ops, newTypoIconButton(in, p, res, "edit", func() { in.StartEditing() }))
	// }
	if p.Ellipsis.On && p.Ellipsis.Expandable {
		ops = append(ops, newTypoExpandButton(in, p, res))
	}

	// ---- Link 点击区（Flutter GestureDetector 包主视觉） ----
	if p.OnClick != nil && !disabled {
		region := behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Disabled: disabled, Label: "typography-link",
		}, visual)
		region.OnTap = p.OnClick
		visual = region
	}

	// ---- 行组装：操作符 placement + suffix（suffix 不被截断） ----
	main := visual
	var suf rendering.RenderObject
	if p.Ellipsis.On && p.Ellipsis.Suffix != "" {
		suf = newTypoSuffixText(p.Ellipsis.Suffix, res)
	}

	if len(ops) == 0 && suf == nil {
		return main // 裸文本保底（旧行为/最简绑定）
	}

	gap := res.OperatorGap
	opRow := func() rendering.RenderObject {
		items := make([]rendering.FlexItem, 0, len(ops))
		for _, o := range ops {
			items = append(items, rendering.FlexItem{Child: o})
		}
		return rendering.NewRenderFlex(true, gap, rendering.FlexAlignCenter, false, items)
	}

	var items []rendering.FlexItem
	if p.ActionsPlacement == TypographyActionsStart {
		items = append(items, rendering.FlexItem{Child: opRow()})
	}
	mainItem := rendering.FlexItem{Child: main}
	if len(ops) > 0 || suf != nil {
		mainItem.Flex = 1 // 主内容吃剩余宽（截断语义在 flex 宽内生效）
	}
	items = append(items, mainItem)
	if p.ActionsPlacement != TypographyActionsStart {
		if len(ops) > 0 {
			items = append(items, rendering.FlexItem{Child: opRow()})
		}
	}
	if suf != nil {
		items = append(items, rendering.FlexItem{Child: suf})
	}
	return rendering.NewRenderFlex(true, gap, rendering.FlexAlignCenter, false, items)
}

// newTypoIconButton builds one icon operator: InteractiveRegion(OnTap) 包
// 图标 RenderBox（Copied 态切 CheckOutlined，paint 闭包读实例态）。
func newTypoIconButton(in *TypographyInstance, p TypographyProps, res ResolvedTypography, icon string, onTap func()) rendering.RenderObject {
	const iconSize = 14
	name := icon
	if icon == "copy" && in.Copied() {
		name = "check" // antd 语义：拷贝成功态换勾
	}
	painter := IconPainterForSpec(IconPaintSpec{
		Name: name, Size: iconSize, Main: res.Color,
	})
	box := rendering.NewRenderBox()
	box.FixedWidth, box.FixedHeight = iconSize+2*res.OperatorGap, iconSize+2*res.OperatorGap
	box.OnPaint = func(pc *rendering.PaintContext, size rendering.Size) {
		if pc == nil {
			return
		}
		painter(pc, size)
	}
	region := behavior.NewInteractiveRegion(behavior.InteractiveConfig{
		Disabled: p.Disabled, Focusable: true, Label: "typography-" + name,
	}, box)
	region.OnTap = onTap
	return region
}

// newTypoExpandButton builds the 展开/收起 text operator（antd expandable
// symbol 的桌面文本等价，locale 文案走 Resolve 输出）。
func newTypoExpandButton(in *TypographyInstance, p TypographyProps, res ResolvedTypography) rendering.RenderObject {
	text := rendering.NewRenderText(res.ExpandCopy)
	text.SetFontSize(res.FontSize)
	text.SetColor(res.Color.R, res.Color.G, res.Color.B, res.Color.A)
	text.SetDecoration(prim.DecorationUnderline)
	region := behavior.NewInteractiveRegion(behavior.InteractiveConfig{
		Disabled: p.Disabled, Focusable: true, Label: "typography-expand",
	}, text)
	region.OnTap = func() { in.ToggleExpand() }
	return region
}

// newTypoSuffixText builds the always-visible suffix tail（antd suffix
// 语义：不参与省略截断）。
func newTypoSuffixText(s string, res ResolvedTypography) rendering.RenderObject {
	t := rendering.NewRenderText(s)
	t.SetFontSize(res.FontSize)
	t.SetColor(res.Color.R, res.Color.G, res.Color.B, res.Color.A)
	return t
}

// detectEllipsis 查询省略状态并触发 OnEllipsis（状态变化沿）。查询读
// 主 label 的 IsOverflowed（ensureLayout 幂等）；调用点=Update 后与
// expanded 翻转后（布局尚未重算的第一帧误差记录为已知局限）。
func (in *TypographyInstance) detectEllipsis() {
	if in == nil || in.node == nil || in.relay == nil {
		return
	}
	in.mu.Lock()
	p := in.props
	last := in.lastEllipsed
	in.mu.Unlock()
	if !p.Ellipsis.On {
		return
	}
	cur := in.node.IsOverflowed()
	if cur == last {
		return
	}
	in.mu.Lock()
	in.lastEllipsed = cur
	in.mu.Unlock()
	if cb := p.Ellipsis.OnEllipsis; cb != nil {
		cb(cur)
	}
}
