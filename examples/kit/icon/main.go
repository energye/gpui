// Command icon is the P6 no-shell Icon example window.
//
// It contains only Icon instances, basic layout containers, static Text and
// a ScrollView. The official five demos are followed by the full registry.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"runtime/pprof"
	"strconv"
	"strings"
	"time"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/theme"

	_ "github.com/energye/gpui/render/gpu"
)

const (
	winW, winH = 1200, 800
	pad        = 24.0
	pageW      = 1152.0
	cardW      = 184.0
	cardH      = 96.0
	cols       = 6
)

type rect struct{ x, y, w, h float64 }

func main() {
	auto := flag.Bool("auto-only", false, "5s gate run, JSON on stdout")
	specAuto := flag.Bool("spec-auto", false, "headless spec matrix verification (JSON verdict on stdout)")
	snapshot := flag.String("snapshot", os.Getenv("GPUI_SNAPSHOT"), "save final frame PNG")
	flag.Parse()
	if *specAuto {
		os.Exit(runIconSpecAuto(filepath.Join("examples", "kit", "icon", "spec.json"), os.Stdout))
	}

	secs := 0
	if v := os.Getenv("RUN_SECONDS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			secs = n
		}
	}
	if *auto {
		secs = 5
	}
	if *snapshot == "" && *auto {
		*snapshot = filepath.Join("examples", "kit", "icon", "testdata", "showcase_icon.png")
	}
	if *snapshot != "" {
		_ = os.MkdirAll(filepath.Dir(*snapshot), 0o755)
	}

	registerCustomSVGs()

	if cpu := os.Getenv("GPUI_CPUPROFILE"); cpu != "" {
		f, err := os.Create(cpu)
		if err != nil {
			fmt.Fprintln(os.Stderr, "cpuprofile:", err)
			os.Exit(1)
		}
		if err := pprof.StartCPUProfile(f); err != nil {
			fmt.Fprintln(os.Stderr, "cpuprofile:", err)
			os.Exit(1)
		}
		defer pprof.StopCPUProfile()
	}
	cfg := kit.AppConfig{Name: "kit-icon"}
	if secs > 0 {
		cfg.RunFor = time.Duration(secs) * time.Second
	}
	cfg.SnapshotPath = *snapshot
	app := kit.NewApp(cfg)
	defer app.Close()
	_, err := app.NewWindow(kit.WindowOptions{
		Title:       "gpui kit icon — official demos and catalog",
		Width:       winW,
		Height:      winH,
		Decorations: true,
		Resizable:   true,
	}, iconPage{static: *auto})
	if err != nil {
		fmt.Fprintln(os.Stderr, "icon: window:", err)
		os.Exit(1)
	}
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "icon: run:", err)
		os.Exit(1)
	}
	if !*auto {
		fmt.Printf("{\"ability\":\"F1-icon\",\"ok\":true,\"registry\":%d}\n", kit.PrimAntdIconCount())
		return
	}

	total := kit.PrimAntdIconCount()
	suffix := ""
	if strings.EqualFold(os.Getenv("GPUI_BACKEND"), "go") {
		suffix = "_go"
	}
	base := filepath.Join("examples", "kit", "icon", "testdata", "showcase_icon_base"+suffix+".png")
	diff, totalPx, seeded, gerr := golden(*snapshot, base, []rect{{0, 0, winW, winH}})
	ok := total == 848 && (seeded || (gerr == nil && diff == 0))
	report := map[string]any{
		"ability": "F1-icon", "ok": ok, "registry": total,
		"pixel_golden_diff_pct": diff, "pixel_golden_total_px": totalPx,
		"golden_seeded": seeded, "snapshot": *snapshot,
	}
	raw, _ := json.Marshal(report)
	fmt.Println(string(raw))
	if !ok {
		if gerr != nil {
			fmt.Fprintln(os.Stderr, "golden:", gerr)
		}
		os.Exit(1)
	}
}

type iconPage struct{ static bool }

