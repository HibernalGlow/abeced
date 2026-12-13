package main

import (
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

const (
	primaryRailWidth   = 40
	secondaryRailWidth = 38
	railGap            = 6
	advanceStepX       = 36 // horizontal distance to step into a deeper prefix level (rail)
	retreatHysteresis  = 22 // leftward hysteresis before stepping back a level (rail)
	advanceStepY       = 34 // vertical downward distance to step deeper (grid)
	retreatHysteresisY = 20 // upward hysteresis before stepping back a level (grid)
	preciseWheelStep   = 22 // trackpad scroll DIPs per candidate step
)

// scrubber manages continuous press-and-drag multi-level letter scrubbing
// (both vertical rail and horizontal grid downward scrubbing), hover-to-select,
// wheel cycling, and keyboard prefix editing.
type scrubber struct {
	committed   *ui.Signal[string] // confirmed prefix after release / hover / wheel / key
	preview     *ui.Signal[string] // live preview prefix while dragging
	scrubbing   *ui.Signal[bool]   // true between PointerPress and PointerRelease/Cancel
	scrubDepth  *ui.Signal[int]    // 0 = L1 primary, 1+ = deeper levels
	hoverParent *ui.Signal[string] // keeps secondary strip stable while gliding across L2 letters
	bubbleX     *ui.Signal[float32]
	bubbleY     *ui.Signal[float32]

	// Fixed drag anchor captured on PointerPress so expanding the secondary
	// rail or sub-row never shifts pointer-to-letter mapping mid-drag.
	anchorLeft     float32
	anchorTop      float32
	anchorHeight   float32
	anchorWidth    float32
	stageX         float32
	stageY         float32
	gridCols       int
	onlyPop        bool
	activeRowCells []letterOption

	basePrefix    string
	pressedPrefix string
	moved         bool
	wheelAccum    float32
}

func newScrubber() *scrubber {
	return &scrubber{
		committed:   ui.NewSignal(""),
		preview:     ui.NewSignal(""),
		scrubbing:   ui.NewSignal(false),
		scrubDepth:  ui.NewSignal(0),
		hoverParent: ui.NewSignal(""),
		bubbleX:     ui.NewSignal[float32](0),
		bubbleY:     ui.NewSignal[float32](0),
		onlyPop:     true,
	}
}

// activePrefix returns the live preview prefix while scrubbing, or the
// committed prefix otherwise.
func (sc *scrubber) activePrefix() string {
	if sc.scrubbing.Get() {
		return sc.preview.Get()
	}
	return sc.committed.Get()
}

// activePrefixPeek reads the active prefix without subscribing.
func (sc *scrubber) activePrefixPeek() string {
	if sc.scrubbing.Peek() {
		return sc.preview.Peek()
	}
	return sc.committed.Peek()
}

// railState describes what the primary and secondary index rails/grids display.
type railState struct {
	Primary      []letterOption
	Secondary    []letterOption
	ParentPrefix string // prefix whose children are shown in Secondary
	ActiveL1     string
	ActiveSub    string
}

// computeRails derives the primary and secondary rail contents reactively
// using populated-only L1 letters (default compatibility helper).
func (sc *scrubber) computeRails(idx appIndex) railState {
	return sc.computeRailsWithOptions(idx, true)
}

// computeRailsWithOptions derives the primary and secondary index contents,
// respecting the onlyPopulated toggle for L1 letters.
func (sc *scrubber) computeRailsWithOptions(idx appIndex, onlyPopulated bool) railState {
	primary := idx.primaryLetters(onlyPopulated)
	prefix := sc.activePrefix()
	st := railState{Primary: primary}
	if prefix == "" {
		return st
	}
	st.ActiveL1 = prefix[:1]

	if sc.scrubbing.Get() {
		depth := sc.scrubDepth.Get()
		if depth == 0 {
			// Primary index is being scrubbed: show next-level children for the
			// currently hovered L1 letter so the user can slide into them.
			st.ParentPrefix = prefix
			st.Secondary = idx.nextLetters(prefix)
			return st
		}
		// Scrubbing a deeper level: Secondary shows the current depth's options.
		parent := prefix[:len(prefix)-1]
		st.ParentPrefix = parent
		st.Secondary = idx.nextLetters(parent)
		st.ActiveSub = prefix[len(prefix)-1:]
		return st
	}

	// While hovering across a secondary strip, keep that parent's candidates
	// pinned in place so gliding horizontally across L2 letters does not jump.
	if hp := sc.hoverParent.Get(); hp != "" && strings.HasPrefix(prefix, hp) && len(prefix) == len(hp)+1 {
		st.ParentPrefix = hp
		st.Secondary = idx.nextLetters(hp)
		st.ActiveSub = prefix[len(prefix)-1:]
		return st
	}

	// Committed state: show next-level candidates if any exist; otherwise keep
	// the leaf level visible so sibling letters remain one click/drag away.
	if next := idx.nextLetters(prefix); len(next) > 0 {
		st.ParentPrefix = prefix
		st.Secondary = next
		return st
	}
	if len(prefix) > 1 {
		parent := prefix[:len(prefix)-1]
		st.ParentPrefix = parent
		st.Secondary = idx.nextLetters(parent)
		st.ActiveSub = prefix[len(prefix)-1:]
	}
	return st
}

// pickOptionAtY maps a window Y coordinate linearly across options using the
// fixed drag anchor bounds. Returns empty string if the hit option has 0 apps.
func pickOptionAtY(options []letterOption, y, top, height float32) string {
	if len(options) == 0 {
		return ""
	}
	if height <= 0 {
		if options[0].Count == 0 {
			return ""
		}
		return options[0].Letter
	}
	t := (y - top) / height
	if t < 0 {
		t = 0
	} else if t >= 1 {
		t = math.Nextafter32(1, 0)
	}
	i := int(t * float32(len(options)))
	if i >= len(options) {
		i = len(options) - 1
	}
	if options[i].Count == 0 {
		return ""
	}
	return options[i].Letter
}

// pickOptionAtX maps a window X coordinate linearly across horizontal options.
func pickOptionAtX(options []letterOption, x, left, width float32) string {
	if len(options) == 0 {
		return ""
	}
	if width <= 0 {
		if options[0].Count == 0 {
			return ""
		}
		return options[0].Letter
	}
	t := (x - left) / width
	if t < 0 {
		t = 0
	} else if t >= 1 {
		t = math.Nextafter32(1, 0)
	}
	i := int(t * float32(len(options)))
	if i >= len(options) {
		i = len(options) - 1
	}
	if options[i].Count == 0 {
		return ""
	}
	return options[i].Letter
}

// pickOptionInGrid maps a window (X, Y) coordinate onto a cols-column grid of
// letter options. Returns empty string if the hit cell is out-of-range or empty.
func pickOptionInGrid(options []letterOption, cols int, x, y, left, top, width, height float32) string {
	if len(options) == 0 || cols <= 0 {
		return ""
	}
	rows := (len(options) + cols - 1) / cols
	if rows <= 0 || width <= 0 || height <= 0 {
		if options[0].Count == 0 {
			return ""
		}
		return options[0].Letter
	}
	tx := (x - left) / width
	if tx < 0 {
		tx = 0
	} else if tx >= 1 {
		tx = math.Nextafter32(1, 0)
	}
	ty := (y - top) / height
	if ty < 0 {
		ty = 0
	} else if ty >= 1 {
		ty = math.Nextafter32(1, 0)
	}
	col := int(tx * float32(cols))
	if col >= cols {
		col = cols - 1
	}
	row := int(ty * float32(rows))
	if row >= rows {
		row = rows - 1
	}
	i := row*cols + col
	if i < 0 || i >= len(options) || options[i].Count == 0 {
		return ""
	}
	return options[i].Letter
}

// onPrimaryPointer handles continuous press-drag-release scrubbing starting on
// the primary A–Z rail (populated-only compatibility helper).
func (sc *scrubber) onPrimaryPointer(ev ui.PointerEvent, bounds ui.Rect, idx appIndex, onChange func()) {
	sc.onPrimaryPointerWithOptions(ev, bounds, true, idx, onChange)
}

// onPrimaryPointerWithOptions handles continuous press-drag-release scrubbing
// on the primary vertical rail while respecting onlyPopulated.
func (sc *scrubber) onPrimaryPointerWithOptions(ev ui.PointerEvent, bounds ui.Rect, onlyPopulated bool, idx appIndex, onChange func()) {
	sc.onlyPop = onlyPopulated
	sc.handlePointer(ev, bounds, "", 0, idx, onChange)
}

// onSecondaryPointer handles continuous press-drag-release scrubbing starting
// on the secondary (child) rail.
func (sc *scrubber) onSecondaryPointer(ev ui.PointerEvent, primaryBounds, secBounds ui.Rect, parentPrefix string, idx appIndex, onChange func()) {
	if parentPrefix == "" {
		sc.handlePointer(ev, primaryBounds, "", 0, idx, onChange)
		return
	}
	// Use primaryBounds.X as the left origin so sliding left back onto the
	// primary rail seamlessly retreats to depth 0.
	anchor := primaryBounds
	if anchor.H <= 0 {
		anchor = secBounds
	}
	sc.handlePointer(ev, anchor, parentPrefix, len(parentPrefix), idx, onChange)
}

func (sc *scrubber) optionsForLevel(parent string, idx appIndex) []letterOption {
	if parent == "" {
		return idx.primaryLetters(sc.onlyPop)
	}
	return idx.nextLetters(parent)
}

func (sc *scrubber) handlePointer(ev ui.PointerEvent, anchor ui.Rect, startParent string, startDepth int, idx appIndex, onChange func()) {
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button != 0 {
			return
		}
		options := sc.optionsForLevel(startParent, idx)
		if len(options) == 0 {
			return
		}
		sc.anchorLeft = anchor.X
		sc.anchorTop = anchor.Y
		sc.anchorHeight = anchor.H
		sc.anchorWidth = anchor.W
		if sc.anchorWidth <= 0 {
			sc.anchorWidth = primaryRailWidth
		}
		sc.basePrefix = startParent
		sc.pressedPrefix = sc.committed.Peek()
		sc.moved = false
		sc.stageX = ev.Window.X
		if startDepth == 0 {
			sc.stageX = sc.anchorLeft
		}

		letter := pickOptionAtY(options, ev.Window.Y, sc.anchorTop, sc.anchorHeight)
		if letter == "" {
			return
		}
		next := sc.basePrefix + letter

		sc.scrubDepth.Set(startDepth)
		sc.preview.Set(next)
		sc.scrubbing.Set(true)
		sc.updateBubble(ev.Window.Y, startDepth, idx, next)
		if next != sc.pressedPrefix && onChange != nil {
			onChange()
		}

	case ui.PointerMove:
		if !sc.scrubbing.Peek() {
			return
		}
		curPreview := sc.preview.Peek()
		depth := sc.scrubDepth.Peek()
		relX := ev.Window.X - sc.anchorLeft

		// Forward progression: slide right to lock current prefix and scrub its children.
		if depth == 0 && relX >= sc.anchorWidth+4 {
			if children := idx.nextLetters(curPreview); len(children) > 0 {
				sc.basePrefix = curPreview
				depth = 1
				sc.scrubDepth.Set(depth)
				sc.stageX = ev.Window.X
				sc.moved = true
			}
		} else if depth >= 1 && ev.Window.X >= sc.stageX+advanceStepX {
			if children := idx.nextLetters(curPreview); len(children) > 0 {
				sc.basePrefix = curPreview
				depth++
				sc.scrubDepth.Set(depth)
				sc.stageX = ev.Window.X
				sc.moved = true
			}
		}

		// Reverse scrubbing: slide left to step back to parent level without restarting.
		if depth == 1 && relX < sc.anchorWidth-4 {
			sc.basePrefix = ""
			depth = 0
			sc.scrubDepth.Set(0)
			sc.stageX = sc.anchorLeft
			sc.moved = true
		} else if depth > 1 && ev.Window.X < sc.stageX-retreatHysteresis {
			sc.basePrefix = sc.basePrefix[:len(sc.basePrefix)-1]
			depth--
			sc.scrubDepth.Set(depth)
			sc.stageX -= advanceStepX
			sc.moved = true
		}

		options := sc.optionsForLevel(sc.basePrefix, idx)
		if len(options) == 0 {
			return
		}
		letter := pickOptionAtY(options, ev.Window.Y, sc.anchorTop, sc.anchorHeight)
		if letter == "" {
			sc.updateBubble(ev.Window.Y, depth, idx, curPreview)
			return
		}
		next := sc.basePrefix + letter

		sc.updateBubble(ev.Window.Y, depth, idx, next)

		// Throttled update: only mutate preview signal when the letter actually changes.
		if next != curPreview {
			sc.moved = true
			sc.preview.Set(next)
			if onChange != nil {
				onChange()
			}
		}

	case ui.PointerRelease:
		if !sc.scrubbing.Peek() {
			return
		}
		final := sc.preview.Peek()
		sc.scrubbing.Set(false)
		sc.scrubDepth.Set(0)
		// A plain click on an already-selected single letter toggles it off.
		if !sc.moved && final == sc.pressedPrefix && len(sc.pressedPrefix) == 1 {
			sc.committed.Set("")
		} else {
			sc.committed.Set(final)
		}
		if onChange != nil {
			onChange()
		}

	case ui.PointerCancel:
		if !sc.scrubbing.Peek() {
			return
		}
		sc.scrubbing.Set(false)
		sc.scrubDepth.Set(0)
		sc.preview.Set(sc.committed.Peek())
	}
}

