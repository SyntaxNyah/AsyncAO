package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"strings"
	"time"
)

// Input owns the per-frame input snapshot.
type Input struct {
	mouseX, mouseY int32
	downX, downY   int32 // left-press origin (logical px)
	clicked        bool  // left released this frame
	// pressFresh: a press no finished draw pass has seen and nothing has clicked on yet; capture: the widget holding the
	// pointer.
	pressFresh  bool
	drawnPass   uint64
	settledPass uint64
	capture     WidgetID
	dblClick    bool      // a double-click landed this frame (doubleClickWindow)
	tripleClick bool      // a third click in the same spot/window (cycles 1→2→3→1)
	clickStreak int       // consecutive same-spot clicks (double/triple detection)
	lastClickAt time.Time // double-click detection state (persists across frames)
	lastClickX  int32
	lastClickY  int32
	ctrlHeld    bool // live modifier state (Ctrl+wheel font sizing)
	shiftHeld   bool // live modifier state (shift-extend text selection)
	// altHeld is the live Alt state, used by the bare-key binds (bareBindChord). Read with !ctrlHeld, because AltGr on
	// Windows reports as Ctrl+Alt and produces text: a bare test would eat every accented character on a European
	// layout.
	altHeld       bool
	rightClicked  bool
	wheelX        int32
	wheelY        int32
	wheelExactX   float32
	wheelExactY   float32
	wheelPrecise  bool
	typed         string
	backspace     bool
	enter         bool
	tabPressed    bool
	escPressed    bool
	fullscreenReq bool        // F11: toggle fullscreen this frame (consumed in app.Frame)
	keyPressed    sdl.Keycode // plain (non-ctrl) keydown this frame (0 = none)
	pasted        string      // Ctrl+V clipboard text (flattened to one line)
	pastedRaw     string      // Ctrl+V clipboard text, newlines preserved (Fields.TextArea only)
	copyReq       bool        // Ctrl+C: focused field copies its selection (else value)
	cutReq        bool        // Ctrl+X: focused field cuts its selection (else clears)
	selectAll     bool        // Ctrl+A armed: the focused field converts it to a real all-selection
	undoReq       bool        // Ctrl+Z routed to the focused field (App consumes the chord pre-screen)
	redoReq       bool        // Ctrl+Y / Ctrl+Shift+Z, same routing
	wordBack      bool        // Ctrl+Backspace in a focused field: delete the preceding word (event flag; gated on wordDeleteOn at consumption)
	// Word editing chords, captured only for a focused field. wordFwdDel is Ctrl+Delete, under the WordDelete pref;
	// wordLeft/wordRight are Ctrl+Left/Right jumps, ungated, and Shift extends through c.Input.shiftHeld.
	wordFwdDel bool
	wordLeft   bool
	wordRight  bool
	// wheelTaken marks the wheel consumed by a hovered widget, so page-level scrolls don't double-act.
	wheelTaken   bool
	mouseDown    bool        // left button currently held (event-tracked)
	middleHeld   bool        // middle (wheel) button held — fast log zoom modifier (event-tracked)
	dropped      string      // SDL_DROPFILE path this frame ("" = none)
	chord        keySnapshot // dispatchable chord, with its event-time modifiers
	captureChord keySnapshot // every valid keydown, for the one KeyCapture owner
	keyNames     [inputKeyNameCap]inputKeyName
	keyNameN     int
	pointerAway  bool
	tipText      string // hover hint to paint at end-of-frame ("" = none)
	tabShift     bool   // shift held at the Tab press → cycle backwards
	draw         *Draw
	dropdowns    *Dropdowns
	focus        *Focus
	layers       *Layers
	scale        *Scale
	window       *Window
	frame        *Frame
}

func newInput(dr *Draw, fc *Focus, sc *Scale) *Input {
	return &Input{draw: dr, focus: fc, scale: sc}
}

