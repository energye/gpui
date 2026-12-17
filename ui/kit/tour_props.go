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

// tour_props.go — Tour 配置面（官方 TourProps + TourStep，复用 G3 引导语义）。
// 声明式入口：Tour(TourProps{Steps: [...]}) → 遮罩打洞 + 引导卡片。

// TourType aliases the G3 panel skin (default/primary).
type TourType = TourMaskType

// TourPlacement aliases the G3 panel placement enum.
type TourPlacement = TourMaskPlacement

const (
	TourTypeDefault = TourMaskTypeDefault
	TourTypePrimary = TourMaskTypePrimary
)

// TourGap controls the highlight hole outset and corner radius
// (official gap: {offset?: number | [number,number]; radius?: number}).
type TourGap struct {
	OffsetX float64
	OffsetY float64
	Radius  float64
}

// DefaultTourGap returns offset 6 radius 2 per antd 6.5.1.
func DefaultTourGap() TourGap {
	return TourGap{OffsetX: 6, OffsetY: 6, Radius: 2}
}

// TourButtonProps mirrors official nextButtonProps/prevButtonProps
// ({ children: ReactNode; onClick: Function }).
type TourButtonProps struct {
	Children string
	OnClick  func()
}

// TourStepProps is one guided card (official TourStep).
type TourStepProps struct {
	Target             TourMaskRect
	TargetSet          bool
	Arrow              bool
	ArrowSet           bool
	CloseIcon          bool
	CloseIconSet       bool
	Cover              bool // desktop equivalent of cover node: reserved band
	CoverSet           bool
	Title              string
	Description        string
	Placement          TourPlacement
	PlacementSet       bool
	OnClose            func()
	Mask               bool
	MaskSet            bool
	Type               TourType
	TypeSet            bool
	NextButtonProps    TourButtonProps
	PrevButtonProps    TourButtonProps
	ScrollIntoViewOptions   bool
	ScrollIntoViewOptionsSet bool
}

// TourProps configures one guided tour (official TourProps).
type TourProps struct {
	Open                     bool
	OpenSet                  bool
	Current                  int
	CurrentSet               bool
	Steps                    []TourStepProps
	Arrow                    bool
	ArrowSet                 bool
	CloseIcon                bool
	CloseIconSet             bool
	DisabledInteraction      bool
	Gap                      TourGap
	GapSet                   bool
	Keyboard                 bool
	KeyboardSet              bool
	Placement                TourPlacement
	PlacementSet             bool
	Mask                     bool
	MaskSet                  bool
	MaskColorSet             bool
	MaskColorR               float64
	MaskColorG               float64
	MaskColorB               float64
	MaskColorA               float64
	Type                     TourType
	ZIndex                   int
	ZIndexSet                bool
	ScrollIntoViewOptions    bool
	ScrollIntoViewOptionsSet bool
	IndicatorsRender         func(current, total int) string
	ActionsRender            func(current, total int) string
	Locale                   string
	ViewportW                float64
	ViewportH                float64
	OnChange                 func(current int)
	OnClose                  func()
	OnFinish                 func()
	TrackID                  string
}

// DefaultTourProps returns antd 6.5.1 aligned defaults.
func DefaultTourProps() TourProps {
	return TourProps{
		Arrow:                 true,
		ArrowSet:              false,
		CloseIcon:             true,
		CloseIconSet:          false,
		DisabledInteraction:   false,
		Gap:                   DefaultTourGap(),
		GapSet:                false,
		Keyboard:              true,
		KeyboardSet:           false,
		Placement:             TourMaskPlacementBottom,
		PlacementSet:          false,
		Mask:                  true,
		MaskSet:               false,
		Type:                  TourTypeDefault,
		ZIndex:                1001,
		ZIndexSet:             false,
		ScrollIntoViewOptions: true,
		Locale:                "", // empty = follow ConfigProvider ctx.Locale
		ViewportW:             1200,
		ViewportH:             800,
	}
}

// TourToMaskProps projects the declarative tour onto the G3 imperative host.
func TourToMaskProps(p TourProps) TourMaskProps {
	mp := DefaultTourMaskProps()
	mp.Open = p.Open
	mp.Current = p.Current
	mp.CurrentSet = p.CurrentSet
	mp.Type = TourMaskType(p.Type)
	mp.Placement = TourMaskPlacement(p.Placement)
	mp.PlacementSet = p.PlacementSet
	mp.Mask = p.Mask
	mp.MaskSet = p.MaskSet
	mp.MaskColorSet = p.MaskColorSet
	mp.MaskColorR, mp.MaskColorG = p.MaskColorR, p.MaskColorG
	mp.MaskColorB, mp.MaskColorA = p.MaskColorB, p.MaskColorA
	mp.Gap = TourMaskGap{OffsetX: p.Gap.OffsetX, OffsetY: p.Gap.OffsetY, Radius: p.Gap.Radius}
	mp.GapSet = p.GapSet
	mp.Arrow = p.Arrow
	mp.ArrowSet = p.ArrowSet
	mp.Keyboard = p.Keyboard
	mp.KeyboardSet = p.KeyboardSet
	mp.CloseIcon = p.CloseIcon
	mp.CloseIconSet = p.CloseIconSet
	mp.DisabledInteraction = p.DisabledInteraction
	mp.ZIndex = p.ZIndex
	mp.ZIndexSet = p.ZIndexSet
	mp.ScrollIntoView = p.ScrollIntoViewOptions
	mp.ScrollIntoViewSet = p.ScrollIntoViewOptionsSet
	return mp
}

// TourStepsToMask projects declarative steps onto the G3 step list.
func TourStepsToMask(steps []TourStepProps) []TourMaskStep {
	out := make([]TourMaskStep, len(steps))
	for i, s := range steps {
		out[i] = TourMaskStep{
			Title:        s.Title,
			Description:  s.Description,
			CoverSet:     s.CoverSet && s.Cover,
			Target:       s.Target,
			TargetSet:    s.TargetSet,
			Placement:    TourMaskPlacement(s.Placement),
			PlacementSet: s.PlacementSet,
			Type:         TourMaskType(s.Type),
			TypeSet:      s.TypeSet,
			Mask:         s.Mask,
			MaskSet:      s.MaskSet,
			Arrow:        s.Arrow,
			ArrowSet:     s.ArrowSet,
			NextText:     s.NextButtonProps.Children,
			PrevText:     s.PrevButtonProps.Children,
		}
	}
	return out
}
