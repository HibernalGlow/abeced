// Abeced is a native A–Z application launcher with a menu bar shortcut.
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"runtime"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// shortcuts are tried in turn: the first one free is Abeced's global toggle.
var shortcuts = []string{"Alt+Shift+Space", "CmdOrCtrl+Alt+Shift+Space"}

const (
	windowWidth  = 540
	windowHeight = 640
	minWidth     = 436
	minHeight    = 504
	iconSize     = 22 // DIPs — crisp Swiss directory row icon
)

// Keep apps, settings, usage stats, and decoded icons across window opens.
type launcher struct {
	tray     *mygo.Tray
	window   *mygo.Window
	shortcut string

	apps          *ui.Signal[[]mygo.InstalledApp]
	loading       *ui.Signal[bool]
	query         *ui.Signal[string]          // independent real-time fuzzy search state
	sortBy        *ui.Signal[sortMode]        // A–Z (default) or USAGE
	showSysApps   *ui.Signal[bool]            // show/hide macOS System Utilities
	settingsOpen  *ui.Signal[bool]            // inline Swiss settings drawer visibility
	onlyPopulated *ui.Signal[bool]            // show only letters that currently have apps
	cjkMode       *ui.Signal[cjkIndexMode]    // "#" symbol vs "A–Z" Pinyin initial for CJK apps
	layoutMode    *ui.Signal[indexLayoutMode] // grid below / right / auto / vertical rail
	hoverSelect   *ui.Signal[bool]            // select letters immediately on mouse hover without clicking
	lang          *ui.Signal[uiLang]          // UI language (defaults to OS system language)
	usageVer      *ui.Signal[int]             // bumped on launch to recompute usage sorting
	scrub         *scrubber
	chosen        *ui.Signal[string] // currently highlighted app key
	index         *ui.Memo[appIndex]
	rows          *ui.Memo[[]appEntry]
	list          *ui.ListElement[appEntry, string]
	input         ui.Element

	usage    map[string]usageStat
	usageSeq int
	icons    map[string]*ui.Bitmap // by app path; nil where the app has none

	// Hooks for headless testing.
	launch func(mygo.InstalledApp) error
	close  func()
	iconOf func(mygo.InstalledApp) *ui.Bitmap
}

func newLauncher() *launcher {
	l := &launcher{
		apps:          ui.NewSignalFunc[[]mygo.InstalledApp](nil, nil),
		loading:       ui.NewSignal(false),
		query:         ui.NewSignal(""),
		sortBy:        ui.NewSignal(sortAlpha),
		showSysApps:   ui.NewSignal(true),
		settingsOpen:  ui.NewSignal(false),
		onlyPopulated: ui.NewSignal(false),
		cjkMode:       ui.NewSignal(cjkSymbol),
		layoutMode:    ui.NewSignal(layoutGridBelow),
		hoverSelect:   ui.NewSignal(false),
		lang:          ui.NewSignal(detectSystemLang()),
		usageVer:      ui.NewSignal(0),
		scrub:         newScrubber(),
		chosen:        ui.NewSignal(""),
		usage:         map[string]usageStat{},
		icons:         map[string]*ui.Bitmap{},
		launch:        mygo.Shell.LaunchApp,
	}
	l.close = func() {
		if l.window != nil {
			l.window.Close()
		}
	}
	l.iconOf = l.icon
	return l
}

