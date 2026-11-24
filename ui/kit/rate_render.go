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

// rate_render.go — Rate 实例模式（Switch 同款：region 五态机 + 分层 opacity
// 活态——empty=bg 层 / full=active 层 / half=bg 层+左半 clip active 层，
// toggle 零重建；hover 星预览/scale 动效挂账 DIFF）。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// rateStarFace is one star's three-layer faces（bg/active/clip-active）.
type rateStarFace struct {
	bg      *rendering.RenderOpacity // 空星层（starBg 色）
	active  *rendering.RenderOpacity // 满星层（starColor 色）
	halfAct *rendering.RenderOpacity // 左半 clip 层（allowHalf；nil=整星）
}

// RateInstance owns one mounted Rate render tree.
type RateInstance struct {
	props   RateProps
	ctx     ScopeCtx
	r       ResolvedRate
	value   float64 // 非受控活值（受控时读 props.Value）
	stars   []rateStarFace
	region  *behavior.InteractiveRegion
	tracked *rendering.RenderBox
	outer   rendering.RenderObject
}

// BuildRate constructs one rate render subtree.
func BuildRate(ctx ScopeCtx, p RateProps) *RateInstance {
	c := ctx.Normalize()
	in := &RateInstance{props: p, ctx: c, r: ResolveRate(c.Theme, p)}
	in.value = p.DefaultValue
	in.refresh()
	return in
}

// Value reports the live value face.
func (in *RateInstance) Value() float64 {
	if in.props.ValueSet {
		return in.props.Value
	}
	return in.value
}

// refresh rebuilds all paint surfaces（根链身份稳定：三层 opacity 活态翻转）.
func (in *RateInstance) refresh() {
	p := in.props
	r := in.r
	canvas := rendering.NewAbsoluteBox(r.Width, r.Height)
	in.stars = make([]rateStarFace, 0, r.Count)
	for i := 0; i < r.Count; i++ {
		face := in.buildStar(i)
		canvas.Place(face.bg, float64(i)*(r.StarSize+r.Gap), 0)
		canvas.Place(face.active, float64(i)*(r.StarSize+r.Gap), 0)
		if face.halfAct != nil {
			canvas.Place(face.halfAct, float64(i)*(r.StarSize+r.Gap), 0)
		}
		in.stars = append(in.stars, face)
	}
	in.tracked = prim.NewCustomPaint(r.Width, r.Height, func(pc *rendering.PaintContext, size rendering.Size) {}, true, canvas)
	in.tracked.SetDebugName("rate-track-" + p.TrackID)

	outer := rendering.RenderObject(in.tracked)
	if !p.Disabled {
		in.region = behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Label: p.TrackID, Disabled: false,
		}, in.tracked)
		in.region.SetDebugName("rate-" + p.TrackID)
		in.region.OnTap = in.toggle
		outer = in.region
	}
	in.outer = outer
	in.syncFaces()
}

// buildStar builds one star's three layers（icon glyph 或文本面）.
func (in *RateInstance) buildStar(index int) rateStarFace {
	r := in.r
	iconName := r.CharacterIcon
	text := r.CharacterText
	if v, ok := r.CharacterIconsByIndex[index]; ok {
		iconName = v
		text = ""
	}
	if v, ok := r.CharacterTextsByIndex[index]; ok {
		text = v
		iconName = ""
	}
	size := r.StarSize
	buildGlyph := func(c theme.Color) rendering.RenderObject {
		if iconName != "" {
			ip := IconProps{Name: iconName, Variant: "filled"}
			ip.Size, ip.SizeSet = size, true
			ip.Color, ip.ColorSet = colorString(c), true
			return BuildIconBox(in.ctx, ip, size, "rate-star").Outer
		}
		lb := prim.NewLabel(prim.LabelProps{
			Text:  text,
			Style: prim.TextStyle{FontSize: size, Color: c, HasColor: true, Weight: 400, LineMult: 1},
			Seed:  in.ctx.Theme,
			Face: in.ctx.Face,
		})
		lb.SetDebugName("rate-char")
		return lb
	}
	opacityNode := func(child rendering.RenderObject) *rendering.RenderOpacity {
		op := prim.NewOpacity(1, child)
		op.FixedWidth, op.FixedHeight = size, size
		return op
	}
	face := rateStarFace{
		bg:     opacityNode(buildGlyph(r.StarBg)),
		active: opacityNode(buildGlyph(r.StarColor)),
	}
	face.bg.SetDebugName("rate-star-bg")
	face.active.SetDebugName("rate-star-active")
	if in.props.AllowHalf {
		clip := rendering.NewRenderClipRRect(face.active)
		clip.FixedWidth, clip.FixedHeight = size/2, size
		half := prim.NewOpacity(1, clip)
		half.FixedWidth, half.FixedHeight = size/2, size
		half.SetDebugName("rate-star-half")
		face.halfAct = half
	}
	return face
}

// syncFaces flips the three-layer opacities per live value（零重建）.
func (in *RateInstance) syncFaces() {
	v := in.Value()
	for i, face := range in.stars {
		full := v >= float64(i+1)
		half := !full && in.props.AllowHalf && v >= float64(i)+0.5
		face.bg.SetOpacity(boolOpacity(!full))
		face.bg.MarkNeedsPaint()
		face.active.SetOpacity(boolOpacity(full))
		face.active.MarkNeedsPaint()
		if face.halfAct != nil {
			face.halfAct.SetOpacity(boolOpacity(half))
			face.halfAct.MarkNeedsPaint()
		}
	}
}

// toggle selects from the tap point（OnTapAt 通道：region 命中点 →
// RateStarStep 半区/整星解析；allowClear 点击已选值清零——rc-rate 语义）.
func (in *RateInstance) toggle() {
	if in.region == nil {
		return
	}
	x, _ := in.region.HitPoint()
	if x < 0 {
		return
	}
	next := in.r.RateStarStep(x, in.props.AllowHalf)
	clear := true
	if !in.props.AllowClearSet || in.props.AllowClear {
		clear = true
	} else {
		clear = false
	}
	if clear && next == in.Value() {
		next = 0
	}
	in.setValue(next)
}

func (in *RateInstance) setValue(next float64) {
	if !in.props.ValueSet {
		in.value = next
	}
	if in.props.OnChange != nil {
		in.props.OnChange(next)
	}
	in.syncFaces()
}

// Outer returns the render root.
func (in *RateInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the rate row edges.
func (in *RateInstance) Size() (float64, float64) { return in.r.Width, in.r.Height }

// updateProps swaps props and refreshes.
func (in *RateInstance) updateProps(p RateProps) {
	in.props = p
	in.r = ResolveRate(in.ctx.Theme, p)
	in.refresh()
}

func boolOpacity(b bool) float64 {
	if b {
		return 1
	}
	return 0
}