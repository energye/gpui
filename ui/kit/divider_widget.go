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

import "github.com/energye/gpui/ui/rendering"

// dividerWidget adapts the component Build to the Widget tree.
type dividerWidget struct{ props DividerProps }

// Divider builds an antd Divider as a Widget.
func Divider(props DividerProps) Widget { return dividerWidget{props: props} }

func (w dividerWidget) Render(ctx BuildContext) rendering.RenderObject {
	p := w.props
	if p.Face == nil {
		p.Face = ctx.Face()
	}
	// Declarative: pure function of (props, ctx) — no instance shell, no
	// private dirty relay. The Element tree owns update/rebuild.
	return BuildDividerNode(ctx.ScopeCtx(), p)
}