func (in *Input) clearPress() {
	in.clicked = false
	in.dblClick = false
	in.tripleClick = false
	in.rightClicked = false
	in.wheelX = 0
	in.wheelY = 0
	in.wheelExactX = 0
	in.wheelExactY = 0
	in.wheelPrecise = false
	in.wheelTaken = false
	in.typed = ""
	in.backspace = false
	in.wordBack = false
	in.wordFwdDel, in.wordLeft, in.wordRight = false, false, false
}

func (in *Input) clearKeys() {
	in.enter = false
	in.tabPressed = false
	in.escPressed = false
	in.fullscreenReq = false
	in.keyPressed = 0
	in.pasted = ""
	in.pastedRaw = ""
	in.copyReq = false
	in.cutReq = false
	in.undoReq = false
	in.redoReq = false
	in.dropped = ""
	in.chord = keySnapshot{}
	in.captureChord = keySnapshot{}
	in.tipText = ""
}

func (in *Input) sample() {
	x, y, _ := sdl.GetMouseState()
	in.setMouse(x, y)
	in.notePointerWindow()
	mods := sdl.GetModState()
	in.ctrlHeld = mods&sdl.KMOD_CTRL != 0
	in.shiftHeld = mods&sdl.KMOD_SHIFT != 0
	in.altHeld = mods&sdl.KMOD_ALT != 0
}

func (in *Input) beginDraw(pass uint64) { in.drawnPass = pass }

func (in *Input) clearSelectAll() {
	in.selectAll = false
	in.takeCode(sdl.K_a, true)
}
func (in *Input) clearUndoRedo() {
	in.undoReq, in.redoReq = false, false
	in.takeCode(sdl.K_z, true)
	in.takeCode(sdl.K_y, true)
}
func (in *Input) setTipText(text string) { in.tipText = text }
func (in *Input) tipTextValue() string   { return in.tipText }

// keyHeld reports whether key is physically down via SDL's live keyboard state, correct even after a missed KEYUP.
func (in *Input) keyHeld(key sdl.Keycode) bool {
	if key == sdl.K_UNKNOWN {
		return false
	}
	sc := sdl.GetScancodeFromKey(key)
	state := sdl.GetKeyboardState()
	return int(sc) < len(state) && state[sc] != 0
}

// doubleClickWindow/Slop: a second left release within the window and within a few logical px of the first.
const doubleClickWindow = 400 * time.Millisecond

const doubleClickSlop = 6

// clickStreakMax is the longest click streak: single, double, triple, then back to single.
const clickStreakMax = 3

