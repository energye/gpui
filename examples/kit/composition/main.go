//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// 综合工作台（组合验证窗）：真实项目里大量控件同屏同时使用的场景验证。
// 目标不是单组件外观，而是"一起用"时的行为：多输入焦点互不串、弹层互斥与
// 外点关闭不吞点击、滚动页内多控件共存。
//
//	go run ./examples/kit/composition [-spec-auto|--audit|-fp baseline|check]

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/energye/gpui/examples/internal/doc"
	_ "github.com/energye/gpui/render/gpu"
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
	"github.com/energye/gpui/uitest/fingerprint"
)

const windowW, windowH = 1200, 800

const (
	cpInputs = "表单区：20 个输入同时使用"
	cpMixed  = "混合控件：弹层/焦点/状态"
	cpForm   = "Form×Mentions（官方 form 组合）"
	cpTag    = "Tag 动态添加（官方 animation 组合）"
	cpApi    = "组合契约"
)

var (
	cpVals = map[string]string{}
	cpWin  *kit.Window

	cpTags           = []string{"Tag 1", "Tag 2", "Tag 3"}
	cpTagInputShown  bool
	cpTagInputValue  string
)

func cpTagRebuild(ctx kit.BuildContext) {
	if w := ctx.Window(); w != nil {
		w.Rebuild()
	}
}

func cpTagDemo(ctx kit.BuildContext) kit.Widget {
	row := []kit.Widget{}
	for _, t := range cpTags {
		tag := t
		row = append(row, kit.Tag(kit.TagProps{
			Children: tag,
			Closable: true,
			OnClose: func() bool {
				out := cpTags[:0]
				for _, v := range cpTags {
					if v != tag {
						out = append(out, v)
					}
				}
				cpTags = out
				cpTagRebuild(ctx)
				return true
			},
		}))
	}
	if cpTagInputShown {
		ip := kit.DefaultInputProps()
		ip.Size = kit.InputSizeSmall
		ip.Width = 78
		ip.Value = cpTagInputValue
		ip.ValueSet = true
		commit := func() {
			v := cpTagInputValue
			if v != "" {
				exists := false
				for _, t := range cpTags {
					if t == v {
						exists = true
					}
				}
				if !exists {
					cpTags = append(cpTags, v)
				}
			}
			cpTagInputShown = false
			cpTagInputValue = ""
			cpTagRebuild(ctx)
		}
		ip.OnChange = func(v string) { cpTagInputValue = v }
		ip.OnPressEnter = commit
		ip.OnBlur = commit
		row = append(row, kit.Input(ip))
	} else {
		row = append(row, kit.GestureBox(kit.Tag(kit.TagProps{Children: "+ New Tag"}),
			kit.GestureProps{Label: "cp-tag-add", OnTap: func() {
				cpTagInputShown = true
				cpTagRebuild(ctx)
			}}))
	}
	return kit.TrackedRect("cp-tag-demo", kit.RowSpacing(8, row...))
}

func cpRecord(id string) func(string) {
	return func(v string) { cpVals[id] = v }
}

func cpInputsDemo() kit.Widget {
	var rows []kit.Widget
	for r := 0; r < 4; r++ {
		var cols []kit.Widget
		for c := 0; c < 5; c++ {
			i := r*5 + c
			id := fmt.Sprintf("cp-in#%d", i)
			p := kit.DefaultInputProps()
			p.TrackID = id
			p.Placeholder = fmt.Sprintf("field %02d", i)
			p.Width = 190
			p.OnChange = cpRecord(id)
			cols = append(cols, kit.TrackedRect(id, kit.Input(p)))
		}
		rows = append(rows, kit.RowSpacing(12, cols...))
	}
	return kit.ColumnSpacing(12, rows...)
}

func cpMixedDemo() kit.Widget {
	in := kit.DefaultInputProps()
	in.TrackID = "cp-focus-in"
	in.Placeholder = "focus target"
	in.Width = 180
	in.OnChange = cpRecord("cp-focus-in")

	ac := kit.DefaultAutoCompleteProps()
	ac.TrackID = "cp-ac"
	ac.Placeholder = "autocomplete"
	ac.Width = 180
	ac.Options = []kit.SelectOption{{Label: "alpha", Value: "alpha"}, {Label: "beta", Value: "beta"}}
	ac.OnChange = cpRecord("cp-ac")

	dp := kit.DefaultDatePickerProps()
	dp.TrackID = "cp-dp"
	dp.Placeholder = "date"
	dp.Width = 180

	row := kit.RowSpacing(12,
		kit.TrackedRect("cp-focus-in", kit.Input(in)),
		kit.TrackedRect("cp-ac", kit.AutoComplete(ac)),
		kit.TrackedRect("cp-dp", kit.DatePicker(dp)),
	)

	sw := kit.DefaultSwitchProps()
	sw.TrackID = "cp-sw"
	ck := kit.DefaultCheckboxProps()
	ck.TrackID = "cp-ck"
	ck.Label = "agree"
	num := kit.DefaultInputNumberProps()
	num.TrackID = "cp-num"
	num.OnChange = func(float64) {}

	row2 := kit.RowSpacing(16,
		kit.TrackedRect("cp-sw", kit.Switch(sw)),
		kit.TrackedRect("cp-ck", kit.Checkbox(ck)),
		kit.TrackedRect("cp-num", kit.InputNumber(num)),
	)
	return kit.ColumnSpacing(12, row, row2)
}

