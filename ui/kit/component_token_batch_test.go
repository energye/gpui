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

	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/theme"
)

func tokenSeed(comp string, kv map[string]string) theme.Tokens {
	return theme.DefaultTokens().WithComponentTokens(map[string]map[string]string{comp: kv})
}

func TestAlertComponentTokens(t *testing.T) {
	seed := tokenSeed("Alert", map[string]string{
		"defaultPadding": "4px 6px", "withDescriptionPadding": "10px 12px", "withDescriptionIconSize": "30",
	})
	r := ResolveAlert(seed, AlertProps{Title: "T", Description: "D"})
	if r.PadV != 4 || r.PadH != 6 || r.WithDescPadV != 10 || r.WithDescPadH != 12 || r.DescIconSize != 30 {
		t.Fatalf("alert tokens = %+v", r)
	}
}

func TestCalendarComponentTokens(t *testing.T) {
	seed := tokenSeed("Calendar", map[string]string{
		"yearControlWidth": "100", "monthControlWidth": "90", "miniContentHeight": "300",
		"fullBg": "#123456", "fullPanelBg": "#234567", "itemActiveBg": "#345678",
	})
	r := ResolveCalendar(seed, CalendarProps{})
	if r.YearSelectW != 100 || r.MonthSelectW != 90 || r.MiniContentH != 300 {
		t.Fatalf("calendar geometry tokens = %+v", r)
	}
	if colorString(r.Bg) != "#123456" || colorString(r.PanelBg) != "#234567" || colorString(r.ItemActiveBg) != "#345678" {
		t.Fatalf("calendar color tokens = %s/%s/%s", colorString(r.Bg), colorString(r.PanelBg), colorString(r.ItemActiveBg))
	}
}

func TestDescriptionsComponentTokens(t *testing.T) {
	seed := tokenSeed("Descriptions", map[string]string{
		"labelBg": "#111111", "labelColor": "#222222", "titleColor": "#333333",
		"titleMarginBottom": "20", "itemPaddingBottom": "14", "itemPaddingEnd": "18",
		"colonMarginRight": "9", "colonMarginLeft": "3", "contentColor": "#444444",
	})
	r := ResolveDescriptions(seed, DescriptionsProps{})
	if r.TitleMarginBottom != 20 || r.ItemPaddingBottom != 14 || r.ItemPaddingEnd != 18 || r.ColonMarginRight != 9 || r.ColonMarginLeft != 3 {
		t.Fatalf("descriptions numeric tokens = %+v", r)
	}
	if colorString(r.LabelBg) != "#111111" || colorString(r.TitleColor) != "#333333" || colorString(r.ContentColor) != "#444444" {
		t.Fatalf("descriptions colors = %s/%s/%s", colorString(r.LabelBg), colorString(r.TitleColor), colorString(r.ContentColor))
	}
}

func TestSkeletonComponentTokens(t *testing.T) {
	seed := tokenSeed("Skeleton", map[string]string{
		"gradientFromColor": "#aaaaaa", "gradientToColor": "#bbbbbb",
		"titleHeight": "20", "blockRadius": "5", "paragraphMarginTop": "24", "paragraphLiHeight": "18",
	})
	r := ResolveSkeleton(seed, SkeletonProps{})
	if colorString(r.GradientFrom) != "#aaaaaa" || colorString(r.GradientTo) != "#bbbbbb" {
		t.Fatalf("skeleton colors = %s/%s", colorString(r.GradientFrom), colorString(r.GradientTo))
	}
	if r.TitleHeight != 20 || r.BlockRadius != 5 || r.ParaMarginTop != 24 || r.ParaLiHeight != 18 {
		t.Fatalf("skeleton geometry = %+v", r)
	}
}

func TestStatisticComponentTokens(t *testing.T) {
	seed := tokenSeed("Statistic", map[string]string{"titleFontSize": "18", "contentFontSize": "30"})
	r := ResolveStatistic(seed, DefaultStatisticProps())
	if r.TitleFontSize != 18 || r.ContentFontSize != 30 {
		t.Fatalf("statistic tokens = %+v", r)
	}
}

func TestTableComponentTokens(t *testing.T) {
	seed := tokenSeed("Table", map[string]string{"headerBg": "#101010", "rowHoverBg": "#202020", "headerSplitColor": "#303030"})
	r := ResolveTable(seed, DefaultTableProps())
	if colorString(r.HeaderBg) != "#101010" || colorString(r.RowHoverBg) != "#202020" || colorString(r.HeaderSplit) != "#303030" {
		t.Fatalf("table colors = %s/%s/%s", colorString(r.HeaderBg), colorString(r.RowHoverBg), colorString(r.HeaderSplit))
	}
}