// Input.HandleEvent feeds one SDL event into the frame's input snapshot.
func (in *Input) HandleEvent(ev sdl.Event) {
	switch e := ev.(type) {
	case *sdl.MouseMotionEvent:
		in.setMouse(e.X, e.Y)
	case *sdl.MouseButtonEvent:
		in.setMouse(e.X, e.Y)
		switch e.Type {
		case sdl.MOUSEBUTTONDOWN:
			switch e.Button {
			case sdl.BUTTON_LEFT:
				in.mouseDown = true
				in.downX, in.downY = in.mouseX, in.mouseY
				in.notePress()
			case sdl.BUTTON_MIDDLE:
				in.middleHeld = true // held = fast log-zoom modifier
			}
		case sdl.MOUSEBUTTONUP:
			switch e.Button {
			case sdl.BUTTON_LEFT:
				// A release without a press is not a click. A press and release in one frame still count.
				in.clicked = in.mouseDown || in.pressFresh
				in.mouseDown = false
				if !in.clicked {
					break
				}
				now := time.Now()
				dx, dy := in.mouseX-in.lastClickX, in.mouseY-in.lastClickY
				if dx < 0 {
					dx = -dx
				}
				if dy < 0 {
					dy = -dy
				}
				// Same-spot clicks in the window cycle 1→2→3→1: fields use double for word-select, triple for all.
				if now.Sub(in.lastClickAt) < doubleClickWindow && dx < doubleClickSlop && dy < doubleClickSlop {
					in.clickStreak = in.clickStreak%clickStreakMax + 1
				} else {
					in.clickStreak = 1
				}
				in.dblClick = in.clickStreak == 2
				in.tripleClick = in.clickStreak == clickStreakMax
				in.lastClickAt, in.lastClickX, in.lastClickY = now, in.mouseX, in.mouseY
			case sdl.BUTTON_RIGHT:
				in.rightClicked = true
			case sdl.BUTTON_MIDDLE:
				in.middleHeld = false
			}
		}
	case *sdl.MouseWheelEvent:
		hasPrecise := e.PreciseX != 0 || e.PreciseY != 0
		precise := hasPrecise && (e.PreciseX != float32(e.X) || e.PreciseY != float32(e.Y))
		if precise {
			in.wheelExactX += e.PreciseX
			in.wheelExactY += e.PreciseY
			in.wheelPrecise = true
		} else {
			in.wheelX += e.X
			in.wheelY += e.Y
		}
	case *sdl.TextInputEvent:
		in.typed += e.Text
	case *sdl.KeyboardEvent:
		// A key event carries the modifiers held at that moment, so a chord pressed and released within one frame
		// reads its own modifiers rather than Frame.Begin's snapshot.
		in.ctrlHeld = e.Keysym.Mod&sdl.KMOD_CTRL != 0
		in.shiftHeld = e.Keysym.Mod&sdl.KMOD_SHIFT != 0
		in.altHeld = e.Keysym.Mod&sdl.KMOD_ALT != 0
		if e.Type != sdl.KEYDOWN {
			return
		}
		in.captureChord = in.makeKeySnapshot(e.Keysym.Sym, e.Keysym.Mod)
		if e.Keysym.Mod&sdl.KMOD_CTRL != 0 {
			// SDL filters control chords out of TEXTINPUT, so no double insert. Input.HandleEvent runs on the render thread.
			switch e.Keysym.Sym {
			case sdl.K_v:
				// Only into a focused field; otherwise fall through, so a hotkey bound to "v" still works.
				if in.focus.focusID != NoWidget {
					if text, err := sdl.GetClipboardText(); err == nil && text != "" {
						in.pasted += flattenClipboard(text)
						in.pastedRaw += text
					}
				} else {
					in.setChord()
				}
			case sdl.K_c:
				// Keep the field's copy request, but leave the chord available when no field owns it.
				in.copyReq = true
				if in.focus.focusID == NoWidget {
					in.setChord()
				}
			case sdl.K_x:
				// Only in a focused field; otherwise fall through, so a hotkey bound to "x" still works.
				if in.focus.focusID != NoWidget {
					in.cutReq = true
				} else {
					in.setChord()
				}
			case sdl.K_a:
				// The focused field converts this into a real whole-value selection; select-all outranks the Ctrl+A
				// hotkey. Without a field, arm the pending selection and leave the chord available for rebinding.
				in.selectAll = true
				if in.focus.focusID == NoWidget {
					in.setChord()
				}
			case sdl.K_BACKSPACE:
				// Focused only, so an unfocused Ctrl+Backspace reaches the hotkeys. The WordDelete pref is checked in
				// textField, so with it off this is a consumed no-op that never leaks to a hotkey mid-typing.
				if in.focus.focusID != NoWidget {
					in.wordBack = true
				} else {
					in.setChord()
				}
			case sdl.K_DELETE:
				// Ctrl+Delete: the same focused-only capture and consumed no-op as Ctrl+Backspace.
				if in.focus.focusID != NoWidget {
					in.wordFwdDel = true
				} else {
					in.setChord()
				}
			case sdl.K_LEFT, sdl.K_RIGHT:
				// Word caret jump; Shift makes it a selection through textField's extend path. Navigation, so not under
				// WordDelete.
				if in.focus.focusID != NoWidget {
					if e.Keysym.Sym == sdl.K_LEFT {
						in.wordLeft = true
					} else {
						in.wordRight = true
					}
				} else {
					in.setChord()
				}
			default:
				// Everything else goes to the configurable Ctrl-chord hotkeys.
				in.setChord()
			}
			return
		}
		switch e.Keysym.Sym {
		case sdl.K_BACKSPACE:
			in.backspace = true
		case sdl.K_RETURN, sdl.K_KP_ENTER:
			in.enter = true
		case sdl.K_TAB:
			in.tabPressed = true
			in.tabShift = e.Keysym.Mod&sdl.KMOD_SHIFT != 0
		case sdl.K_ESCAPE:
			in.escPressed = true
		case sdl.K_F11:
			in.fullscreenReq = true // toggle fullscreen — the keyboard escape from a too-big window
		default:
			// Plain keys feed the character keybinds; consumers check focus before acting.
			in.setKey(e.Keysym.Sym)
		}
	case *sdl.DropEvent:
		if e.Type == sdl.DROPFILE {
			in.dropped = e.File // consumed by the visible screen this frame
		}
	}
}