func (pg iconPage) Build(ctx kit.BuildContext) kit.Widget {
	t := ctx.Theme()
	items := make([]kit.Widget, 0, 1024)

	title := func(s string) kit.Widget {
		return kit.Text(s, kit.TextSize(15), kit.TextColor(t.ColorTextHeading))
	}
	desc := func(s string) kit.Widget {
		return kit.Text(s, kit.TextSize(11), kit.TextColor(t.ColorTextSecondary))
	}
	section := func(name, text string, demo kit.Widget) kit.Widget {
		return kit.ColumnSpacing(6, title(name), desc(text), demo)
	}
	icon := func(name, variant string, size float64) kit.Widget {
		p := kit.DefaultIconProps(name)
		p.Variant = variant
		if size > 0 {
			p.Size, p.SizeSet = size, true
		}
		return kit.Icon(p)
	}
	row := func(children ...kit.Widget) kit.Widget {
		return kit.RowSpacing(10, children...)
	}

	items = append(items,
		title("图标 Icon"),
		desc("语义化的矢量图形。官方 demo 按文档顺序展示；下方是全量注册表目录。"),
		section("基本用法", "HomeOutlined / SettingFilled / SmileOutlined / SyncOutlined spin / SmileOutlined rotate=180 / LoadingOutlined。",
			row(
				icon("home", "outlined", 0),
				icon("setting", "filled", 0),
				icon("smile", "outlined", 0),
				func() kit.Widget {
					p := kit.DefaultIconProps("sync")
					p.Variant = "outlined"
					p.Spin = !pg.static
					return kit.Icon(p)
				}(),
				func() kit.Widget {
					p := kit.DefaultIconProps("smile")
					p.Variant = "outlined"
					p.Rotate = 180
					return kit.Icon(p)
				}(),
				icon("loading", "outlined", 0),
			)),
		section("多色图标", "SmileTwoTone / HeartTwoTone #eb2f96 / CheckCircleTwoTone #52c41a。",
			row(
				icon("smile", "twotone", 0),
				func() kit.Widget {
					p := kit.DefaultIconProps("heart")
					p.Variant = "twotone"
					p.TwoTonePrimary, p.TwoToneSet = "#eb2f96", true
					return kit.Icon(p)
				}(),
				func() kit.Widget {
					p := kit.DefaultIconProps("check-circle")
					p.Variant = "twotone"
					p.TwoTonePrimary, p.TwoToneSet = "#52c41a", true
					return kit.Icon(p)
				}(),
			)),
		section("自定义图标", "自定义 HeartIcon / PandaIcon / component=HomeOutlined / HomeOutlined。",
			row(
				func() kit.Widget {
					p := kit.DefaultIconProps("custom-heart")
					p.CustomPainter, p.CustomPainterID = "custom-heart", "custom-heart"
					p.Color, p.ColorSet = "#ff69b4", true
					return kit.Icon(p)
				}(),
				func() kit.Widget {
					p := kit.DefaultIconProps("custom-panda")
					p.CustomPainter, p.CustomPainterID = "custom-panda", "custom-panda"
					p.Size, p.SizeSet = 32, true
					return kit.Icon(p)
				}(),
				func() kit.Widget {
					p := kit.DefaultIconProps("home")
					p.Variant = "outlined"
					p.CustomPainter, p.CustomPainterID = "home", "home"
					return kit.Icon(p)
				}(),
				icon("home", "outlined", 0),
			)),
		section("使用 iconfont.cn", "离线 iconfont 族：icon-tuichu / icon-facebook #1877F2 / icon-twitter。",
			row(
				func() kit.Widget {
					p := iconFont("f1-s1", "icon-tuichu")
					return kit.Icon(p)
				}(),
				func() kit.Widget {
					p := iconFont("f1-s1", "icon-facebook")
					p.Color, p.ColorSet = "#1877F2", true
					return kit.Icon(p)
				}(),
				func() kit.Widget {
					p := iconFont("f1-s1", "icon-twitter")
					return kit.Icon(p)
				}(),
			)),
		section("使用 iconfont.cn 的多个资源", "多源注册，后源覆盖同名类型：javascript / java / shoppingcart / python。",
			row(
				func() kit.Widget { return kit.Icon(iconFont("f1-s1", "icon-javascript")) }(),
				func() kit.Widget { return kit.Icon(iconFont("f1-s1", "icon-java")) }(),
				func() kit.Widget { return kit.Icon(iconFont("f1-s2", "icon-shoppingcart")) }(),
				func() kit.Widget { return kit.Icon(iconFont("f1-s2", "icon-python")) }(),
			)),
		kit.SizedBox(0, 10, title("图标列表")),
		desc(fmt.Sprintf("注册表 %d 个图标；按官方分类顺序全部直接入页，窗口滚动查看。", kit.PrimAntdIconCount())),
	)

	for _, group := range catalogGroups() {
		items = append(items, kit.SizedBox(0, 10,
			kit.Text(group.name, kit.TextSize(13), kit.TextColor(t.ColorTextHeading))))
		for i := 0; i < len(group.icons); i += cols {
			end := i + cols
			if end > len(group.icons) {
				end = len(group.icons)
			}
			cards := make([]kit.Widget, 0, end-i)
			for _, ic := range group.icons[i:end] {
				cards = append(cards, iconCard(ic, t))
			}
			items = append(items, kit.RowSpacing(8, cards...))
		}
	}

	return kit.Padding(kit.EdgeInsetsAll(pad),
		kit.ScrollView(kit.ColumnSpacing(14, items...)))
}