func TestTimelineComponentTokens(t *testing.T) {
	seed := tokenSeed("Timeline", map[string]string{"tailColor": "#404040", "tailWidth": "3", "dotSize": "12", "itemPaddingBottom": "22"})
	r := ResolveTimeline(seed, DefaultTimelineProps())
	if colorString(r.TailColor) != "#404040" || r.TailWidth != 3 || r.DotSize != 12 || r.ItemPaddingBottom != 22 {
		t.Fatalf("timeline tokens = %+v", r)
	}
}

func TestAvatarComponentTokens(t *testing.T) {
	seed := tokenSeed("Avatar", map[string]string{
		"containerSize": "40", "containerSizeLG": "60", "textFontSize": "18", "textFontSizeLG": "22", "iconFontSize": "20",
	})
	r := ResolveAvatar(seed, DefaultAvatarProps())
	if r.Size != 40 || r.FontSize != 18 || r.IconSize != 20 {
		t.Fatalf("avatar tokens = %+v", r)
	}
	p := DefaultAvatarProps()
	p.Size = "large"
	if rl := ResolveAvatar(seed, p); rl.Size != 60 || rl.FontSize != 22 {
		t.Fatalf("avatar large tokens = %+v", rl)
	}
}

func TestBadgeComponentTokens(t *testing.T) {
	seed := tokenSeed("Badge", map[string]string{
		"indicatorHeight": "22", "indicatorHeightSM": "14", "dotSize": "8", "statusSize": "9",
		"textFontSize": "13", "textFontWeight": "600",
	})
	p := BadgeProps{Count: 5, CountSet: true}
	r := ResolveBadge(seed, p)
	if r.IndicatorHeight != 22 || r.DotSize != 8 || r.StatusSize != 9 || r.FontSize != 13 || r.FontWeight != 600 {
		t.Fatalf("badge tokens = %+v", r)
	}
	p.Size = BadgeSmall
	if rs := ResolveBadge(seed, p); rs.IndicatorHeight != 14 {
		t.Fatalf("badge SM height = %v", rs.IndicatorHeight)
	}
}

func TestConfigProviderRenderEmptyCascade(t *testing.T) {
	cp := configProviderWidget{props: ConfigProviderProps{RenderEmpty: func(name string) string { return "empty:" + name }}}
	ctx := cp.ProvideScope(scope.DefaultCtx())
	if !ctx.RenderEmptySet || ctx.RenderEmpty("Select") != "empty:Select" {
		t.Fatalf("renderEmpty cascade = %q set=%v", ctx.RenderEmpty("Select"), ctx.RenderEmptySet)
	}
}

func TestSkeletonParagraphWidthArray(t *testing.T) {
	p := DefaultSkeletonProps()
	p.ParagraphWidths = []string{"100%", "120", "61%"}
	r := ResolveSkeleton(theme.DefaultTokens(), p)
	if len(r.ParaWidths) != 3 || r.ParaWidths[1] != "120" {
		t.Fatalf("para widths = %v", r.ParaWidths)
	}
	if got := skeletonRowWidth("50%", 200); got != 100 {
		t.Fatalf("50%% of 200 = %v", got)
	}
	if got := skeletonRowWidth("120px", 200); got != 120 {
		t.Fatalf("120px = %v", got)
	}
}

func TestSkeletonElementSubcomponents(t *testing.T) {
	avatar := layoutWidget(t, SkeletonAvatar(SkeletonElementProps{}))
	button := layoutWidget(t, SkeletonButton(SkeletonElementProps{}))
	input := layoutWidget(t, SkeletonInput(SkeletonElementProps{}))
	if avatar.Width != 32 || avatar.Height != 32 {
		t.Fatalf("avatar = %vx%v", avatar.Width, avatar.Height)
	}
	if button.Width != 64 || button.Height != 32 {
		t.Fatalf("button = %vx%v", button.Width, button.Height)
	}
	if input.Width != 160 || input.Height != 32 {
		t.Fatalf("input = %vx%v", input.Width, input.Height)
	}
	image := layoutWidget(t, SkeletonImage(SkeletonElementProps{Size: "large", Shape: "circle"}))
	if image.Width != 96 || image.Height != 96 {
		t.Fatalf("image base = %vx%v want 96 (imageSizeBase*2)", image.Width, image.Height)
	}
}

func TestAlertBannerFace(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveAlert(seed, AlertProps{Title: "Warning text", Banner: true})
	if r.Type != AlertTypeWarning || r.Radius != 0 || r.BorderColor.A != 0 {
		t.Fatalf("banner face = type %s radius %v border %v", r.Type, r.Radius, r.BorderColor)
	}
	if colorString(r.Bg) != colorString(seed.ColorWarningBg) {
		t.Fatalf("banner bg = %s", colorString(r.Bg))
	}
}