// flattenClipboard makes pasted text safe for the kit's single-line fields.
func flattenClipboard(s string) string {
	return strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ", "\t", " ").Replace(s)
}

// toLogical converts window pixels to logical coordinates by dividing by the global scale.
func (in *Input) setMouse(x, y int32) {
	in.mouseX, in.mouseY = in.scale.toLogical(x)+in.window.originX, in.scale.toLogical(y)+in.window.originY
}

// Input.Hovering reports whether the mouse is inside r and nothing blocks it there.
func (in *Input) Hovering(r sdl.Rect) bool { return in.hitAt(in.mouseX, in.mouseY, r) }

// SuspendedInput is a frame's input set aside by Input.Suspend while a view-only pass draws.
type SuspendedInput struct {
	mouseX, mouseY, downX, downY, wheelX, wheelY int32
	wheelExactX, wheelExactY                     float32
	wheelPrecise                                 bool
	clicked, dblClick, tripleClick               bool
	rightClicked                                 bool
	mouseDown, middleHeld                        bool
	backspace, enter, tabPressed, escPressed     bool
	keyPressed                                   sdl.Keycode
	chord, captureChord                          keySnapshot
	typed, pasted, pastedRaw, dropped            string
	pressFresh                                   bool
	capture                                      WidgetID
	copyReq, cutReq, selectAll, wheelTaken       bool
	undoReq, redoReq                             bool
	wordBack                                     bool
	// tipText and fieldCount are the tooltip and the Tab order's length before the pass.
	tipText    string
	fieldCount int
}

// parkedPointer is off every window, so no hover or hit test passes while input is suspended.
const parkedPointer = -30000

