package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// uiLang selects the active interface language.
type uiLang int

const (
	langEN uiLang = iota
	langZH
)

func (l uiLang) label() string {
	if l == langZH {
		return "中文"
	}
	return "EN"
}

// detectSystemLang detects the OS default language (Simplified/Traditional
// Chinese -> langZH, otherwise langEN) without requiring CGO.
func detectSystemLang() uiLang {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			if isChineseLocale(v) {
				return langZH
			}
			// Respect explicit non-C locale env vars when present.
			lv := strings.ToLower(v)
			if lv != "c" && lv != "posix" && !strings.HasPrefix(lv, "c.") {
				return langEN
			}
		}
	}
	if runtime.GOOS == "darwin" {
		if out, err := exec.Command("defaults", "read", "-g", "AppleLanguages").Output(); err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				s := strings.TrimSpace(line)
				s = strings.Trim(s, `()," `)
				if s == "" {
					continue
				}
				if isChineseLocale(s) {
					return langZH
				}
				return langEN
			}
		}
	}
	return langEN
}

func isChineseLocale(s string) bool {
	lv := strings.ToLower(strings.TrimSpace(s))
	return strings.HasPrefix(lv, "zh")
}

// i18nStrings holds all localized UI copy for Abeced.
type i18nStrings struct {
	SearchPlaceholder string
	SearchLabel       string
	ClearEsc          string
	ClearPrefix       string

	SortPrefix string
	SortAlpha  string
	SortUsage  string

	SysOn       string
	SysHidden   string
	Settings    string
	SettingsHit string

	LabelLayout string
	LayoutBelow string
	LayoutRight string
	LayoutAuto  string
	LayoutRail  string

	LabelLetters   string
	LettersAll     string
	LettersPopOnly string

	LabelChinese string
	CJKSymbol    string
	CJKPinyin    string

	LabelHover string
	HoverOff   string
	HoverOn    string

	LabelLanguage string

	ScanningApps string
	NoAppsFound  string

	AutoStageHint string
	LeftPaneHint  string

	FooterRailScrubL1  string
	FooterRailScrubSub string
	FooterGridScrubL1  string
	FooterGridScrubSub string
	FooterRailIdle     string
	FooterGridIdle     string
	FooterHoverIdle    string

	MenuFile        string
	MenuView        string
	MenuOpenAbeced  string
	MenuSettings    string
	MenuKeyboard    string
	MenuOpenAtLogin string
	MenuLayoutBelow string
	MenuLayoutRight string
	MenuLayoutAuto  string
	MenuLayoutRail  string
}

