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

// 实现模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）。

import (
	"fmt"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// Avatar builds one antd Avatar.
func Avatar(props AvatarProps) Widget { return avatarWidget{props: props} }

type avatarWidget struct{ props AvatarProps }

func (w avatarWidget) CreateState() State { return &avatarState{props: w.props} }

type avatarState struct {
	StateBase
	props AvatarProps
}

func (s *avatarState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(avatarWidget); ok {
		s.props = w.props
	}
}

func (s *avatarState) Build(ctx BuildContext) Widget {
	p := s.props
	p.Screens = screensFor(ctx, p.Screens)
	seed := ctx.Theme()
	res := ResolveAvatar(seed, p)

	// src 加载失败链（官方 onError）：nil buf → OnError → false 回退 icon/text。
	if res.Mode == "image" && p.SrcBuf == nil {
		fallback := true
		if p.OnError != nil {
			fallback = !p.OnError()
		}
		if fallback {
			switch {
			case p.Icon != "":
				res.Mode = "icon"
			case p.Children != "":
				res.Mode = "text"
			default:
				res.Mode = "empty"
			}
		}
	}

	var content Widget
	switch res.Mode {
	case "image":
		im := rendering.NewRenderImage(res.Size, res.Size)
		im.SetImage(p.SrcBuf)
		content = renderObjectWidget{ro: im}
	case "icon":
		ip := DefaultIconProps(p.Icon)
		ip.Variant = "outlined"
		ip.Size, ip.SizeSet = res.IconSize, true
		ip.Color, ip.ColorSet = colorString(res.TextColor), true
		content = Icon(ip)
	case "text":
		label := prim.NewLabel(prim.LabelProps{
			Text:  p.Children,
			Style: prim.TextStyle{FontSize: res.FontSize, Color: res.TextColor, HasColor: true},
			Seed:  seed, Face: ctx.Face(),
		})
		scale := AvatarTextScale(res, label.MeasureWidth(p.Children))
		content = Text(p.Children, TextSize(res.FontSize*scale), TextColor(res.TextColor))
	}

	return SizedBox(res.Size, res.Size, DecoratedBox(PrimDecorSpec{
		FixedW: res.Size, FixedH: res.Size,
		Bg: res.Bg, Radius: res.Radius,
	}, Center(content)))
}

// AvatarGroup builds Avatar.Group（重叠排列 + maxCount +N；popover 待 F4）.
func AvatarGroup(props AvatarGroupProps) Widget { return avatarGroupWidget{props: props} }

type avatarGroupWidget struct{ props AvatarGroupProps }

func (w avatarGroupWidget) CreateState() State { return &avatarGroupState{props: w.props} }

type avatarGroupState struct {
	StateBase
	props AvatarGroupProps
}

func (s *avatarGroupState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(avatarGroupWidget); ok {
		s.props = w.props
	}
}

func (s *avatarGroupState) Build(ctx BuildContext) Widget {
	p := s.props
	seed := ctx.Theme()
	res := ResolveAvatarGroup(seed, p)

	shown := p.Avatars
	if p.MaxCount > 0 && len(shown) > p.MaxCount {
		shown = shown[:p.MaxCount]
	}
	var items []Widget
	for _, ap := range shown {
		if p.Size != "" {
			ap.Size = p.Size
		}
		if p.Shape != "" {
			ap.Shape = p.Shape
		}
		av := Avatar(ap)
		// group边框环（groupBorderColor + lineWidth）。
		r := ResolveAvatar(seed, ap)
		items = append(items, SizedBox(r.Size+2*res.BorderWidth, r.Size+2*res.BorderWidth,
			DecoratedBox(PrimDecorSpec{
				FixedW: r.Size + 2*res.BorderWidth, FixedH: r.Size + 2*res.BorderWidth,
				Bg: res.BorderColor, Radius: r.Radius + res.BorderWidth,
			}, Center(av))))
	}
	if res.Overflow > 0 {
		extra := AvatarProps{Children: fmt.Sprintf("+%d", res.Overflow), Size: p.Size, Shape: p.Shape}
		if p.MaxStyle != nil {
			extra = *p.MaxStyle
			extra.Children = fmt.Sprintf("+%d", res.Overflow)
		}
		extraBase := Widget(Avatar(extra))
		extraWidget := extraBase
		// 官方 maxPopover：+N 浮层展示被折叠的头像。
		rest := p.Avatars
		if p.MaxCount > 0 && len(rest) > p.MaxCount {
			rest = rest[p.MaxCount:]
		} else {
			rest = nil
		}
		if len(rest) > 0 {
			var restItems []Widget
			for _, ap := range rest {
				if p.Size != "" {
					ap.Size = p.Size
				}
				if p.Shape != "" {
					ap.Shape = p.Shape
				}
				restItems = append(restItems, Avatar(ap))
			}
			trigger := p.MaxPopoverTrigger
			if trigger == "" {
				trigger = "hover"
			}
			extraWidget = Popover(PopoverProps{
				Content:   "max",
				Placement: p.MaxPopoverPlacement,
				Trigger:   trigger,
				Arrow:     false, ArrowSet: true,
				Child:        extraBase,
				TrackID:      p.TrackID + "-max",
				OnOpenChange: p.OnMaxPopoverChange,
			})
		}
		if p.TrackID != "" {
			extraWidget = TrackedRect(p.TrackID+"-max", extraWidget)
		}
		items = append(items, extraWidget)
	}
	// 重叠：负 spacing（官方 marginInlineStart -marginXS）。
	return RowSpacing(res.Overlapping, items...)
}
