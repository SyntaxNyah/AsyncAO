package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// Scope identifies the courtroom tab a layer belongs to. The zero value is global.
type Scope struct{ state *scopeState }

type scopeState struct{ _ byte }

// GlobalScope is the zero Scope shared by app-wide surfaces; it is never mutated.
var GlobalScope Scope

// NewScope returns a distinct scope for one courtroom tab.
func NewScope() Scope { return Scope{state: &scopeState{}} }

type layerKey struct {
	scope Scope
	id    WidgetID
}

// Layers owns retained pointer-input layers and their close options.
type Layers struct {
	entries       [layerCap]layerEntry
	stack         [layerCap]layerKey
	stackN        int
	stackOverflow int
	nextOrder     uint64
	live          [LayerLiveScopeCap]Scope
	liveSet       bool
	windowRect    sdl.Rect
	frame         *Frame
	input         *Input
	focus         *Focus
	ren           *sdl.Renderer
	scale         *Scale
}

func newLayers(in *Input, ren *sdl.Renderer, sc *Scale) *Layers {
	return &Layers{input: in, ren: ren, scale: sc}
}

func (ly *Layers) finish() { ly.stackN = 0; ly.stackOverflow = 0 }

// Layer is a pointer-input layer above the implicit base screen.
type Layer uint8

const (
	layerBase Layer = iota
	LayerFloating
	LayerModal
	LayerPopover
)

// layerCap bounds open layers and the retained rectangles of closed floating windows.
const layerCap = 64

// LayerLiveScopeCap holds the active courtroom tab and the pinned split tab.
const LayerLiveScopeCap = 2

// CloseOpts says which input actions close a layer.
type CloseOpts struct {
	Escape       bool
	OutsidePress bool
}

// CloseReason is the option that closed a layer.
type CloseReason uint8

const (
	CloseEscape CloseReason = iota + 1
	CloseOutsidePress
)

type layerEntry struct {
	kind         Layer
	key          layerKey
	rect         sdl.Rect
	opts         CloseOpts
	order        uint64
	open         bool
	begun        bool
	dropdown     bool
	closedReason CloseReason
	closePending bool
}

// SetLive sets the tab scopes that participate in input, alongside GlobalScope.
func (ly *Layers) SetLive(scopes [LayerLiveScopeCap]Scope) {
	old, oldSet := ly.live, ly.liveSet
	ly.live, ly.liveSet = scopes, true
	if ly.focus == nil {
		return
	}
	for i := range ly.entries {
		e := &ly.entries[i]
		if !e.open || e.kind != LayerModal {
			continue
		}
		was, now := !oldSet || liveScope(old, e.key.scope), liveScope(ly.live, e.key.scope)
		if was && !now {
			ly.focus.closeScope(e.key)
		} else if !was && now {
			ly.focus.openScope(e.key)
		}
	}
}

func liveScope(scopes [LayerLiveScopeCap]Scope, want Scope) bool {
	if want == GlobalScope {
		return true
	}
	return scopes[0] == want || scopes[1] == want
}

func (ly *Layers) isLive(scope Scope) bool {
	return !ly.liveSet || liveScope(ly.live, scope) // headless users are live until their first frame sets scopes
}

// Open opens id in GlobalScope, or leaves an already-open id unchanged.
func (ly *Layers) Open(id WidgetID, kind Layer, opts CloseOpts) {
	ly.OpenIn(GlobalScope, id, kind, opts)
}

// OpenIn opens id in scope, or leaves an already-open id unchanged.
func (ly *Layers) OpenIn(scope Scope, id WidgetID, kind Layer, opts CloseOpts) {
	if id == NoWidget {
		return
	}
	key := layerKey{scope: scope, id: id}
	e := ly.find(key)
	if e != nil && e.open {
		return
	}
	if e == nil {
		e = ly.freeEntry()
		if e == nil {
			return
		}
	}
	e.kind, e.key, e.opts = kind, key, opts
	e.dropdown = false
	e.order = ly.takeOrder()
	e.open = true
	e.begun = false
	e.closePending = false
	e.closedReason = 0
	if kind == LayerModal && ly.windowRect.W > 0 && ly.windowRect.H > 0 {
		e.rect = ly.windowRect
	}
	if kind == LayerModal && ly.focus != nil && ly.isLive(scope) {
		ly.focus.openScope(key)
	}
}

