package main

import (
	"cmp"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"unicode"

	"github.com/egoist/mygo"
)

// indexLetters defines the fixed A–Z + # top-level index order.
var indexLetters = []string{
	"A", "B", "C", "D", "E", "F", "G", "H", "I",
	"J", "K", "L", "M", "N", "O", "P", "Q", "R",
	"S", "T", "U", "V", "W", "X", "Y", "Z", "#",
}

// sortMode controls how applications are ordered in the launcher list.
type sortMode int

const (
	sortAlpha sortMode = iota
	sortUsage
)

func (m sortMode) label() string {
	if m == sortUsage {
		return "USAGE"
	}
	return "A–Z"
}

// cjkIndexMode controls whether Chinese/CJK app names are bucketed under "#"
// or mapped to their Pinyin A–Z initials.
type cjkIndexMode int

const (
	cjkSymbol cjkIndexMode = iota // Group CJK names under "#"
	cjkPinyin                     // Map CJK names to Pinyin A–Z initials
)

func (m cjkIndexMode) label() string {
	if m == cjkPinyin {
		return "A–Z PINYIN"
	}
	return "# SYMBOL"
}

// indexLayoutMode controls how the A–Z index and application list are arranged.
type indexLayoutMode int

const (
	layoutGridBelow    indexLayoutMode = iota // Full-width horizontal grid on top, L2 strip + apps below
	layoutGridRight                           // Horizontal grid + L2 strip on left, apps on right
	layoutGridAuto                            // Full-width grid stage; auto-reveals apps once indexed / sliding down
	layoutVerticalRail                        // Classic vertical A–Z spine on left, apps on right
)

func (m indexLayoutMode) label() string {
	switch m {
	case layoutGridRight:
		return "RIGHT"
	case layoutGridAuto:
		return "AUTO"
	case layoutVerticalRail:
		return "RAIL"
	default:
		return "BELOW"
	}
}

// usageStat tracks per-app launch frequency and recency sequence.
type usageStat struct {
	Count int
	Seq   int
}

// letterOption is a candidate letter at a given prefix level.
type letterOption struct {
	Letter string
	Count  int
}

// indexedApp pairs an installed app with its normalized prefix-matching key.
type indexedApp struct {
	App        mygo.InstalledApp
	Letter     string // top-level bucket: "A".."Z" or "#"
	Norm       string // uppercase ASCII prefix key, e.g. "ADOBEACROBAT", "#1PASSWORD", or "WX"
	LowerNorm  string
	LowerName  string
	SystemTool bool
}

// appEntry represents either a section header or a numbered application row.
type appEntry struct {
	Key      string
	Letter   string
	IsHeader bool
	IsFirst  bool
	IsLast   bool
	RowNum   int // 1-based Swiss directory index (01, 02, ...)
	Count    int
	App      mygo.InstalledApp
}

// appIndex holds installed apps sorted and indexed for A–Z grouping,
// multi-level prefix scrubbing, and real-time fuzzy search.
type appIndex struct {
	Total    int
	CJKMode  cjkIndexMode
	Counts   map[string]int
	ByLetter map[string][]appEntry
	AllRows  []appEntry
	AllApps  []indexedApp
}

// isSystemTool classifies macOS system utilities and CoreServices helper apps
// based on bundle path rather than display name alone.
func isSystemTool(app mygo.InstalledApp) bool {
	p := filepath.ToSlash(app.Path)
	return strings.HasPrefix(p, "/System/Applications/Utilities/") ||
		strings.HasPrefix(p, "/System/Library/CoreServices/")
}

// letterOf maps an app display name to "A".."Z", or "#" for digits,
// punctuation, and non-Latin scripts (default symbol mode).
func letterOf(name string) string {
	return letterOfWithMode(name, cjkSymbol)
}

// letterOfWithMode maps an app display name to "A".."Z" or "#", optionally
// using Pinyin initials for Chinese characters when mode == cjkPinyin.
func letterOfWithMode(name string, mode cjkIndexMode) string {
	trimmed := strings.TrimSpace(name)
	for _, r := range trimmed {
		if r >= 'a' && r <= 'z' {
			return string(unicode.ToUpper(r))
		}
		if r >= 'A' && r <= 'Z' {
			return string(r)
		}
		if mode == cjkPinyin {
			if py, ok := cjkPinyinInitial(r); ok {
				return string(py)
			}
		}
		return "#"
	}
	return "#"
}

