//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

import (
	"testing"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// TrackedRect 原语契约单测。K1 教训（2026-11-21）：renderWithChild 直接返回
// child 会让渲染节点与元素树父子归属错位 → 脏标记传播断链 → 帧完成 0 呈现。
// 本文件把「真包装节点」契约钉死，防回归。矩形数值与布局联动由 audit 车道
// （uitest geometry/fact 断言）覆盖，这里只测注册表与包装契约本身。

func TestTrackRegisterAndUnregister(t *testing.T) {
	child := prim.NewSizedBox(10, 10, nil)
	w := trackRectWidget{name: "probe-a", child: child}
	w.renderWithChild(&buildContext{}, child)
	if TrackedNode("probe-a") == nil {
		t.Fatal("注册失败: renderWithChild 后 TrackedNode 为空")
	}
	if _, ok := TrackedRects(child)["probe-a"]; !ok {
		t.Fatal("TrackedRects 未含已注册 id（child 作根直算）")
	}
	// child=nil 注销
	w.renderWithChild(&buildContext{}, nil)
	if TrackedNode("probe-a") != nil {
		t.Fatal("注销失败: nil child 后仍注册")
	}
	_ = w
}

func TestTrackWrapperIsRealNode(t *testing.T) {
	child := prim.NewSizedBox(10, 10, nil)
	w := trackRectWidget{name: "probe-b", child: child}
	out := w.renderWithChild(&buildContext{}, child)
	if out == nil {
		t.Fatal("包装节点为 nil")
	}
	if out == child {
		t.Fatal("契约违反: renderWithChild 直接返回 child（父子归属错位→K1 脏传播断链）")
	}
	found := false
	for _, c := range out.Children() {
		if c == child {
			found = true
		}
	}
	if !found {
		t.Fatal("包装节点未包含 child")
	}
	// 二次包装（update 场景）同样不得直返
	out2 := w.renderWithChild(&buildContext{}, out)
	if out2 == out {
		t.Fatal("契约违反: 更新路径直接返回旧包装节点")
	}
	w.renderWithChild(&buildContext{}, nil)
}

func TestTrackedRectsUnknownIdOmitted(t *testing.T) {
	child := prim.NewSizedBox(10, 10, nil)
	w := trackRectWidget{name: "probe-c", child: child}
	wrap := w.renderWithChild(&buildContext{}, child)
	root := prim.NewPaddingBox(prim.EdgeInsets{}, wrap)
	rects := TrackedRects(root)
	if _, ok := rects["probe-c"]; !ok {
		t.Fatal("根内已注册节点未被 TrackedRects 收录")
	}
	if _, ok := rects["probe-不存在"]; ok {
		t.Fatal("未注册 id 不应出现")
	}
	w.renderWithChild(&buildContext{}, nil)
}

// 编译期守住 renderWithChild 签名（rendering.RenderObject 进出）。
var _ func(BuildContext, rendering.RenderObject) rendering.RenderObject = trackRectWidget{}.renderWithChild