// Close closes id in GlobalScope without reporting a close reason.
func (ly *Layers) Close(id WidgetID) { ly.CloseIn(GlobalScope, id) }

// CloseIn closes id in scope without reporting a close reason.
func (ly *Layers) CloseIn(scope Scope, id WidgetID) {
	e := ly.find(layerKey{scope: scope, id: id})
	if e == nil || !e.open {
		return
	}
	key, kind, live := e.key, e.kind, ly.isLive(e.key.scope)
	e.open = false
	e.closePending = false
	e.closedReason = 0
	if kind == LayerModal && live && ly.focus != nil {
		ly.focus.closeScope(key)
	}
}

// CloseScope closes and forgets every layer in scope when its tab closes.
func (ly *Layers) CloseScope(scope Scope) {
	if scope == GlobalScope {
		return
	}
	for i := range ly.entries {
		e := &ly.entries[i]
		if e.key.scope != scope {
			continue
		}
		if e.open && e.kind == LayerModal && ly.isLive(scope) && ly.focus != nil {
			ly.focus.closeScope(e.key)
		}
		*e = layerEntry{}
	}
}

// IsOpen reports whether id is open in GlobalScope, including while its scope is not live.
func (ly *Layers) IsOpen(id WidgetID) bool { return ly.IsOpenIn(GlobalScope, id) }

// IsOpenIn reports whether id is open in scope, including while scope is not live.
func (ly *Layers) IsOpenIn(scope Scope, id WidgetID) bool {
	e := ly.find(layerKey{scope: scope, id: id})
	return e != nil && e.open
}

// OpenDropdown opens a dropdown list as a popover and marks its identity for Dropdowns.Open.
func (ly *Layers) OpenDropdown(id WidgetID, opts CloseOpts) {
	ly.Open(id, LayerPopover, opts)
	if e := ly.find(layerKey{scope: GlobalScope, id: id}); e != nil {
		e.dropdown = true
	}
}

// DropdownOpenID returns the top live open dropdown and its scope.
func (ly *Layers) DropdownOpenID() (WidgetID, Scope, bool) {
	var top *layerEntry
	for i := range ly.entries {
		e := &ly.entries[i]
		if e.open && e.dropdown && ly.isLive(e.key.scope) && (top == nil || higherLayer(e, top)) {
			top = e
		}
	}
	if top == nil {
		return NoWidget, GlobalScope, false
	}
	return top.key.id, top.key.scope, true
}

// TakeClosed returns the option that closed id in GlobalScope once.
func (ly *Layers) TakeClosed(id WidgetID) (CloseReason, bool) {
	return ly.TakeClosedIn(GlobalScope, id)
}

// TakeClosedIn returns the option that closed id in scope once.
func (ly *Layers) TakeClosedIn(scope Scope, id WidgetID) (CloseReason, bool) {
	e := ly.find(layerKey{scope: scope, id: id})
	if e == nil || !e.closePending {
		return 0, false
	}
	reason := e.closedReason
	e.closePending = false
	e.closedReason = 0
	return reason, true
}

// Raise moves id in GlobalScope above other live layers of its kind.
func (ly *Layers) Raise(id WidgetID) { ly.RaiseIn(GlobalScope, id) }

// RaiseIn moves id in scope above other live layers of its kind.
func (ly *Layers) RaiseIn(scope Scope, id WidgetID) {
	if e := ly.find(layerKey{scope: scope, id: id}); e != nil && e.open && ly.isLive(scope) {
		e.order = ly.takeOrder()
	}
}

// Begin scopes the widgets that follow to a live id in GlobalScope and updates its rectangle.
func (ly *Layers) Begin(id WidgetID, r sdl.Rect) bool { return ly.BeginIn(GlobalScope, id, r) }