func TestTimelineVariantDots(t *testing.T) {
	if got := TimelineVariant(DefaultTimelineProps()); got != "outlined" {
		t.Fatalf("default variant = %q", got)
	}
	p := DefaultTimelineProps()
	p.Variant = "filled"
	if got := TimelineVariant(p); got != "filled" {
		t.Fatalf("filled variant = %q", got)
	}
	if r := ResolveTimeline(theme.DefaultTokens(), p); r.DotBorderWidth <= 0 {
		t.Fatalf("dot border width = %v", r.DotBorderWidth)
	}
}

func TestBadgeRTLPositions(t *testing.T) {
	if got := badgeIndicatorLeft(false, 100, 20, 4); got != 94 {
		t.Fatalf("LTR indicator left = %v want 94", got)
	}
	if got := badgeIndicatorLeft(true, 100, 20, 4); got != -14 {
		t.Fatalf("RTL indicator left = %v want -14", got)
	}
	if got := ribbonLeft(false, 100, 40, 8, "end"); got != 68 {
		t.Fatalf("LTR ribbon end = %v", got)
	}
	if got := ribbonLeft(false, 100, 40, 8, "start"); got != -8 {
		t.Fatalf("LTR ribbon start = %v", got)
	}
	if got := ribbonLeft(true, 100, 40, 8, "end"); got != -8 {
		t.Fatalf("RTL ribbon end = %v", got)
	}
	if got := ribbonLeft(true, 100, 40, 8, "start"); got != 68 {
		t.Fatalf("RTL ribbon start = %v", got)
	}
}

func TestCheckboxRTLPositions(t *testing.T) {
	if got := checkboxBoxX(false, 120, 16); got != 0 {
		t.Fatalf("LTR box x = %v", got)
	}
	if got := checkboxBoxX(true, 120, 16); got != 104 {
		t.Fatalf("RTL box x = %v", got)
	}
	if got := checkboxLabelX(false, 120, 16, 8, 40); got != 24 {
		t.Fatalf("LTR label x = %v", got)
	}
	if got := checkboxLabelX(true, 120, 16, 8, 40); got != 56 {
		t.Fatalf("RTL label x = %v", got)
	}
}

func TestCheckboxFocusBinding(t *testing.T) {
	var focusN, blurN int
	n := focus.NewFocusNode("")
	bindCheckboxFocus(n, CheckboxProps{Value: "a", groupName: "agree", OnFocus: func() { focusN++ }, OnBlur: func() { blurN++ }})
	if n.DebugLabel != "agree.a" {
		t.Fatalf("debug label = %q", n.DebugLabel)
	}
	n.OnFocusChange(true)
	n.OnFocusChange(false)
	if focusN != 1 || blurN != 1 {
		t.Fatalf("focus/blur = %d/%d", focusN, blurN)
	}
}

// TestRenderEmptyConsumers proves the official renderEmpty consumers beyond
// Empty/List/Select (table/tree-select/cascader/mentions/transfer) read the
// ConfigProvider override when their own empty copy is unset.
func TestRenderEmptyConsumers(t *testing.T) {
	emptyFn := func(name string) string { return "empty:" + name }
	wrap := func(w Widget) Widget {
		return ConfigProvider(ConfigProviderProps{Child: w, RenderEmpty: emptyFn})
	}
	// TreeSelect empty panel text.
	{
		p := DefaultTreeSelectProps()
		p.TrackID = "re-ts"
		p.TreeData = nil
		p.Open, p.OpenSet = true, true
		tree := newElementTree(scope.DefaultCtx(), wrap(TreeSelect(p)))
		_ = tree.RenderObject()
		st := findStateInElement(tree.root, func(s State) bool { _, ok := s.(*treeSelectState); return ok }).(*treeSelectState)
		if got := st.inst.emptyText(); got != "empty:Select" {
			t.Fatalf("tree-select empty text = %q want empty:Select", got)
		}
		tree.Unmount()
	}
	// Mentions empty panel text.
	{
		p := DefaultMentionsProps()
		p.TrackID = "re-mentions"
		p.Options = nil
		in := BuildMentions(DefaultScopeCtx(), p)
		in.ctx.RenderEmptySet = true
		in.ctx.RenderEmpty = emptyFn
		if got := in.mentionsNotFoundText(); got != "empty:Select" {
			t.Fatalf("mentions empty text = %q want empty:Select", got)
		}
	}
	// Cascader search list empty text.
	{
		p := DefaultCascaderProps()
		p.TrackID = "re-cascader"
		p.ShowSearch = true
		p.SearchValue, p.SearchValueSet = "zzz", true
		p.Options = []CascaderOption{{Value: "a", Label: "Alpha"}}
		in := BuildCascader(DefaultScopeCtx(), p)
		in.ctx.RenderEmptySet = true
		in.ctx.RenderEmpty = emptyFn
		in.open = true
		in.refresh()
		if got := in.emptyText(); got != "empty:Cascader" {
			t.Fatalf("cascader empty text = %q want empty:Cascader", got)
		}
	}
}
