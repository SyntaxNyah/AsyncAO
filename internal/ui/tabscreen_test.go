package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
	"github.com/SyntaxNyah/AsyncAO/internal/tabs"
)

// TestTabScreenStateIsPerTab pins the per-tab ownership: character-select view state belongs to the tab, survives
// switching away and back, and a fresh tab/session starts with AO2's defaults.
func TestTabScreenStateIsPerTab(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	first := &courtTab{state: a.activeState()}
	second := &courtTab{state: &sessionState{}}
	a.tabs = []*courtTab{first, second}
	a.activeTab = 0

	s0 := a.activeScreen()
	if !s0.charShowTaken || s0.charListSel != -1 {
		t.Fatalf("fresh screen defaults: showTaken=%v sel=%d, want true/-1", s0.charShowTaken, s0.charListSel)
	}
	s0.charSearch, s0.charScroll, s0.charListSel, s0.charListScroll = "phoenix", 120, 7, 300

	a.activeTab = 1
	s1 := a.activeScreen()
	if s1 == s0 {
		t.Fatal("two tabs must not share one screen state")
	}
	if s1.charSearch != "" || s1.charScroll != 0 || s1.charListSel != -1 || s1.charListScroll != 0 {
		t.Fatalf("second tab inherited first tab's screen state: %+v", s1)
	}
	s1.charSearch = "edgeworth"

	a.activeTab = 0
	if got := a.activeScreen(); got != s0 || got.charSearch != "phoenix" || got.charScroll != 120 ||
		got.charListSel != 7 || got.charListScroll != 300 {
		t.Fatalf("returning tab lost its screen state: %+v", got)
	}
	if s1.charSearch != "edgeworth" {
		t.Fatalf("other tab's screen changed: %+v", s1)
	}

	a.resetActiveScreen()
	if s0.charSearch != "" || s0.charScroll != 0 || !s0.charShowTaken || s0.charListSel != -1 || s0.charListScroll != 0 {
		t.Fatalf("resetActiveScreen did not restore defaults: %+v", s0)
	}
}