// Swiss Modernism × Editorial × subtle Industrial styles mapped 1:1 from `.design`.
var (
	canvasStyle = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(swCanvas),
		s.TextColor(swInkPrimary),
		s.Padding(0),
		s.Gap(0),
	)

	// components.search_bar — full-bleed panel, 1px strong bottom rule.
	searchBarRow = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Width(s.Fill),
		s.Height(44),
		s.Padding(0, 12),
		s.Gap(8),
		s.Background(swPanel),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(swHairlineStrong),
	)
	searchPrefixMark = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Bold),
		s.TextColor(swSignal),
		s.NoShrink(true),
	)
	searchInputStyle = s.Of(
		s.Grow(1),
		s.FontSize(14),
		s.FontWeight(s.Medium),
		s.TextColor(swInkPrimary),
		s.Background(s.Transparent),
		s.BorderColor(s.Transparent),
		s.Focused(s.BorderColor(s.Transparent)),
	)
	searchClearBtn = s.Of(
		s.Padding(3, 7),
		s.Radius(swRadiusMicro),
		s.Background(swSubtle),
		s.TextColor(swInkPrimary),
		s.FontSize(10),
		s.FontWeight(s.Bold),
		s.LetterSpacing(0.8),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(swSignal), s.TextColor(swInkInverse)),
		ui.Animate(swFastTransition),
	)

	// components.filter_strip — compact single-line utility bar, 1px hairline.
	filterStripRow = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Width(s.Fill),
		s.Height(30),
		s.Padding(0, 12),
		s.Gap(8),
		s.Background(swCanvas),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(swHairline),
	)
	utilityToggleBtn = s.Of(
		s.Padding(2, 6),
		s.Radius(swRadiusMicro),
		s.Background(s.Transparent),
		s.TextColor(swInkSecondary),
		s.FontSize(10),
		s.FontWeight(s.Bold),
		s.LetterSpacing(0.9),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(swSubtle), s.TextColor(swInkPrimary)),
		ui.Animate(swFastTransition),
	)
	utilityToggleActive = s.Of(
		utilityToggleBtn,
		s.Background(swInkPrimary),
		s.TextColor(swInkInverse),
		s.Hover(s.Background(swInkPrimary), s.TextColor(swInkInverse)),
	)
	utilityCountBadge = s.Of(
		s.FontSize(10),
		s.FontWeight(s.Medium),
		s.LetterSpacing(0.8),
		s.TextColor(swInkMuted),
	)

	// Inline Swiss settings drawer — zero-modal, 1px strong bottom rule.
	settingsPanel = s.Of(
		s.Width(s.Fill),
		s.Padding(8, 12),
		s.Gap(6),
		s.Background(swPanel),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(swHairlineStrong),
	)
	settingsRow = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Width(s.Fill),
		s.Gap(8),
	)
	settingsLabel = s.Of(
		s.Width(68),
		s.NoShrink(true),
		s.FontSize(10),
		s.FontWeight(s.Bold),
		s.LetterSpacing(0.9),
		s.TextColor(swInkMuted),
	)
	settingsSegmentGroup = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(4),
	)
	settingsChip = s.Of(
		s.Padding(3, 8),
		s.Radius(swRadiusMicro),
		s.Background(swSubtle),
		s.TextColor(swInkSecondary),
		s.FontSize(10),
		s.FontWeight(s.Bold),
		s.LetterSpacing(0.7),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(swRailHover), s.TextColor(swInkPrimary)),
		ui.Animate(swFastTransition),
	)
	settingsChipActive = s.Of(
		settingsChip,
		s.Background(swInkPrimary),
		s.TextColor(swInkInverse),
		s.Hover(s.Background(swInkPrimary), s.TextColor(swInkInverse)),
	)

	// Main body containers.
	bodyRow = s.Of(
		s.Direction(s.Horizontal),
		s.Grow(1),
		s.Width(s.Fill),
		s.Height(0),
		s.Gap(0),
	)
	bodyColumn = s.Of(
		s.Grow(1),
		s.Width(s.Fill),
		s.Height(0),
		s.Gap(0),
	)

	// Horizontal A–Z Grid styles (full-width or left split pane) with in-place L2 expansion.
	gridSectionWrap = s.Of(
		s.Width(s.Fill),
		s.Background(swCanvas),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(swHairline),
		s.Gap(0),
	)
	gridContainer = s.Of(
		s.Width(s.Fill),
		s.Padding(6, 10),
		s.Gap(3),
		s.Background(swCanvas),
	)
	gridContainerExpanded = s.Of(
		gridContainer,
		s.Padding(12, 12),
		s.Gap(6),
	)
	gridRowBlock = s.Of(
		s.Width(s.Fill),
		s.Gap(3),
	)
	gridRowStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Width(s.Fill),
		s.Gap(3),
		s.Cursor(s.CursorPointer),
	)
	gridRowExpanded = s.Of(
		gridRowStyle,
		s.Gap(6),
	)
	gridCellBase = s.Of(
		s.Grow(1),
		s.Height(28),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(swRadiusMicro),
		s.FontSize(11),
		s.FontWeight(s.Bold),
		s.Background(swPanel),
		s.TextColor(swInkPrimary),
		s.BorderWidth(1),
		s.BorderColor(swHairline),
		s.Hover(s.Background(swRailHover)),
		ui.Animate(swFastTransition),
	)
	gridCellExpanded = s.Of(
		gridCellBase,
		s.Height(46),
		s.FontSize(14),
	)
	gridCellEmpty = s.Of(
		gridCellBase,
		s.Background(s.Transparent),
		s.TextColor(swInkMuted),
		s.Opacity(0.32),
		s.Hover(s.Background(s.Transparent)),
	)
	gridCellEmptyExpanded = s.Of(
		gridCellExpanded,
		s.Background(s.Transparent),
		s.TextColor(swInkMuted),
		s.Opacity(0.32),
		s.Hover(s.Background(s.Transparent)),
	)
	gridCellActive = s.Of(
		gridCellBase,
		s.Background(swSignal),
		s.TextColor(swInkInverse),
		s.BorderColor(swSignal),
		s.Hover(s.Background(swSignalHover)),
	)
	gridCellActiveExpanded = s.Of(
		gridCellExpanded,
		s.Background(swSignal),
		s.TextColor(swInkInverse),
		s.BorderColor(swSignal),
		s.Hover(s.Background(swSignalHover)),
	)
	gridCellParent = s.Of(
		gridCellBase,
		s.Background(swInkPrimary),
		s.TextColor(swInkInverse),
		s.BorderColor(swInkPrimary),
	)
	gridCellParentExpanded = s.Of(
		gridCellExpanded,
		s.Background(swInkPrimary),
		s.TextColor(swInkInverse),
		s.BorderColor(swInkPrimary),
	)
	gridSpacerCell = s.Of(
		s.Grow(1),
		s.Height(28),
		s.Background(s.Transparent),
	)
	gridSpacerExpanded = s.Of(
		s.Grow(1),
		s.Height(46),
		s.Background(s.Transparent),
	)

	// In-place L2 / deeper horizontal index strip expanded directly below the active L1 row.
	subRowStrip = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Width(s.Fill),
		s.Padding(4, 6),
		s.Gap(4),
		s.Radius(swRadiusMicro),
		s.Background(swSubtle),
		s.BorderWidth(0, 0, 0, 2),
		s.BorderColor(swSignal),
		s.Cursor(s.CursorPointer),
	)
	subRowPrefixTag = s.Of(
		s.Padding(0, 6, 0, 2),
		s.NoShrink(true),
		s.FontSize(10),
		s.FontWeight(s.Bold),
		s.LetterSpacing(0.6),
		s.TextColor(swSignal),
	)
	subRowCellsWrap = s.Of(
		s.Direction(s.Horizontal),
		s.Grow(1),
		s.Gap(3),
	)
	subRowCellBase = s.Of(
		s.Grow(1),
		s.Height(25),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(swRadiusMicro),
		s.FontSize(11),
		s.FontWeight(s.Bold),
		s.Background(swPanel),
		s.TextColor(swInkPrimary),
		s.BorderWidth(1),
		s.BorderColor(swHairline),
		s.Hover(s.Background(swRailHover)),
		ui.Animate(swFastTransition),
	)
	subRowCellActive = s.Of(
		subRowCellBase,
		s.Background(swSignal),
		s.TextColor(swInkInverse),
		s.BorderColor(swSignal),
		s.Hover(s.Background(swSignalHover)),
	)

	// Left split pane for layoutGridRight.
	leftGridPane = s.Of(
		s.Width(216),
		s.NoShrink(true),
		s.Height(s.Fill),
		s.Background(swCanvas),
		s.BorderWidth(0, 1, 0, 0),
		s.BorderColor(swHairline),
		s.Gap(0),
	)
	leftPaneHint = s.Of(
		s.Padding(10, 12),
		s.FontSize(10),
		s.LetterSpacing(0.5),
		s.TextColor(swInkMuted),
	)

	// Full-window idle stage hint for layoutGridAuto.
	autoStageHintBox = s.Of(
		s.Grow(1),
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Padding(16),
		s.Background(swCanvas),
	)
	autoStageHintText = s.Of(
		s.FontSize(11),
		s.FontWeight(s.Medium),
		s.LetterSpacing(0.8),
		s.TextColor(swInkMuted),
	)

	// Classic vertical A–Z spine styles (layoutVerticalRail).
	railsGroup = s.Of(
		s.Direction(s.Horizontal),
		s.Height(s.Fill),
		s.NoShrink(true),
		s.Gap(railGap),
	)
	primaryRailCard = s.Of(
		s.Width(primaryRailWidth),
		s.NoShrink(true),
		s.Height(s.Fill),
		s.Background(swCanvas),
		s.Radius(swRadiusNone),
		s.BorderWidth(0, 1, 0, 0),
		s.BorderColor(swHairline),
		s.Padding(4, 3),
		s.Gap(0),
		s.Cursor(s.CursorPointer),
	)
	secondaryRailCard = s.Of(
		s.Width(secondaryRailWidth),
		s.NoShrink(true),
		s.Height(s.Fill),
		s.Background(swPanel),
		s.Radius(swRadiusNone),
		s.BorderWidth(0, 1, 0, 0),
		s.BorderColor(swHairline),
		s.Padding(4, 3),
		s.Gap(0),
		s.Cursor(s.CursorPointer),
	)
	railHeaderTag = s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Padding(2, 0, 4, 0),
		s.FontSize(9),
		s.FontWeight(s.Bold),
		s.TextColor(swSignal),
	)

	indexBtnBase = s.Of(
		s.Grow(1),
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(swRadiusMicro),
		s.FontSize(10),
		s.FontWeight(s.Bold),
		s.Background(s.Transparent),
		s.TextColor(swInkPrimary),
		s.Hover(s.Background(swRailHover)),
		ui.Animate(swFastTransition),
	)
	indexBtnDimmed = s.Of(
		indexBtnBase,
		s.TextColor(swInkMuted),
		s.Opacity(0.32),
	)
	indexBtnActive = s.Of(
		indexBtnBase,
		s.Radius(swRadiusMicro),
		s.FontWeight(s.Bold),
		s.Background(swSignal),
		s.TextColor(swInkInverse),
		s.Hover(s.Background(swSignalHover)),
	)
	indexBtnParent = s.Of(
		indexBtnBase,
		s.Radius(swRadiusMicro),
		s.FontWeight(s.Bold),
		s.Background(swInkPrimary),
		s.TextColor(swInkInverse),
	)

	// components.scrub_bubble — crisp Swiss HUD following the pointer, zero bounce.
	scrubBubbleBase = s.Of(
		s.Position(s.Absolute),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(10),
		s.Padding(8, 12),
		s.Radius(swRadiusMicro),
		s.Background(swInkPrimary),
		s.TextColor(swInkInverse),
		s.BorderWidth(0, 0, 0, 3),
		s.BorderColor(swSignal),
		s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: s.RGBA(20, 20, 19, 0.18)}),
	)
	scrubBubbleChar = s.Of(
		s.FontSize(24),
		s.FontWeight(s.Bold),
		s.TextColor(swInkInverse),
	)
	scrubBubbleMeta = s.Of(
		s.Gap(1),
	)
	scrubBubbleTrail = s.Of(
		s.FontSize(11),
		s.FontWeight(s.Bold),
		s.LetterSpacing(0.6),
		s.TextColor(swInkInverse),
	)
	scrubBubbleCount = s.Of(
		s.FontSize(10),
		s.TextColor(swInkInverse),
		s.Opacity(0.72),
	)

	// Main directory column: index_header + high-density numbered app_row list.
	mainColumn = s.Of(
		s.Grow(1),
		s.Width(s.Fill),
		s.Height(0),
		s.Background(swCanvas),
		s.Gap(0),
	)
	mainColumnSplit = s.Of(
		s.Grow(1),
		s.Height(s.Fill),
		s.Background(swCanvas),
		s.Gap(0),
	)

	// components.index_header — big typographic hero letterform + hairline rule.
	indexHeaderRow = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Width(s.Fill),
		s.Padding(8, 14, 6, 14),
		s.Gap(10),
		s.Background(swCanvas),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(swHairline),
	)
	heroIndexText = s.Of(
		s.Grow(1),
		s.FontSize(24),
		s.FontWeight(s.Bold),
		s.LetterSpacing(-0.6),
		s.TextColor(swInkPrimary),
		s.SingleLine(true),
	)
	heroIndexScrubbing = s.Of(
		heroIndexText,
		s.TextColor(swSignal),
	)
	prefixClearChip = s.Of(
		s.Padding(3, 8),
		s.Radius(swRadiusMicro),
		s.Background(swSubtle),
		s.TextColor(swInkPrimary),
		s.FontSize(10),
		s.FontWeight(s.Bold),
		s.LetterSpacing(0.8),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(swSignal), s.TextColor(swInkInverse)),
		ui.Animate(swFastTransition),
	)

	listContainer = s.Of(
		s.Grow(1),
		s.Width(s.Fill),
		s.Height(0),
		s.Background(swCanvas),
	)
	listStyle = s.Of(
		s.Grow(1),
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(s.Transparent),
		s.Gap(0),
	)
	listRowWrapper = s.Of(
		s.Padding(0),
		s.Background(s.Transparent),
	)

	sectionHeader = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Width(s.Fill),
		s.Padding(6, 14, 4, 14),
		s.Background(swSubtle),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(swHairline),
	)
	sectionHeaderLetter = s.Of(
		s.FontSize(11),
		s.FontWeight(s.Bold),
		s.LetterSpacing(1.2),
		s.TextColor(swInkPrimary),
		s.Grow(1),
	)
	sectionHeaderCount = s.Of(
		s.FontSize(10),
		s.FontWeight(s.Medium),
		s.LetterSpacing(0.6),
		s.TextColor(swInkMuted),
	)

	// components.app_row — flat 0px radius, 1px bottom hairline, tabular index.
	appRowBase = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Width(s.Fill),
		s.Height(40),
		s.Padding(0, 12, 0, 0),
		s.Gap(10),
		s.Background(swCanvas),
		s.TextColor(swInkPrimary),
		s.Radius(swRadiusNone),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(swHairline),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(swRowHover)),
		s.Pressed(s.Background(swRowPressed)),
		ui.Animate(swFastTransition),
	)
	appRowSelected = s.Of(
		appRowBase,
		s.Background(swSubtle),
		s.TextColor(swInkPrimary),
		s.Hover(s.Background(swSubtle)),
	)
	rowAccentBarOff = s.Of(
		s.Width(3),
		s.Height(s.Fill),
		s.NoShrink(true),
		s.Background(s.Transparent),
	)
	rowAccentBarOn = s.Of(
		rowAccentBarOff,
		s.Background(swSignal),
	)
	rowIndexNumStyle = s.Of(
		s.Width(22),
		s.NoShrink(true),
		s.FontSize(11),
		s.FontWeight(s.Medium),
		s.LetterSpacing(0.4),
		s.TextColor(swInkMuted),
	)
	rowIndexNumSelected = s.Of(
		rowIndexNumStyle,
		s.FontWeight(s.Bold),
		s.TextColor(swSignal),
	)
	appIconStyle = s.Of(
		s.Width(iconSize),
		s.Height(iconSize),
		s.NoShrink(true),
		s.Radius(swRadiusSm),
	)
	appMetaCol   = s.Of(s.Grow(1), s.Gap(1))
	appNameStyle = s.Of(
		s.FontSize(13),
		s.FontWeight(s.Semibold),
		s.TextColor(swInkPrimary),
		s.SingleLine(true),
	)
	appPathStyle = s.Of(
		s.FontSize(10),
		s.TextColor(swInkSecondary),
		s.SingleLine(true),
	)
	rowReturnHint = s.Of(
		s.FontSize(11),
		s.FontWeight(s.Bold),
		s.TextColor(swSignal),
		s.NoShrink(true),
	)

	emptyStateStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Padding(20),
		s.TextColor(swInkMuted),
		s.FontSize(12),
		s.LetterSpacing(0.4),
	)

	footerRow = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Width(s.Fill),
		s.Height(28),
		s.Padding(0, 12),
		s.Gap(8),
		s.Background(swCanvas),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(swHairline),
	)
	footerText = s.Of(
		s.FontSize(10),
		s.FontWeight(s.Medium),
		s.LetterSpacing(0.6),
		s.TextColor(swInkSecondary),
	)
	footerHint = s.Of(
		s.FontSize(10),
		s.LetterSpacing(0.4),
		s.TextColor(swInkMuted),
	)
)

