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

// border_beam_props.go — BorderBeam 配置面（官方 BorderBeamProps：children/
// color/duration/lineWidth/outset/size + 控制器事实面）。

// BorderBeamStop is one gradient stop（官方 { color, percent }；percent 0~100）.
type BorderBeamStop struct {
	Color   string
	Percent float64
}

// BorderBeamProps configures one antd BorderBeam.
type BorderBeamProps struct {
	// Child 被装饰容器（官方 children；gpui 单子件）.
	Child Widget
	// Color 单色流光；为空则用主题色（colorPrimary→colorPrimaryHover）.
	Color string
	// Gradient 渐变停靠点数组（优先于 Color；percent 0~100）.
	Gradient []BorderBeamStop
	// Duration 绕一圈时间（秒，默认 6）.
	Duration float64
	// LineWidth 流光线宽（默认 1）.
	LineWidth float64
	// Outset 流光层相对容器边缘的外扩距离（默认 0；负值向外扩）.
	Outset float64
	// OutsetText 官方 number|string 的字符串形态（如 "-2px"/"1px"，优先）.
	OutsetText string
	// Size 流光可见段长度（默认 100）.
	Size float64
	// Radius 宿主容器圆角（官方由 DOM 计算读取；gpui 无 DOM 内省，
	// 显式传入；默认 0 = 直角）.
	Radius float64
	// Controller 事实面.
	Controller *BorderBeamController
	TrackID    string
}

// DefaultBorderBeamProps returns antd 6.5.1 aligned defaults.
func DefaultBorderBeamProps() BorderBeamProps {
	return BorderBeamProps{Duration: 6, LineWidth: 1, Size: 100}
}

// BorderBeamController exposes resolved facts for facts/demos.
type BorderBeamController struct{ st *borderBeamState }

func (c *BorderBeamController) res() BorderBeamResolved {
	if c == nil || c.st == nil {
		return BorderBeamResolved{}
	}
	return c.st.res
}

func (c *BorderBeamController) LineWidth() float64 { return c.res().LineWidth }
func (c *BorderBeamController) Size() float64      { return c.res().Size }
func (c *BorderBeamController) Duration() float64  { return c.res().Duration }
func (c *BorderBeamController) Outset() float64    { return c.res().Outset }
func (c *BorderBeamController) Radius() float64    { return c.res().Radius }

// Stops reports the gradient stop count.
func (c *BorderBeamController) Stops() int {
	if c == nil || c.st == nil {
		return 0
	}
	return len(c.st.res.Stops)
}

// Visible reports whether the beam is shown (0/1; reduced-motion → 0).
func (c *BorderBeamController) Visible() int {
	if c == nil || c.st == nil {
		return 0
	}
	if c.st.node != nil && c.st.node.Visible {
		return 1
	}
	return 0
}

// Animating reports whether the by-ticker animation runs (0/1).
func (c *BorderBeamController) Animating() int {
	if c == nil || c.st == nil {
		return 0
	}
	if c.st.ticker != nil {
		return 1
	}
	return 0
}