var (
	stringsEN = i18nStrings{
		SearchPlaceholder: "Search apps (e.g. adps) · ⌘F",
		SearchLabel:       "Search apps",
		ClearEsc:          "ESC ×",
		ClearPrefix:       "CLEAR ×",

		SortPrefix: "SORT: ",
		SortAlpha:  "A–Z",
		SortUsage:  "USAGE",

		SysOn:       "SYS: ON",
		SysHidden:   "SYS: HIDDEN",
		Settings:    "SETTINGS",
		SettingsHit: "SETTINGS ×",

		LabelLayout: "LAYOUT",
		LayoutBelow: "BELOW",
		LayoutRight: "RIGHT",
		LayoutAuto:  "AUTO",
		LayoutRail:  "RAIL",

		LabelLetters:   "LETTERS",
		LettersAll:     "ALL A–Z",
		LettersPopOnly: "POPULATED ONLY",

		LabelChinese: "CHINESE",
		CJKSymbol:    "# SYMBOL",
		CJKPinyin:    "A–Z PINYIN",

		LabelHover: "HOVER",
		HoverOff:   "CLICK / DRAG",
		HoverOn:    "HOVER SELECT",

		LabelLanguage: "LANGUAGE",

		ScanningApps: "SCANNING APPLICATIONS…",
		NoAppsFound:  "No applications found",

		AutoStageHint: "SELECT OR SLIDE ↓ ON A LETTER TO REVEAL APPS",
		LeftPaneHint:  "Slide ↓ on a letter for L2 index",

		FooterRailScrubL1:  "Slide → deeper · Release to confirm",
		FooterRailScrubSub: "Slide ← back · → deeper · Release",
		FooterGridScrubL1:  "Slide ↓ L2 index · Release to confirm",
		FooterGridScrubSub: "Slide ↑ back · ↓ deeper · Release",
		FooterRailIdle:     "⌘F Search · Drag rail · ↵ Open",
		FooterGridIdle:     "⌘F Search · Drag ↓ L2 · ↵ Open",
		FooterHoverIdle:    "⌘F Search · Hover letter to select · ↵ Open",

		MenuFile:        "File",
		MenuView:        "View",
		MenuOpenAbeced:  "Open Abeced",
		MenuSettings:    "Settings…",
		MenuKeyboard:    "Show Keyboard Viewer",
		MenuOpenAtLogin: "Open at Login",
		MenuLayoutBelow: "Layout: Grid Below",
		MenuLayoutRight: "Layout: Grid Right",
		MenuLayoutAuto:  "Layout: Grid Auto",
		MenuLayoutRail:  "Layout: Vertical Rail",
	}

	stringsZH = i18nStrings{
		SearchPlaceholder: "搜索应用（如 adps / wx）· ⌘F",
		SearchLabel:       "搜索应用",
		ClearEsc:          "ESC ×",
		ClearPrefix:       "清除 ×",

		SortPrefix: "排序: ",
		SortAlpha:  "A–Z",
		SortUsage:  "常用",

		SysOn:       "系统: 显示",
		SysHidden:   "系统: 隐藏",
		Settings:    "设置",
		SettingsHit: "设置 ×",

		LabelLayout: "布局",
		LayoutBelow: "下方",
		LayoutRight: "右侧",
		LayoutAuto:  "自动",
		LayoutRail:  "竖条",

		LabelLetters:   "字母",
		LettersAll:     "全部 A–Z",
		LettersPopOnly: "仅已有应用",

		LabelChinese: "中文索引",
		CJKSymbol:    "归入 #",
		CJKPinyin:    "拼音首字母",

		LabelHover: "悬停选中",
		HoverOff:   "点击 / 拖动",
		HoverOn:    "悬停即选",

		LabelLanguage: "语言",

		ScanningApps: "正在扫描应用…",
		NoAppsFound:  "未找到应用",

		AutoStageHint: "点选字母或向下滑动以展开对应应用",
		LeftPaneHint:  "在字母上向下滑动展开二级索引",

		FooterRailScrubL1:  "向右滑动深入 · 松开确认",
		FooterRailScrubSub: "向左返回 · 向右深入 · 松开确认",
		FooterGridScrubL1:  "向下滑动进入二级索引 · 松开确认",
		FooterGridScrubSub: "向上返回 · 向下深入 · 松开确认",
		FooterRailIdle:     "⌘F 搜索 · 拖动轨道 · ↵ 启动",
		FooterGridIdle:     "⌘F 搜索 · 向下滑二级 · ↵ 启动",
		FooterHoverIdle:    "⌘F 搜索 · 悬停即选字母 · ↵ 启动",

		MenuFile:        "文件",
		MenuView:        "视图",
		MenuOpenAbeced:  "打开 Abeced",
		MenuSettings:    "设置…",
		MenuKeyboard:    "显示虚拟键盘",
		MenuOpenAtLogin: "登录时自动打开",
		MenuLayoutBelow: "布局：下方显示",
		MenuLayoutRight: "布局：右侧显示",
		MenuLayoutAuto:  "布局：下滑自动显示",
		MenuLayoutRail:  "布局：经典竖条",
	}
)

func tr(lang uiLang) i18nStrings {
	if lang == langZH {
		return stringsZH
	}
	return stringsEN
}

func formatAppsBadge(lang uiLang, n int) string {
	if lang == langZH {
		return fmt.Sprintf("%02d 应用", n)
	}
	return fmt.Sprintf("%02d APPS", n)
}

func formatBubbleCount(lang uiLang, n int) string {
	if lang == langZH {
		return fmt.Sprintf("%02d 个应用", n)
	}
	if n == 1 {
		return "01 APP"
	}
	return fmt.Sprintf("%02d APPS", n)
}

func formatFooterStatus(lang uiLang, query, prefix string, count int) string {
	if lang == langZH {
		if query != "" {
			return fmt.Sprintf("搜索 %q · %d 个应用", query, count)
		}
		label := "A–Z"
		if prefix != "" {
			label = formatBreadcrumb(prefix)
		}
		return fmt.Sprintf("%s · %d 个应用", label, count)
	}
	noun := "applications"
	if count == 1 {
		noun = "application"
	}
	if query != "" {
		return fmt.Sprintf("SEARCH %q · %d %s", query, count, noun)
	}
	label := "A–Z"
	if prefix != "" {
		label = formatBreadcrumb(prefix)
	}
	return fmt.Sprintf("%s · %d %s", label, count, noun)
}

func (m sortMode) labelFor(lang uiLang) string {
	t := tr(lang)
	if m == sortUsage {
		return t.SortUsage
	}
	return t.SortAlpha
}

func (m cjkIndexMode) labelFor(lang uiLang) string {
	t := tr(lang)
	if m == cjkPinyin {
		return t.CJKPinyin
	}
	return t.CJKSymbol
}

func (m indexLayoutMode) labelFor(lang uiLang) string {
	t := tr(lang)
	switch m {
	case layoutGridRight:
		return t.LayoutRight
	case layoutGridAuto:
		return t.LayoutAuto
	case layoutVerticalRail:
		return t.LayoutRail
	default:
		return t.LayoutBelow
	}
}
