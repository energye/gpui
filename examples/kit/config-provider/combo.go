//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package main

// combo.go — ConfigProvider「消费者实测」组合验证卡（ConfigProvider×真组件）。
// 前面 cpProbe 卡用基础 Text 读 ctx（证注入），本文件改用**真组件**验证 ctx 消费者
// 端到端：尺寸→真窗几何高度档、语言→真窗文本、外观→真窗底色占比、禁用→真窗点击零变化。
// 全部走一窗内的组合摆位 + 断言，不实现组件行为。

import "github.com/energye/gpui/ui/kit"

const (
	ccSizeTitle     = "消费者尺寸实测"
	ccVariantTitle  = "消费者外观实测"
	ccLocaleTitle   = "消费者语言实测"
	ccDisabledTitle = "消费者禁用实测"
)

// ccSizeRow renders one real component under componentSize=large and =small,
// each wrapped in a TrackedRect so the audit can assert its height tier.
func ccSizeRow(slug string, mk func() kit.Widget) kit.Widget {
	return kit.ColumnSpacing(4,
		kit.Text(slug),
		kit.RowSpacing(12,
			kit.TrackedRect("cc-"+slug+"-l", kit.ConfigProvider(kit.ConfigProviderProps{Child: mk(), Size: kit.SizeType("large"), SizeSet: true})),
			kit.TrackedRect("cc-"+slug+"-s", kit.ConfigProvider(kit.ConfigProviderProps{Child: mk(), Size: kit.SizeType("small"), SizeSet: true})),
		),
	)
}

// ccSizeDemo renders every wired size-carrying control under large/small.
func ccSizeDemo() kit.Widget {
	return kit.ColumnSpacing(10,
		ccSizeRow("input", func() kit.Widget { return kit.Input(kit.InputProps{Width: 200}) }),
		ccSizeRow("input-number", func() kit.Widget { return kit.InputNumber(kit.InputNumberProps{}) }),
		ccSizeRow("select", func() kit.Widget {
			return kit.Select(kit.SelectProps{Options: []kit.SelectOption{{Label: "A", Value: "a"}}, Width: 200})
		}),
		ccSizeRow("auto-complete", func() kit.Widget { return kit.AutoComplete(kit.AutoCompleteProps{}) }),
		ccSizeRow("cascader", func() kit.Widget { return kit.Cascader(kit.CascaderProps{}) }),
		ccSizeRow("tree-select", func() kit.Widget { return kit.TreeSelect(kit.TreeSelectProps{}) }),
		ccSizeRow("date-picker", func() kit.Widget { return kit.DatePicker(kit.DatePickerProps{}) }),
		ccSizeRow("time-picker", func() kit.Widget { return kit.TimePicker(kit.TimePickerProps{}) }),
		ccSizeRow("color-picker", func() kit.Widget { return kit.ColorPicker(kit.ColorPickerProps{}) }),
		ccSizeRow("button", func() kit.Widget { return kit.Button(kit.ButtonProps{Title: "OK"}) }),
		ccSizeRow("radio", func() kit.Widget {
			return kit.RadioGroup(kit.RadioGroupProps{OptionType: "button", Options: []kit.RadioOption{{Label: "A", Value: "a"}}})
		}),
		ccSizeRow("switch", func() kit.Widget { return kit.Switch(kit.SwitchProps{}) }),
		ccSizeRow("mentions", func() kit.Widget { return kit.Mentions(kit.MentionsProps{}) }),
	)
}

// ccVariantDemo renders a real Select under variant=filled (底色=colorFillAlter).
func ccVariantDemo() kit.Widget {
	return kit.ColumnSpacing(10,
		kit.Text("Select variant=filled"),
		kit.TrackedRect("cc-variant-filled", kit.ConfigProvider(kit.ConfigProviderProps{
			Child:   kit.Select(kit.SelectProps{Options: []kit.SelectOption{{Label: "A", Value: "a"}}, Width: 200}),
			Variant: kit.ScopeVariantType("filled"), VariantSet: true,
		})),
	)
}

// ccLocaleDemo renders real Transfer/List (empty) under locale=en-US.
func ccLocaleDemo() kit.Widget {
	return kit.ColumnSpacing(10,
		kit.Text("Transfer locale=en-US"),
		kit.TrackedRect("cc-locale-transfer", kit.ConfigProvider(kit.ConfigProviderProps{
			Child:  kit.Transfer(kit.TransferProps{ShowSearch: true, Titles: [2]string{"Left", "Right"}}),
			Locale: "en-US", LocaleSet: true,
		})),
		kit.Text("List locale=en-US"),
		kit.TrackedRect("cc-locale-list", kit.ConfigProvider(kit.ConfigProviderProps{
			Child:  kit.List(kit.ListProps{}),
			Locale: "en-US", LocaleSet: true,
		})),
		kit.Text("Select locale=en-US"),
		kit.TrackedRect("cc-locale-select", kit.ConfigProvider(kit.ConfigProviderProps{
			Child:  kit.Select(kit.SelectProps{TrackID: "cc-locale-select-sel", Width: 200}),
			Locale: "en-US", LocaleSet: true,
		})),
	)
}

// ccDisabledDemo renders a real Button under componentDisabled=true.
func ccDisabledDemo() kit.Widget {
	d := true
	return kit.ColumnSpacing(10,
		kit.Text("componentDisabled=true → Button"),
		kit.TrackedRect("cc-btn-disabled", kit.ConfigProvider(kit.ConfigProviderProps{
			Child: kit.Button(kit.ButtonProps{Title: "OK"}), ComponentDisabled: &d,
		})),
	)
}