// TestTabScreenColumnStateIsPerTab pins the log/chat-column view state: it belongs to the tab, survives switching
// away and back, is not shared, and a fresh session restores defaults (seed values included).
func TestTabScreenColumnStateIsPerTab(t *testing.T) {
	const (
		testTab      = logTabAreas
		testScroll   = int32(42)
		testVis      = float64(21)
		testSearch   = "objection"
		testShowname = "edgeworth"
		testPos      = "pro"
		testSort     = playerSortName
		testAreaSort = areaSortPop
		testHistory  = "Lobby"
		testOtherTab = "edgeworth"
	)
	a := newTestApp(t, fullTestApp, nil)
	first := &courtTab{state: a.activeState()}
	second := &courtTab{state: &sessionState{}}
	a.tabs = []*courtTab{first, second}
	a.activeTab = 0

	s0 := a.activeScreen()
	if !s0.icStick || !s0.oocStick {
		t.Fatalf("fresh screen must follow the log tail: ic=%v ooc=%v", s0.icStick, s0.oocStick)
	}
	s0.logTab = testTab
	s0.icScroll, s0.icScrollVis = testScroll, testVis
	s0.oocScroll = testScroll
	s0.icStick, s0.oocStick = false, false
	s0.logSearch = testSearch
	s0.logFilterShowname, s0.logFilterPos = testShowname, testPos
	s0.logFilterColor, s0.logFilterOpen = logColorFilterStdFirst, true
	s0.debugOOC, s0.debugOOCScroll = true, testScroll
	s0.volStripOn, s0.musicVolMode = true, true
	s0.musicSearch = testSearch
	s0.musicFiltered = []int{0}
	s0.musicCollapsed = map[int]bool{0: true}
	s0.musicCollapseGen = 1
	s0.musicRows = []musicRow{{ti: 0, header: true}}
	s0.musicCount = shownTotalMemo{shown: 1, total: 1}
	s0.areaSearch = testSearch
	s0.areaFiltered[areaQuerySlotOwn] = []int{0}
	s0.areaScroll = testScroll
	s0.areaHistory = []string{testHistory}
	s0.playerScroll, s0.pairListScroll = testScroll, testScroll
	s0.playerSort, s0.playerAreaSort = testSort, testAreaSort
	s0.playerOrder = []int{0}
	s0.playerRows = []rosterRow{{idx: 0}}
	s0.rosterLegacy = true

	a.activeTab = 1
	s1 := a.activeScreen()
	if s1 == s0 {
		t.Fatal("two tabs must not share one screen state")
	}
	if s1.logTab != 0 || s1.icScroll != 0 || s1.icScrollVis != 0 || s1.oocScroll != 0 ||
		!s1.icStick || !s1.oocStick || s1.logSearch != "" || s1.logFilterShowname != "" ||
		s1.logFilterPos != "" || s1.logFilterColor != 0 || s1.logFilterOpen ||
		s1.debugOOC || s1.debugOOCScroll != 0 || s1.volStripOn || s1.musicVolMode ||
		s1.musicSearch != "" || s1.musicFiltered != nil || s1.musicCollapsed != nil || s1.musicRows != nil ||
		s1.areaSearch != "" || s1.areaFiltered[areaQuerySlotOwn] != nil || s1.areaScroll != 0 ||
		s1.areaHistory != nil || s1.playerScroll != 0 || s1.pairListScroll != 0 ||
		s1.playerSort != 0 || s1.playerAreaSort != 0 || s1.playerOrder != nil || s1.playerRows != nil ||
		s1.rosterLegacy {
		t.Fatalf("second tab inherited first tab's column state: %+v", s1)
	}
	s1.logSearch = testOtherTab

	a.activeTab = 0
	got := a.activeScreen()
	if got != s0 || got.logTab != testTab || got.icScroll != testScroll || got.icScrollVis != testVis ||
		got.oocScroll != testScroll || got.icStick || got.oocStick || got.logSearch != testSearch ||
		got.logFilterShowname != testShowname || got.logFilterPos != testPos ||
		got.logFilterColor != logColorFilterStdFirst || !got.logFilterOpen ||
		!got.debugOOC || got.debugOOCScroll != testScroll || !got.volStripOn || !got.musicVolMode ||
		got.musicSearch != testSearch || len(got.musicFiltered) != 1 || !got.musicCollapsed[0] ||
		got.musicCollapseGen != 1 || len(got.musicRows) != 1 || got.musicCount.total != 1 ||
		got.areaSearch != testSearch || len(got.areaFiltered[areaQuerySlotOwn]) != 1 ||
		got.areaScroll != testScroll || len(got.areaHistory) != 1 ||
		got.playerScroll != testScroll || got.pairListScroll != testScroll ||
		got.playerSort != testSort || got.playerAreaSort != testAreaSort ||
		len(got.playerOrder) != 1 || len(got.playerRows) != 1 || !got.rosterLegacy {
		t.Fatalf("returning tab lost its column state: %+v", got)
	}
	if s1.logSearch != testOtherTab {
		t.Fatalf("other tab's column state changed: %+v", s1)
	}

	a.d.Prefs.Update(func(sn *config.Settings) {
		sn.PlayerListSort = testSort
		sn.PlayerListAreaSort = testAreaSort
		sn.VolStripOn = true
		sn.MusicVolMode = true
	})
	a.resetSessionState()
	got = a.activeScreen()
	if got.logTab != 0 || got.icScroll != 0 || got.icScrollVis != 0 || got.oocScroll != 0 ||
		!got.icStick || !got.oocStick || got.logSearch != "" || got.logFilterShowname != "" ||
		got.logFilterPos != "" || got.logFilterColor != 0 || got.logFilterOpen ||
		got.debugOOC || got.debugOOCScroll != 0 || got.musicSearch != "" || got.musicFiltered != nil ||
		got.musicCollapsed != nil || got.musicCollapseGen != 0 || got.musicRows != nil ||
		got.musicCount.total != 0 || got.areaSearch != "" || got.areaFiltered[areaQuerySlotOwn] != nil ||
		got.areaScroll != 0 || got.areaHistory != nil || got.playerScroll != 0 || got.pairListScroll != 0 ||
		got.playerOrder != nil || got.playerRows != nil || got.rosterLegacy {
		t.Fatalf("fresh session did not reset column state: %+v", got)
	}
	if got.playerSort != testSort || got.playerAreaSort != testAreaSort || !got.volStripOn || !got.musicVolMode {
		t.Fatalf("fresh session lost its seeded view state: sort=%d/%d vol=%v musicVol=%v",
			got.playerSort, got.playerAreaSort, got.volStripOn, got.musicVolMode)
	}
}

