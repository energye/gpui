//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Form 示例窗：doc 标准窗 + 联调 demo（Input/Button 作为 Form.Item 载荷）
// + 审计接线。fields 受控/persist/clone-child/异步校验等挂账见 PROGRESS。
//
//	go run ./examples/kit/form [-spec-auto|--audit|-fp baseline|check] [-theme ...]

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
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
	fmBasic    = "基本使用"
	fmMethod   = "表单方法调用"
	fmLayout   = "表单布局"
	fmDisabled = "表单禁用"
	fmVariant  = "表单变体"
	fmRequired = "必选样式"
	fmSize     = "表单尺寸"
	fmTiming   = "校验时机"
	fmListDemo = "动态增减"
	fmListDrag = "Form.List 拖拽排序"
	fmScroll   = "滚动到首个错误"
	fmFields   = "fields 受控 / preserve"
	fmAsync    = "异步校验/防抖/Provider"
	fmFeedback = "反馈图标"
)

var (
	fmBasicInst    = &kit.FormInstance{}
	fmMethodInst   = &kit.FormInstance{}
	fmHLayInst     = &kit.FormInstance{}
	fmVLayInst     = &kit.FormInstance{}
	fmILayInst     = &kit.FormInstance{}
	fmDisInst      = &kit.FormInstance{}
	fmVarInsts     = [4]*kit.FormInstance{{}, {}, {}, {}}
	fmReqInsts     = [3]*kit.FormInstance{{}, {}, {}}
	fmSizeInsts    = [3]*kit.FormInstance{{}, {}, {}}
	fmOnInst       = &kit.FormInstance{}
	fmBlurInst     = &kit.FormInstance{}
	fmListInst     = &kit.FormInstance{}
	fmListDragInst = &kit.FormInstance{}
	fmScrollInst   = &kit.FormInstance{}
	fmFieldsInst   = &kit.FormInstance{}
	fmFieldsState  = []kit.FormFieldData{
		{Name: []string{"username"}, Value: "Ant Design", ValueSet: true},
		{Name: []string{"profile", "email"}, Value: "antd@example.com", ValueSet: true},
	}
	fmFieldsChange   int
	fmFieldsSetCount int
	fmFeedbackInst   = &kit.FormInstance{}

	fmMethodMsg = ""
)

func fmNum(v float64) *float64 { return &v }