// onGridPointer handles continuous press-drag-release scrubbing on the
// horizontal A–Z grid. Dragging downward past the bottom edge of the L1 grid
// steps into the L2 horizontal index row (and further down into L3), while
// dragging upward retreats cleanly to the parent level.
func (sc *scrubber) onGridPointer(ev ui.PointerEvent, bounds ui.Rect, cols int, onlyPopulated bool, idx appIndex, onChange func()) {
	sc.onlyPop = onlyPopulated
	sc.gridCols = cols
	sc.handleGridPointer(ev, bounds, bounds, "", 0, idx, onChange)
}

// onSubRowPointer handles continuous press-drag-release scrubbing starting
// directly on the horizontal L2/L3 index row beneath the grid.
func (sc *scrubber) onSubRowPointer(ev ui.PointerEvent, gridBounds, subBounds ui.Rect, cols int, onlyPopulated bool, parentPrefix string, idx appIndex, onChange func()) {
	sc.onlyPop = onlyPopulated
	sc.gridCols = cols
	if parentPrefix == "" {
		sc.handleGridPointer(ev, gridBounds, gridBounds, "", 0, idx, onChange)
		return
	}
	anchor := gridBounds
	if anchor.W <= 0 {
		anchor = subBounds
	}
	sc.handleGridPointer(ev, anchor, subBounds, parentPrefix, len(parentPrefix), idx, onChange)
}