func (l *launcher) scrollListTop() {
	if l.list != nil {
		l.list.ScrollTo(0, s.Start)
	}
}

func (l *launcher) isSearching() bool {
	return strings.TrimSpace(l.query.Get()) != ""
}

func (l *launcher) isSearchingPeek() bool {
	return strings.TrimSpace(l.query.Peek()) != ""
}

func (l *launcher) view() {
	c := ui.Current()
	c.Root().Style(s.Background(swCanvas))

	l.index = ui.NewMemoFunc(func() appIndex {
		return buildFilteredAppIndexWithOptions(l.apps.Get(), l.showSysApps.Get(), l.cjkMode.Get())
	}, func(a, b appIndex) bool {
		return false
	})

	l.rows = ui.NewMemoFunc(func() []appEntry {
		idx := l.index.Get()
		if q := strings.TrimSpace(l.query.Get()); q != "" {
			return idx.fuzzySearch(q)
		}
		prefix := l.scrub.activePrefix()
		if l.sortBy.Get() == sortUsage {
			_ = l.usageVer.Get()
			return idx.rowsByUsage(prefix, l.usage, l.usageSeq)
		}
		return idx.rowsForPrefix(prefix)
	}, func(a, b []appEntry) bool {
		return len(a) == len(b) && slices.EqualFunc(a, b, func(x, y appEntry) bool {
			return x.Key == y.Key && x.RowNum == y.RowNum && x.Count == y.Count
		})
	})

	// Keep the first non-header row chosen whenever the displayed list changes.
	ui.WatchFunc(l.rows.Get, func(rows, _ []appEntry) {
		for _, r := range rows {
			if !r.IsHeader {
				l.chosen.Set(r.Key)
				return
			}
		}
		l.chosen.Set("")
	}, func(a, b []appEntry) bool {
		return len(a) == len(b) && slices.EqualFunc(a, b, func(x, y appEntry) bool { return x.Key == y.Key })
	})

	// Escape: clear search -> close settings drawer -> clear A–Z prefix -> close window.
	ui.Shortcut(0, ui.KeyEscape, func() {
		if l.isSearchingPeek() {
			l.query.Set("")
			l.scrollListTop()
			return
		}
		if l.settingsOpen.Peek() {
			l.settingsOpen.Set(false)
			return
		}
		if l.scrub.clear() {
			l.scrollListTop()
			return
		}
		l.close()
	})
	ui.Shortcut(ui.Cmd, ui.KeyF, func() {
		l.input.Focus()
	})
	ui.Shortcut(0, ui.KeyBackspace, func() {
		if l.isSearchingPeek() {
			return
		}
		if l.scrub.backspace() {
			l.scrollListTop()
		}
	})
	for k := ui.KeyA; k <= ui.KeyZ; k++ {
		ch := string(rune('A' + (k - ui.KeyA)))
		ui.Shortcut(0, k, func() {
			if l.isSearchingPeek() {
				return
			}
			if l.scrub.typeChar(ch, l.index.Peek()) {
				l.scrollListTop()
			}
		})
	}
	for k := ui.Key0; k <= ui.Key9; k++ {
		ch := string(rune('0' + (k - ui.Key0)))
		ui.Shortcut(0, k, func() {
			if l.isSearchingPeek() {
				return
			}
			if l.scrub.typeChar(ch, l.index.Peek()) {
				l.scrollListTop()
			}
		})
	}
	ui.Shortcut(0, ui.KeyDown, func() { l.move(1) })
	ui.Shortcut(0, ui.KeyUp, func() { l.move(-1) })
	ui.Shortcut(0, ui.KeyEnter, l.openChosen)
	ui.Shortcut(ui.Cmd, ui.KeyQ, mygo.App.Quit)

	ui.Column().Style(canvasStyle).Children(func() {
		// 1. Top Search Bar (full-bleed, bottom strong 1px rule)
		ui.Row().Style(searchBarRow).Children(func() {
			ui.Text("/").Style(searchPrefixMark)
			l.input = ui.TextInput(l.query).
				Placeholder(tr(l.lang.Peek()).SearchPlaceholder).
				OnSubmit(l.openChosen).
				Label(tr(l.lang.Peek()).SearchLabel).
				Style(searchInputStyle)
			ui.Show(l.isSearching, func() {
				ui.Box().Style(searchClearBtn).OnClick(func() {
					l.query.Set("")
					l.scrollListTop()
				}).Children(func() {
					ui.Text(func() string { return tr(l.lang.Get()).ClearEsc })
				})
			})
		})

		// 2. Compact Utility Filter Strip
		ui.Row().Style(filterStripRow).Children(func() {
			ui.Box().Style(s.Dynamic(func() s.Attr {
				if l.sortBy.Get() == sortUsage {
					return utilityToggleActive
				}
				return utilityToggleBtn
			})).OnClick(func() {
				if l.sortBy.Peek() == sortAlpha {
					l.sortBy.Set(sortUsage)
				} else {
					l.sortBy.Set(sortAlpha)
				}
				l.scrollListTop()
			}).Children(func() {
				ui.Text(func() string {
					lang := l.lang.Get()
					return tr(lang).SortPrefix + l.sortBy.Get().labelFor(lang)
				})
			})

			ui.Box().Style(s.Dynamic(func() s.Attr {
				if !l.showSysApps.Get() {
					return utilityToggleActive
				}
				return utilityToggleBtn
			})).OnClick(func() {
				l.showSysApps.Set(!l.showSysApps.Peek())
				l.scrollListTop()
			}).Children(func() {
				ui.Text(func() string {
					t := tr(l.lang.Get())
					if l.showSysApps.Get() {
						return t.SysOn
					}
					return t.SysHidden
				})
			})

			ui.Box().Style(s.Dynamic(func() s.Attr {
				if l.settingsOpen.Get() {
					return utilityToggleActive
				}
				return utilityToggleBtn
			})).OnClick(func() {
				l.settingsOpen.Set(!l.settingsOpen.Peek())
			}).Children(func() {
				ui.Text(func() string {
					t := tr(l.lang.Get())
					if l.settingsOpen.Get() {
						return t.SettingsHit
					}
					return t.Settings
				})
			})

			ui.Box().Style(s.Grow(1))

			ui.Text(func() string {
				return formatAppsBadge(l.lang.Get(), l.visibleAppCount())
			}).Style(utilityCountBadge)
		})

		// 2b. Collapsible Inline Swiss Settings Drawer
		ui.Show(l.settingsOpen.Get, func() {
			l.settingsDrawer()
		})

		// 3. Body: switches cleanly among Grid-Below, Grid-Right, Grid-Auto, and Classic Rail.
		ui.Show(func() bool { return l.layoutMode.Get() == layoutGridBelow }, func() {
			ui.Column().Style(bodyColumn).Children(func() {
				l.gridIndexSection(9, false)
				l.directoryColumn(false)
			})
		})

		ui.Show(func() bool { return l.layoutMode.Get() == layoutGridRight }, func() {
			ui.Row().Style(bodyRow).Children(func() {
				ui.Column().Style(leftGridPane).Children(func() {
					l.gridIndexSection(6, false)
					ui.Text(func() string { return tr(l.lang.Get()).LeftPaneHint }).Style(leftPaneHint)
				})
				l.directoryColumn(true)
			})
		})

		ui.Show(func() bool { return l.layoutMode.Get() == layoutGridAuto }, func() {
			showApps := func() bool {
				return l.isSearching() || l.scrub.activePrefix() != ""
			}
			ui.Column().Style(bodyColumn).Children(func() {
				ui.Show(func() bool { return !showApps() }, func() {
					l.gridIndexSection(9, true)
					ui.Box().Style(autoStageHintBox).Children(func() {
						ui.Text(func() string { return tr(l.lang.Get()).AutoStageHint }).Style(autoStageHintText)
					})
				})
				ui.Show(showApps, func() {
					l.gridIndexSection(9, false)
					l.directoryColumn(false)
				})
			})
		})

		ui.Show(func() bool { return l.layoutMode.Get() == layoutVerticalRail }, func() {
			ui.Row().Style(bodyRow).Children(func() {
				l.scrubberRails()
				l.directoryColumn(true)
			})
		})

		// 4. Minimalist Swiss Footer
		ui.Row().Style(footerRow).Children(func() {
			ui.Text(func() string {
				return formatFooterStatus(
					l.lang.Get(),
					strings.TrimSpace(l.query.Get()),
					l.scrub.activePrefix(),
					l.visibleAppCount(),
				)
			}).Style(footerText, s.Grow(1))

			ui.Text(func() string {
				t := tr(l.lang.Get())
				if l.scrub.scrubbing.Get() {
					if l.layoutMode.Get() == layoutVerticalRail {
						if l.scrub.scrubDepth.Get() == 0 {
							return t.FooterRailScrubL1
						}
						return t.FooterRailScrubSub
					}
					if l.scrub.scrubDepth.Get() == 0 {
						return t.FooterGridScrubL1
					}
					return t.FooterGridScrubSub
				}
				if l.hoverSelect.Get() {
					return t.FooterHoverIdle
				}
				if l.layoutMode.Get() == layoutVerticalRail {
					return t.FooterRailIdle
				}
				return t.FooterGridIdle
			}).Style(footerHint)
		})
	})

	// Floating sharp Swiss callout HUD following the pointer while scrubbing.
	ui.Show(l.scrub.scrubbing.Get, func() {
		ui.Overlay(func() {
			ui.Row().IgnoreInput(true).Style(s.Dynamic(func() s.Attr {
				return s.Of(
					scrubBubbleBase,
					s.Left(l.scrub.bubbleX.Get()),
					s.Top(l.scrub.bubbleY.Get()),
				)
			})).Children(func() {
				ui.Text(func() string {
					p := l.scrub.preview.Get()
					if p == "" {
						return ""
					}
					return p[len(p)-1:]
				}).Style(scrubBubbleChar)
				ui.Column().Style(scrubBubbleMeta).Children(func() {
					ui.Text(func() string {
						return formatBreadcrumb(l.scrub.preview.Get())
					}).Style(scrubBubbleTrail)
					ui.Text(func() string {
						n := l.index.Get().countForPrefix(l.scrub.preview.Get())
						return formatBubbleCount(l.lang.Get(), n)
					}).Style(scrubBubbleCount)
				})
			})
		})
	})
}