// TestTabScreenPanelStateIsPerTab pins the evidence, mod/CM and floating-box view state: it belongs to the tab,
// survives switching away and back, is not shared, and a fresh session restores the defaults (evidIdx = -1).
func TestTabScreenPanelStateIsPerTab(t *testing.T) {
	const (
		testEvidIdx     = 3
		testTargetIdx   = 2
		testScroll      = int32(42)
		testX           = int32(11)
		testY           = int32(22)
		testW           = int32(333)
		testIcon        = int32(64)
		testName        = "Knife"
		testDesc        = "proof"
		testImage       = "knife.png"
		testOrigin      = "local://mount"
		testSearch      = "kn"
		testReason      = "trolling"
		testUID         = "7"
		testDurInput    = "2 days"
		testCustomDur   = "45m"
		testHexA        = "aabbcc"
		testHexB        = "ddeeff"
		testBgKey       = "bg-url"
		testWarm        = "emote-base"
		testOtherTab    = "edgeworth"
		testAuditAction = "Kick"
	)
	a := newTestApp(t, fullTestApp, nil)
	first := &courtTab{state: a.activeState()}
	second := &courtTab{state: &sessionState{}}
	a.tabs = []*courtTab{first, second}
	a.activeTab = 0

	s0 := a.activeScreen()
	if s0.evidIdx != -1 || s0.showEmojiPicker || a.floatPanelOpen(floatID{layer: floatEvidence}) ||
		a.floatPanelOpen(floatID{layer: floatModDash}) || a.floatPanelOpen(floatID{layer: floatCM}) ||
		a.floatPanelOpen(floatID{layer: floatModcall}) || a.floatPanelOpen(floatID{layer: floatStyle}) ||
		a.floatPanelOpen(floatID{layer: floatFxPicker}) || a.floatPanelOpen(floatID{layer: floatColorWheel}) {
		t.Fatal("fresh screen must start with every retained panel closed")
	}
	if s0.modAudit != nil || s0.modDashSelected != nil || s0.bulkBoxUIDs != nil || s0.evidServerNames != nil {
		t.Fatalf("fresh screen must not allocate panel lists: %+v", s0)
	}
	a.activeState().sess = courtroom.NewOfflineSession()
	s0.evidIdx, s0.evidEditing = testEvidIdx, true
	s0.evidName, s0.evidDesc, s0.evidImage = testName, testDesc, testImage
	s0.evidScroll, s0.evidDescScroll, s0.evidDescScrollIdx = testScroll, testScroll, testEvidIdx
	s0.evidCtxX, s0.evidCtxY = testX, testY
	a.openEvidenceContextMenu(testX, testY)
	s0.evidInspectorDetached = true
	s0.evidInspectorWin = floatWin{x: testX, y: testY, w: testW, placed: true}
	a.openFloatPanel(floatEvidence)
	s0.evidGridView, s0.evidIconSize = true, testIcon
	s0.evidStream, s0.evidLocalOrigin = true, testOrigin
	a.openServerEvidencePicker()
	s0.evidServerBusy = true
	s0.evidServerNames, s0.evidServerLower = []string{testName}, []string{"knife"}
	s0.evidServerSearch, s0.evidServerScroll = testSearch, testScroll
	a.openEvidenceDiscardConfirm(testTargetIdx)
	s0.evidConflict, s0.evidIncoming = true, courtroom.EvidenceItem{Name: testName, Description: testDesc, Image: testImage}
	a.openFloatPanel(floatModDash)
	a.openFloatPanel(floatCM)
	a.openFloatPanel(floatModcall)
	s0.modReason = testReason
	s0.modDashTargetUID = testUID
	s0.modDashScroll, s0.cmRosterScroll = testScroll, testScroll
	s0.banBoxUID, s0.banBoxIPID, s0.banBoxName = testUID, "ipid", testName
	a.openBanBox(1)
	s0.banBoxDur, s0.banBoxCustomDur, s0.banBoxReason = courtroom.Ban1Day, testCustomDur, testReason
	s0.modDashShowAudit, s0.modAuditScroll = true, testScroll
	s0.modAudit = []modAuditEntry{{action: testAuditAction}}
	s0.modDashSelected, s0.bulkBoxUIDs = map[string]bool{testUID: true}, []string{testUID}
	s0.modTemplatesEdit, s0.modDurEdit, s0.modDurInput = true, true, testDurInput
	s0.favBoxX, s0.favBoxY, s0.favBoxPlaced = testX, testY, true
	s0.favBoxDragging, s0.favBoxGrabDX, s0.favBoxGrabDY = true, testX, testY
	s0.styleBoxX, s0.styleBoxY, s0.styleBoxPlaced = testX, testY, true
	a.openFloatPanel(floatStyle)
	s0.styleBoxDragging, s0.styleBoxResizing, s0.styleBoxUserW = true, true, testW
	s0.styleBoxScroll, s0.styleBoxGrabDX, s0.styleBoxGrabDY = testScroll, testX, testY
	s0.stylePrevOff, s0.stylePrevBgKey, s0.stylePrevWarm = true, testBgKey, testWarm
	a.glitchHexA, a.glitchHexB = testHexA, testHexB
	s0.fxBtnRect = sdl.Rect{X: testX, Y: testY, W: testW, H: testW}
	a.openFloatPanel(floatFxPicker)
	s0.icSwatchRect, s0.icColorHexBuf = sdl.Rect{X: testX, Y: testY}, testHexA
	a.openFloatPanel(floatColorWheel)
	s0.showEmojiPicker, s0.emojiBtnRect = true, sdl.Rect{X: testX, Y: testY}

	a.activeTab = 1
	s1 := a.activeScreen()
	if s1 == s0 {
		t.Fatal("two tabs must not share one screen state")
	}
	if s1.evidIdx != -1 || s1.evidEditing || s1.evidName != "" || s1.evidScroll != 0 ||
		s1.evidInspectorDetached || s1.evidGridView || s1.evidIconSize != 0 ||
		s1.evidStream || s1.evidLocalOrigin != "" || s1.evidServerBusy ||
		s1.evidServerNames != nil || s1.evidServerSearch != "" || s1.evidConflict || s1.modReason != "" ||
		s1.modDashTargetUID != "" || s1.modDashScroll != 0 || s1.cmRosterScroll != 0 ||
		s1.banBoxKind != 0 || s1.banBoxUID != "" || s1.modDashShowAudit || s1.modAudit != nil ||
		s1.modAuditScroll != 0 || s1.modDashSelected != nil || s1.bulkBoxUIDs != nil ||
		s1.modTemplatesEdit || s1.modDurEdit || s1.modDurInput != "" ||
		s1.favBoxX != 0 || s1.favBoxY != 0 || s1.favBoxPlaced || s1.favBoxDragging ||
		s1.styleBoxX != 0 || s1.styleBoxPlaced || s1.styleBoxScroll != 0 ||
		s1.stylePrevOff || s1.stylePrevBgKey != "" || s1.fxBtnRect != (sdl.Rect{}) ||
		s1.icSwatchRect != (sdl.Rect{}) || s1.icColorHexBuf != "" ||
		s1.showEmojiPicker || s1.emojiBtnRect != (sdl.Rect{}) ||
		a.floatPanelOpen(floatID{layer: floatEvidence}) || a.floatPanelOpen(floatID{layer: floatEvidInspector}) ||
		a.floatPanelOpen(floatID{layer: floatModDash}) || a.floatPanelOpen(floatID{layer: floatCM}) ||
		a.floatPanelOpen(floatID{layer: floatModcall}) || a.floatPanelOpen(floatID{layer: floatBan}) ||
		a.floatPanelOpen(floatID{layer: floatStyle}) || a.floatPanelOpen(floatID{layer: floatFxPicker}) ||
		a.floatPanelOpen(floatID{layer: floatColorWheel}) || a.tabLayerOpen(evidenceContextMenuLayerID) ||
		a.tabLayerOpen(evidServerPickerLayerID) || a.tabLayerOpen(evidDiscardConfirmLayerID) {
		t.Fatalf("second tab inherited first tab's panel view state: %+v", s1)
	}
	s1.evidName = testOtherTab

	a.activeTab = 0
	got := a.activeScreen()
	if got != s0 {
		t.Fatal("returning to a tab must restore its own screen state")
	}
	if !a.floatPanelOpen(floatID{layer: floatEvidence}) || !a.floatPanelOpen(floatID{layer: floatEvidInspector}) ||
		!a.floatPanelOpen(floatID{layer: floatCM}) || !a.floatPanelOpen(floatID{layer: floatModcall}) ||
		!a.floatPanelOpen(floatID{layer: floatBan}) || !a.floatPanelOpen(floatID{layer: floatStyle}) ||
		!a.floatPanelOpen(floatID{layer: floatFxPicker}) || !a.floatPanelOpen(floatID{layer: floatColorWheel}) ||
		!a.tabLayerOpen(evidenceContextMenuLayerID) || !a.tabLayerOpen(evidServerPickerLayerID) ||
		!a.tabLayerOpen(evidDiscardConfirmLayerID) {
		t.Fatal("returning to a tab lost its retained open surfaces")
	}
	if a.floatPanelOpen(floatID{layer: floatModDash}) {
		t.Fatal("the dashboard must stay hidden while its ban box is open")
	}
	if got.evidIdx != testEvidIdx || !got.evidEditing ||
		got.evidName != testName || got.evidDesc != testDesc || got.evidImage != testImage ||
		got.evidScroll != testScroll || got.evidDescScroll != testScroll || got.evidDescScrollIdx != testEvidIdx ||
		got.evidCtxX != testX || got.evidCtxY != testY ||
		!got.evidInspectorDetached || got.evidInspectorWin != (floatWin{x: testX, y: testY, w: testW, placed: true}) ||
		!got.evidGridView || got.evidIconSize != testIcon || !got.evidStream || got.evidLocalOrigin != testOrigin ||
		!got.evidServerBusy || len(got.evidServerNames) != 1 ||
		len(got.evidServerLower) != 1 || got.evidServerSearch != testSearch || got.evidServerScroll != testScroll ||
		got.evidDiscardTarget != testTargetIdx || !got.evidConflict ||
		got.evidIncoming.Name != testName || got.evidIncoming.Description != testDesc ||
		got.evidIncoming.Image != testImage || got.modReason != testReason ||
		got.modDashTargetUID != testUID || got.modDashScroll != testScroll || got.cmRosterScroll != testScroll ||
		got.banBoxKind != 1 || got.banBoxUID != testUID || got.banBoxIPID != "ipid" || got.banBoxName != testName ||
		got.banBoxDur != courtroom.Ban1Day || got.banBoxCustomDur != testCustomDur || got.banBoxReason != testReason ||
		!got.modDashShowAudit || len(got.modAudit) != 1 || got.modAuditScroll != testScroll ||
		!got.modDashSelected[testUID] || len(got.bulkBoxUIDs) != 1 ||
		!got.modTemplatesEdit || !got.modDurEdit || got.modDurInput != testDurInput ||
		got.favBoxX != testX || got.favBoxY != testY || !got.favBoxPlaced || !got.favBoxDragging ||
		got.favBoxGrabDX != testX || got.favBoxGrabDY != testY ||
		got.styleBoxX != testX || got.styleBoxY != testY || !got.styleBoxPlaced ||
		!got.styleBoxDragging || !got.styleBoxResizing || got.styleBoxUserW != testW ||
		got.styleBoxScroll != testScroll || got.styleBoxGrabDX != testX || got.styleBoxGrabDY != testY ||
		!got.stylePrevOff || got.stylePrevBgKey != testBgKey || got.stylePrevWarm != testWarm ||
		a.glitchHexA != testHexA || a.glitchHexB != testHexB ||
		got.fxBtnRect != (sdl.Rect{X: testX, Y: testY, W: testW, H: testW}) ||
		got.icSwatchRect != (sdl.Rect{X: testX, Y: testY}) ||
		got.icColorHexBuf != testHexA || !got.showEmojiPicker ||
		got.emojiBtnRect != (sdl.Rect{X: testX, Y: testY}) {
		t.Fatalf("returning tab lost its panel view state: %+v", got)
	}
	if s1.evidName != testOtherTab {
		t.Fatalf("other tab's panel view state changed: %+v", s1)
	}

	a.resetSessionState()
	got = a.activeScreen()
	if got.evidIdx != -1 || got.evidEditing || got.evidName != "" || got.evidScroll != 0 ||
		got.evidInspectorDetached || got.evidGridView || got.evidStream ||
		got.evidServerNames != nil || got.evidConflict || got.modReason != "" ||
		got.banBoxKind != 0 || got.modAudit != nil || got.modDashSelected != nil || got.bulkBoxUIDs != nil ||
		got.modTemplatesEdit || got.modDurEdit || got.modDurInput != "" ||
		got.favBoxPlaced || got.stylePrevOff || got.showEmojiPicker ||
		a.floatPanelOpen(floatID{layer: floatEvidence}) || a.floatPanelOpen(floatID{layer: floatEvidInspector}) ||
		a.floatPanelOpen(floatID{layer: floatModDash}) || a.floatPanelOpen(floatID{layer: floatCM}) ||
		a.floatPanelOpen(floatID{layer: floatModcall}) || a.floatPanelOpen(floatID{layer: floatBan}) ||
		a.floatPanelOpen(floatID{layer: floatStyle}) || a.floatPanelOpen(floatID{layer: floatFxPicker}) ||
		a.floatPanelOpen(floatID{layer: floatColorWheel}) || a.tabLayerOpen(evidenceContextMenuLayerID) ||
		a.tabLayerOpen(evidServerPickerLayerID) || a.tabLayerOpen(evidDiscardConfirmLayerID) {
		t.Fatalf("fresh session did not reset panel view state: %+v", got)
	}
}