// normalizeName produces an uppercase ASCII prefix key for multi-level
// scrubbing using the default symbol mode for CJK names.
func normalizeName(name string) string {
	return normalizeNameWithMode(name, cjkSymbol)
}

// normalizeNameWithMode produces an uppercase ASCII prefix key for multi-level
// scrubbing. The first character matches letterOfWithMode ("A".."Z" or "#"),
// and subsequent characters keep uppercase ASCII letters, digits, and (when
// mode == cjkPinyin) CJK Pinyin initials while skipping whitespace/punctuation.
func normalizeNameWithMode(name string, mode cjkIndexMode) string {
	first := letterOfWithMode(name, mode)
	var b strings.Builder
	b.WriteString(first)

	trimmed := strings.TrimSpace(name)
	skippedFirst := false
	for _, r := range trimmed {
		if !skippedFirst {
			skippedFirst = true
			if first != "#" {
				continue
			}
			if r >= '0' && r <= '9' {
				b.WriteRune(r)
			}
			continue
		}
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(unicode.ToUpper(r))
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case mode == cjkPinyin:
			if py, ok := cjkPinyinInitial(r); ok {
				b.WriteByte(py)
			}
		}
	}
	return b.String()
}

// buildAppIndex sorts apps alphabetically and precomputes both the full
// grouped view (with letter headers) and prefix-searchable slices.
func buildAppIndex(apps []mygo.InstalledApp) appIndex {
	return buildFilteredAppIndexWithOptions(apps, true, cjkSymbol)
}

// buildFilteredAppIndex builds an appIndex optionally excluding system tools.
func buildFilteredAppIndex(apps []mygo.InstalledApp, showSystemTools bool) appIndex {
	return buildFilteredAppIndexWithOptions(apps, showSystemTools, cjkSymbol)
}

// buildFilteredAppIndexWithOptions builds an appIndex with system-tool
// filtering and configurable CJK indexing (symbol "#" vs Pinyin "A".."Z").
func buildFilteredAppIndexWithOptions(apps []mygo.InstalledApp, showSystemTools bool, cjkMode cjkIndexMode) appIndex {
	filtered := make([]mygo.InstalledApp, 0, len(apps))
	for _, app := range apps {
		if !showSystemTools && isSystemTool(app) {
			continue
		}
		filtered = append(filtered, app)
	}

	slices.SortFunc(filtered, func(a, b mygo.InstalledApp) int {
		if cjkMode == cjkPinyin {
			na := normalizeNameWithMode(a.Name, cjkMode)
			nb := normalizeNameWithMode(b.Name, cjkMode)
			if c := cmp.Compare(na, nb); c != 0 {
				return c
			}
		}
		if c := cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); c != 0 {
			return c
		}
		return cmp.Compare(a.Path, b.Path)
	})

	grouped := make(map[string][]mygo.InstalledApp, len(indexLetters))
	allApps := make([]indexedApp, 0, len(filtered))
	for _, app := range filtered {
		l := letterOfWithMode(app.Name, cjkMode)
		norm := normalizeNameWithMode(app.Name, cjkMode)
		grouped[l] = append(grouped[l], app)
		allApps = append(allApps, indexedApp{
			App:        app,
			Letter:     l,
			Norm:       norm,
			LowerNorm:  strings.ToLower(norm),
			LowerName:  strings.ToLower(app.Name),
			SystemTool: isSystemTool(app),
		})
	}

	idx := appIndex{
		Total:    len(filtered),
		CJKMode:  cjkMode,
		Counts:   make(map[string]int, len(indexLetters)),
		ByLetter: make(map[string][]appEntry, len(indexLetters)),
		AllApps:  allApps,
	}

	globalNum := 0
	for _, letter := range indexLetters {
		group := grouped[letter]
		if len(group) == 0 {
			continue
		}
		idx.Counts[letter] = len(group)
		idx.AllRows = append(idx.AllRows, appEntry{
			Key:      "hdr:" + letter,
			Letter:   letter,
			IsHeader: true,
			Count:    len(group),
		})
		rows := make([]appEntry, len(group))
		for i, app := range group {
			globalNum++
			entry := appEntry{
				Key:     app.Path,
				Letter:  letter,
				IsFirst: i == 0,
				IsLast:  i == len(group)-1,
				RowNum:  i + 1,
				App:     app,
			}
			rows[i] = entry
			allEntry := entry
			allEntry.RowNum = globalNum
			idx.AllRows = append(idx.AllRows, allEntry)
		}
		idx.ByLetter[letter] = rows
	}

	return idx
}