// BeginIn scopes the widgets that follow to a live id in scope and updates its rectangle.
func (ly *Layers) BeginIn(scope Scope, id WidgetID, r sdl.Rect) bool {
	key := layerKey{scope: scope, id: id}
	e := ly.find(key)
	if e == nil || !e.open || !ly.isLive(scope) {
		return false
	}
	if ly.stackOverflow > 0 {
		ly.stackOverflow++
		return true
	}
	if ly.stackN >= layerCap {
		ly.stackOverflow = 1
		return true
	}
	if e.kind == LayerModal && ly.ren == nil && ly.windowRect.W == 0 && ly.windowRect.H == 0 {
		ly.windowRect = r
	}
	e.rect = r
	e.begun = true
	ly.stack[ly.stackN] = key
	ly.stackN++
	return true
}

// End leaves the layer scope started by Begin or BeginIn.
func (ly *Layers) End() {
	if ly.stackOverflow > 0 {
		ly.stackOverflow--
		return
	}
	if ly.stackN > 0 {
		ly.stackN--
	}
}

// HandleInput applies retained-layer close options after key captures and before screen input.
func (ly *Layers) HandleInput() {
	if ly.input.escPressed {
		if e := ly.topWithEscape(); e != nil {
			ly.closeByOption(e, CloseEscape)
			ly.input.TakeEsc()
			return
		}
	}
	ly.handleOutsidePress()
}

// handleOutsidePress applies outside-close after input and again after drawing published rects.
func (ly *Layers) handleOutsidePress() {
	if !ly.input.pressFresh {
		return
	}
	e := ly.topWithOutsidePress()
	if e == nil || PointIn(ly.input.downX, ly.input.downY, e.rect) {
		return
	}
	ly.closeByOption(e, CloseOutsidePress)
	if ly.input.capture == NoWidget {
		ly.input.capture = pressOnNothing
	}
	ly.input.pressFresh = false
	ly.input.clicked = false
}

func (ly *Layers) closeByOption(e *layerEntry, reason CloseReason) {
	key, kind := e.key, e.kind
	e.open = false
	e.closedReason = reason
	e.closePending = true
	if kind == LayerModal && ly.focus != nil {
		ly.focus.closeScope(key)
	}
}

func (ly *Layers) find(key layerKey) *layerEntry {
	for i := range ly.entries {
		if ly.entries[i].key == key {
			return &ly.entries[i]
		}
	}
	return nil
}

func (ly *Layers) freeEntry() *layerEntry {
	for i := range ly.entries {
		e := &ly.entries[i]
		if e.key.id == NoWidget || (!e.open && !e.closePending) {
			return e
		}
	}
	return nil
}

func (ly *Layers) takeOrder() uint64 {
	ly.nextOrder++
	return ly.nextOrder
}

func higherLayer(a, b *layerEntry) bool {
	if a.kind != b.kind {
		return a.kind > b.kind
	}
	return a.order > b.order
}

// hitRect blocks the whole window from Open while still allowing a modal's own overflowing panel to take input.
func (ly *Layers) hitRect(e *layerEntry) sdl.Rect {
	if e.kind == LayerModal {
		return UnionRect(ly.windowRect, e.rect)
	}
	return e.rect
}

func (ly *Layers) currentLayer() layerEntry {
	if ly.stackN == 0 {
		return layerEntry{kind: layerBase}
	}
	if e := ly.find(ly.stack[ly.stackN-1]); e != nil {
		return *e
	}
	return layerEntry{kind: layerBase}
}

func (ly *Layers) currentLayerKey() layerKey {
	if ly.stackN == 0 {
		return layerKey{}
	}
	return ly.stack[ly.stackN-1]
}

func (ly *Layers) currentLayerID() WidgetID { return ly.currentLayerKey().id }

func (ly *Layers) topModal() *layerEntry {
	var top *layerEntry
	for i := range ly.entries {
		e := &ly.entries[i]
		if e.open && e.kind == LayerModal && ly.isLive(e.key.scope) && (top == nil || higherLayer(e, top)) {
			top = e
		}
	}
	return top
}