// TestTabScreenCappedAndDropped pins the screen map's bound and cleanup when a tab closes. The tab-less screen (ID 0)
// lives on App.noTabScreen, so it never takes a map slot: the map holds one screen per tab.
func TestTabScreenCappedAndDropped(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	if a.activeScreen() != a.screenFor(0) || a.noTabScreen == nil {
		t.Fatal("the tab-less screen must resolve through noTabScreen")
	}
	if len(a.screens) != 0 {
		t.Fatalf("the tab-less screen must stay out of the map, have %d entries", len(a.screens))
	}
	for id := tab.ID(1); id <= tabs.MaxTabs; id++ {
		a.screenFor(id)
	}
	if len(a.screens) != tabScreenCap {
		t.Fatalf("screens len = %d, want %d", len(a.screens), tabScreenCap)
	}
	fb := a.screenFor(tabs.MaxTabs + 1)
	if len(a.screens) != tabScreenCap {
		t.Fatal("a screen past the cap grew the map")
	}
	if fb == nil {
		t.Fatal("a screen past the cap must still answer")
	}

	b := newTestApp(t, fullTestApp, nil)
	b.screens, b.screenFallback, b.noTabScreen = nil, nil, nil
	first := &courtTab{state: b.activeState()}
	second := &courtTab{state: &sessionState{}}
	b.tabs = []*courtTab{first, second}
	b.activeTab = 0
	b.activeScreen()
	b.activeTab = 1
	b.activeScreen()
	if len(b.screens) != 2 {
		t.Fatalf("two tabs should have two screens, got %d", len(b.screens))
	}
	b.closeParkedTab(0)
	if len(b.screens) != 1 {
		t.Fatalf("closing a tab must drop its screen, have %d", len(b.screens))
	}
	if b.activeScreen() == nil {
		t.Fatal("the remaining tab lost its screen")
	}
}

