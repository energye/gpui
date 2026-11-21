//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package theme

// Seed is the designer-facing seed token set, mirroring antd 6.5.1
// components/theme/themes/seed.ts (SeedToken). Color seeds are strings:
// empty ColorLink/ColorTextBase/ColorBgBase mean "algorithm default"
// (link falls back to colorInfo; neutral bases fall back per theme).
//
// The derivation pipeline is Seed → DefaultAlgorithm → Dark/Compact
// overrides → alias layer, exactly the official order
// (getDesignToken: seed → algorithm chain → formatToken).
type Seed struct {
	// Preset color palettes (defaultPresetColors).
	Blue, Purple, Cyan, Green, Magenta, Pink, Red, Orange, Yellow, Volcano, Geekblue, Gold, Lime string

	// Color
	ColorPrimary   string
	ColorSuccess   string
	ColorWarning   string
	ColorError     string
	ColorInfo      string
	ColorLink      string
	ColorTextBase  string
	ColorBgBase    string

	// Font
	FontFamily     string
	FontFamilyCode string
	FontSize       float64

	// Line
	LineWidth float64
	LineType  string

	// Motion
	MotionUnit float64
	MotionBase        float64
	MotionEaseOutCirc string
	MotionEaseInOutCirc string
	MotionEaseOut       string
	MotionEaseInOut     string
	MotionEaseOutBack   string
	MotionEaseInBack    string
	MotionEaseInQuint   string
	MotionEaseOutQuint  string

	// Radius
	BorderRadius float64

	// Size
	SizeUnit       float64
	SizeStep       float64
	SizePopupArrow float64

	// Control Base
	ControlHeight float64

	// zIndex
	ZIndexBase      float64
	ZIndexPopupBase float64

	// Image
	OpacityImage float64

	// Wireframe
	Wireframe bool

	// Motion
	Motion bool
}

// DefaultSeed returns the antd 6.5.1 default seed verbatim (seed.ts).
func DefaultSeed() Seed {
	return Seed{
		Blue:     "#1677FF",
		Purple:   "#722ED1",
		Cyan:     "#13C2C2",
		Green:    "#52C41A",
		Magenta:  "#EB2F96",
		Pink:     "#EB2F96",
		Red:      "#F5222D",
		Orange:   "#FA8C16",
		Yellow:   "#FADB14",
		Volcano:  "#FA541C",
		Geekblue: "#2F54EB",
		Gold:     "#FAAD14",
		Lime:     "#A0D911",

		ColorPrimary:  "#1677ff",
		ColorSuccess:  "#52c41a",
		ColorWarning:  "#faad14",
		ColorError:    "#ff4d4f",
		ColorInfo:     "#1677ff",
		ColorLink:     "",
		ColorTextBase: "",
		ColorBgBase:   "",

		FontFamily: `-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial,
'Noto Sans', sans-serif, 'Apple Color Emoji', 'Segoe UI Emoji', 'Segoe UI Symbol',
'Noto Color Emoji'`,
		FontFamilyCode: `'SFMono-Regular', Consolas, 'Liberation Mono', Menlo, Courier, monospace`,
		FontSize:       14,

		LineWidth: 1,
		LineType:  "solid",

		MotionUnit:        0.1,
		MotionBase:        0,
		MotionEaseOutCirc:   "cubic-bezier(0.08, 0.82, 0.17, 1)",
		MotionEaseInOutCirc: "cubic-bezier(0.78, 0.14, 0.15, 0.86)",
		MotionEaseOut:       "cubic-bezier(0.215, 0.61, 0.355, 1)",
		MotionEaseInOut:     "cubic-bezier(0.645, 0.045, 0.355, 1)",
		MotionEaseOutBack:   "cubic-bezier(0.12, 0.4, 0.29, 1.46)",
		MotionEaseInBack:    "cubic-bezier(0.71, -0.46, 0.88, 0.6)",
		MotionEaseInQuint:   "cubic-bezier(0.755, 0.05, 0.855, 0.06)",
		MotionEaseOutQuint:  "cubic-bezier(0.23, 1, 0.32, 1)",

		BorderRadius: 6,

		SizeUnit:       4,
		SizeStep:       4,
		SizePopupArrow: 16,

		ControlHeight: 32,

		ZIndexBase:      0,
		ZIndexPopupBase: 1000,

		OpacityImage: 1,
		Wireframe:    false,
		Motion:       true,
	}
}