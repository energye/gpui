package prim

import (
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// RulePattern selects the rail stroke pattern.
type RulePattern = rendering.RulePattern

const (
	// RuleSolid is a continuous line.
	RuleSolid = rendering.RuleSolid
	// RuleDashed is a dashed line.
	RuleDashed = rendering.RuleDashed
	// RuleDotted is a dotted line.
	RuleDotted = rendering.RuleDotted
)

// RuleSpec describes one divider rail.
type RuleSpec struct {
	Horizontal  bool
	Thickness   float64
	Color       theme.Color
	Pattern     RulePattern
	FixedLength float64
	OffsetY     float64
}

// NewRule builds a decorative horizontal/vertical rail.
func NewRule(spec RuleSpec) *rendering.RenderRule {
	r := rendering.NewRenderRule(spec.Horizontal, spec.Thickness, rendering.Color{
		R: spec.Color.R, G: spec.Color.G, B: spec.Color.B, A: spec.Color.A,
	}, spec.Pattern)
	r.FixedLength = spec.FixedLength
	r.OffsetY = spec.OffsetY
	return r
}

// SetRuleFixedLength pins the rail main-axis length after construction.
func SetRuleFixedLength(r *rendering.RenderRule, length float64) {
	if r != nil {
		r.FixedLength = length
		r.MarkNeedsLayout()
	}
}

// SetRuleOffsetY shifts a vertical rail's paint origin.
func SetRuleOffsetY(r *rendering.RenderRule, offset float64) {
	if r != nil {
		r.OffsetY = offset
		r.MarkNeedsPaint()
	}
}