func (sc *scrubber) handleGridPointer(ev ui.PointerEvent, gridAnchor, subAnchor ui.Rect, startParent string, startDepth int, idx appIndex, onChange func()) {
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button != 0 {
			return
		}
		options := sc.optionsForLevel(startParent, idx)
		if len(options) == 0 {
			return
		}
		sc.anchorLeft = gridAnchor.X
		sc.anchorTop = gridAnchor.Y
		sc.anchorWidth = gridAnchor.W
		sc.anchorHeight = gridAnchor.H
		sc.basePrefix = startParent
		sc.pressedPrefix = sc.committed.Peek()
		sc.moved = false
		sc.stageY = ev.Window.Y
		if startDepth == 0 {
			sc.stageY = sc.anchorTop
		}

		var letter string
		if startDepth == 0 {
			letter = pickOptionInGrid(options, sc.gridCols, ev.Window.X, ev.Window.Y, sc.anchorLeft, sc.anchorTop, sc.anchorWidth, sc.anchorHeight)
		} else {
			letter = pickOptionAtX(options, ev.Window.X, subAnchor.X, subAnchor.W)
		}
		if letter == "" {
			return
		}
		next := sc.basePrefix + letter

		sc.scrubDepth.Set(startDepth)
		sc.preview.Set(next)
		sc.scrubbing.Set(true)
		sc.updateGridBubble(ev.Window.X, ev.Window.Y)
		if next != sc.pressedPrefix && onChange != nil {
			onChange()
		}

	case ui.PointerMove:
		if !sc.scrubbing.Peek() {
			return
		}
		curPreview := sc.preview.Peek()
		depth := sc.scrubDepth.Peek()
		gridBottom := sc.anchorTop + sc.anchorHeight

		// Downward progression: slide down past L1 grid into L2 row, and further
		// downward into L3 if children exist.
		if depth == 0 && ev.Window.Y >= gridBottom+4 {
			if children := idx.nextLetters(curPreview); len(children) > 0 {
				sc.basePrefix = curPreview
				depth = 1
				sc.scrubDepth.Set(depth)
				sc.stageY = ev.Window.Y
				sc.moved = true
			}
		} else if depth >= 1 && ev.Window.Y >= sc.stageY+advanceStepY {
			if children := idx.nextLetters(curPreview); len(children) > 0 {
				sc.basePrefix = curPreview
				depth++
				sc.scrubDepth.Set(depth)
				sc.stageY = ev.Window.Y
				sc.moved = true
			}
		}

		// Upward retreat: slide back up to return to parent level without releasing.
		if depth == 1 && ev.Window.Y < gridBottom-4 {
			sc.basePrefix = ""
			depth = 0
			sc.scrubDepth.Set(0)
			sc.stageY = sc.anchorTop
			sc.moved = true
		} else if depth > 1 && ev.Window.Y < sc.stageY-retreatHysteresisY {
			sc.basePrefix = sc.basePrefix[:len(sc.basePrefix)-1]
			depth--
			sc.scrubDepth.Set(depth)
			sc.stageY -= advanceStepY
			sc.moved = true
		}

		options := sc.optionsForLevel(sc.basePrefix, idx)
		if len(options) == 0 {
			return
		}
		var letter string
		if depth == 0 {
			letter = pickOptionInGrid(options, sc.gridCols, ev.Window.X, ev.Window.Y, sc.anchorLeft, sc.anchorTop, sc.anchorWidth, sc.anchorHeight)
		} else {
			left := sc.anchorLeft
			width := sc.anchorWidth
			if subAnchor.W > 0 {
				left = subAnchor.X
				width = subAnchor.W
			}
			letter = pickOptionAtX(options, ev.Window.X, left, width)
		}
		sc.updateGridBubble(ev.Window.X, ev.Window.Y)
		if letter == "" {
			return
		}
		next := sc.basePrefix + letter

		if next != curPreview {
			sc.moved = true
			sc.preview.Set(next)
			if onChange != nil {
				onChange()
			}
		}

	case ui.PointerRelease:
		if !sc.scrubbing.Peek() {
			return
		}
		final := sc.preview.Peek()
		sc.scrubbing.Set(false)
		sc.scrubDepth.Set(0)
		// Clicking an already-selected single letter toggles it off.
		if !sc.moved && final == sc.pressedPrefix && len(sc.pressedPrefix) == 1 {
			sc.committed.Set("")
		} else {
			sc.committed.Set(final)
		}
		if onChange != nil {
			onChange()
		}

	case ui.PointerCancel:
		if !sc.scrubbing.Peek() {
			return
		}
		sc.scrubbing.Set(false)
		sc.scrubDepth.Set(0)
		sc.preview.Set(sc.committed.Peek())
	}
}