// the private-message compose box, selected partner, group selection and panel visibility are per tab.
func TestPMComposeAndPanelStateArePerTab(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	first := &courtTab{state: &sessionState{serverName: "A", serverKey: "ws://a"}}
	second := &courtTab{state: &sessionState{serverName: "B", serverKey: "ws://b"}}
	a.tabs = []*courtTab{first, second}
	a.activeTab = 0

	a.openFloatPanel(floatMessages)
	a.activeScreen().msgSel = "Maya"
	a.activeScreen().msgInput = "draft in A"
	a.activeScreen().msgListScroll = 7

	a.activeTab = 1
	if scr := a.activeScreen(); a.floatPanelOpen(floatID{layer: floatMessages}) || scr.msgSel != "" || scr.msgInput != "" || scr.msgListScroll != 0 {
		t.Fatalf("tab B inherited tab A's PM panel/draft: %+v", scr)
	}
	a.activeScreen().msgInput = "draft in B"
	a.activeTab = 0
	if scr := a.activeScreen(); !a.floatPanelOpen(floatID{layer: floatMessages}) || scr.msgSel != "Maya" || scr.msgInput != "draft in A" || scr.msgListScroll != 7 {
		t.Fatalf("tab A lost its PM state: %+v", scr)
	}
}

// every tab allowed by the tab limit gets its own view state, including the last ID; none shares the fallback.
func TestTabScreensAtMaxTabsAreDistinct(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	seen := map[*tabScreen]tab.ID{}
	for id := tab.ID(1); id <= tabs.MaxTabs; id++ {
		scr := a.screenFor(id)
		if prev, dup := seen[scr]; dup {
			t.Fatalf("tab %d shares its screen with tab %d", id, prev)
		}
		seen[scr] = id
	}
}