type catalogIcon struct {
	name, theme string
}

type catalogGroup struct {
	name  string
	icons []catalogIcon
}

func catalogGroups() []catalogGroup {
	byNameTheme := map[string]map[string]catalogIcon{}
	var bases []string
	for i := 0; i < kit.PrimAntdIconCount(); i++ {
		key, name, themeName, ok := kit.PrimAntdIconEntry(i)
		if !ok {
			continue
		}
		suffix := map[string]string{"outlined": "Outlined", "filled": "Filled", "twotone": "TwoTone"}[themeName]
		if suffix == "" || !strings.HasSuffix(key, suffix) {
			continue
		}
		base := strings.TrimSuffix(key, suffix)
		if _, exists := byNameTheme[base]; !exists {
			byNameTheme[base] = map[string]catalogIcon{}
			bases = append(bases, base)
		}
		byNameTheme[base][themeName] = catalogIcon{name: name, theme: themeName}
	}

	groups := []catalogGroup{
		{"方向性图标", iconsForBases(catDirection, byNameTheme)},
		{"提示建议性图标", iconsForBases(catSuggestion, byNameTheme)},
		{"编辑类图标", iconsForBases(catEditor, byNameTheme)},
		{"数据类图标", iconsForBases(catData, byNameTheme)},
		{"品牌和标识", iconsForBases(catLogo, byNameTheme)},
	}
	covered := map[string]bool{}
	// covered 以注册表基名（PascalCase）为键：命名分组的 bases 与 rest 组的
	// 枚举键必须同一口径。旧实现存 kebab 名（ic.name）却按基名查询，永远
	// 查不中 → rest 组把命名分组的图标全部重复编入（331 张重复卡）。
	for _, base := range catDirection {
		covered[base] = true
	}
	for _, base := range catSuggestion {
		covered[base] = true
	}
	for _, base := range catEditor {
		covered[base] = true
	}
	for _, base := range catData {
		covered[base] = true
	}
	for _, base := range catLogo {
		covered[base] = true
	}
	ignore := map[string]bool{"CopyrightCircle": true, "DollarCircle": true}
	var rest []catalogIcon
	for _, base := range bases {
		if covered[base] || ignore[base] {
			continue
		}
		for _, th := range []string{"outlined", "filled", "twotone"} {
			if ic, ok := byNameTheme[base][th]; ok {
				rest = append(rest, ic)
			}
		}
	}
	return append(groups, catalogGroup{"网站通用图标", rest})
}

func iconsForBases(bases []string, byNameTheme map[string]map[string]catalogIcon) []catalogIcon {
	var out []catalogIcon
	for _, base := range bases {
		if base == "CopyrightCircle" || base == "DollarCircle" {
			continue
		}
		for _, th := range []string{"outlined", "filled", "twotone"} {
			if ic, ok := byNameTheme[base][th]; ok {
				out = append(out, ic)
			}
		}
	}
	return out
}