func fmStr(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func fmCount(v any) int {
	switch x := v.(type) {
	case []any:
		return len(x)
	case []string:
		return len(x)
	}
	return 0
}

// fmInput 把字段状态喂给 Input（联调载荷：value/status/size/variant/disabled）。
func fmInput(st kit.FormFieldState, placeholder, id string) kit.Widget {
	return kit.TrackedRect(id, kit.Input(kit.InputProps{
		Value: st.StringValue(), ValueSet: true, Placeholder: placeholder,
		Width: st.WrapperWidth, Disabled: st.Disabled,
		Size: st.CtrlSize, Variant: st.CtrlVariant, Status: st.CtrlStatus,
		OnChange: func(v string) { st.SetValue(v) },
		OnBlur:   st.Blur,
	}))
}

func fmBtn(title, id string, primary bool, onTap func()) kit.Widget {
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

var (
	fmAsyncErr       string // 异步校验结果（fm-async）
	fmDebounceMs     float64
	fmProviderEvents int // Form.Provider 聚合事件计数
)

// fmAsyncForm 演示异步 validator、validateDebounce 与 Form.Provider。
func fmAsyncForm() kit.Widget {
	fmDebounceMs = 300
	asyncInst := &kit.FormInstance{}
	asyncForm := kit.Form(kit.FormProps{
		Controller: asyncInst, Width: 600,
		Children: func(f *kit.FormInstance) []kit.Widget {
			return []kit.Widget{
				kit.FormItem(kit.FormItemProps{
					Form: f, Name: []string{"user"}, Label: "Async",
					Rules: []kit.FormRule{{AsyncValidator: func(v any, _ map[string]any, done func(error)) {
						sv, _ := v.(string)
						go func() {
							if sv == "bad" {
								fmAsyncErr = "异步校验失败"
								done(fmt.Errorf("异步校验失败"))
							} else {
								fmAsyncErr = ""
								done(nil)
							}
						}()
					}}},
					Children: func(st kit.FormFieldState) kit.Widget {
						return fmInput(st, "输入 bad 触发异步失败", "fm-async-user")
					},
				}),
			}
		},
	})
	debounceInst := &kit.FormInstance{}
	debounceForm := kit.Form(kit.FormProps{
		Controller: debounceInst, Width: 600, ValidateDebounce: 300,
		Children: func(f *kit.FormInstance) []kit.Widget {
			return []kit.Widget{
				kit.FormItem(kit.FormItemProps{
					Form: f, Name: []string{"mail"}, Label: "Debounce",
					Rules: []kit.FormRule{{Required: true, Message: "必填"}},
					Children: func(st kit.FormFieldState) kit.Widget {
						return fmInput(st, "防抖校验（300ms）", "fm-debounce-mail")
					},
				}),
			}
		},
	})
	provider := kit.FormProvider(kit.FormProviderProps{
		OnFormChange: func(kit.FormProviderInfo) { fmProviderEvents++ },
		OnFormFinish: func(kit.FormProviderInfo) { fmProviderEvents++ },
		Children: func() []kit.Widget {
			var kids []kit.Widget
			for i := 0; i < 2; i++ {
				inst := &kit.FormInstance{}
				kids = append(kids, kit.Form(kit.FormProps{
					Controller: inst, Width: 600, Name: fmt.Sprintf("p%d", i),
					Children: func(f *kit.FormInstance) []kit.Widget {
						return []kit.Widget{
							kit.FormItem(kit.FormItemProps{
								Form: f, Name: []string{"n"}, Label: fmt.Sprintf("P%d", i),
								Children: func(st kit.FormFieldState) kit.Widget {
									return fmInput(st, "provider 表单", fmt.Sprintf("fm-prov%d-n", i))
								},
							}),
							kit.FormItem(kit.FormItemProps{Form: f, Children: func(kit.FormFieldState) kit.Widget {
								return fmBtn("Submit", fmt.Sprintf("fm-prov%d-submit", i), true, func() { f.Submit() })
							}}),
						}
					},
				}))
			}
			return kids
		},
	})
	return kit.TrackedRect("fm-async", kit.ColumnSpacing(16, asyncForm, debounceForm, provider))
}

func fmFeedbackForm() kit.Widget {
	return kit.TrackedRect("fm-feedback", kit.Form(kit.FormProps{
		Controller: fmFeedbackInst, Width: 600,
		FeedbackIcons: &kit.FormFeedbackIcons{Success: "smile"},
		Children: func(f *kit.FormInstance) []kit.Widget {
			return []kit.Widget{
				kit.FormItem(kit.FormItemProps{
					Form: f, Name: []string{"nick"}, Label: "Nickname", HasFeedback: true,
					Rules: []kit.FormRule{
						{Required: true, Message: "请输入昵称"},
						{Min: fmNum(3), Message: "至少 3 个字符"},
					},
					Children: func(st kit.FormFieldState) kit.Widget {
						return fmInput(st, "键入触发校验", "fm-feedback-nick")
					},
				}),
				kit.FormItem(kit.FormItemProps{
					Form: f, Name: []string{"code"}, Label: "Async code", HasFeedback: true,
					Rules: []kit.FormRule{{AsyncValidator: func(v any, _ map[string]any, done func(error)) {
						go func() {
							time.Sleep(600 * time.Millisecond)
							if sv, _ := v.(string); sv == "bad" {
								done(fmt.Errorf("code 不可用"))
								return
							}
							done(nil)
						}()
					}}},
					Children: func(st kit.FormFieldState) kit.Widget {
						return fmInput(st, "输入 bad 触发 validating→error", "fm-feedback-code")
					},
				}),
				kit.FormItem(kit.FormItemProps{
					Form: f,
					Children: func(kit.FormFieldState) kit.Widget {
						return kit.RowSpacing(12,
							fmBtn("Type bad", "fm-feedback-bad", false, func() { f.SetFieldValue([]string{"code"}, "bad") }),
							fmBtn("Type valid", "fm-feedback-ok", false, func() { f.SetFieldValue([]string{"code"}, "ok") }),
							fmBtn("Reset", "fm-feedback-reset", false, func() { f.ResetFields() }),
						)
					},
				}),
			}
		},
	}))
}

func fmBasicForm() kit.Widget {
	return kit.TrackedRect("fm-basic", kit.Form(kit.FormProps{
		Controller: fmBasicInst, Width: 600,
		Children: func(f *kit.FormInstance) []kit.Widget {
			return []kit.Widget{
				kit.FormItem(kit.FormItemProps{
					Form: f, Name: []string{"username"}, Label: "Username",
					Rules: []kit.FormRule{
						{Required: true, Message: "Please input your username!"},
						{Min: fmNum(3), Message: "至少 3 个字符"},
					},
					Children: func(st kit.FormFieldState) kit.Widget {
						return fmInput(st, "Please input your username!", "fm-basic-user")
					},
				}),
				kit.FormItem(kit.FormItemProps{
					Form: f, Name: []string{"password"}, Label: "Password",
					Rules: []kit.FormRule{
						{Required: true, Message: "Please input your password!"},
						{Min: fmNum(6), Message: "至少 6 个字符"},
					},
					Children: func(st kit.FormFieldState) kit.Widget {
						return fmInput(st, "Please input your password!", "fm-basic-pass")
					},
				}),
				kit.FormItem(kit.FormItemProps{
					Form: f,
					Children: func(kit.FormFieldState) kit.Widget {
						return kit.RowSpacing(12,
							fmBtn("Submit", "fm-basic-submit", true, func() { f.Submit() }),
							fmBtn("Type ab", "fm-basic-type", false, func() { f.SetFieldValue([]string{"username"}, "ab") }),
							fmBtn("Reset", "fm-basic-reset", false, func() { f.ResetFields() }),
						)
					},
				}),
			}
		},
	}))
}

func fmMethodForm() kit.Widget {
	return kit.TrackedRect("fm-method", kit.Form(kit.FormProps{
		Controller: fmMethodInst, Width: 600,
		Children: func(f *kit.FormInstance) []kit.Widget {
			return []kit.Widget{
				kit.FormItem(kit.FormItemProps{
					Form: f, Name: []string{"store"}, Label: "Store",
					Rules: []kit.FormRule{{Required: true, Message: "store 必填"}},
					Children: func(st kit.FormFieldState) kit.Widget {
						return fmInput(st, "store value", "fm-method-store")
					},
				}),
				kit.FormItem(kit.FormItemProps{
					Form: f,
					Children: func(kit.FormFieldState) kit.Widget {
						return kit.RowSpacing(12,
							fmBtn("Fill", "fm-method-fill", false, func() {
								f.SetFieldsValue(map[string]any{"store": "filled"})
							}),
							fmBtn("Validate", "fm-method-validate", false, func() {
								fmMethodMsg = fmt.Sprintf("errors=%d", len(f.ValidateOnly()))
							}),
							fmBtn("Reset", "fm-method-reset", false, func() {
								f.ResetFields()
								fmMethodMsg = ""
							}),
						)
					},
				}),
				kit.FormItem(kit.FormItemProps{
					Form: f,
					Children: func(kit.FormFieldState) kit.Widget {
						return kit.Text("Last: "+fmMethodMsg, kit.TextSize(12))
					},
				}),
			}
		},
	}))
}

func fmLayoutForms() kit.Widget {
	h := kit.TrackedRect("fm-lay-h", kit.Form(kit.FormProps{
		Controller: fmHLayInst, Width: 420,
		Children: func(f *kit.FormInstance) []kit.Widget {
			return []kit.Widget{kit.FormItem(kit.FormItemProps{
				Form: f, Name: []string{"h"}, Label: "Horizontal",
				Children: func(st kit.FormFieldState) kit.Widget {
					return fmInput(st, "horizontal", "fm-lay-h-input")
				},
			})}
		},
	}))
	v := kit.TrackedRect("fm-lay-v", kit.Form(kit.FormProps{
		Controller: fmVLayInst, Width: 420, Layout: "vertical",
		Children: func(f *kit.FormInstance) []kit.Widget {
			return []kit.Widget{kit.FormItem(kit.FormItemProps{
				Form: f, Name: []string{"v"}, Label: "Vertical",
				Children: func(st kit.FormFieldState) kit.Widget {
					return fmInput(st, "vertical", "fm-lay-v-input")
				},
			})}
		},
	}))
	i := kit.TrackedRect("fm-lay-i", kit.Form(kit.FormProps{
		Controller: fmILayInst, Layout: "inline",
		Children: func(f *kit.FormInstance) []kit.Widget {
			return []kit.Widget{kit.FormItem(kit.FormItemProps{
				Form: f, Name: []string{"i"}, Label: "Inline",
				Children: func(kit.FormFieldState) kit.Widget {
					return kit.Input(kit.InputProps{Placeholder: "inline", Width: 180})
				},
			})}
		},
	}))
	return kit.ColumnSpacing(16, h, v, i)
}

func fmDisabledForm() kit.Widget {
	return kit.TrackedRect("fm-disabled", kit.Form(kit.FormProps{
		Controller: fmDisInst, Width: 600, Disabled: true,
		InitialValues: map[string]any{"dis": "disabled value"},
		Children: func(f *kit.FormInstance) []kit.Widget {
			return []kit.Widget{kit.FormItem(kit.FormItemProps{
				Form: f, Name: []string{"dis"}, Label: "Disabled",
				Children: func(st kit.FormFieldState) kit.Widget {
					return fmInput(st, "disabled", "fm-disabled-input")
				},
			})}
		},
	}))
}

func fmVariantForms() kit.Widget {
	variants := []string{"outlined", "filled", "borderless", "underlined"}
	var items []kit.Widget
	for i, v := range variants {
		idx := i
		inst := fmVarInsts[idx]
		width := 270.0
		items = append(items, kit.TrackedRect("fm-var-"+strconv.Itoa(idx),
			kit.Form(kit.FormProps{
				Controller: inst, Width: width, Variant: v,
				InitialValues: map[string]any{"v": v},
				Children: func(f *kit.FormInstance) []kit.Widget {
					return []kit.Widget{kit.FormItem(kit.FormItemProps{
						Form: f, Name: []string{"v"}, Label: v,
						Children: func(st kit.FormFieldState) kit.Widget {
							return fmInput(st, v, "fm-var-input-"+strconv.Itoa(idx))
						},
					})}
				},
			})))
	}
	return kit.RowSpacing(16, items...)
}

func fmRequiredForms() kit.Widget {
	marks := []string{"true", "optional", "false"}
	var items []kit.Widget
	for i, mark := range marks {
		idx := i
		inst := fmReqInsts[idx]
		items = append(items, kit.TrackedRect("fm-req-"+strconv.Itoa(idx),
			kit.Form(kit.FormProps{
				Controller: inst, Width: 360, RequiredMark: mark,
				InitialValues: map[string]any{"r": "required"},
				Children: func(f *kit.FormInstance) []kit.Widget {
					return []kit.Widget{
						kit.FormItem(kit.FormItemProps{
							Form: f, Name: []string{"r"}, Label: "Required",
							Rules: []kit.FormRule{{Required: true, Message: "必填"}},
							Children: func(st kit.FormFieldState) kit.Widget {
								return fmInput(st, "required", "fm-req-input-"+strconv.Itoa(idx))
							},
						}),
						kit.TrackedRect("fm-req-opt-"+strconv.Itoa(idx), kit.FormItem(kit.FormItemProps{
							Form: f, Name: []string{"o"}, Label: "Optional",
							Children: func(st kit.FormFieldState) kit.Widget {
								return fmInput(st, "optional", "fm-req-input-opt-"+strconv.Itoa(idx))
							},
						})),
					}
				},
			})))
	}
	return kit.RowSpacing(16, items...)
}

func fmSizeForms() kit.Widget {
	sizes := []string{"small", "middle", "large"}
	var items []kit.Widget
	for i, size := range sizes {
		idx := i
		inst := fmSizeInsts[idx]
		items = append(items, kit.TrackedRect("fm-size-"+strconv.Itoa(idx),
			kit.Form(kit.FormProps{
				Controller: inst, Width: 360, Size: size,
				InitialValues: map[string]any{"s": size},
				Children: func(f *kit.FormInstance) []kit.Widget {
					return []kit.Widget{kit.FormItem(kit.FormItemProps{
						Form: f, Name: []string{"s"}, Label: size,
						Children: func(st kit.FormFieldState) kit.Widget {
							return fmInput(st, size, "fm-size-input-"+strconv.Itoa(idx))
						},
					})}
				},
			})))
	}
	return kit.RowSpacing(16, items...)
}

func fmTimingForms() kit.Widget {
	onChange := kit.TrackedRect("fm-timing-on", kit.Form(kit.FormProps{
		Controller: fmOnInst, Width: 600, ValidateTrigger: "onChange",
		Children: func(f *kit.FormInstance) []kit.Widget {
			return []kit.Widget{
				kit.FormItem(kit.FormItemProps{
					Form: f, Name: []string{"email"}, Label: "Email (onChange)",
					Rules: []kit.FormRule{{Type: "email", Message: "不是合法邮箱"}},
					Children: func(st kit.FormFieldState) kit.Widget {
						return fmInput(st, "type and validate immediately", "fm-timing-on-input")
					},
				}),
				kit.FormItem(kit.FormItemProps{Form: f, Children: func(kit.FormFieldState) kit.Widget {
					return fmBtn("Set invalid", "fm-timing-on-bad", false, func() {
						f.SetFieldValue([]string{"email"}, "bad")
					})
				}}),
			}
		},
	}))
	onBlur := kit.TrackedRect("fm-timing-blur", kit.Form(kit.FormProps{
		Controller: fmBlurInst, Width: 600, ValidateTrigger: "onBlur",
		Children: func(f *kit.FormInstance) []kit.Widget {
			return []kit.Widget{
				kit.FormItem(kit.FormItemProps{
					Form: f, Name: []string{"email"}, Label: "Email (onBlur)",
					Rules: []kit.FormRule{{Type: "email", Message: "不是合法邮箱"}},
					Children: func(st kit.FormFieldState) kit.Widget {
						return fmInput(st, "blur to validate", "fm-timing-blur-input")
					},
				}),
				kit.FormItem(kit.FormItemProps{
					Form: f, Name: []string{"other"}, Label: "Blur target",
					Children: func(st kit.FormFieldState) kit.Widget {
						return fmInput(st, "click me to blur", "fm-timing-blur-target")
					},
				}),
				kit.FormItem(kit.FormItemProps{Form: f, Children: func(kit.FormFieldState) kit.Widget {
					return kit.RowSpacing(12,
						fmBtn("Set silent invalid", "fm-timing-blur-bad", false, func() {
							f.SetFieldValueSilent([]string{"email"}, "bad")
						}),
						fmBtn("Blur email", "fm-timing-blur-commit", false, func() {
							f.BlurField([]string{"email"})
						}),
					)
				}}),
			}
		},
	}))
	return kit.ColumnSpacing(16, onChange, onBlur)
}

func fmListForm() kit.Widget {
	return kit.TrackedRect("fm-list", kit.Form(kit.FormProps{
		Controller: fmListInst, Width: 660,
		Children: func(f *kit.FormInstance) []kit.Widget {
			return []kit.Widget{kit.FormList(kit.FormListProps{
				Form: f, Name: []string{"users"},
				InitialValue: []any{map[string]any{"first": "Ann", "last": "Lee"}},
				Children: func(fields []kit.FormListField, op kit.FormListOperation) kit.Widget {
					var rows []kit.Widget
					for _, fd := range fields {
						idx := fd.Index
						rows = append(rows, kit.RowSpacing(12,
							kit.SizedBox(220, 0, kit.FormItem(kit.FormItemProps{
								Form: f, Name: fd.Path("first"), Label: "First",
								Layout: "vertical", Required: true, RequiredSet: true,
								Rules: []kit.FormRule{{Required: true, Message: "first 必填"}},
								Children: func(st kit.FormFieldState) kit.Widget {
									return fmInput(st, "first", "fm-list-first-"+strconv.Itoa(idx))
								},
							})),
							kit.SizedBox(220, 0, kit.FormItem(kit.FormItemProps{
								Form: f, Name: fd.Path("last"), Label: "Last", Layout: "vertical",
								Children: func(st kit.FormFieldState) kit.Widget {
									return fmInput(st, "last", "fm-list-last-"+strconv.Itoa(idx))
								},
							})),
							fmBtn("Remove", "fm-list-del-"+strconv.Itoa(idx), false, func() { op.Remove(idx) }),
						))
					}
					rows = append(rows, kit.RowSpacing(12,
						fmBtn("Add", "fm-list-add", false, func() {
							op.Add(map[string]any{"first": "", "last": ""})
						}),
						fmBtn("Move first→last", "fm-list-move", false, func() {
							if len(fields) > 1 {
								op.Move(0, len(fields)-1)
							}
						}),
					))
					return kit.ColumnSpacing(12, rows...)
				},
			})}
		},
	}))
}

func fmListDragForm() kit.Widget {
	return kit.TrackedRect("fm-list-drag", kit.Form(kit.FormProps{
		Controller: fmListDragInst, Width: 420,
		Children: func(f *kit.FormInstance) []kit.Widget {
			return []kit.Widget{kit.FormList(kit.FormListProps{
				Form: f, Name: []string{"members"}, TrackID: "fm-list-drag-list",
				DragSorting: true, DragRowHeight: 40,
				InitialValue: []any{
					map[string]any{"name": "Alice"},
					map[string]any{"name": "Bob"},
				},
				Children: func(fields []kit.FormListField, op kit.FormListOperation) kit.Widget {
					var rows []kit.Widget
					for _, fd := range fields {
						idx := fd.Index
						row := []kit.Widget{}
						if fd.DragHandle != nil {
							row = append(row, kit.Center(fd.DragHandle()))
						}
						row = append(row, kit.SizedBox(200, 0, kit.FormItem(kit.FormItemProps{
							Form: f, Name: fd.Path("name"), Label: "Name", Layout: "vertical",
							Children: func(st kit.FormFieldState) kit.Widget {
								return fmInput(st, "name", "fm-drag-name-"+fmt.Sprint(idx))
							},
						})))
						rows = append(rows, kit.RowSpacing(12, row...))
					}
					return kit.ColumnSpacing(8, rows...)
				},
			})}
		},
	}))
}

func fmScrollForm() kit.Widget {
	return kit.TrackedRect("fm-scroll", kit.Form(kit.FormProps{
		Controller: fmScrollInst, Width: 420, TrackID: "fm-scroll-form", ScrollToFirstError: true,
		Children: func(f *kit.FormInstance) []kit.Widget {
			return []kit.Widget{
				kit.FormItem(kit.FormItemProps{
					Form: f, Name: []string{"user"}, Label: "User",
					Rules: []kit.FormRule{{Required: true, Message: "user 必填"}},
					Children: func(st kit.FormFieldState) kit.Widget {
						return fmInput(st, "user", "fm-scroll-user")
					},
				}),
				kit.SizedBox(0, 700, nil),
				fmBtn("Submit", "fm-scroll-submit", true, func() { f.Submit() }),
			}
		},
	}))
}

func fmFieldsStateValue(parts ...string) string {
	for _, fd := range fmFieldsState {
		if len(fd.Name) != len(parts) {
			continue
		}
		ok := true
		for i := range parts {
			if fd.Name[i] != parts[i] {
				ok = false
				break
			}
		}
		if ok {
			return fmStr(fd.Value)
		}
	}
	return ""
}

func fmFieldsForm() kit.Widget {
	return kit.TrackedRect("fm-fields", kit.Form(kit.FormProps{
		Controller: fmFieldsInst, Width: 420, Name: "global_state",
		Fields: fmFieldsState, FieldsSet: true,
		OnFieldsChange: func(changed, all []kit.FormFieldData) {
			fmFieldsChange++
			fmFieldsState = all
		},
		Children: func(f *kit.FormInstance) []kit.Widget {
			return []kit.Widget{
				kit.FormItem(kit.FormItemProps{
					Form: f, Name: []string{"username"}, Label: "Username",
					Rules: []kit.FormRule{{Required: true, Message: "Username is required"}},
					Children: func(st kit.FormFieldState) kit.Widget {
						return fmInput(st, "Username", "fm-fields-username")
					},
				}),
				kit.FormItem(kit.FormItemProps{
					Form: f, Name: []string{"profile", "email"}, Label: "Email",
					Children: func(st kit.FormFieldState) kit.Widget {
						return fmInput(st, "Email", "fm-fields-email")
					},
				}),
				fmBtn("Set Fields", "fm-fields-set", false, func() {
					fmFieldsSetCount++
					fmFieldsInst.SetFields([]kit.FormFieldData{
						{Name: []string{"username"}, Value: "Controlled", ValueSet: true},
						{Name: []string{"profile", "email"}, Value: "store@example.com", ValueSet: true},
					})
				}),
			}
		},
	}))
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	out["fm.async.err"] = fmAsyncErr
	out["fm.async.debounce_ms"] = fmDebounceMs
	out["fm.provider.events"] = float64(fmProviderEvents)

	out["fm.basic.user"] = fmStr(fmBasicInst.GetFieldValue([]string{"username"}))
	out["fm.basic.pass"] = fmStr(fmBasicInst.GetFieldValue([]string{"password"}))
	out["fm.basic.errors"] = len(fmBasicInst.ErrorFields())

	out["fm.method.store"] = fmStr(fmMethodInst.GetFieldValue([]string{"store"}))
	out["fm.method.msg"] = fmMethodMsg

	out["fm.layout.h"] = fmStr(fmHLayInst.GetFieldValue([]string{"h"}))
	out["fm.layout.v"] = fmStr(fmVLayInst.GetFieldValue([]string{"v"}))
	out["fm.layout.i"] = fmStr(fmILayInst.GetFieldValue([]string{"i"}))

	out["fm.disabled.value"] = fmStr(fmDisInst.GetFieldValue([]string{"dis"}))
	for i := range fmVarInsts {
		out["fm.variant."+strconv.Itoa(i)] = fmStr(fmVarInsts[i].GetFieldValue([]string{"v"}))
	}
	for i := range fmReqInsts {
		out["fm.required."+strconv.Itoa(i)] = fmStr(fmReqInsts[i].GetFieldValue([]string{"r"}))
	}
	for i := range fmSizeInsts {
		out["fm.size."+strconv.Itoa(i)] = fmStr(fmSizeInsts[i].GetFieldValue([]string{"s"}))
	}

	out["fm.timing.on.errors"] = len(fmOnInst.ErrorFields())
	out["fm.timing.blur.errors"] = len(fmBlurInst.ErrorFields())

	listVal := fmListInst.GetFieldValue([]string{"users"})
	out["fm.list.count"] = fmCount(listVal)
	out["fm.list.first0"] = fmStr(fmListInst.GetFieldValue([]string{"users", "0", "first"}))
	out["fm.listdrag.count"] = fmCount(fmListDragInst.GetFieldValue([]string{"members"}))
	out["fm.listdrag.first0"] = fmStr(fmListDragInst.GetFieldValue([]string{"members", "0", "name"}))
	out["fm.scroll.errors"] = len(fmScrollInst.ErrorFields())
	out["fm.scroll.scrolled"] = float64(fmScrollInst.ScrollCount())
	out["fm.fields.count"] = len(fmFieldsState)
	out["fm.fields.username"] = fmStr(fmFieldsInst.GetFieldValue([]string{"username"}))
	out["fm.fields.email"] = fmStr(fmFieldsInst.GetFieldValue([]string{"profile", "email"}))
	out["fm.fields.changed"] = float64(fmFieldsChange)
	out["fm.fields.setcount"] = float64(fmFieldsSetCount)
	out["fm.fields.store_user"] = fmFieldsStateValue("username")
	out["fm.fields.store_email"] = fmFieldsStateValue("profile", "email")
	out["fm.feedback.errors"] = len(fmFeedbackInst.ErrorFields())
	out["fm.feedback.code"] = fmStr(fmFeedbackInst.GetFieldValue([]string{"code"}))
	return out
}

type headlessController struct{ tokens theme.Tokens }

func (c headlessController) Facts() map[string]any            { return namespacedFacts(c.tokens) }
func (c headlessController) ScrollY() float64                 { return 0 }
func (c headlessController) InjectPointer(input.PointerEvent) {}
func (c headlessController) InjectKey(input.KeyEvent)         {}

type realController struct {
	win    *kit.Window
	tokens theme.Tokens
}

func (c realController) Facts() map[string]any               { return namespacedFacts(c.tokens) }
func (c realController) ScrollY() float64                    { return c.win.PageScrollY() }
func (c realController) InjectPointer(ev input.PointerEvent) { c.win.InjectPointer(ev) }
func (c realController) InjectKey(ev input.KeyEvent)         { c.win.InjectKey(ev) }

type fmPage struct{}

func (fmPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(fmPageMeta()) }

func fmPageMeta() doc.Meta {
	return doc.Meta{
		ID: "form", Title: "Form 表单",
		What: []string{
			"表单（对齐 antd Form 6.5.1：数据域、校验状态机、布局三段式）",
			"字段绑定为显式 builder(FieldState)（React clone-child 语义挂 DIFF）；Input 家族作 Item 载荷",
			"度量官方 prepareComponentToken verbatim（label 高=controlHeight 32、项距 marginLG 24、冒号 2/8、错误距 4/字号 12）",
			"已实现：异步 validator/防抖/Form.Provider、hasFeedback/feedbackIcons、scrollToFirstError/ScrollToField、Form.List 拖拽排序；未实现：fields 全受控（DIFF-004）",
		},
		Demos: []doc.Demo{
			{Title: fmBasic, Note: "官方 basic：两字段 + 提交/重置，onChange 默认校验。", Build: func(ctx kit.BuildContext) kit.Widget { return fmBasicForm() }},
			{Title: fmMethod, Note: "官方 表单方法调用：Fill/Validate/Reset（实例方法）。", Build: func(ctx kit.BuildContext) kit.Widget { return fmMethodForm() }},
			{Title: fmLayout, Note: "官方 表单布局：horizontal / vertical / inline。", Build: func(ctx kit.BuildContext) kit.Widget { return fmLayoutForms() }},
			{Title: fmDisabled, Note: "官方 表单禁用：disabled 下发控件。", Build: func(ctx kit.BuildContext) kit.Widget { return fmDisabledForm() }},
			{Title: fmVariant, Note: "官方 表单变体：outlined/filled/borderless/underlined。", Build: func(ctx kit.BuildContext) kit.Widget { return fmVariantForms() }},
			{Title: fmRequired, Note: "官方 必选样式：requiredMark true/optional/false。", Build: func(ctx kit.BuildContext) kit.Widget { return fmRequiredForms() }},
			{Title: fmSize, Note: "官方 表单尺寸：small/middle/large。", Build: func(ctx kit.BuildContext) kit.Widget { return fmSizeForms() }},
			{Title: fmTiming, Note: "官方 校验时机：onChange 键入即验 vs onBlur 失焦才验。", Build: func(ctx kit.BuildContext) kit.Widget { return fmTimingForms() }},
			{Title: fmListDemo, Note: "官方 动态增减：Form.List add/remove（可提交数组）。", Build: func(ctx kit.BuildContext) kit.Widget { return fmListForm() }},
			{Title: fmListDrag, Note: "官方 dynamic-form-items-drag-sorting：Form.List 行拖拽手柄（A5 Sortable）。", Build: func(ctx kit.BuildContext) kit.Widget { return fmListDragForm() }},
			{Title: fmScroll, Note: "官方 scrollToFirstError：提交失败滚动到首个错误字段（Tall spacer 制造视口外）。", Build: func(ctx kit.BuildContext) kit.Widget { return fmScrollForm() }},
			{Title: fmFields, Note: "官方 global-state：fields 受控 store（FieldData[]）+ OnFieldsChange 平铺回传；preserve 未注册值可读。", Build: func(ctx kit.BuildContext) kit.Widget { return fmFieldsForm() }},
			{Title: fmAsync, Note: "异步 validator（validating 态回写）+ validateDebounce 防抖 + Form.Provider 聚合事件。", Build: func(ctx kit.BuildContext) kit.Widget { return fmAsyncForm() }},
			{Title: fmFeedback, Note: "官方 hasFeedback：成功/失败图标 zoomIn + 异步 validating 转圈（全局 feedbackIcons 自定义成功图标）。", Build: func(ctx kit.BuildContext) kit.Widget { return fmFeedbackForm() }},
		},
		API: formAPITable(),
	}
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "form", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/form/testdata/spec_golden/form_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/form/testdata/spec_golden/form_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunForm(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(fmPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-form", Theme: uitest.ThemeTokens(*themeName)}
	if *auditReal {
		// 动效窗审计：反馈图标 zoomIn/validating 转圈会扰动帧断言，审计车道 reduced-motion 冻结。
		cfg.Motion = kit.MotionConfig{Enabled: true, ReducedMotion: true}
	}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit form — 10 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, fmPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "form: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-fm-audit"); err == nil {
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
			rep, err := uitest.RunReal(win, realController{win: win, tokens: uitest.ThemeTokens(*themeName)}, specPath, reportPath, *themeName)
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
		fmt.Fprintln(os.Stderr, "form: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-form", "ok": true, "demos": 9, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunForm(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-form-fp", Theme: uitest.ThemeTokens(themeName)}
	cfg.Motion = kit.MotionConfig{Enabled: true, ReducedMotion: true} // 指纹车道冻结反馈图标动效
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit form — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, fmPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "form fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "form fp: run:", err)
		os.Exit(1)
	}
}
