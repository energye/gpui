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

import (
	"testing"

	"github.com/energye/gpui/ui/theme"
)

func TestPopconfirmGeometryThemes(t *testing.T) {
	cases := []struct {
		name   string
		tokens theme.Tokens
		wantH  float64
		iconW  float64
		iconH  float64
		btnH   float64
		msgGap float64
	}{
		{"default", theme.DefaultTokens(), 104, 22, 22, 24, 8},
		{"dark", theme.DarkTokens(), 104, 22, 22, 24, 8},
		{"compact", theme.CompactTokens(), 93, 16, 20, 21, 4},
		{"dark-compact", theme.DarkCompactTokens(), 93, 16, 20, 21, 4},
	}
	for _, c := range cases {
		p := DefaultPopconfirmProps()
		p.Title = "Delete the task"
		p.Description = "Are you sure to delete this task?"
		p.OkText = "Yes"
		p.CancelText = "No"
		in := BuildPopconfirm(DefaultScopeCtx().WithTheme(c.tokens), p)
		if in.r.IconW != c.iconW || in.r.IconH != c.iconH || in.r.BtnH != c.btnH || in.r.MsgGap != c.msgGap {
			t.Fatalf("%s geometry icon=%v/%v btnH=%v msgGap=%v want %v/%v/%v/%v", c.name, in.r.IconW, in.r.IconH, in.r.BtnH, in.r.MsgGap, c.iconW, c.iconH, c.btnH, c.msgGap)
		}
		if _, h := in.BubbleSize(); h != c.wantH {
			t.Fatalf("%s bubble h = %v want %v", c.name, h, c.wantH)
		}
	}
}

func TestPopconfirmIconName(t *testing.T) {
	if g, th := PopconfirmIconName(""); g != "exclamation-circle" || th != "filled" {
		t.Fatalf("default icon = %v/%v", g, th)
	}
	if g, th := PopconfirmIconName("QuestionCircleOutlined"); g != "question-circle" || th != "outlined" {
		t.Fatalf("custom icon = %v/%v", g, th)
	}
	if g, th := PopconfirmIconName("not-a-real-icon"); g != "exclamation-circle" || th != "filled" {
		t.Fatalf("unknown icon fallback = %v/%v", g, th)
	}
}

func TestPopconfirmLocaleDefaults(t *testing.T) {
	if ok, cancel := ResolvePopconfirmLocale("zh-CN"); ok != "确定" || cancel != "取消" {
		t.Fatalf("zh labels = %v/%v", ok, cancel)
	}
	if ok, cancel := ResolvePopconfirmLocale("en-US"); ok != "OK" || cancel != "Cancel" {
		t.Fatalf("en labels = %v/%v", ok, cancel)
	}
}

// Content/Icon Widget 槽进入气泡内容树并按测量尺寸参与布局。
func TestPopconfirmContentIconWidgets(t *testing.T) {
	p := DefaultPopconfirmProps()
	p.TrackID = "popc-test"
	p.Open = true
	p.OpenSet = true
	p.ContentWidget = TrackedRect("popc-content-node", Text("custom content"))
	p.IconWidget = TrackedRect("popc-icon-node", Text("icon"))
	in := BuildPopconfirm(DefaultScopeCtx(), p)
	in.SetWidgetSizes(120, 20, 24, 24)
	ro, release := HeadlessTree(in.popupContentWidget(), 400, 300)
	defer release()
	rects := TrackedRects(ro)
	if _, ok := rects["popc-content-node"]; !ok {
		t.Fatal("content widget missing")
	}
	if _, ok := rects["popc-icon-node"]; !ok {
		t.Fatal("icon widget missing")
	}
	if w, h := in.BubbleSize(); w < 120 || h < 20 {
		t.Fatalf("bubble size = %vx%v", w, h)
	}
}
