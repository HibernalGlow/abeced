package main

import (
	"slices"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func sampleApps() []mygo.InstalledApp {
	names := []string{
		"Ableton Live", "Adobe Acrobat", "Adobe Photoshop", "Affinity Designer",
		"Arc", "App Store", "Activity Monitor", "Alacritty",
		"Calendar", "Calculator", "Xcode", "1Password",
	}
	apps := make([]mygo.InstalledApp, 0, len(names))
	for _, n := range names {
		path := "/Applications/" + n + ".app"
		if n == "Activity Monitor" {
			path = "/System/Applications/Utilities/Activity Monitor.app"
		}
		apps = append(apps, mygo.InstalledApp{Name: n, Path: path})
	}
	return apps
}

func TestLetterOfAndNormalizeName(t *testing.T) {
	cases := map[string]string{
		"Arc":       "A",
		"alacritty": "A",
		"  Xcode":   "X",
		"1Password": "#",
		"微信":        "#",
		"":          "#",
	}
	for input, want := range cases {
		if got := letterOf(input); got != want {
			t.Errorf("letterOf(%q) = %q, want %q", input, got, want)
		}
	}

	normCases := map[string]string{
		"Adobe Acrobat": "ADOBEACROBAT",
		"App Store":     "APPSTORE",
		"1Password":     "#1PASSWORD",
		"微信":            "#",
	}
	for input, want := range normCases {
		if got := normalizeName(input); got != want {
			t.Errorf("normalizeName(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestBuildAppIndexAndPrefixLevels(t *testing.T) {
	idx := buildAppIndex(sampleApps())
	if idx.Total != 12 {
		t.Fatalf("Total = %d, want 12", idx.Total)
	}
	if idx.Counts["A"] != 8 || idx.Counts["C"] != 2 || idx.Counts["X"] != 1 || idx.Counts["#"] != 1 {
		t.Fatalf("unexpected Counts: %+v", idx.Counts)
	}

	// System tools filtering excludes /System/Applications/Utilities/*
	noSys := buildFilteredAppIndex(sampleApps(), false)
	if noSys.Total != 11 || noSys.Counts["A"] != 7 {
		t.Fatalf("filtered without system tools: Total=%d A=%d", noSys.Total, noSys.Counts["A"])
	}

	// L1 nextLetters skips empty letters (only A, C, X, # exist).
	var l1 []string
	for _, o := range idx.nextLetters("") {
		l1 = append(l1, o.Letter)
	}
	if !slices.Equal(l1, []string{"A", "C", "X", "#"}) {
		t.Fatalf("L1 letters = %v, want [A C X #]", l1)
	}

	// L2 under "A": B, C, D, F, L, P, R
	var l2 []string
	for _, o := range idx.nextLetters("A") {
		l2 = append(l2, o.Letter)
	}
	if !slices.Equal(l2, []string{"B", "C", "D", "F", "L", "P", "R"}) {
		t.Fatalf("L2(A) = %v, want [B C D F L P R]", l2)
	}

	// Prefix "AD" matches Adobe Acrobat & Adobe Photoshop with 1-based RowNum.
	adRows := idx.rowsForPrefix("AD")
	var gotNames []string
	for _, r := range adRows {
		gotNames = append(gotNames, r.App.Name)
	}
	if !slices.Equal(gotNames, []string{"Adobe Acrobat", "Adobe Photoshop"}) {
		t.Fatalf("AD rows = %v", gotNames)
	}
	if adRows[0].RowNum != 1 || adRows[1].RowNum != 2 {
		t.Errorf("unexpected RowNum on AD rows: %d, %d", adRows[0].RowNum, adRows[1].RowNum)
	}
}

func TestFuzzySearchAndUsageSorting(t *testing.T) {
	idx := buildAppIndex(sampleApps())

	// Subsequence / acronym fuzzy match: "adps" -> "Adobe Photoshop".
	hits := idx.fuzzySearch("adps")
	if len(hits) == 0 || hits[0].App.Name != "Adobe Photoshop" {
		t.Fatalf("fuzzySearch(adps) = %+v, want Adobe Photoshop first", hits)
	}

	// Usage sorting promotes frequently & recently launched apps.
	stats := map[string]usageStat{
		"/Applications/Xcode.app": {Count: 5, Seq: 10},
		"/Applications/Arc.app":   {Count: 2, Seq: 8},
	}
	byUsage := idx.rowsByUsage("", stats, 10)
	if len(byUsage) < 2 || byUsage[0].App.Name != "Xcode" || byUsage[1].App.Name != "Arc" {
		t.Fatalf("rowsByUsage top 2 = %q, %q; want Xcode, Arc", byUsage[0].App.Name, byUsage[1].App.Name)
	}
}

func TestScrubberDragLevelsAndReverse(t *testing.T) {
	idx := buildAppIndex(sampleApps())
	sc := newScrubber()
	bounds := ui.Rect{X: 14, Y: 60, W: 40, H: 400}

	changes := 0
	onChange := func() { changes++ }

	// 1. Press near top of primary rail -> previews "A" without committing yet.
	sc.onPrimaryPointer(ui.PointerEvent{
		Kind:   ui.PointerPress,
		Button: 0,
		Window: ui.Point{X: 25, Y: 70},
	}, bounds, idx, onChange)
	if !sc.scrubbing.Peek() || sc.preview.Peek() != "A" || sc.committed.Peek() != "" {
		t.Fatalf("after press: scrubbing=%v preview=%q committed=%q", sc.scrubbing.Peek(), sc.preview.Peek(), sc.committed.Peek())
	}

	// 2. Slide right past primary rail (X >= 14+40+4=58) at Y ~35% -> enters L2 ("AD").
	sc.onPrimaryPointer(ui.PointerEvent{
		Kind:   ui.PointerMove,
		Button: 0,
		Window: ui.Point{X: 62, Y: 200},
	}, bounds, idx, onChange)
	if sc.preview.Peek() != "AD" || sc.scrubDepth.Peek() != 1 {
		t.Fatalf("after slide right to L2: preview=%q depth=%d", sc.preview.Peek(), sc.scrubDepth.Peek())
	}

	// 3. Slide further right (X >= 62+36=98) -> enters L3 ("ADO").
	sc.onPrimaryPointer(ui.PointerEvent{
		Kind:   ui.PointerMove,
		Button: 0,
		Window: ui.Point{X: 102, Y: 200},
	}, bounds, idx, onChange)
	if sc.preview.Peek() != "ADO" || sc.scrubDepth.Peek() != 2 {
		t.Fatalf("after slide right to L3: preview=%q depth=%d", sc.preview.Peek(), sc.scrubDepth.Peek())
	}

	// 4. Reverse slide left (X < 102-22=80) -> retreats cleanly back to L2 ("AD").
	sc.onPrimaryPointer(ui.PointerEvent{
		Kind:   ui.PointerMove,
		Button: 0,
		Window: ui.Point{X: 70, Y: 200},
	}, bounds, idx, onChange)
	if sc.preview.Peek() != "AD" || sc.scrubDepth.Peek() != 1 {
		t.Fatalf("after reverse slide left: preview=%q depth=%d", sc.preview.Peek(), sc.scrubDepth.Peek())
	}

	// 5. Release commits "AD".
	sc.onPrimaryPointer(ui.PointerEvent{
		Kind:   ui.PointerRelease,
		Button: 0,
		Window: ui.Point{X: 70, Y: 200},
	}, bounds, idx, onChange)
	if sc.scrubbing.Peek() || sc.committed.Peek() != "AD" {
		t.Fatalf("after release: scrubbing=%v committed=%q", sc.scrubbing.Peek(), sc.committed.Peek())
	}

	// 6. Start another drag and cancel -> reverts cleanly to committed "AD".
	sc.onPrimaryPointer(ui.PointerEvent{
		Kind:   ui.PointerPress,
		Button: 0,
		Window: ui.Point{X: 25, Y: 350},
	}, bounds, idx, onChange)
	sc.onPrimaryPointer(ui.PointerEvent{Kind: ui.PointerCancel}, bounds, idx, onChange)
	if sc.scrubbing.Peek() || sc.committed.Peek() != "AD" {
		t.Fatalf("after cancel: scrubbing=%v committed=%q", sc.scrubbing.Peek(), sc.committed.Peek())
	}
}

func TestScrubberWheelAndShiftWheel(t *testing.T) {
	idx := buildAppIndex(sampleApps())
	sc := newScrubber()

	sc.onWheel(ui.ScrollEvent{DY: 40}, idx, nil)
	if sc.committed.Peek() != "A" {
		t.Fatalf("first wheel = %q, want A", sc.committed.Peek())
	}
	sc.onWheel(ui.ScrollEvent{DY: 40}, idx, nil)
	if sc.committed.Peek() != "C" {
		t.Fatalf("second wheel = %q, want C", sc.committed.Peek())
	}

	sc.onWheel(ui.ScrollEvent{DY: 40, Mods: ui.Shift}, idx, nil)
	if sc.committed.Peek() != "CA" {
		t.Fatalf("Shift+wheel down = %q, want CA", sc.committed.Peek())
	}

	sc.onWheel(ui.ScrollEvent{DY: -40, Mods: ui.Shift}, idx, nil)
	if sc.committed.Peek() != "C" {
		t.Fatalf("Shift+wheel up = %q, want C", sc.committed.Peek())
	}
}

func TestReopenFilteredWindow(t *testing.T) {
	l := newLauncher()
	l.lang.Set(langEN)
	l.iconOf = func(mygo.InstalledApp) *ui.Bitmap { return nil }
	var launched string
	l.launch = func(a mygo.InstalledApp) error { launched = a.Name; return nil }
	l.apps.Set(sampleApps())
	l.scrub.setPrefix("C")
	tt := ui.NewTester(l.view, minWidth, minHeight)
	if !tt.HasText("C · 2 applications") || !tt.HasText("Calculator") {
		t.Fatalf("missing filtered apps on reopen: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if launched != "Calculator" {
		t.Errorf("Enter on reopen launched %q, want Calculator", launched)
	}
}

func TestAbecedViewAndSearchStateSeparation(t *testing.T) {
	l := newLauncher()
	l.lang.Set(langEN)
	var launched []string
	closed := 0
	l.launch = func(a mygo.InstalledApp) error { launched = append(launched, a.Name); return nil }
	l.close = func() { closed++ }
	l.iconOf = func(mygo.InstalledApp) *ui.Bitmap { return nil }

	tt := ui.NewTester(l.view, windowWidth, windowHeight)
	if !tt.HasText("No applications found") {
		t.Fatalf("expected empty state, got %q", tt.Texts())
	}

	l.apps.Set(sampleApps())
	tt.Frame()
	if !tt.HasText("A–Z · 12 applications") || !tt.HasText("01") {
		t.Fatalf("expected total footer and numbered row, got %q", tt.Texts())
	}

	// Keyboard typing extends prefix ("A" -> "AD") and Backspace pops ("AD" -> "A").
	tt.Key(0, ui.KeyA)
	tt.Key(0, ui.KeyD)
	tt.Frame()
	if !tt.HasText("A › D · 2 applications") || !tt.HasText("Adobe Acrobat") || tt.HasText("Arc") {
		t.Fatalf("unexpected AD keyboard prefix state: %q", tt.Texts())
	}

	// Independent search state: querying "adps" shows Adobe Photoshop,
	// and pressing Escape once clears search and restores "A › D" browse state.
	l.query.Set("adps")
	tt.Frame()
	if !tt.HasText("Adobe Photoshop") || tt.HasText("Adobe Acrobat") {
		t.Fatalf("unexpected fuzzy search state: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if l.query.Peek() != "" || l.scrub.activePrefixPeek() != "AD" || closed != 0 {
		t.Fatalf("Escape after search should restore AD prefix: query=%q prefix=%q closed=%d",
			l.query.Peek(), l.scrub.activePrefixPeek(), closed)
	}

	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if !tt.HasText("A · 8 applications") {
		t.Fatalf("expected A after Backspace, got %q", tt.Texts())
	}

	// Escape clears prefix first, second Escape closes the window.
	tt.Key(0, ui.KeyEscape)
	if l.scrub.activePrefixPeek() != "" || closed != 0 {
		t.Errorf("first Escape: prefix=%q closed=%d", l.scrub.activePrefixPeek(), closed)
	}
	tt.Key(0, ui.KeyEscape)
	if closed != 1 {
		t.Errorf("second Escape: closed=%d, want 1", closed)
	}

	// Enter launches the chosen app and closes the window.
	tt.Key(0, ui.KeyEnter)
	if len(launched) != 1 || launched[0] != "Ableton Live" || closed != 2 {
		t.Errorf("Enter launched=%v closed=%d", launched, closed)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
}

func TestCJKIndexModesAndPopulatedToggle(t *testing.T) {
	apps := append(sampleApps(),
		mygo.InstalledApp{Name: "微信", Path: "/Applications/WeChat.app"},
		mygo.InstalledApp{Name: "钉钉", Path: "/Applications/DingTalk.app"},
		mygo.InstalledApp{Name: "网易云音乐", Path: "/Applications/NeteaseMusic.app"},
	)

	// Symbol mode keeps Chinese apps under "#".
	sym := buildFilteredAppIndexWithOptions(apps, true, cjkSymbol)
	if sym.Counts["#"] != 4 || sym.Counts["W"] != 0 || sym.Counts["D"] != 0 {
		t.Fatalf("cjkSymbol counts: #=%d W=%d D=%d, want 4/0/0", sym.Counts["#"], sym.Counts["W"], sym.Counts["D"])
	}

	// Pinyin mode maps Chinese apps to their A–Z Pinyin initials and multi-level prefixes.
	py := buildFilteredAppIndexWithOptions(apps, true, cjkPinyin)
	if py.Counts["#"] != 1 || py.Counts["W"] != 2 || py.Counts["D"] != 1 {
		t.Fatalf("cjkPinyin counts: #=%d W=%d D=%d, want 1/2/1", py.Counts["#"], py.Counts["W"], py.Counts["D"])
	}
	wxRows := py.rowsForPrefix("WX")
	if len(wxRows) != 1 || wxRows[0].App.Name != "微信" {
		t.Fatalf("cjkPinyin prefix WX = %+v, want [微信]", wxRows)
	}
	hits := py.fuzzySearch("wx")
	if len(hits) == 0 || hits[0].App.Name != "微信" {
		t.Fatalf("cjkPinyin fuzzySearch(wx) = %+v, want 微信 first", hits)
	}

	// primaryLetters(true) returns only populated letters; primaryLetters(false) returns all 27.
	pop := py.primaryLetters(true)
	all := py.primaryLetters(false)
	if len(all) != 27 {
		t.Fatalf("primaryLetters(false) len = %d, want 27", len(all))
	}
	if len(pop) != 6 { // A, C, D, W, X, #
		t.Fatalf("primaryLetters(true) len = %d, want 6 (%+v)", len(pop), pop)
	}
}

func TestGridScrubberDownwardLevelsAndRetreat(t *testing.T) {
	idx := buildAppIndex(sampleApps())
	sc := newScrubber()
	// 9 columns x 3 rows horizontal grid at X=10..530, Y=80..176 (height=96).
	gridBounds := ui.Rect{X: 10, Y: 80, W: 520, H: 96}

	// 1. Press top-left cell ("A") in all-27 grid.
	sc.onGridPointer(ui.PointerEvent{
		Kind:   ui.PointerPress,
		Button: 0,
		Window: ui.Point{X: 30, Y: 95},
	}, gridBounds, 9, false, idx, nil)
	if !sc.scrubbing.Peek() || sc.preview.Peek() != "A" || sc.scrubDepth.Peek() != 0 {
		t.Fatalf("after grid press: scrubbing=%v preview=%q depth=%d", sc.scrubbing.Peek(), sc.preview.Peek(), sc.scrubDepth.Peek())
	}

	// 2. Slide downward past gridBottom (80+96+4=180) at ~35% X -> enters L2 ("AD").
	// L2 under A = [B, C, D, F, L, P, R] (7 items); index 2 ("D") is around X = 10 + 520*(2.5/7) ≈ 196.
	sc.onGridPointer(ui.PointerEvent{
		Kind:   ui.PointerMove,
		Button: 0,
		Window: ui.Point{X: 196, Y: 190},
	}, gridBounds, 9, false, idx, nil)
	if sc.preview.Peek() != "AD" || sc.scrubDepth.Peek() != 1 {
		t.Fatalf("after slide down to L2: preview=%q depth=%d", sc.preview.Peek(), sc.scrubDepth.Peek())
	}

	// 3. Continue sliding downward (Y >= 190+34=224) -> enters L3 ("ADO").
	sc.onGridPointer(ui.PointerEvent{
		Kind:   ui.PointerMove,
		Button: 0,
		Window: ui.Point{X: 196, Y: 230},
	}, gridBounds, 9, false, idx, nil)
	if sc.preview.Peek() != "ADO" || sc.scrubDepth.Peek() != 2 {
		t.Fatalf("after slide down to L3: preview=%q depth=%d", sc.preview.Peek(), sc.scrubDepth.Peek())
	}

	// 4. Slide upward (Y < 230-20=210) -> retreats cleanly back to L2 ("AD").
	sc.onGridPointer(ui.PointerEvent{
		Kind:   ui.PointerMove,
		Button: 0,
		Window: ui.Point{X: 196, Y: 205},
	}, gridBounds, 9, false, idx, nil)
	if sc.preview.Peek() != "AD" || sc.scrubDepth.Peek() != 1 {
		t.Fatalf("after slide up to L2: preview=%q depth=%d", sc.preview.Peek(), sc.scrubDepth.Peek())
	}

	// 5. Release commits "AD".
	sc.onGridPointer(ui.PointerEvent{
		Kind:   ui.PointerRelease,
		Button: 0,
		Window: ui.Point{X: 196, Y: 205},
	}, gridBounds, 9, false, idx, nil)
	if sc.scrubbing.Peek() || sc.committed.Peek() != "AD" {
		t.Fatalf("after grid release: scrubbing=%v committed=%q", sc.scrubbing.Peek(), sc.committed.Peek())
	}
}

func TestSettingsAndLayoutModesUI(t *testing.T) {
	l := newLauncher()
	l.lang.Set(langEN)
	l.iconOf = func(mygo.InstalledApp) *ui.Bitmap { return nil }
	apps := append(sampleApps(), mygo.InstalledApp{Name: "微信", Path: "/Applications/WeChat.app"})
	l.apps.Set(apps)

	tt := ui.NewTester(l.view, windowWidth, windowHeight)
	if !tt.HasText("SETTINGS") {
		t.Fatalf("expected SETTINGS toggle in filter strip, got %q", tt.Texts())
	}

	// Open settings drawer and verify all setting controls appear.
	l.settingsOpen.Set(true)
	tt.Frame()
	if !tt.HasText("POPULATED ONLY") || !tt.HasText("A–Z PINYIN") || !tt.HasText("AUTO") {
		t.Fatalf("expected settings drawer controls, got %q", tt.Texts())
	}

	// Switch to Pinyin mode: pressing 'W' now filters to 微信.
	l.cjkMode.Set(cjkPinyin)
	l.settingsOpen.Set(false)
	tt.Key(0, ui.KeyW)
	tt.Frame()
	if !tt.HasText("微信") || !tt.HasText("W · 1 application") {
		t.Fatalf("expected 微信 under W in Pinyin mode, got %q", tt.Texts())
	}

	// Switch to AUTO layout: clearing prefix hides list and shows idle stage hint;
	// typing 'A' automatically reveals matching apps.
	l.scrub.clear()
	l.layoutMode.Set(layoutGridAuto)
	tt.Frame()
	if !tt.HasText("SELECT OR SLIDE ↓ ON A LETTER TO REVEAL APPS") {
		t.Fatalf("expected AUTO idle stage hint, got %q", tt.Texts())
	}
	tt.Key(0, ui.KeyA)
	tt.Frame()
	if !tt.HasText("Ableton Live") || tt.HasText("SELECT OR SLIDE ↓ ON A LETTER TO REVEAL APPS") {
		t.Fatalf("expected AUTO mode to reveal apps on prefix A, got %q", tt.Texts())
	}

	// Switch to RIGHT and RAIL modes and verify rendering stays clean.
	l.layoutMode.Set(layoutGridRight)
	tt.Frame()
	if !tt.HasText("Ableton Live") {
		t.Fatalf("expected apps in RIGHT mode, got %q", tt.Texts())
	}
	l.layoutMode.Set(layoutVerticalRail)
	tt.Frame()
	if !tt.HasText("Ableton Live") {
		t.Fatalf("expected apps in RAIL mode, got %q", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
}

func TestGridInPlaceRowScrubbing(t *testing.T) {
	idx := buildAppIndex(sampleApps())
	sc := newScrubber()
	rowCells := idx.primaryLetters(false)[:9] // A..I
	rowBounds := ui.Rect{X: 10, Y: 80, W: 520, H: 28}

	// Press 'A' in Row 0.
	sc.onGridRowPointer(ui.PointerEvent{
		Kind:   ui.PointerPress,
		Button: 0,
		Window: ui.Point{X: 25, Y: 92},
	}, rowBounds, rowCells, idx, nil)
	if !sc.scrubbing.Peek() || sc.preview.Peek() != "A" || sc.scrubDepth.Peek() != 0 {
		t.Fatalf("after row press: scrubbing=%v preview=%q depth=%d", sc.scrubbing.Peek(), sc.preview.Peek(), sc.scrubDepth.Peek())
	}

	// Slide downward right past Row 0 bottom (80+28+2=110) into in-place L2 strip -> "AD".
	sc.onGridRowPointer(ui.PointerEvent{
		Kind:   ui.PointerMove,
		Button: 0,
		Window: ui.Point{X: 196, Y: 120},
	}, rowBounds, rowCells, idx, nil)
	if sc.preview.Peek() != "AD" || sc.scrubDepth.Peek() != 1 {
		t.Fatalf("after slide down to in-place L2: preview=%q depth=%d", sc.preview.Peek(), sc.scrubDepth.Peek())
	}

	// Slide back up into Row 0 (Y < 106) -> returns cleanly to L1 ("A").
	sc.onGridRowPointer(ui.PointerEvent{
		Kind:   ui.PointerMove,
		Button: 0,
		Window: ui.Point{X: 25, Y: 92},
	}, rowBounds, rowCells, idx, nil)
	if sc.preview.Peek() != "A" || sc.scrubDepth.Peek() != 0 {
		t.Fatalf("after slide up to Row 0: preview=%q depth=%d", sc.preview.Peek(), sc.scrubDepth.Peek())
	}
}

func TestI18nChineseUI(t *testing.T) {
	l := newLauncher()
	l.lang.Set(langZH)
	l.iconOf = func(mygo.InstalledApp) *ui.Bitmap { return nil }
	l.apps.Set(sampleApps())

	tt := ui.NewTester(l.view, windowWidth, windowHeight)
	if !tt.HasText("设置") || !tt.HasText("排序: A–Z") || !tt.HasText("A–Z · 12 个应用") {
		t.Fatalf("expected Chinese UI strings, got %q", tt.Texts())
	}

	l.settingsOpen.Set(true)
	tt.Frame()
	if !tt.HasText("拼音首字母") || !tt.HasText("仅已有应用") || !tt.HasText("下方") {
		t.Fatalf("expected Chinese settings drawer, got %q", tt.Texts())
	}

	l.settingsOpen.Set(false)
	l.layoutMode.Set(layoutGridAuto)
	tt.Frame()
	if !tt.HasText("点选字母或向下滑动以展开对应应用") {
		t.Fatalf("expected Chinese AUTO hint, got %q", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
}

func TestHoverSelectL1AndSubRow(t *testing.T) {
	idx := buildAppIndex(sampleApps())
	sc := newScrubber()
	rowCells := idx.primaryLetters(false)[:9] // A..I
	rowBounds := ui.Rect{X: 10, Y: 80, W: 520, H: 28}
	subBounds := ui.Rect{X: 10, Y: 112, W: 520, H: 25}

	// Hovering over 'A' in Row 0 immediately commits "A" without clicking.
	sc.onGridRowHover(ui.PointerEvent{
		Kind:   ui.PointerMove,
		Window: ui.Point{X: 25, Y: 92},
	}, rowBounds, rowCells, nil)
	if sc.committed.Peek() != "A" {
		t.Fatalf("after L1 hover: committed=%q, want A", sc.committed.Peek())
	}

	// Gliding onto the in-place L2 strip under "A" selects "AD" while keeping
	// ParentPrefix pinned to "A" so horizontal gliding across siblings stays stable.
	sc.onGridSubRowHover(ui.PointerEvent{
		Kind:   ui.PointerMove,
		Window: ui.Point{X: 196, Y: 124},
	}, subBounds, "A", idx, nil)
	if sc.committed.Peek() != "AD" {
		t.Fatalf("after L2 hover: committed=%q, want AD", sc.committed.Peek())
	}
	st := sc.computeRailsWithOptions(idx, false)
	if st.ParentPrefix != "A" || st.ActiveSub != "D" {
		t.Fatalf("expected pinned hover parent A with ActiveSub D, got ParentPrefix=%q ActiveSub=%q", st.ParentPrefix, st.ActiveSub)
	}
}
