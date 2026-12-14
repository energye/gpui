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

import "testing"

func TestColorPickerHandlerHoverScale(t *testing.T) {
	in := BuildColorPicker(DefaultScopeCtx(), DefaultColorPickerProps())
	if in.handlerSize() != in.r.HandlerSizeSM {
		t.Fatalf("rest handler = %v want SM", in.handlerSize())
	}
	in.panelHover = true
	if in.handlerSize() != in.r.HandlerSize {
		t.Fatalf("hover handler = %v want default", in.handlerSize())
	}
}
