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

// math_shared.go — 组件共用的标量插值 helper。

// lerp linearly interpolates a→b by t.
func lerp(a, b, t float64) float64 { return a + (b-a)*t }