func (l *launcher) setLang(lang uiLang) {
	if l.lang.Peek() == lang {
		return
	}
	l.lang.Set(lang)
	l.applyAppMenu()
	l.applyTrayMenu()
}

func (l *launcher) settingsDrawer() {
	ui.Column().Style(settingsPanel).Children(func() {
		// Row 1: Index Layout & App Display Position
		ui.Row().Style(settingsRow).Children(func() {
			ui.Text(func() string { return tr(l.lang.Get()).LabelLayout }).Style(settingsLabel)
			ui.Row().Style(settingsSegmentGroup).Children(func() {
				for _, mode := range []indexLayoutMode{
					layoutGridBelow,
					layoutGridRight,
					layoutGridAuto,
					layoutVerticalRail,
				} {
					m := mode
					ui.Box().Style(s.Dynamic(func() s.Attr {
						if l.layoutMode.Get() == m {
							return settingsChipActive
						}
						return settingsChip
					})).OnClick(func() {
						l.layoutMode.Set(m)
					}).Children(func() {
						ui.Text(func() string { return m.labelFor(l.lang.Get()) })
					})
				}
			})
		})

		// Row 2: Only Show Populated Letters toggle
		ui.Row().Style(settingsRow).Children(func() {
			ui.Text(func() string { return tr(l.lang.Get()).LabelLetters }).Style(settingsLabel)
			ui.Row().Style(settingsSegmentGroup).Children(func() {
				ui.Box().Style(s.Dynamic(func() s.Attr {
					if !l.onlyPopulated.Get() {
						return settingsChipActive
					}
					return settingsChip
				})).OnClick(func() {
					l.onlyPopulated.Set(false)
				}).Children(func() {
					ui.Text(func() string { return tr(l.lang.Get()).LettersAll })
				})
				ui.Box().Style(s.Dynamic(func() s.Attr {
					if l.onlyPopulated.Get() {
						return settingsChipActive
					}
					return settingsChip
				})).OnClick(func() {
					l.onlyPopulated.Set(true)
				}).Children(func() {
					ui.Text(func() string { return tr(l.lang.Get()).LettersPopOnly })
				})
			})
		})

		// Row 3: Chinese App Indexing (# Symbol vs A–Z Pinyin Initial)
		ui.Row().Style(settingsRow).Children(func() {
			ui.Text(func() string { return tr(l.lang.Get()).LabelChinese }).Style(settingsLabel)
			ui.Row().Style(settingsSegmentGroup).Children(func() {
				for _, mode := range []cjkIndexMode{cjkSymbol, cjkPinyin} {
					m := mode
					ui.Box().Style(s.Dynamic(func() s.Attr {
						if l.cjkMode.Get() == m {
							return settingsChipActive
						}
						return settingsChip
					})).OnClick(func() {
						if l.cjkMode.Peek() == m {
							return
						}
						l.cjkMode.Set(m)
						// Clear active prefix if it no longer matches after re-indexing.
						if p := l.scrub.activePrefixPeek(); p != "" {
							if l.index.Peek().countForPrefix(p) == 0 {
								l.scrub.clear()
							}
						}
						l.scrollListTop()
					}).Children(func() {
						ui.Text(func() string { return m.labelFor(l.lang.Get()) })
					})
				}
			})
		})

		// Row 4: Hover-to-select toggle (select letter on mouse hover without clicking)
		ui.Row().Style(settingsRow).Children(func() {
			ui.Text(func() string { return tr(l.lang.Get()).LabelHover }).Style(settingsLabel)
			ui.Row().Style(settingsSegmentGroup).Children(func() {
				ui.Box().Style(s.Dynamic(func() s.Attr {
					if !l.hoverSelect.Get() {
						return settingsChipActive
					}
					return settingsChip
				})).OnClick(func() {
					l.hoverSelect.Set(false)
				}).Children(func() {
					ui.Text(func() string { return tr(l.lang.Get()).HoverOff })
				})
				ui.Box().Style(s.Dynamic(func() s.Attr {
					if l.hoverSelect.Get() {
						return settingsChipActive
					}
					return settingsChip
				})).OnClick(func() {
					l.hoverSelect.Set(true)
				}).Children(func() {
					ui.Text(func() string { return tr(l.lang.Get()).HoverOn })
				})
			})
		})

		// Row 5: Language switcher (defaults to OS system language)
		ui.Row().Style(settingsRow).Children(func() {
			ui.Text(func() string { return tr(l.lang.Get()).LabelLanguage }).Style(settingsLabel)
			ui.Row().Style(settingsSegmentGroup).Children(func() {
				for _, lg := range []uiLang{langZH, langEN} {
					langOpt := lg
					ui.Box().Style(s.Dynamic(func() s.Attr {
						if l.lang.Get() == langOpt {
							return settingsChipActive
						}
						return settingsChip
					})).OnClick(func() {
						l.setLang(langOpt)
					}).Children(func() {
						ui.Text(langOpt.label())
					})
				}
			})
		})
	})
}