// pickOptionInRow maps a window X coordinate onto a single horizontal row of
// grid cells, returning empty string if the hit slot is a spacer or empty.
func pickOptionInRow(cells []letterOption, x, left, width float32) string {
	if len(cells) == 0 {
		return ""
	}
	if width <= 0 {
		if cells[0].Letter == "" || cells[0].Count == 0 {
			return ""
		}
		return cells[0].Letter
	}
	t := (x - left) / width
	if t < 0 {
		t = 0
	} else if t >= 1 {
		t = math.Nextafter32(1, 0)
	}
	i := int(t * float32(len(cells)))
	if i >= len(cells) {
		i = len(cells) - 1
	}
	if cells[i].Letter == "" || cells[i].Count == 0 {
		return ""
	}
	return cells[i].Letter
}

// onGridRowPointer handles continuous press-drag-release scrubbing on a single
// horizontal L1 row with in-place L2 expansion directly beneath that row.
func (sc *scrubber) onGridRowPointer(ev ui.PointerEvent, rowBounds ui.Rect, rowCells []letterOption, idx appIndex, onChange func()) {
	sc.handleGridRowPointer(ev, rowBounds, rowBounds, rowCells, "", 0, idx, onChange)
}

// onGridSubRowPointer handles continuous press-drag-release scrubbing starting
// on the in-place L2/L3 strip directly beneath the active L1 row.
func (sc *scrubber) onGridSubRowPointer(ev ui.PointerEvent, rowBounds, subBounds ui.Rect, rowCells []letterOption, parentPrefix string, idx appIndex, onChange func()) {
	if parentPrefix == "" {
		sc.handleGridRowPointer(ev, rowBounds, rowBounds, rowCells, "", 0, idx, onChange)
		return
	}
	anchor := rowBounds
	if anchor.W <= 0 {
		anchor = subBounds
	}
	sc.handleGridRowPointer(ev, anchor, subBounds, rowCells, parentPrefix, len(parentPrefix), idx, onChange)
}

