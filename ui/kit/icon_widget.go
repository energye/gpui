//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

// BuildIcon is the sole icon construction entry (WIDGET_MODEL Build):
// pure function of (ctx, props) — the declarative replacement for the
// instance shell. Probes and hosts read the returned IconSpec.
func BuildIcon(ctx ScopeCtx, props IconProps) IconSpec {
	return ResolveIconSpec(ctx, props)
}

// NewIcon builds with the default context (convenience for tests/demos).
func NewIcon(name string) IconSpec {
	return BuildIcon(DefaultScopeCtx(), DefaultIconProps(name))
}