func (l *launcher) directoryColumn(split bool) {
	colStyle := mainColumn
	if split {
		colStyle = mainColumnSplit
	}
	ui.Column().Style(colStyle).Children(func() {
		// Hero Index Header
		ui.Row().Style(indexHeaderRow).Children(func() {
			ui.Text(func() string {
				if q := strings.TrimSpace(l.query.Get()); q != "" {
					return strings.ToUpper(q)
				}
				if p := l.scrub.activePrefix(); p != "" {
					return formatBreadcrumb(p)
				}
				if l.sortBy.Get() == sortUsage {
					return tr(l.lang.Get()).SortUsage
				}
				return tr(l.lang.Get()).SortAlpha
			}).Style(s.Dynamic(func() s.Attr {
				if l.scrub.scrubbing.Get() {
					return heroIndexScrubbing
				}
				return heroIndexText
			}))

			ui.Show(func() bool { return !l.isSearching() && l.scrub.activePrefix() != "" }, func() {
				ui.Box().Style(prefixClearChip).OnClick(func() {
					if l.scrub.clear() {
						l.scrollListTop()
					}
				}).Children(func() {
					ui.Text(func() string { return tr(l.lang.Get()).ClearPrefix })
				})
			})
		})

		// High-Density Numbered App List
		ui.Box().Style(listContainer).Children(func() {
			l.list = ui.List(l.rows, func(e appEntry) string { return e.Key }, l.renderRow).
				Header(func(e appEntry) bool { return e.IsHeader }).
				Select(l.chosen).
				RowLabel(func(e appEntry) string {
					if e.IsHeader {
						return e.Letter
					}
					return e.App.Name
				}).
				RowStyle(listRowWrapper).
				OnActivate(func(e appEntry) {
					if !e.IsHeader {
						l.launchAndClose(e.App)
					}
				}).
				Style(listStyle)

			ui.Show(func() bool { return len(l.rows.Get()) == 0 }, func() {
				ui.Box().Style(emptyStateStyle).Children(func() {
					ui.Text(func() string {
						t := tr(l.lang.Get())
						if l.loading.Get() {
							return t.ScanningApps
						}
						return t.NoAppsFound
					})
				})
			})
		})
	})
}