func antdEntry(i int) (name, themeName string, ok bool) {
	key, name, themeName, valid := kit.PrimAntdIconEntry(i)
	if !valid {
		return "", "", false
	}
	_ = key
	return name, themeName, true
}

func iconCard(ic catalogIcon, t theme.Tokens) kit.Widget {
	label := ic.name
	if len(label) > 22 {
		label = label[:21] + "…"
	}
	_ = t
	// 官方 icon 总览页交互（hover 高亮 / 点击回调）在组件层实现；
	// 示例只传演示数据。
	return kit.IconCard(kit.IconCardProps{
		Name:    ic.name,
		Variant: ic.theme,
		Label:   label,
		Size:    32,
		CardW:   cardW,
		CardH:   cardH,
		OnClick: func(name string) {
			fmt.Printf("icon click: %s\n", name)
		},
	})
}

func iconFont(sourceID, typeName string) kit.IconProps {
	fam := kit.CreateFromIconfont(kit.IconfontOptions{Sources: []string{"f1-s1", "f1-s2"}})
	switch typeName {
	case "icon-tuichu":
		fam.Register("f1-s1", "icon-tuichu", "iconfont-tuichu")
	case "icon-facebook":
		fam.Register("f1-s1", "icon-facebook", "iconfont-facebook")
	case "icon-twitter":
		fam.Register("f1-s1", "icon-twitter", "iconfont-twitter")
	case "icon-javascript":
		fam.Register("f1-s1", "icon-javascript", "iconfont-javascript")
	case "icon-java":
		fam.Register("f1-s1", "icon-java", "iconfont-java")
	case "icon-shoppingcart":
		fam.Register("f1-s1", "icon-shoppingcart", "iconfont-shoppingcart-f1")
		fam.Register("f1-s2", "icon-shoppingcart", "iconfont-shoppingcart-f2")
	case "icon-python":
		fam.Register("f1-s2", "icon-python", "iconfont-python-f2")
	}
	return fam.NewIcon(typeName)
}

