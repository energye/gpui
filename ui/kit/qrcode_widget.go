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
	"github.com/energye/gpui/ui/kit/internal/scope"
)

// BuildQRCode is the imperative construction entry (G7 能力窗/宿主直接取实例
// 做矩阵/布局查询）。声明式组件入口见 QRCode(props) Widget。
func BuildQRCode(ctx scope.Ctx, props QRCodeProps) *QRCodeInstance {
	return BuildQRCodeTree(ctx, props)
}

// BuildQRCodeWithGenerate binds a custom encode implementation.
// Components keep working unchanged: only the generate config swaps.
func BuildQRCodeWithGenerate(ctx scope.Ctx, props QRCodeProps, gen QRCodeGenerateConfig) *QRCodeInstance {
	in := BuildQRCodeTree(ctx, props)
	if gen != nil {
		in.gen = gen
		in.reencode()
		if in.base != nil {
			in.base.MarkNeedsPaint()
		}
	}
	return in
}

// QRCodeSubscribedAspects reports Ctx aspects the QR code reads.
func QRCodeSubscribedAspects() []scope.Aspect {
	return []scope.Aspect{
		scope.AspectTheme,
		scope.AspectLocale,
	}
}
