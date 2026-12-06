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

// wave_paint.go — antd Wave 点击波纹的共享绘制器（Button/Checkbox/Radio/
// Switch 共用）：box-shadow spread 0→6px（motionEaseOutCirc），opacity
// 0.2→0（2s）；颜色取边框色（无效则底色）。动效由各组件状态 ticker 驱动。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// wavePaint owns one component's ripple state + paint.
type wavePaint struct {
	wave  *behavior.Wave
	color theme.Color
}

func (w *wavePaint) ensure() *behavior.Wave {
	if w.wave == nil {
		w.wave = behavior.NewWave()
	}
	return w.wave
}

// Start begins a post-tap ripple when allowed（disabled/loading/text-link/
// reduced-motion suppressed by behavior.CanWave）.
func (w *wavePaint) Start(motion scope.MotionConfig, cfg behavior.WaveConfig, border, bg theme.Color) bool {
	if w == nil {
		return false
	}
	if !w.ensure().Start(motion, cfg) {
		return false
	}
	w.color = behavior.WaveColor(border, bg, cfg.HasBorder)
	return true
}

// Tick advances the ripple and reports whether it is still running.
func (w *wavePaint) Tick(dt float64) bool {
	if w == nil || w.wave == nil {
		return false
	}
	return w.wave.Tick(dt)
}

// Running reports an active ripple.
func (w *wavePaint) Running() bool { return w != nil && w.wave != nil && w.wave.IsRunning() }

// Paint draws the outward halo ring（box-shadow 0 0 0 spread color）。
func (w *wavePaint) Paint(pc *rendering.PaintContext, x, y, width, height, radius float64) {
	if w == nil || w.wave == nil || !w.wave.IsRunning() {
		return
	}
	spread := w.wave.Radius()
	alpha := w.wave.Alpha()
	if spread <= 0 || alpha <= 0 {
		return
	}
	c := w.color
	// Stroke path 位于外扩半宽处：ring 覆盖 [0, spread] 的外侧一圈。
	rendering.StrokeRoundRect(pc, x-spread/2, y-spread/2, width+spread, height+spread,
		radius+spread/2, spread, c.R, c.G, c.B, alpha)
}