// gridRowChunk groups a fixed number of cells for one horizontal row of the A–Z grid.
type gridRowChunk struct {
	Key   string
	Cells []letterOption
}

// gridIndexSection renders the horizontal multi-row A–Z grid where the L2/deeper
// horizontal index strip expands in-place directly beneath the active L1 row.
func (l *launcher) gridIndexSection(cols int, expanded bool) {
	rails := ui.NewMemoFunc(func() railState {
		return l.scrub.computeRailsWithOptions(l.index.Get(), l.onlyPopulated.Get())
	}, func(a, b railState) bool {
		return a.ParentPrefix == b.ParentPrefix &&
			a.ActiveL1 == b.ActiveL1 &&
			a.ActiveSub == b.ActiveSub &&
			slices.Equal(a.Primary, b.Primary) &&
			slices.Equal(a.Secondary, b.Secondary)
	})

	gridRows := ui.NewMemoFunc(func() []gridRowChunk {
		opts := rails.Get().Primary
		if len(opts) == 0 {
			return nil
		}
		var out []gridRowChunk
		for i := 0; i < len(opts); i += cols {
			end := min(i+cols, len(opts))
			cells := make([]letterOption, cols)
			copy(cells, opts[i:end])
			// Key encodes letters so ui.For refreshes when populated-only filter changes.
			var kb strings.Builder
			for _, c := range cells {
				if c.Letter == "" {
					kb.WriteByte('_')
				} else {
					kb.WriteString(c.Letter)
				}
			}
			out = append(out, gridRowChunk{
				Key:   fmt.Sprintf("%d:%s", i, kb.String()),
				Cells: cells,
			})
		}
		return out
	}, func(a, b []gridRowChunk) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i].Key != b[i].Key || !slices.Equal(a[i].Cells, b[i].Cells) {
				return false
			}
		}
		return true
	})

	secondaryOpts := ui.NewMemoFunc(func() []letterOption {
		if l.isSearching() {
			return nil
		}
		return rails.Get().Secondary
	}, slices.Equal)

	searchLetters := ui.NewMemoFunc(func() map[string]bool {
		if !l.isSearching() {
			return nil
		}
		return searchLetterSet(l.rows.Get())
	}, func(a, b map[string]bool) bool {
		if len(a) != len(b) {
			return false
		}
		for k := range a {
			if !b[k] {
				return false
			}
		}
		return true
	})

	cStyle := gridContainer
	rStyle := gridRowStyle
	cellBase := gridCellBase
	cellEmpty := gridCellEmpty
	cellActive := gridCellActive
	cellParent := gridCellParent
	spacerStyle := gridSpacerCell
	if expanded {
		cStyle = gridContainerExpanded
		rStyle = gridRowExpanded
		cellBase = gridCellExpanded
		cellEmpty = gridCellEmptyExpanded
		cellActive = gridCellActiveExpanded
		cellParent = gridCellParentExpanded
		spacerStyle = gridSpacerExpanded
	}

	ui.Column().Style(gridSectionWrap).Children(func() {
		ui.Column().Style(cStyle).
			OnScroll(func(ev ui.ScrollEvent) bool {
				if l.isSearchingPeek() {
					l.query.Set("")
				}
				return l.scrub.onWheel(ev, l.index.Peek(), l.scrollListTop)
			}).
			Children(func() {
				ui.For(gridRows, func(r gridRowChunk) string { return r.Key }, func(row gridRowChunk) {
					rowCells := row.Cells
					ui.Column().Style(gridRowBlock).Children(func() {
						var rowEl ui.Element
						rowEl = ui.Row().Style(rStyle).
							OnPointer(func(ev ui.PointerEvent) {
								if ev.Kind == ui.PointerPress && l.isSearchingPeek() {
									l.query.Set("")
								}
								if ev.Kind == ui.PointerMove && l.hoverSelect.Peek() && !l.isSearchingPeek() {
									l.scrub.onGridRowHover(ev, rowEl.LayoutBounds(), rowCells, l.scrollListTop)
								}
								l.scrub.onGridRowPointer(ev, rowEl.LayoutBounds(), rowCells, l.index.Peek(), l.scrollListTop)
							}).
							Children(func() {
								for _, opt := range rowCells {
									if opt.Letter == "" {
										ui.Box().IgnoreInput(true).Style(spacerStyle)
										continue
									}
									letter := opt.Letter
									hasApps := opt.Count > 0
									ui.Box().IgnoreInput(true).Style(s.Dynamic(func() s.Attr {
										if !hasApps {
											return cellEmpty
										}
										if hits := searchLetters.Get(); hits != nil {
											if !hits[letter] {
												return cellEmpty
											}
											return cellBase
										}
										st := rails.Get()
										if st.ActiveL1 != letter {
											return cellBase
										}
										if st.ActiveSub != "" {
											return cellParent
										}
										return cellActive
									})).Children(func() {
										ui.Text(letter)
									})
								}
							})

						// In-place L2 / deeper index strip expanded directly below the active L1 row.
						rowHasActive := func() bool {
							if len(secondaryOpts.Get()) == 0 {
								return false
							}
							activeL1 := rails.Get().ActiveL1
							if activeL1 == "" {
								return false
							}
							for _, cell := range rowCells {
								if cell.Letter == activeL1 {
									return true
								}
							}
							return false
						}

						ui.Show(rowHasActive, func() {
							var subRowEl ui.Element
							subRowEl = ui.Row().Style(subRowStrip).
								OnPointer(func(ev ui.PointerEvent) {
									if ev.Kind == ui.PointerMove && l.hoverSelect.Peek() && !l.isSearchingPeek() {
										l.scrub.onGridSubRowHover(ev, subRowEl.LayoutBounds(), rails.Peek().ParentPrefix, l.index.Peek(), l.scrollListTop)
									}
									l.scrub.onGridSubRowPointer(
										ev,
										rowEl.LayoutBounds(),
										subRowEl.LayoutBounds(),
										rowCells,
										rails.Peek().ParentPrefix,
										l.index.Peek(),
										l.scrollListTop,
									)
								}).
								OnScroll(func(ev ui.ScrollEvent) bool {
									return l.scrub.onWheel(ev, l.index.Peek(), l.scrollListTop)
								}).
								Children(func() {
									ui.Text(func() string {
										p := rails.Get().ParentPrefix
										if len(p) > 2 {
											return "…" + p[len(p)-1:] + " ›"
										}
										return p + " ›"
									}).Style(subRowPrefixTag)
									ui.Row().IgnoreInput(true).Style(subRowCellsWrap).Children(func() {
										ui.For(secondaryOpts, func(o letterOption) string { return o.Letter }, func(opt letterOption) {
											letter := opt.Letter
											ui.Box().IgnoreInput(true).Style(s.Dynamic(func() s.Attr {
												if rails.Get().ActiveSub == letter {
													return subRowCellActive
												}
												return subRowCellBase
											})).Children(func() {
												ui.Text(letter)
											})
										})
									})
								})
						})
					})
				})
			})
	})
}

func (l *launcher) visibleAppCount() int {
	if l.isSearching() {
		return len(l.rows.Get())
	}
	return l.index.Get().countForPrefix(l.scrub.activePrefix())
}

