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

import (
	"sync"

	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/semantics"
)

// DividerInstance is one mounted Divider (WIDGET_MODEL State facet). Divider
// is stateless: no WidgetState bits, no SetState, no ticker. The only dirty
// path is a props/context update, declared through dividerDirty.
type DividerInstance struct {
	props DividerProps
	ctx   scope.Ctx
	node  rendering.RenderObject
	relay scope.DirtyRelay

	mu      sync.Mutex
	mounted bool
}

const dividerStateProps scope.WidgetState = 1 << 16

var dividerDirty = scope.DirtyTable{LayoutBits: dividerStateProps}

// newDividerInstance builds the render node at mount time.
func newDividerInstance(ctx scope.Ctx, p DividerProps) *DividerInstance {
	ctx = ctx.Normalize()
	return &DividerInstance{props: p, ctx: ctx, node: BuildDividerNode(ctx, p)}
}

// BuildDivider is the component construction entry. It welds the binding
// (scope.Instance + WidgetNode) like every kit component.
func BuildDivider(ctx scope.Ctx, p DividerProps) (*DividerInstance, *scope.WidgetNode) {
	in := newDividerInstance(ctx, p)
	node := scope.Attach(in, DividerSubscribedAspects()...)
	in.Mount(in.ctx, node)
	return in, node
}

// Mount snapshots ctx/relay (binding contract).
func (in *DividerInstance) Mount(ctx scope.Ctx, relay scope.DirtyRelay) {
	if in == nil {
		return
	}
	in.mu.Lock()
	in.ctx = ctx.Normalize()
	in.relay = relay
	in.mounted = true
	if in.node == nil {
		in.node = BuildDividerNode(in.ctx, in.props)
	}
	in.mu.Unlock()
}

// UpdateCtx re-resolves the theme/size/dir context (InheritedWidget path).
func (in *DividerInstance) UpdateCtx(ctx scope.Ctx) {
	if in == nil {
		return
	}
	in.mu.Lock()
	in.ctx = ctx.Normalize()
	in.node = BuildDividerNode(in.ctx, in.props)
	relay := in.relay
	in.mu.Unlock()
	if relay != nil {
		relay.MarkStateDirty(dividerStateProps)
	}
}

// Update swaps Props and rebuilds the render tree.
func (in *DividerInstance) Update(ctx scope.Ctx, next DividerProps) {
	if in == nil {
		return
	}
	in.mu.Lock()
	in.ctx = ctx.Normalize()
	in.props = next
	in.node = BuildDividerNode(in.ctx, in.props)
	relay := in.relay
	in.mu.Unlock()
	if relay != nil {
		relay.MarkStateDirty(dividerStateProps)
	}
}

// Unmount ends the lifecycle (idempotent).
func (in *DividerInstance) Unmount() {
	if in == nil {
		return
	}
	in.mu.Lock()
	in.mounted = false
	in.relay = nil
	in.mu.Unlock()
}

// Node returns the render root (binding contract).
func (in *DividerInstance) Node() rendering.RenderObject {
	if in == nil {
		return nil
	}
	in.mu.Lock()
	defer in.mu.Unlock()
	return in.node
}

// DirtyClassOf declares the update path as layout (no interactive states).
func (in *DividerInstance) DirtyClassOf(changed scope.WidgetState) scope.DirtyClass {
	return dividerDirty.Classify(changed)
}

// DividerSubscribedAspects reports the Ctx aspects Divider reads.
func DividerSubscribedAspects() []scope.Aspect {
	return []scope.Aspect{scope.AspectTheme, scope.AspectSize, scope.AspectDir}
}

// Role reports separator for named dividers, none for decorative ones.
func (in *DividerInstance) Role() semantics.Role {
	if in == nil {
		return semantics.RoleNone
	}
	in.mu.Lock()
	label := in.props.AriaLabel
	in.mu.Unlock()
	if label == "" {
		return semantics.RoleNone
	}
	return semantics.RoleSeparator
}

// SemanticsNode returns the separator node, or nil for a decorative divider.
func (in *DividerInstance) SemanticsNode() *semantics.Node {
	if in == nil {
		return nil
	}
	in.mu.Lock()
	label := in.props.AriaLabel
	in.mu.Unlock()
	if label == "" {
		return nil
	}
	return semantics.New(semantics.RoleSeparator, label)
}

// TabStop reports false: dividers never take keyboard focus.
func (in *DividerInstance) TabStop() bool { return false }