// Suspend sets the frame's input aside and leaves c with none and the pointer parked off-screen, for a pass that
// only draws. The tooltip anchor needs no save: with the pointer parked only Tooltip's hover check writes it.
func (in *Input) Suspend() SuspendedInput {
	saved := SuspendedInput{
		mouseX: in.mouseX, mouseY: in.mouseY, downX: in.downX, downY: in.downY, wheelX: in.wheelX, wheelY: in.wheelY,
		wheelExactX: in.wheelExactX, wheelExactY: in.wheelExactY, wheelPrecise: in.wheelPrecise,
		clicked: in.clicked, dblClick: in.dblClick, tripleClick: in.tripleClick, rightClicked: in.rightClicked,
		mouseDown: in.mouseDown, middleHeld: in.middleHeld,
		backspace: in.backspace, enter: in.enter, tabPressed: in.tabPressed, escPressed: in.escPressed,
		keyPressed: in.keyPressed,
		chord:      in.chord, captureChord: in.captureChord,
		typed: in.typed, pasted: in.pasted, pastedRaw: in.pastedRaw, dropped: in.dropped,
		pressFresh: in.pressFresh, capture: in.capture,
		copyReq: in.copyReq, cutReq: in.cutReq, selectAll: in.selectAll, wheelTaken: in.wheelTaken,
		undoReq: in.undoReq, redoReq: in.redoReq,
		wordBack: in.wordBack,
		tipText:  in.tipText, fieldCount: len(in.focus.fieldSeq),
	}
	in.mouseX, in.mouseY = parkedPointer, parkedPointer
	in.downX, in.downY, in.wheelX, in.wheelY = parkedPointer, parkedPointer, 0, 0
	in.wheelExactX, in.wheelExactY, in.wheelPrecise = 0, 0, false
	in.clicked, in.dblClick, in.tripleClick, in.rightClicked = false, false, false, false
	in.mouseDown, in.middleHeld = false, false
	in.backspace, in.enter, in.tabPressed, in.escPressed = false, false, false, false
	in.keyPressed = 0
	in.chord, in.captureChord = keySnapshot{}, keySnapshot{}
	in.typed, in.pasted, in.pastedRaw, in.dropped = "", "", "", ""
	in.pressFresh, in.capture = false, pressOnNothing
	in.copyReq, in.cutReq, in.selectAll, in.wheelTaken = false, false, false, false
	in.undoReq, in.redoReq = false, false
	in.wordBack = false
	return saved
}

// Resume puts back what Input.Suspend set aside and drops the fields the pass added to the Tab order.
func (in *Input) Resume(saved SuspendedInput) {
	in.mouseX, in.mouseY, in.downX, in.downY, in.wheelX, in.wheelY = saved.mouseX, saved.mouseY, saved.downX, saved.downY, saved.wheelX, saved.wheelY
	in.wheelExactX, in.wheelExactY, in.wheelPrecise = saved.wheelExactX, saved.wheelExactY, saved.wheelPrecise
	in.clicked, in.dblClick, in.tripleClick, in.rightClicked = saved.clicked, saved.dblClick, saved.tripleClick, saved.rightClicked
	in.mouseDown, in.middleHeld = saved.mouseDown, saved.middleHeld
	in.backspace, in.enter, in.tabPressed, in.escPressed = saved.backspace, saved.enter, saved.tabPressed, saved.escPressed
	in.keyPressed = saved.keyPressed
	in.chord, in.captureChord = saved.chord, saved.captureChord
	in.typed, in.pasted, in.pastedRaw, in.dropped = saved.typed, saved.pasted, saved.pastedRaw, saved.dropped
	in.pressFresh, in.capture = saved.pressFresh, saved.capture
	in.copyReq, in.cutReq, in.selectAll, in.wheelTaken = saved.copyReq, saved.cutReq, saved.selectAll, saved.wheelTaken
	in.undoReq, in.redoReq = saved.undoReq, saved.redoReq
	in.wordBack = saved.wordBack
	in.tipText = saved.tipText
	in.focus.truncateFields(saved.fieldCount)
}

// wheelDelta is a wheel gesture in logical pixels. precise reports a fractional touchpad delta, which must not be eased.
type wheelDelta struct {
	x, y    float32
	precise bool
}

// takeWheel returns this frame's ticks and marks them used when hit and no widget used them yet, else 0.
func (in *Input) takeWheel(hit bool) int32 {
	if in.wheelTaken || in.wheelY == 0 && !in.wheelPrecise || !hit || in.layers.pointerBelowModal() {
		return 0
	}
	in.wheelTaken = true
	if in.wheelPrecise {
		return int32(in.wheelExactY)
	}
	return in.wheelY
}