// scrubberRails renders the classic fixed-anchor vertical primary A–Z spine and
// the dynamically expanding secondary rail beside it (layoutVerticalRail).
func (l *launcher) scrubberRails() {
	rails := ui.NewMemoFunc(func() railState {
		return l.scrub.computeRailsWithOptions(l.index.Get(), l.onlyPopulated.Get())
	}, func(a, b railState) bool {
		return a.ParentPrefix == b.ParentPrefix &&
			a.ActiveL1 == b.ActiveL1 &&
			a.ActiveSub == b.ActiveSub &&
			slices.Equal(a.Primary, b.Primary) &&
			slices.Equal(a.Secondary, b.Secondary)
	})

	primaryOpts := ui.NewMemoFunc(func() []letterOption {
		return rails.Get().Primary
	}, slices.Equal)

	secondaryOpts := ui.NewMemoFunc(func() []letterOption {
		if l.isSearching() {
			return nil
		}
		return rails.Get().Secondary
	}, slices.Equal)

	searchLetters := ui.NewMemoFunc(func() map[string]bool {
		if !l.isSearching() {
			return nil
		}
		return searchLetterSet(l.rows.Get())
	}, func(a, b map[string]bool) bool {
		if len(a) != len(b) {
			return false
		}
		for k := range a {
			if !b[k] {
				return false
			}
		}
		return true
	})

	ui.Row().Style(railsGroup).Children(func() {
		var primaryEl ui.Element
		primaryEl = ui.Column().Style(primaryRailCard).
			OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerPress && l.isSearchingPeek() {
					l.query.Set("")
				}
				if ev.Kind == ui.PointerMove && l.hoverSelect.Peek() && !l.isSearchingPeek() {
					l.scrub.onPrimaryRailHover(ev, primaryEl.LayoutBounds(), l.onlyPopulated.Peek(), l.index.Peek(), l.scrollListTop)
				}
				l.scrub.onPrimaryPointerWithOptions(ev, primaryEl.LayoutBounds(), l.onlyPopulated.Peek(), l.index.Peek(), l.scrollListTop)
			}).
			OnScroll(func(ev ui.ScrollEvent) bool {
				if l.isSearchingPeek() {
					l.query.Set("")
				}
				return l.scrub.onWheel(ev, l.index.Peek(), l.scrollListTop)
			}).
			Children(func() {
				ui.For(primaryOpts, func(o letterOption) string { return o.Letter }, func(opt letterOption) {
					letter := opt.Letter
					hasApps := opt.Count > 0
					ui.Box().IgnoreInput(true).Style(s.Dynamic(func() s.Attr {
						if !hasApps {
							return indexBtnDimmed
						}
						if hits := searchLetters.Get(); hits != nil {
							if !hits[letter] {
								return indexBtnDimmed
							}
							return indexBtnBase
						}
						st := rails.Get()
						if st.ActiveL1 != letter {
							return indexBtnBase
						}
						if st.ActiveSub != "" {
							return indexBtnParent
						}
						return indexBtnActive
					})).Children(func() {
						ui.Text(letter)
					})
				})
			})

		ui.Show(func() bool { return len(secondaryOpts.Get()) > 0 }, func() {
			var secEl ui.Element
			secEl = ui.Column().Style(secondaryRailCard).
				OnPointer(func(ev ui.PointerEvent) {
					if ev.Kind == ui.PointerMove && l.hoverSelect.Peek() && !l.isSearchingPeek() {
						l.scrub.onSecondaryRailHover(ev, secEl.LayoutBounds(), rails.Peek().ParentPrefix, l.index.Peek(), l.scrollListTop)
					}
					l.scrub.onSecondaryPointer(
						ev,
						primaryEl.LayoutBounds(),
						secEl.LayoutBounds(),
						rails.Peek().ParentPrefix,
						l.index.Peek(),
						l.scrollListTop,
					)
				}).
				OnScroll(func(ev ui.ScrollEvent) bool {
					return l.scrub.onWheel(ev, l.index.Peek(), l.scrollListTop)
				}).
				Children(func() {
					ui.Box().IgnoreInput(true).Style(railHeaderTag).Children(func() {
						ui.Text(func() string {
							p := rails.Get().ParentPrefix
							if len(p) > 2 {
								return "…" + p[len(p)-1:] + "›"
							}
							return p + "›"
						})
					})
					ui.For(secondaryOpts, func(o letterOption) string { return o.Letter }, func(opt letterOption) {
						letter := opt.Letter
						ui.Box().IgnoreInput(true).Style(s.Dynamic(func() s.Attr {
							if rails.Get().ActiveSub == letter {
								return indexBtnActive
							}
							return indexBtnBase
						})).Children(func() {
							ui.Text(letter)
						})
					})
				})
		})
	})
}

func (l *launcher) renderRow(entry appEntry, r ui.ListRow) {
	if entry.IsHeader {
		ui.Row().Style(sectionHeader).Children(func() {
			ui.Text(entry.Letter).Style(sectionHeaderLetter)
			ui.Text(fmt.Sprintf("%02d", entry.Count)).Style(sectionHeaderCount)
		})
		return
	}

	ui.Row().Style(s.Dynamic(func() s.Attr {
		if r.Selected() {
			return appRowSelected
		}
		return appRowBase
	})).OnClick(func() {
		l.launchAndClose(entry.App)
	}).Children(func() {
		ui.Box().Style(s.Dynamic(func() s.Attr {
			if r.Selected() {
				return rowAccentBarOn
			}
			return rowAccentBarOff
		}))
		ui.Text(fmt.Sprintf("%02d", entry.RowNum)).Style(s.Dynamic(func() s.Attr {
			if r.Selected() {
				return rowIndexNumSelected
			}
			return rowIndexNumStyle
		}))
		if bitmap := l.iconOf(entry.App); bitmap != nil {
			ui.Image(bitmap).Style(appIconStyle)
		} else {
			ui.Avatar(entry.App.Name, nil).Style(appIconStyle)
		}
		ui.Column().Style(appMetaCol).Children(func() {
			ui.Text(entry.App.Name).Style(appNameStyle)
			ui.Text(where(entry.App)).Style(appPathStyle)
		})
		ui.Show(r.Selected, func() {
			ui.Text("↵").Style(rowReturnHint)
		})
	})
}

func (l *launcher) move(by int) {
	rows := l.rows.Peek()
	if len(rows) == 0 {
		return
	}
	cur := slices.IndexFunc(rows, func(e appEntry) bool { return !e.IsHeader && e.Key == l.chosen.Peek() })
	next := cur
	for {
		next += by
		if next < 0 || next >= len(rows) {
			return
		}
		if !rows[next].IsHeader {
			l.chosen.Set(rows[next].Key)
			if l.list != nil {
				l.list.ScrollTo(next, 0)
			}
			return
		}
	}
}

func (l *launcher) openChosen() {
	rows := l.rows.Peek()
	i := slices.IndexFunc(rows, func(e appEntry) bool { return !e.IsHeader && e.Key == l.chosen.Peek() })
	if i < 0 {
		return
	}
	l.launchAndClose(rows[i].App)
}

func (l *launcher) launchAndClose(app mygo.InstalledApp) {
	l.usageSeq++
	st := l.usage[app.Path]
	st.Count++
	st.Seq = l.usageSeq
	l.usage[app.Path] = st
	l.usageVer.Set(l.usageVer.Peek() + 1)

	l.close()
	if err := l.launch(app); err != nil {
		log.Printf("launching %s: %v", app.Name, err)
	}
}

func (l *launcher) icon(app mygo.InstalledApp) *ui.Bitmap {
	if b, ok := l.icons[app.Path]; ok {
		return b
	}
	scale := 1.0
	for _, d := range mygo.Screen.Displays() {
		scale = max(scale, d.ScaleFactor)
	}
	var bitmap *ui.Bitmap
	if data, err := mygo.Shell.FileIcon(app.Path, int(iconSize*scale)); err == nil {
		bitmap, _ = ui.DecodeBitmap(data)
	}
	l.icons[app.Path] = bitmap
	return bitmap
}