func (sc *scrubber) handleGridRowPointer(ev ui.PointerEvent, rowAnchor, subAnchor ui.Rect, rowCells []letterOption, startParent string, startDepth int, idx appIndex, onChange func()) {
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button != 0 {
			return
		}
		sc.anchorLeft = rowAnchor.X
		sc.anchorTop = rowAnchor.Y
		sc.anchorWidth = rowAnchor.W
		sc.anchorHeight = rowAnchor.H
		sc.activeRowCells = rowCells
		sc.basePrefix = startParent
		sc.pressedPrefix = sc.committed.Peek()
		sc.moved = false
		sc.stageY = ev.Window.Y
		if startDepth == 0 {
			sc.stageY = sc.anchorTop
		}

		var letter string
		if startDepth == 0 {
			letter = pickOptionInRow(rowCells, ev.Window.X, sc.anchorLeft, sc.anchorWidth)
		} else {
			opts := idx.nextLetters(startParent)
			letter = pickOptionAtX(opts, ev.Window.X, subAnchor.X, subAnchor.W)
		}
		if letter == "" {
			return
		}
		next := sc.basePrefix + letter

		sc.hoverParent.Set("")
		sc.scrubDepth.Set(startDepth)
		sc.preview.Set(next)
		sc.scrubbing.Set(true)
		sc.updateGridBubble(ev.Window.X, ev.Window.Y)
		if next != sc.pressedPrefix && onChange != nil {
			onChange()
		}

	case ui.PointerMove:
		if !sc.scrubbing.Peek() {
			return
		}
		curPreview := sc.preview.Peek()
		depth := sc.scrubDepth.Peek()
		rowBottom := sc.anchorTop + sc.anchorHeight

		// Slide downward past the active row directly into its in-place L2 strip.
		if depth == 0 && ev.Window.Y >= rowBottom+2 {
			if children := idx.nextLetters(curPreview); len(children) > 0 {
				sc.basePrefix = curPreview
				depth = 1
				sc.scrubDepth.Set(depth)
				sc.stageY = ev.Window.Y
				sc.moved = true
			}
		} else if depth >= 1 && ev.Window.Y >= sc.stageY+advanceStepY {
			if children := idx.nextLetters(curPreview); len(children) > 0 {
				sc.basePrefix = curPreview
				depth++
				sc.scrubDepth.Set(depth)
				sc.stageY = ev.Window.Y
				sc.moved = true
			}
		}

		// Slide upward back into the parent row or previous level.
		if depth == 1 && ev.Window.Y < rowBottom-2 {
			sc.basePrefix = ""
			depth = 0
			sc.scrubDepth.Set(0)
			sc.stageY = sc.anchorTop
			sc.moved = true
		} else if depth > 1 && ev.Window.Y < sc.stageY-retreatHysteresisY {
			sc.basePrefix = sc.basePrefix[:len(sc.basePrefix)-1]
			depth--
			sc.scrubDepth.Set(depth)
			sc.stageY -= advanceStepY
			sc.moved = true
		}

		var letter string
		if depth == 0 {
			letter = pickOptionInRow(sc.activeRowCells, ev.Window.X, sc.anchorLeft, sc.anchorWidth)
		} else {
			opts := idx.nextLetters(sc.basePrefix)
			left := sc.anchorLeft
			width := sc.anchorWidth
			if subAnchor.W > 0 {
				left = subAnchor.X
				width = subAnchor.W
			}
			letter = pickOptionAtX(opts, ev.Window.X, left, width)
		}
		sc.updateGridBubble(ev.Window.X, ev.Window.Y)
		if letter == "" {
			return
		}
		next := sc.basePrefix + letter

		if next != curPreview {
			sc.moved = true
			sc.preview.Set(next)
			if onChange != nil {
				onChange()
			}
		}

	case ui.PointerRelease:
		if !sc.scrubbing.Peek() {
			return
		}
		final := sc.preview.Peek()
		sc.scrubbing.Set(false)
		sc.scrubDepth.Set(0)
		if !sc.moved && final == sc.pressedPrefix && len(sc.pressedPrefix) == 1 {
			sc.committed.Set("")
		} else {
			sc.committed.Set(final)
		}
		if onChange != nil {
			onChange()
		}

	case ui.PointerCancel:
		if !sc.scrubbing.Peek() {
			return
		}
		sc.scrubbing.Set(false)
		sc.scrubDepth.Set(0)
		sc.preview.Set(sc.committed.Peek())
	}
}