// takeWheelDelta returns the unconsumed wheel gesture over r in logical pixels.
func (in *Input) takeWheelDelta(r sdl.Rect) (wheelDelta, bool) {
	if in.wheelTaken || !in.Hovering(r) || in.layers.pointerBelowModal() {
		return wheelDelta{}, false
	}
	if in.wheelX == 0 && in.wheelY == 0 && !in.wheelPrecise {
		return wheelDelta{}, false
	}
	in.wheelTaken = true
	return wheelDelta{
		x:       (float32(in.wheelX) + in.wheelExactX) * ScrollStepPx,
		y:       (float32(in.wheelY) + in.wheelExactY) * ScrollStepPx,
		precise: in.wheelPrecise,
	}, true
}

// Input.WheelIn returns this frame's wheel ticks when the cursor is inside r and no earlier widget consumed them, else 0.
// A hit marks the wheel taken, so stacked surfaces never both scroll.
func (in *Input) WheelIn(r sdl.Rect) int32 { return in.takeWheel(in.Hovering(r)) }

// Input.PressInWindow is where the button went down, measured from the window's corner.
func (in *Input) PressInWindow() (x, y int32) {
	x, y = in.PressPos()
	return x - in.window.originX, y - in.window.originY
}

// Mouse is this frame's pointer position in the logical coordinates every hit test uses.
func (in *Input) Mouse() (x, y int32) {
	if in.layers.pointerBelowModal() {
		return -1, -1
	}
	return in.mouseX, in.mouseY
}

// Drag returns the pointer position and its movement from the press origin while id holds capture. It deliberately
// reads the raw pointer: a drag keeps its capture when another layer covers the cursor.
func (in *Input) Drag(id WidgetID) (x, y, dx, dy int32, ok bool) {
	if id == NoWidget || id == pressOnNothing || in.capture != id {
		return 0, 0, 0, 0, false
	}
	return in.mouseX, in.mouseY, in.mouseX - in.downX, in.mouseY - in.downY, true
}

// Input.TakeClick uses up this frame's left click, so the widgets drawn after see none.
func (in *Input) TakeClick() { in.clicked = false }

// Input.RightClicked reports a right click released this frame that nothing has taken yet.
func (in *Input) RightClicked() bool { return in.rightClicked && !in.layers.pointerBelowModal() }

// Input.TakeRightClick uses up this frame's right click.
func (in *Input) TakeRightClick() { in.rightClicked = false }

// Input.DoubleClicked reports that this frame's click was the second in one place.
func (in *Input) DoubleClicked() bool { return in.dblClick && !in.layers.pointerBelowModal() }

// Input.TakeDoubleClick uses up this frame's double click.
func (in *Input) TakeDoubleClick() { in.dblClick = false }

// Input.TripleClicked reports that this frame's click was the third in one place.
func (in *Input) TripleClicked() bool { return in.tripleClick && !in.layers.pointerBelowModal() }

// Input.TakeTripleClick uses up this frame's triple click.
func (in *Input) TakeTripleClick() { in.tripleClick = false }

// Input.ClickCount is how many clicks in one place this one ends: 1, 2 or 3, then 1 again.
func (in *Input) ClickCount() int { return in.clickStreak }

// Input.MouseDown reports the left button held.
func (in *Input) MouseDown() bool { return in.mouseDown && !in.layers.pointerBelowModal() }

// Pressed reports a left press no widget has had a frame to take and no click has used; a press and release within one
// frame count.
func (in *Input) Pressed() bool { return in.pressFresh && !in.layers.pointerBelowModal() }

// Input.MiddleHeld reports the middle button held.
func (in *Input) MiddleHeld() bool { return in.middleHeld && !in.layers.pointerBelowModal() }

// Input.PressPos is where the left button last went down.
func (in *Input) PressPos() (x, y int32) {
	if in.layers.pointerBelowModal() {
		return -1, -1
	}
	return in.downX, in.downY
}

// Input.PressIn reports that the left button last went down inside r.
func (in *Input) PressIn(r sdl.Rect) bool {
	return !in.layers.pointerBelowModal() && PointIn(in.downX, in.downY, r)
}