// rowsFor returns the rows for a specific top-level letter, or all grouped
// rows when letter is empty.
func (idx appIndex) rowsFor(letter string) []appEntry {
	return idx.rowsForPrefix(letter)
}

// rowsForPrefix returns numbered app rows matching prefix, or all grouped
// rows when prefix is empty.
func (idx appIndex) rowsForPrefix(prefix string) []appEntry {
	if prefix == "" {
		return idx.AllRows
	}
	if len(prefix) == 1 {
		return idx.ByLetter[prefix]
	}
	var matched []indexedApp
	for _, a := range idx.AllApps {
		if strings.HasPrefix(a.Norm, prefix) {
			matched = append(matched, a)
		}
	}
	if len(matched) == 0 {
		return nil
	}
	rows := make([]appEntry, len(matched))
	for i, a := range matched {
		rows[i] = appEntry{
			Key:     a.App.Path,
			Letter:  a.Letter,
			IsFirst: i == 0,
			IsLast:  i == len(matched)-1,
			RowNum:  i + 1,
			App:     a.App,
		}
	}
	return rows
}

// rowsByUsage orders all apps (or prefix-filtered apps) by composite usage +
// recency score (0.6*Usage + 0.4*Recency), breaking ties alphabetically.
func (idx appIndex) rowsByUsage(prefix string, stats map[string]usageStat, maxSeq int) []appEntry {
	var candidates []indexedApp
	for _, a := range idx.AllApps {
		if prefix == "" || strings.HasPrefix(a.Norm, prefix) {
			candidates = append(candidates, a)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	maxCount := 1
	for _, st := range stats {
		if st.Count > maxCount {
			maxCount = st.Count
		}
	}
	if maxSeq < 1 {
		maxSeq = 1
	}
	score := func(path string) float64 {
		st := stats[path]
		if st.Count == 0 {
			return 0
		}
		u := float64(st.Count) / float64(maxCount)
		r := float64(st.Seq) / float64(maxSeq)
		return 0.6*u + 0.4*r
	}
	slices.SortStableFunc(candidates, func(a, b indexedApp) int {
		sa, sb := score(a.App.Path), score(b.App.Path)
		if sa != sb {
			if sa > sb {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.LowerName, b.LowerName)
	})
	rows := make([]appEntry, len(candidates))
	for i, a := range candidates {
		rows[i] = appEntry{
			Key:     a.App.Path,
			Letter:  a.Letter,
			IsFirst: i == 0,
			IsLast:  i == len(candidates)-1,
			RowNum:  i + 1,
			App:     a.App,
		}
	}
	return rows
}

// fuzzySearch performs real-time subsequence/acronym/substring fuzzy matching
// (e.g. "adps" -> "Adobe Photoshop"), returning ranked numbered rows.
func (idx appIndex) fuzzySearch(query string) []appEntry {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil
	}
	type hit struct {
		app   indexedApp
		score int
	}
	var hits []hit
	for _, a := range idx.AllApps {
		best, ok := fuzzyScore(a.LowerName, q)
		if idx.CJKMode == cjkPinyin && a.LowerNorm != "" {
			if sc, ok2 := fuzzyScore(a.LowerNorm, q); ok2 && (!ok || sc > best) {
				best, ok = sc, true
			}
		}
		if ok {
			hits = append(hits, hit{app: a, score: best})
		}
	}
	if len(hits) == 0 {
		return nil
	}
	slices.SortStableFunc(hits, func(a, b hit) int {
		if a.score != b.score {
			return cmp.Compare(b.score, a.score) // higher score first
		}
		return cmp.Compare(a.app.LowerName, b.app.LowerName)
	})
	rows := make([]appEntry, len(hits))
	for i, h := range hits {
		rows[i] = appEntry{
			Key:     h.app.App.Path,
			Letter:  h.app.Letter,
			IsFirst: i == 0,
			IsLast:  i == len(hits)-1,
			RowNum:  i + 1,
			App:     h.app.App,
		}
	}
	return rows
}

// fuzzyScore returns (score, true) when query runes appear in order inside
// candidate, rewarding exact prefixes, word-boundary/acronym hits, and
// consecutive character runs.
func fuzzyScore(candidate, query string) (int, bool) {
	if strings.HasPrefix(candidate, query) {
		return 1000 - len(candidate), true
	}
	if i := strings.Index(candidate, query); i >= 0 {
		bonus := 600 - i*4
		if i > 0 && isWordSep(candidate[i-1]) {
			bonus += 120
		}
		return bonus, true
	}

	cRunes := []rune(candidate)
	qRunes := []rune(query)
	qi := 0
	score := 0
	consecutive := 0
	for ci, cr := range cRunes {
		if qi >= len(qRunes) {
			break
		}
		if cr == qRunes[qi] {
			score += 10
			if ci == 0 || isWordSep(byte(cRunes[ci-1])) {
				score += 28 // strong acronym/word-initial bonus (e.g. adps -> Adobe Photoshop)
			}
			if consecutive > 0 {
				score += 14 * consecutive
			}
			consecutive++
			qi++
		} else {
			consecutive = 0
		}
	}
	if qi != len(qRunes) {
		return 0, false
	}
	return score - len(cRunes)/4, true
}

func isWordSep(b byte) bool {
	return b == ' ' || b == '-' || b == '_' || b == '.'
}

// searchLetterSet returns the set of top-level index letters present in rows.
func searchLetterSet(rows []appEntry) map[string]bool {
	set := make(map[string]bool, len(rows))
	for _, r := range rows {
		if !r.IsHeader {
			set[r.Letter] = true
		}
	}
	return set
}

// countFor returns the number of apps shown for prefix (or total when empty).
func (idx appIndex) countFor(prefix string) int {
	return idx.countForPrefix(prefix)
}

// countForPrefix returns the number of apps matching prefix.
func (idx appIndex) countForPrefix(prefix string) int {
	if prefix == "" {
		return idx.Total
	}
	if len(prefix) == 1 {
		return idx.Counts[prefix]
	}
	n := 0
	for _, a := range idx.AllApps {
		if strings.HasPrefix(a.Norm, prefix) {
			n++
		}
	}
	return n
}

// primaryLetters returns top-level A–Z + # index options. When onlyPopulated
// is true, empty buckets are omitted; otherwise all 27 slots are returned with
// Count == 0 for empty letters so grid positions remain spatially fixed.
func (idx appIndex) primaryLetters(onlyPopulated bool) []letterOption {
	if onlyPopulated {
		return idx.nextLetters("")
	}
	opts := make([]letterOption, len(indexLetters))
	for i, letter := range indexLetters {
		opts[i] = letterOption{Letter: letter, Count: idx.Counts[letter]}
	}
	return opts
}

// nextLetters returns the sorted, non-empty candidate characters that can
// extend prefix. Empty buckets are skipped so scrubbing never lands on an
// empty result.
func (idx appIndex) nextLetters(prefix string) []letterOption {
	if prefix == "" {
		opts := make([]letterOption, 0, len(indexLetters))
		for _, letter := range indexLetters {
			if c := idx.Counts[letter]; c > 0 {
				opts = append(opts, letterOption{Letter: letter, Count: c})
			}
		}
		return opts
	}

	counts := map[string]int{}
	depth := len(prefix)
	for _, a := range idx.AllApps {
		if len(a.Norm) <= depth || !strings.HasPrefix(a.Norm, prefix) {
			continue
		}
		ch := a.Norm[depth : depth+1]
		counts[ch]++
	}
	if len(counts) == 0 {
		return nil
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	opts := make([]letterOption, len(keys))
	for i, k := range keys {
		opts[i] = letterOption{Letter: k, Count: counts[k]}
	}
	return opts
}

// formatBreadcrumb renders a prefix like "ADO" as "A › D › O".
func formatBreadcrumb(prefix string) string {
	if len(prefix) <= 1 {
		return prefix
	}
	parts := make([]string, len(prefix))
	for i := range len(prefix) {
		parts[i] = prefix[i : i+1]
	}
	return strings.Join(parts, " › ")
}

// where returns a short, human-readable location label for an app.
func where(app mygo.InstalledApp) string {
	switch runtime.GOOS {
	case "darwin":
		dir := filepath.Dir(app.Path)
		if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(dir, home) {
			return "~" + dir[len(home):]
		}
		for _, system := range []string{"/System/Applications", "/System/Library/CoreServices/Applications", "/System/Library/CoreServices"} {
			if rest, ok := strings.CutPrefix(dir, system); ok {
				return "System" + rest
			}
		}
		return strings.TrimPrefix(dir, "/")
	case "windows":
		if i := strings.LastIndex(app.ID, `\`); i >= 0 {
			return app.ID[i+1:]
		}
		return "App"
	}
	return strings.TrimSuffix(app.ID, ".desktop")
}