// cpFormDemo 复现官方 Mentions form 组合：Form.Item + Mentions 作为字段控件，
// 提交经 getMentions 校验（至少两个 @ 提及）；Bio 必填。
func cpFormDemo() kit.Widget {
	return kit.TrackedRect("cp-form", kit.Form(kit.FormProps{
		Layout: "horizontal", Width: 720,
		LabelCol: kit.FormCol{Span: 6}, WrapperCol: kit.FormCol{Span: 16},
		Children: func(f *kit.FormInstance) []kit.Widget {
			return []kit.Widget{
				kit.FormItem(kit.FormItemProps{
					Form: f, Name: []string{"coders"}, Label: "Top coders",
					Rules: []kit.FormRule{{Validator: func(v any, _ map[string]any) error {
						if n := len(kit.MentionsGetMentions(fmt.Sprint(v), nil, " ")); n < 2 {
							return fmt.Errorf("More than one must be selected!")
						}
						return nil
					}}},
					Children: func(st kit.FormFieldState) kit.Widget {
						return cpMentionsField(st, "cp-form-coders", 1, "Top coders")
					},
				}),
				kit.FormItem(kit.FormItemProps{
					Form: f, Name: []string{"bio"}, Label: "Bio",
					Rules: []kit.FormRule{{Required: true, Message: "Please input bio!"}},
					Children: func(st kit.FormFieldState) kit.Widget {
						return cpMentionsField(st, "cp-form-bio", 3, "You can use @ to ref user here")
					},
				}),
				kit.FormItem(kit.FormItemProps{
					Form: f,
					Children: func(kit.FormFieldState) kit.Widget {
						return kit.RowSpacing(12,
							cpBtn("Submit", "cp-form-submit", true, func() { f.Submit() }),
							cpBtn("Reset", "cp-form-reset", false, func() { f.ResetFields() }),
						)
					},
				}),
			}
		},
	}))
}

func cpMentionsField(st kit.FormFieldState, id string, rows int, ph string) kit.Widget {
	p := kit.DefaultMentionsProps()
	p.TrackID = id
	p.Width = st.WrapperWidth
	if p.Width <= 0 {
		p.Width = 360
	}
	p.Rows = rows
	p.Placeholder = ph
	p.Value = st.StringValue()
	p.ValueSet = true
	p.Options = []kit.SelectOption{
		{Label: "afc163", Value: "afc163"},
		{Label: "zombieJ", Value: "zombieJ"},
		{Label: "yesmeck", Value: "yesmeck"},
	}
	p.Disabled = st.Disabled
	p.Size = st.CtrlSize
	p.Variant = st.CtrlVariant
	p.VariantSet = true
	p.Status = st.CtrlStatus
	p.OnChange = func(v string) { st.SetValue(v) }
	p.OnBlur = st.Blur
	return kit.TrackedRect(id, kit.Mentions(p))
}

func cpBtn(title, id string, primary bool, onTap func()) kit.Widget {
	p := kit.DefaultButtonProps()
	if !primary {
		p.Color = kit.ButtonColorDefault
		p.Variant = kit.ButtonVariantOutlined
	}
	p.Title = title
	p.OnTap = onTap
	p.TrackID = id
	return kit.TrackedRect(id, kit.Button(p))
}

func cpMeta() doc.Meta {
	return doc.Meta{
		ID:    "composition",
		Title: "综合工作台（多组件同时使用）",
		What: []string{
			"组合验证窗（独立类别）：不验证单一组件外观，验证大量控件同屏使用的行为正确性",
			"表单区 20 个输入同时存在：焦点切换互不串、值互不污染",
			"混合区 AutoComplete/DatePicker 弹层：外点关闭不吞点击、弹层互斥且锚定各自触发框",
			"状态控件（Switch/Checkbox/InputNumber）同屏共存",
		},
		Demos: []doc.Demo{
			{Title: cpInputs, Note: "20 个输入同屏：点击切换焦点后各自独立编辑。", Build: func(ctx kit.BuildContext) kit.Widget { return cpInputsDemo() }},
			{Title: cpMixed, Note: "焦点目标 + 两个弹层控件 + 状态控件同屏。", Build: func(ctx kit.BuildContext) kit.Widget { return cpMixedDemo() }},
			{Title: cpForm, Note: "官方 Mentions form 组合：Form.Item 字段控件 + getMentions 校验 + 必填。", Build: func(ctx kit.BuildContext) kit.Widget { return cpFormDemo() }},
			{Title: cpTag, Note: "官方 Tag animation 组合：关闭删除、+ New Tag 展开 Input，Enter/失焦新增。", Build: func(ctx kit.BuildContext) kit.Widget { return cpTagDemo(ctx) }},
		},
		API: []doc.APIRow{
			{Name: "组合契约：焦点单一", Type: "行为", Default: "-", Desc: "同屏多输入切换焦点后，编辑只作用于当前焦点控件，既往前值不丢"},
			{Name: "组合契约：弹层互斥", Type: "行为", Default: "-", Desc: "打开第二弹层时前一层按外点关闭，任意时刻仅一层在屏"},
			{Name: "组合契约：点击不吞", Type: "行为", Default: "-", Desc: "外点关闭弹层的那次点击同时落到目标控件（关闭+聚焦一次完成）"},
		},
	}
}

