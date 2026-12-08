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

import "testing"

func TestConfigProviderVirtualScope(t *testing.T) {
	parent := DefaultScopeCtx()
	if !parent.Virtual {
		t.Fatal("default virtual must be true")
	}
	off := false
	child := configProviderWidget{props: ConfigProviderProps{Virtual: &off}}.ProvideScope(parent)
	if child.Virtual {
		t.Fatal("provider virtual=false not inherited")
	}
	on := true
	back := configProviderWidget{props: ConfigProviderProps{Virtual: &on}}.ProvideScope(child)
	if !back.Virtual {
		t.Fatal("nested provider virtual=true not inherited")
	}
	if !parent.Virtual {
		t.Fatal("parent scope mutated")
	}
}