func (l *launcher) load(target *mygo.Window) {
	go func() {
		apps, err := mygo.Shell.InstalledApps()
		target.Update(func() {
			// A previous scan may finish after the window was reopened.
			if l.window != target {
				return
			}
			if err != nil {
				log.Print(err)
			} else {
				l.apps.Set(apps)
			}
			l.loading.Set(false)
		})
	}()
}

func (l *launcher) showWindow() {
	if mygo.App.IsHidden() {
		mygo.App.Show()
	}
	if w := l.window; w != nil {
		if w.IsMinimized() {
			w.Restore()
		}
		w.Show()
		return
	}
	l.loading.Set(true)
	l.window = mygo.NewWindow(mygo.WindowOptions{
		Title:           "Abeced",
		Width:           windowWidth,
		Height:          windowHeight,
		UseContentSize:  true,
		MinWidth:        minWidth,
		MinHeight:       minHeight,
		BackgroundColor: surfaceHex(mygo.Theme.IsDark()),
		Content:         ui.View(l.view),
	})
	l.window.OnClosed(func() {
		l.window = nil
		l.list = nil
		var empty ui.Element
		l.input = empty
	})
	l.load(l.window)
}

func (l *launcher) toggle() {
	if w := l.window; w != nil && w.IsFocused() && !w.IsMinimized() {
		l.close()
		return
	}
	l.showWindow()
}

func (l *launcher) showOnScreenKeyboard() {
	go func() {
		if err := openOnScreenKeyboard(); err != nil {
			log.Printf("on-screen keyboard: %v", err)
		}
	}()
}

func (l *launcher) ready() {
	l.applyAppMenu()
	for _, sc := range shortcuts {
		if err := mygo.GlobalShortcut.Register(sc, l.toggle); err == nil {
			l.shortcut = sc
			break
		} else {
			log.Printf("shortcut %s: %v", sc, err)
		}
	}
	l.setUpTray()
	if !mygo.App.WasOpenedAtLogin() || l.tray == nil {
		l.showWindow()
	}
}

func (l *launcher) applyAppMenu() {
	if runtime.GOOS != "darwin" {
		return
	}
	t := tr(l.lang.Peek())
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: t.MenuFile, Submenu: []*mygo.MenuItem{
			l.openMenuItem("CmdOrCtrl+O"),
			l.settingsMenuItem("CmdOrCtrl+,"),
			l.keyboardViewerMenuItem(),
			mygo.Separator(),
			{Role: mygo.RoleClose},
		}},
		{Role: mygo.RoleEditMenu},
		{Label: t.MenuView, Submenu: l.layoutMenuItems()},
		{Role: mygo.RoleWindowMenu},
	}))
}

func (l *launcher) openMenuItem(accelerator string) *mygo.MenuItem {
	return &mygo.MenuItem{
		Label: tr(l.lang.Peek()).MenuOpenAbeced, Accelerator: accelerator,
		Click: func(*mygo.MenuItem, *mygo.Window) { l.showWindow() },
	}
}

func (l *launcher) settingsMenuItem(accelerator string) *mygo.MenuItem {
	return &mygo.MenuItem{
		Label: tr(l.lang.Peek()).MenuSettings, Accelerator: accelerator,
		Click: func(*mygo.MenuItem, *mygo.Window) {
			l.showWindow()
			l.settingsOpen.Set(!l.settingsOpen.Peek())
		},
	}
}

func (l *launcher) layoutMenuItems() []*mygo.MenuItem {
	t := tr(l.lang.Peek())
	return []*mygo.MenuItem{
		{Label: t.MenuLayoutBelow, Click: func(*mygo.MenuItem, *mygo.Window) { l.layoutMode.Set(layoutGridBelow) }},
		{Label: t.MenuLayoutRight, Click: func(*mygo.MenuItem, *mygo.Window) { l.layoutMode.Set(layoutGridRight) }},
		{Label: t.MenuLayoutAuto, Click: func(*mygo.MenuItem, *mygo.Window) { l.layoutMode.Set(layoutGridAuto) }},
		{Label: t.MenuLayoutRail, Click: func(*mygo.MenuItem, *mygo.Window) { l.layoutMode.Set(layoutVerticalRail) }},
	}
}

func (l *launcher) keyboardViewerMenuItem() *mygo.MenuItem {
	return &mygo.MenuItem{
		ID:    "keyboard-viewer",
		Label: tr(l.lang.Peek()).MenuKeyboard,
		Click: func(*mygo.MenuItem, *mygo.Window) { l.showOnScreenKeyboard() },
	}
}

func (l *launcher) buildTrayMenu() *mygo.Menu {
	t := tr(l.lang.Peek())
	items := []*mygo.MenuItem{
		l.openMenuItem(l.shortcut),
		l.settingsMenuItem("CmdOrCtrl+,"),
	}
	if hasOnScreenKeyboard {
		items = append(items, l.keyboardViewerMenuItem())
	}
	items = append(items, mygo.Separator())
	items = append(items, l.layoutMenuItems()...)
	items = append(items,
		mygo.Separator(),
		&mygo.MenuItem{
			Label:   t.MenuOpenAtLogin,
			Type:    mygo.MenuItemCheckbox,
			ID:      "login",
			Checked: mygo.App.OpenAtLogin(),
			Click: func(it *mygo.MenuItem, _ *mygo.Window) {
				if err := mygo.App.SetOpenAtLogin(it.Checked); err != nil {
					log.Print(err)
				}
			},
		},
		mygo.Separator(),
		&mygo.MenuItem{Role: mygo.RoleQuit},
	)
	return mygo.NewMenu(items)
}

func (l *launcher) applyTrayMenu() {
	if l.tray == nil {
		return
	}
	l.tray.SetMenu(l.buildTrayMenu())
}

func (l *launcher) setUpTray() {
	var err error
	l.tray, err = mygo.NewTray(mygo.TrayOptions{
		ID:             "Abeced",
		Icon:           trayIcon(),
		IconIsTemplate: true,
		ToolTip:        "Abeced",
	})
	if err != nil {
		log.Print("tray: ", err)
		return
	}
	// Attach the tray menu directly so clicking the macOS menu bar icon reliably
	// opens the full menu (avoiding async PopUpMenu + deferred SetMenu(nil) race).
	l.tray.SetMenu(l.buildTrayMenu())
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { l.tray.Destroy() })
}

// trayIcon draws a minimalist Swiss geometric "A" glyph for the menu bar.
func trayIcon() []byte {
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	ink := color.NRGBA{R: 224, G: 58, B: 36, A: 255}
	if runtime.GOOS == "darwin" {
		ink = color.NRGBA{A: 255}
	}
	// Sharp square Swiss frame + geometric "A" inside.
	for y := 4; y < 28; y++ {
		for x := 4; x < 28; x++ {
			onBorder := x <= 5 || x >= 26 || y <= 5 || y >= 26
			onLeftLeg := y >= 9 && y <= 22 && absf(float64(x)-(15.5-float64(y-9)*0.38)) <= 1.35
			onRightLeg := y >= 9 && y <= 22 && absf(float64(x)-(15.5+float64(y-9)*0.38)) <= 1.35
			onBar := y >= 17 && y <= 19 && x >= 12 && x <= 19
			if onBorder || onLeftLeg || onRightLeg || onBar {
				img.Set(x, y, ink)
			}
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

func absf(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	l := newLauncher()
	mygo.App.SetName("Abeced")
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyRegular)
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnActivate(func(visible bool) {
		if !visible || (l.window != nil && l.window.IsMinimized()) {
			l.showWindow()
		}
	})
	mygo.App.OnSecondInstance(func([]string, string) { l.showWindow() })
	mygo.App.WhenReady(l.ready)
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