func (ly *Layers) layerTop(x, y int32) (layerEntry, bool) {
	var top *layerEntry
	for i := range ly.entries {
		e := &ly.entries[i]
		if e.open && ly.isLive(e.key.scope) && PointIn(x, y, ly.hitRect(e)) && (top == nil || higherLayer(e, top)) {
			top = e
		}
	}
	if top == nil {
		return layerEntry{}, false
	}
	return *top, true
}

// layerHit reports whether x,y belongs to the current layer under retained stacking.
func (ly *Layers) layerHit(x, y int32) bool {
	cur := ly.currentLayer()
	if cur.kind == layerBase {
		for i := range ly.entries {
			e := &ly.entries[i]
			if e.open && ly.isLive(e.key.scope) && PointIn(x, y, ly.hitRect(e)) {
				return false
			}
		}
		return true
	}
	if !cur.open || !PointIn(x, y, ly.hitRect(&cur)) {
		return false
	}
	top, covered := ly.layerTop(x, y)
	return covered && top.key == cur.key
}

// pointerBelowModal reports that raw pointer reads belong below the top modal during a draw pass.
func (ly *Layers) pointerBelowModal() bool {
	if ly.frame == nil || !ly.frame.DrawPassOpen() {
		return false
	}
	cur := ly.currentLayer()
	if cur.kind >= LayerPopover {
		return false
	}
	var top *layerEntry
	for i := range ly.entries {
		e := &ly.entries[i]
		if e.open && e.kind == LayerModal && ly.isLive(e.key.scope) && PointIn(ly.input.mouseX, ly.input.mouseY, ly.hitRect(e)) && (top == nil || higherLayer(e, top)) {
			top = e
		}
	}
	if top == nil {
		return false
	}
	return cur.kind != LayerModal || cur.key != top.key
}

// ModalOpen reports whether a live modal layer is open.
func (ly *Layers) ModalOpen() bool { return ly.topModal() != nil }

// PopoverOpen reports whether a live popover layer is open.
func (ly *Layers) PopoverOpen() bool {
	for i := range ly.entries {
		e := &ly.entries[i]
		if e.open && e.kind == LayerPopover && ly.isLive(e.key.scope) {
			return true
		}
	}
	return false
}

// ModalOrPopoverUnderPointer reports whether a live modal or popover layer covers the real pointer.
func (ly *Layers) ModalOrPopoverUnderPointer() bool {
	for i := range ly.entries {
		e := &ly.entries[i]
		if e.open && e.kind >= LayerModal && ly.isLive(e.key.scope) && PointIn(ly.input.mouseX, ly.input.mouseY, ly.hitRect(e)) {
			return true
		}
	}
	return false
}

func (ly *Layers) topWithEscape() *layerEntry {
	var top *layerEntry
	for i := range ly.entries {
		e := &ly.entries[i]
		if e.open && e.opts.Escape && ly.isLive(e.key.scope) && (top == nil || higherLayer(e, top)) {
			top = e
		}
	}
	return top
}

func (ly *Layers) topWithOutsidePress() *layerEntry {
	var top *layerEntry
	for i := range ly.entries {
		e := &ly.entries[i]
		if e.open && e.opts.OutsidePress && ly.isLive(e.key.scope) && (top == nil || higherLayer(e, top)) {
			top = e
		}
	}
	return top
}

// SetWindowRect sets the logical window used as a modal's minimum hit rect.
func (ly *Layers) SetWindowRect(r sdl.Rect) {
	ly.windowRect = r
	for i := range ly.entries {
		e := &ly.entries[i]
		if e.open && e.kind == LayerModal && !e.begun {
			e.rect = r
		}
	}
}

// beginLayerPass updates the window rectangle used by modal layers.
func (ly *Layers) beginLayerPass() {
	ly.stackN, ly.stackOverflow = 0, 0
	if ly.ren == nil {
		return
	}
	w, h, err := ly.ren.GetOutputSize()
	if err == nil {
		ly.windowRect = sdl.Rect{W: ly.scale.toLogical(w), H: ly.scale.toLogical(h)}
	}
}