// activeScreen follows passState the way activeState does: a pinned pass resolves the pinned tab's screen, and a
// pass over a session with no tab (the editor preview) gets a screen of its own.
func TestActiveScreenFollowsPassState(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	pin := &courtTab{state: &sessionState{serverName: "PinnedServer"}}
	a.tabs = append(a.tabs, pin)
	active := a.activeScreen()
	pinned := a.tabScreen(pin)
	if active == pinned {
		t.Fatal("setup: expected distinct screens")
	}

	a.passState = pin.state
	if got := a.activeScreen(); got != pinned {
		t.Fatal("pinned pass resolved the active tab's screen, not the pinned tab's")
	}
	a.passState = &sessionState{serverName: "Preview"}
	preview := a.activeScreen()
	if preview == active || preview == pinned {
		t.Fatal("a pass over a session with no tab must not use a tab's screen")
	}
	a.passState = nil
	if got := a.activeScreen(); got != active {
		t.Fatal("active screen not restored after the pass")
	}
}

// The pinned pass writes its own tab's view state (here: an HP change's memo), not the active tab's.
func TestPinnedPassWritesOnlyThePinnedTabsScreen(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.activeState().sess = courtroom.NewOfflineSession("Phoenix")
	pin := &courtTab{state: &sessionState{serverName: "PinnedServer"}}
	a.tabs = append(a.tabs, pin)
	a.tabScreen(pin).hpPrev = [2]int{7, 7}
	a.activeScreen().hpPrev = [2]int{3, 3}

	a.passState = pin.state
	got := a.activeScreen().hpPrev
	a.passState = nil

	if got != [2]int{7, 7} {
		t.Errorf("pinned pass saw hpPrev %v, want the pinned tab's 7,7", got)
	}
	if a.activeScreen().hpPrev != [2]int{3, 3} {
		t.Errorf("active tab's hpPrev changed to %v", a.activeScreen().hpPrev)
	}
}