type cpPage struct{}

func (cpPage) Build(ctx kit.BuildContext) kit.Widget {
	return kit.Stack(doc.Page(cpMeta()), kit.PopupHost{})
}

func cpFacts(tokens theme.Tokens, win *kit.Window) map[string]any {
	out := map[string]any{}
	for i := 0; i < 20; i++ {
		id := fmt.Sprintf("cp-in#%d", i)
		out["cp.in."+id] = cpVals[id]
	}
	out["cp.in.cp-focus-in"] = cpVals["cp-focus-in"]
	out["cp.value.ac"] = cpVals["cp-ac"]
	out["cp.tags"] = float64(len(cpTags))
	out["cp.tag_input"] = cpTagInputShown
	if win != nil {
		if reg := win.Popups(); reg != nil {
			out["cp.popup_count"] = float64(reg.Len())
		}
	}
	return out
}

type cpHeadless struct{ tokens theme.Tokens }

func (c cpHeadless) Facts() map[string]any            { return cpFacts(c.tokens, nil) }
func (c cpHeadless) ScrollY() float64                 { return 0 }
func (c cpHeadless) InjectPointer(input.PointerEvent) {}
func (c cpHeadless) InjectKey(input.KeyEvent)         {}

type cpReal struct {
	win    *kit.Window
	tokens theme.Tokens
}

func (c cpReal) Facts() map[string]any               { return cpFacts(c.tokens, c.win) }
func (c cpReal) ScrollY() float64                    { return c.win.PageScrollY() }
func (c cpReal) InjectPointer(ev input.PointerEvent) { c.win.InjectPointer(ev) }
func (c cpReal) InjectKey(ev input.KeyEvent)         { c.win.InjectKey(ev) }

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "composition", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/composition/testdata/spec_golden/composition_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/composition/testdata/spec_golden/composition_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			cfg := kit.AppConfig{Name: "kit-composition-fp", Theme: uitest.ThemeTokens(*themeName)}
			app := kit.NewApp(cfg)
			defer app.Close()
			win, err := app.NewWindow(kit.WindowOptions{Title: "gpui kit composition — fingerprint", Width: windowW, Height: windowH, Decorations: true, Resizable: false}, cpPage{})
			if err != nil {
				fmt.Fprintln(os.Stderr, "composition fp: window:", err)
				os.Exit(1)
			}
			go func() { os.Exit(fingerprint.Lane(win, *fpMode, fpPath)) }()
			if err := app.Run(); err != nil {
				fmt.Fprintln(os.Stderr, "composition fp: run:", err)
				os.Exit(1)
			}
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(cpHeadless{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(cpPage{}, uitest.ThemeTokens(*themeName), windowW, 12000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-composition", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit composition — 多组件同屏", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, cpPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "composition: window:", err)
		os.Exit(1)
	}
	cpWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-cp-audit"); err == nil {
			reportPath = filepath.Join(d, "audit_report.json")
		} else {
			reportPath = filepath.Join(os.TempDir(), "audit_report.json")
		}
		go func() {
			for i := 0; i < 100; i++ {
				if win.RootNode() != nil && win.FrameStats().Frames >= 1 {
					break
				}
				time.Sleep(100 * time.Millisecond)
			}
			rep, err := uitest.RunReal(win, cpReal{win: win, tokens: uitest.ThemeTokens(*themeName)}, specPath, reportPath, *themeName)
			if err != nil {
				fmt.Fprintln(os.Stderr, "audit:", err)
				os.Exit(2)
			}
			fmt.Printf("real-window audit: pass=%v failed=%d skipped=%d warn=%d report=%s\n",
				rep.Pass, rep.Failed, rep.Skipped, rep.Warn, reportPath)
			app.Quit()
		}()
	}

	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "composition: run:", err)
		os.Exit(1)
	}

	if *auditReal {
		raw, err := os.ReadFile(reportPath)
		if err != nil {
			os.Exit(2)
		}
		fmt.Println(string(raw))
		var rep struct {
			Pass   bool `json:"pass"`
			Failed int  `json:"failed"`
		}
		if json.Unmarshal(raw, &rep) != nil || !rep.Pass {
			os.Exit(1)
		}
		return
	}
	raw, _ := json.Marshal(map[string]any{"ability": "composition-workbench", "ok": true, "spec": "v2"})
	fmt.Println(string(raw))
}
