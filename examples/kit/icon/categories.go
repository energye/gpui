package main

import (
	"strings"

	"github.com/energye/gpui/ui/kit"
)

var catDirection = []string{
	"StepBackward",
	"StepForward",
	"FastBackward",
	"FastForward",
	"Shrink",
	"ArrowsAlt",
	"Down",
	"Up",
	"Left",
	"Right",
	"CaretUp",
	"CaretDown",
	"CaretLeft",
	"CaretRight",
	"UpCircle",
	"DownCircle",
	"LeftCircle",
	"RightCircle",
	"DoubleRight",
	"DoubleLeft",
	"VerticalLeft",
	"VerticalRight",
	"VerticalAlignTop",
	"VerticalAlignMiddle",
	"VerticalAlignBottom",
	"Forward",
	"Backward",
	"Rollback",
	"Enter",
	"Retweet",
	"Swap",
	"SwapLeft",
	"SwapRight",
	"ArrowUp",
	"ArrowDown",
	"ArrowLeft",
	"ArrowRight",
	"PlayCircle",
	"UpSquare",
	"DownSquare",
	"LeftSquare",
	"RightSquare",
	"Login",
	"Logout",
	"MenuFold",
	"MenuUnfold",
	"BorderBottom",
	"BorderHorizontal",
	"BorderInner",
	"BorderOuter",
	"BorderLeft",
	"BorderRight",
	"BorderTop",
	"BorderVerticle",
	"PicCenter",
	"PicLeft",
	"PicRight",
	"RadiusBottomleft",
	"RadiusBottomright",
	"RadiusUpleft",
	"RadiusUpright",
	"Fullscreen",
	"FullscreenExit",
}

var catSuggestion = []string{
	"Question",
	"QuestionCircle",
	"Plus",
	"PlusCircle",
	"Pause",
	"PauseCircle",
	"Minus",
	"MinusCircle",
	"PlusSquare",
	"MinusSquare",
	"Info",
	"InfoCircle",
	"Exclamation",
	"ExclamationCircle",
	"Close",
	"CloseCircle",
	"CloseSquare",
	"Check",
	"CheckCircle",
	"CheckSquare",
	"ClockCircle",
	"Warning",
	"IssuesClose",
	"Stop",
}

var catEditor = []string{
	"Edit",
	"Form",
	"Copy",
	"Scissor",
	"Delete",
	"Snippets",
	"Diff",
	"Highlight",
	"AlignCenter",
	"AlignLeft",
	"AlignRight",
	"BgColors",
	"Bold",
	"Italic",
	"Underline",
	"Strikethrough",
	"Redo",
	"Undo",
	"ZoomIn",
	"ZoomOut",
	"FontColors",
	"FontSize",
	"LineHeight",
	"Dash",
	"SmallDash",
	"SortAscending",
	"SortDescending",
	"Drag",
	"OrderedList",
	"UnorderedList",
	"RadiusSetting",
	"ColumnWidth",
	"ColumnHeight",
}

var catData = []string{
	"AreaChart",
	"PieChart",
	"BarChart",
	"DotChart",
	"LineChart",
	"RadarChart",
	"HeatMap",
	"Fall",
	"Rise",
	"Stock",
	"BoxPlot",
	"Fund",
	"Sliders",
}

var catLogo = []string{
	"Android",
	"Apple",
	"Windows",
	"Ie",
	"Chrome",
	"Github",
	"Aliwangwang",
	"Dingding",
	"WeiboSquare",
	"WeiboCircle",
	"TaobaoCircle",
	"Html5",
	"Weibo",
	"Twitter",
	"Wechat",
	"WhatsApp",
	"Youtube",
	"AlipayCircle",
	"Taobao",
	"Dingtalk",
	"Skype",
	"Qq",
	"MediumWorkmark",
	"Gitlab",
	"Medium",
	"Linkedin",
	"GooglePlus",
	"Dropbox",
	"Facebook",
	"Codepen",
	"CodeSandbox",
	"CodeSandboxCircle",
	"Amazon",
	"Google",
	"CodepenCircle",
	"Alipay",
	"AntDesign",
	"AntCloud",
	"Aliyun",
	"Zhihu",
	"Slack",
	"SlackSquare",
	"Behance",
	"BehanceSquare",
	"Dribbble",
	"DribbbleSquare",
	"Instagram",
	"Yuque",
	"Alibaba",
	"Yahoo",
	"Reddit",
	"Sketch",
	"WechatWork",
	"OpenAI",
	"Anthropic",
	"Claude",
	"Gemini",
	"Mistral",
	"DeepSeek",
	"Qwen",
	"Perplexity",
	"HuggingFace",
	"Ollama",
	"Replicate",
	"ElevenLabs",
	"Telegram",
	"Mastodon",
	"Threads",
	"Snapchat",
	"Discord",
	"X",
	"Bilibili",
	"Pinterest",
	"TikTok",
	"Spotify",
	"Twitch",
	"Linux",
	"Java",
	"JavaScript",
	"Python",
	"Ruby",
	"DotNet",
	"Kubernetes",
	"Docker",
	"Baidu",
	"HarmonyOS",
}

// ---- 目录分组（官方 icon 总览页分类；注册表基名 PascalCase 口径） ----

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