// onGridRowHover selects the hovered L1 letter immediately on PointerMove
// without clicking when hover-select mode is enabled.
func (sc *scrubber) onGridRowHover(ev ui.PointerEvent, rowBounds ui.Rect, rowCells []letterOption, onChange func()) {
	if ev.Kind != ui.PointerMove || sc.scrubbing.Peek() {
		return
	}
	letter := pickOptionInRow(rowCells, ev.Window.X, rowBounds.X, rowBounds.W)
	if letter == "" {
		return
	}
	sc.hoverParent.Set("")
	if sc.committed.Peek() != letter {
		sc.committed.Set(letter)
		if onChange != nil {
			onChange()
		}
	}
}

// onGridSubRowHover selects the hovered L2/L3 letter immediately on PointerMove
// while pinning parentPrefix so gliding horizontally stays on the same strip.
func (sc *scrubber) onGridSubRowHover(ev ui.PointerEvent, subBounds ui.Rect, parentPrefix string, idx appIndex, onChange func()) {
	if ev.Kind != ui.PointerMove || sc.scrubbing.Peek() || parentPrefix == "" {
		return
	}
	opts := idx.nextLetters(parentPrefix)
	letter := pickOptionAtX(opts, ev.Window.X, subBounds.X, subBounds.W)
	if letter == "" {
		return
	}
	next := parentPrefix + letter
	sc.hoverParent.Set(parentPrefix)
	if sc.committed.Peek() != next {
		sc.committed.Set(next)
		if onChange != nil {
			onChange()
		}
	}
}