// Input.ForgetPress drops where the button went down, so letting go counts as no click on anything.
func (in *Input) ForgetPress() { in.downX, in.downY = -1, -1 }

// Key is this frame's plain key press, 0 for none or once taken; chords arrive on Input.Chord instead.
func (in *Input) Key() sdl.Keycode { return in.keyPressed }

// Input.TakeKey uses up this frame's key press.
func (in *Input) TakeKey() {
	code := in.keyPressed
	in.keyPressed = 0
	if code != sdl.K_UNKNOWN {
		in.takeCode(code, false)
	}
}

// Esc reports Escape pressed this frame and not yet taken.
func (in *Input) Esc() bool { return in.escPressed }

// Input.TakeEsc uses up this frame's Escape.
func (in *Input) TakeEsc() {
	in.escPressed = false
	in.takeCode(sdl.K_ESCAPE, false)
}

// Enter reports Enter pressed this frame and not yet taken.
func (in *Input) Enter() bool { return in.enter }

// Input.TakeEnter uses up this frame's Enter.
func (in *Input) TakeEnter() {
	in.enter = false
	in.takeCode(sdl.K_RETURN, false)
	in.takeCode(sdl.K_KP_ENTER, false)
}

// Tab reports Tab pressed this frame, and whether Shift made it go back.
func (in *Input) Tab() (pressed, back bool) { return in.tabPressed, in.tabShift }

// Input.TakeTab uses up this frame's Tab, so focus stays where it is.
func (in *Input) TakeTab() {
	in.tabPressed = false
	in.takeCode(sdl.K_TAB, false)
}

// Input.CopyRequested reports Ctrl+C this frame that no field took.
func (in *Input) CopyRequested() bool { return in.copyReq }

// Input.TakeCopy uses up this frame's Ctrl+C.
func (in *Input) TakeCopy() {
	in.copyReq = false
	in.takeCode(sdl.K_c, true)
}

// Typed is the text typed this frame that no field has taken.
func (in *Input) Typed() string { return in.typed }

// Input.TakeTyped uses up this frame's typed text.
func (in *Input) TakeTyped() { in.typed = "" }

// Dropped is the path of a file dropped on the window this frame, "" for none.
func (in *Input) Dropped() string { return in.dropped }

// Input.TakeDrop uses up this frame's dropped file.
func (in *Input) TakeDrop() { in.dropped = "" }

// Ctrl reports a Ctrl key held.
func (in *Input) Ctrl() bool { return in.ctrlHeld }

// Shift reports a Shift key held.
func (in *Input) Shift() bool { return in.shiftHeld }

// Alt reports an Alt key held.
func (in *Input) Alt() bool { return in.altHeld }

// Input.RouteUndoChords turns this frame's Ctrl+Z, Ctrl+Shift+Z and Ctrl+Y into undo or redo for the focused field, so no
// later chord handler sees them; without a focused field they stay on Input.Chord.
func (in *Input) RouteUndoChords() {
	if in.focus.focusID == NoWidget || !in.chord.valid || !in.chord.chord.Ctrl {
		return
	}
	switch {
	case strings.EqualFold(in.chord.chord.Key, "z"):
		shift := in.shiftHeld
		in.consumeSnapshot(in.chord)
		in.undoReq, in.redoReq = !shift, shift
	case strings.EqualFold(in.chord.chord.Key, "y"):
		in.consumeSnapshot(in.chord)
		in.redoReq = true
	}
}

// notePointerWindow moves the pointer out of a Ctx whose window it is not over. A drag that left the window goes on.
func (in *Input) notePointerWindow() {
	away := in.window.winID != 0 && !in.mouseDown && sdl.GetMouseFocusID() != in.window.winID
	if away {
		in.mouseX, in.mouseY = -1, -1
	} else if in.pointerAway {
		in.window.resetCursorShown() // the other window may have set another
	}
	in.pointerAway = away
}