func registerCustomSVGs() {
	kit.PrimRegisterCustomSVG(kit.PrimCustomSVGEntry{
		Key: "custom-heart", W: 1024, H: 1024,
		Paths: []kit.PrimCustomSVGPath{{
			D: "M923 283.6c-13.4-31.1-32.6-58.9-56.9-82.8-24.3-23.8-52.5-42.4-84-55.5-32.5-13.5-66.9-20.3-102.4-20.3-49.3 0-97.4 13.5-139.2 39-10 6.1-19.5 12.8-28.5 20.1-9-7.3-18.5-14-28.5-20.1-41.8-25.5-89.9-39-139.2-39-35.5 0-69.9 6.8-102.4 20.3-31.4 13-59.7 31.7-84 55.5-24.4 23.9-43.5 51.7-56.9 82.8-13.9 32.3-21 66.6-21 101.9 0 33.3 6.8 68 20.3 103.3 11.3 29.5 27.5 60.1 48.2 91 32.8 48.9 77.9 99.9 133.9 151.6 92.8 85.7 184.7 144.9 188.6 147.3l23.7 15.2c10.5 6.7 24 6.7 34.5 0l23.7-15.2c3.9-2.5 95.7-61.6 188.6-147.3 56-51.7 101.1-102.7 133.9-151.6 20.7-30.9 37-61.5 48.2-91 13.5-35.3 20.3-70 20.3-103.3 0.1-35.3-7-69.6-20.9-101.9z",
		}},
	})
	kit.PrimRegisterCustomSVG(kit.PrimCustomSVGEntry{
		Key: "custom-panda", W: 1024, H: 1024,
		Paths: []kit.PrimCustomSVGPath{
			{D: "M99.096 315.634s-82.58-64.032-82.58-132.13c0-66.064 33.032-165.162 148.646-148.646 83.37 11.91 99.096 165.162 99.096 165.162l-165.162 115.614z", Fill: "#6B676E"},
			{D: "M924.906 315.634s82.58-64.032 82.58-132.13c0-66.064-33.032-165.162-148.646-148.646-83.37 11.91-99.096 165.162-99.096 165.162l165.162 115.614z", Fill: "#6B676E"},
			{D: "M1024 561.548c0 264.526-229.23 429.42-512.002 429.42S0 826.076 0 561.548 283.96 66.064 512.002 66.064 1024 297.022 1024 561.548z", Fill: "#FFEBD2"},
			{D: "M330.324 842.126c0 82.096 81.34 148.646 181.678 148.646s181.678-66.55 181.678-148.646H330.324z", Fill: "#E9D7C3"},
			{D: "M644.13 611.098C594.582 528.516 561.55 512 512.002 512c-49.548 0-82.58 16.516-132.13 99.096-42.488 70.814-78.73 211.264-49.548 247.742 66.064 82.58 165.162 33.032 181.678 33.032 16.516 0 115.614 49.548 181.678-33.032 29.18-36.476-7.064-176.93-49.55-247.74z", Fill: "#FFFFFF"},
			{D: "M611.098 495.484c0-45.608 36.974-82.58 82.58-82.58 49.548 0 198.194 99.098 198.194 165.162s-79.934 144.904-148.646 99.096c-49.548-33.032-132.128-148.646-132.128-181.678z", Fill: "#6B676E"},
			{D: "M412.904 495.484c0-45.608-36.974-82.58-82.58-82.58-49.548 0-198.194 99.098-198.194 165.162s79.934 144.904 148.646 99.096c49.548-33.032 132.128-148.646 132.128-181.678z", Fill: "#6B676E"},
			{D: "M512.002 726.622c-30.06 0-115.614 5.668-115.614 33.032 0 49.638 105.484 85.24 115.614 82.58 10.128 2.66 115.614-32.944 115.614-82.58-0.002-27.366-85.556-33.032-115.614-33.032z", Fill: "#464655"},
			{D: "M330.324 495.484m-33.032 0a33.032 33.032 0 1 0 66.064 0 33.032 33.032 0 1 0-66.064 0Z", Fill: "#464655"},
			{D: "M693.678 495.484m-33.032 0a33.032 33.032 0 1 0 66.064 0 33.032 33.032 0 1 0-66.064 0Z", Fill: "#464655"},
		},
	})
}

func golden(cur, base string, rects []rect) (float64, int64, bool, error) {
	if _, err := os.Stat(base); err != nil {
		if os.Getenv("GPUI_ACCEPT_GOLDEN") != "1" {
			return 100, 0, false, fmt.Errorf("baseline missing: %s", base)
		}
		data, err := os.ReadFile(cur)
		if err != nil {
			return 100, 0, false, err
		}
		if err := os.WriteFile(base, data, 0o644); err != nil {
			return 100, 0, false, err
		}
		return 0, 0, true, nil
	}
	return comparePNG(base, cur, rects)
}

func loadImage(path string) image.Image {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil
	}
	return img
}

func comparePNG(basePath, curPath string, rects []rect) (float64, int64, bool, error) {
	a, b := loadImage(basePath), loadImage(curPath)
	if a == nil || b == nil {
		return 100, 0, false, fmt.Errorf("load image")
	}
	var diffPx, allPx int64
	for _, rc := range rects {
		for y := int(rc.y); y < int(rc.y+rc.h) && y < a.Bounds().Dy(); y++ {
			for x := int(rc.x); x < int(rc.x+rc.w) && x < a.Bounds().Dx(); x++ {
				ar, ag, ab, _ := a.At(x, y).RGBA()
				br, bg, bb, _ := b.At(x, y).RGBA()
				allPx++
				if ar != br || ag != bg || ab != bb {
					diffPx++
				}
			}
		}
	}
	if allPx == 0 {
		return 100, 0, false, fmt.Errorf("no comparison pixels")
	}
	return float64(diffPx) / float64(allPx) * 100, allPx, false, nil
}

var _ = strings.TrimSpace