// onPrimaryRailHover selects the hovered L1 letter on the vertical rail.
func (sc *scrubber) onPrimaryRailHover(ev ui.PointerEvent, bounds ui.Rect, onlyPopulated bool, idx appIndex, onChange func()) {
	if ev.Kind != ui.PointerMove || sc.scrubbing.Peek() {
		return
	}
	letter := pickOptionAtY(idx.primaryLetters(onlyPopulated), ev.Window.Y, bounds.Y, bounds.H)
	if letter == "" {
		return
	}
	sc.hoverParent.Set("")
	if sc.committed.Peek() != letter {
		sc.committed.Set(letter)
		if onChange != nil {
			onChange()
		}
	}
}

// onSecondaryRailHover selects the hovered L2/L3 letter on the secondary vertical rail.
func (sc *scrubber) onSecondaryRailHover(ev ui.PointerEvent, secBounds ui.Rect, parentPrefix string, idx appIndex, onChange func()) {
	if ev.Kind != ui.PointerMove || sc.scrubbing.Peek() || parentPrefix == "" {
		return
	}
	letter := pickOptionAtY(idx.nextLetters(parentPrefix), ev.Window.Y, secBounds.Y, secBounds.H)
	if letter == "" {
		return
	}
	next := parentPrefix + letter
	sc.hoverParent.Set(parentPrefix)
	if sc.committed.Peek() != next {
		sc.committed.Set(next)
		if onChange != nil {
			onChange()
		}
	}
}

func (sc *scrubber) updateBubble(winY float32, depth int, idx appIndex, prefix string) {
	// Place the floating bubble just to the right of the active rail area.
	hasSecondary := depth > 0 || len(idx.nextLetters(prefix)) > 0
	x := sc.anchorLeft + sc.anchorWidth + 12
	if hasSecondary {
		x += railGap + secondaryRailWidth
	}
	y := winY - 26
	minY := sc.anchorTop
	maxY := sc.anchorTop + sc.anchorHeight - 52
	if maxY < minY {
		maxY = minY
	}
	if y < minY {
		y = minY
	} else if y > maxY {
		y = maxY
	}
	sc.bubbleX.Set(x)
	sc.bubbleY.Set(y)
}

func (sc *scrubber) updateGridBubble(winX, winY float32) {
	// Place the floating HUD slightly right/above the pointer while keeping it inside the window.
	x := winX + 16
	if x > sc.anchorLeft+sc.anchorWidth-116 {
		x = winX - 124
	}
	if x < 8 {
		x = 8
	}
	y := winY - 56
	if y < 8 {
		y = winY + 18
	}
	sc.bubbleX.Set(x)
	sc.bubbleY.Set(y)
}

// onWheel handles wheel events hovering over the index rails or grid:
//   - Normal wheel: cycles candidate letters at the current level.
//   - Shift + wheel: steps into the next level (down/right) or back a level (up/left).
func (sc *scrubber) onWheel(ev ui.ScrollEvent, idx appIndex, onChange func()) bool {
	if ev.Momentum {
		return true
	}
	delta := ev.DY
	if ev.Mods&ui.Shift != 0 && delta == 0 {
		// macOS converts Shift+vertical scroll into horizontal DX.
		delta = ev.DX
	}
	if delta == 0 {
		return true
	}

	step := float32(1)
	if ev.Precise {
		step = preciseWheelStep
	}
	sc.wheelAccum += delta
	if sc.wheelAccum > -step && sc.wheelAccum < step {
		return true
	}
	dir := 1
	if sc.wheelAccum < 0 {
		dir = -1
	}
	sc.wheelAccum = 0

	var changed bool
	if ev.Mods&ui.Shift != 0 {
		if dir < 0 {
			changed = sc.backspace()
		} else {
			changed = sc.stepDeeper(idx)
		}
	} else {
		changed = sc.cycleCurrentLevel(idx, dir)
	}
	if changed && onChange != nil {
		onChange()
	}
	return true
}

// cycleCurrentLevel moves to the next/previous non-empty letter at the current
// prefix level.
func (sc *scrubber) cycleCurrentLevel(idx appIndex, dir int) bool {
	cur := sc.committed.Peek()
	var parent, currentChar string
	if cur != "" {
		parent = cur[:len(cur)-1]
		currentChar = cur[len(cur)-1:]
	}
	options := idx.nextLetters(parent)
	if len(options) == 0 {
		return false
	}
	pos := slices.IndexFunc(options, func(o letterOption) bool { return o.Letter == currentChar })
	if pos < 0 {
		if dir > 0 {
			pos = 0
		} else {
			pos = len(options) - 1
		}
	} else {
		pos += dir
		if pos < 0 {
			pos = 0
		} else if pos >= len(options) {
			pos = len(options) - 1
		}
	}
	next := parent + options[pos].Letter
	if next == cur {
		return false
	}
	sc.committed.Set(next)
	return true
}

// stepDeeper extends the current prefix by its first available child letter.
func (sc *scrubber) stepDeeper(idx appIndex) bool {
	cur := sc.committed.Peek()
	children := idx.nextLetters(cur)
	if len(children) == 0 {
		return false
	}
	sc.hoverParent.Set("")
	sc.committed.Set(cur + children[0].Letter)
	return true
}

// backspace removes the last character from the committed prefix.
func (sc *scrubber) backspace() bool {
	cur := sc.committed.Peek()
	if cur == "" {
		return false
	}
	sc.hoverParent.Set("")
	sc.committed.Set(cur[:len(cur)-1])
	return true
}

// typeChar appends an uppercase ASCII character if it matches at least one app.
func (sc *scrubber) typeChar(ch string, idx appIndex) bool {
	cur := sc.committed.Peek()
	next := cur + ch
	if idx.countForPrefix(next) > 0 {
		sc.hoverParent.Set("")
		sc.committed.Set(next)
		return true
	}
	return false
}

// setPrefix sets the committed prefix directly (e.g. clicking a breadcrumb).
func (sc *scrubber) setPrefix(prefix string) {
	sc.hoverParent.Set("")
	sc.scrubbing.Set(false)
	sc.scrubDepth.Set(0)
	sc.committed.Set(prefix)
}

// clear resets the prefix to empty (All A–Z).
func (sc *scrubber) clear() bool {
	if sc.committed.Peek() == "" && !sc.scrubbing.Peek() {
		return false
	}
	sc.hoverParent.Set("")
	sc.scrubbing.Set(false)
	sc.scrubDepth.Set(0)
	sc.committed.Set("")
	return true
}
