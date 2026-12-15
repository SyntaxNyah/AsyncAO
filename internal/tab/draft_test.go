package tab

import (
	"fmt"
	"testing"
)

const (
	extraSent  = 5
	wireColor  = 4
	extColor   = 1
	customRGB  = 0x12AB34
	textFx     = 3
	shoutHold  = 2
	shoutObj   = 3
	sfxRow     = 2
	overlayRow = 1
	evidID     = 3
	emoteIdx   = 2
	otherEmote = 3
	thirdEmote = 4
	pairOffX   = 30
	pairOffY   = -20
)

func TestDraftZeroValue(t *testing.T) {
	var d Draft
	if d.IC != "" || d.ICPendingSent != "" || d.OOC != "" || d.OOCName != "" || d.PMTarget != "" || d.PM != "" {
		t.Errorf("zero draft has text: %+v", d)
	}
	if d.ActiveChar() != "" {
		t.Errorf("ActiveChar = %q, want empty", d.ActiveChar())
	}
	if d.SideOrDefault() != defaultSide {
		t.Errorf("SideOrDefault = %q, want %q", d.SideOrDefault(), defaultSide)
	}
	if d.RecallIC(true) || d.RecallIC(false) || d.RecallOOC(true) || d.RecallOOC(false) {
		t.Error("an empty draft's recall consumed a key")
	}
	if d.OutgoingImmediate() || d.OutgoingEvidenceID() != 0 {
		t.Errorf("zero draft ships immediate=%v evidence=%d, want off and none",
			d.OutgoingImmediate(), d.OutgoingEvidenceID())
	}
	if got := d.EffectiveShowname("Saved"); got != "Saved" {
		t.Errorf("EffectiveShowname = %q, want the saved name", got)
	}
	if d.ICColor != 0 || d.ICExtColor != 0 || d.ICCustomOn || d.ICEffect != 0 || d.ICShout != 0 ||
		d.SFXChoice != 0 || d.OverlayChoice != 0 || d.EvidenceID != 0 || d.EvidencePresent || d.EmoteIdx != 0 {
		t.Errorf("zero draft has a picker choice: %+v", d)
	}
}

func TestDraftICSendEchoAndRecall(t *testing.T) {
	var d Draft
	d.IC = "hello"
	d.SendIC(SendOptions{})
	if d.IC != "hello" {
		t.Fatalf("box = %q, want the sent text kept until the echo", d.IC)
	}
	if d.ICPendingSent != "hello" {
		t.Fatalf("pending = %q, want the sent line", d.ICPendingSent)
	}
	d.IC = "hello there" // typed during the round trip
	d.NoteICEcho()
	if d.IC != " there" {
		t.Errorf("after echo box = %q, want only the continuation kept", d.IC)
	}
	if d.ICPendingSent != "" {
		t.Errorf("pending after echo = %q, want empty", d.ICPendingSent)
	}
	if !d.RecallIC(true) || d.IC != "hello" {
		t.Fatalf("Up gave %q consumed, want the sent line", d.IC)
	}
	if !d.RecallIC(true) || d.IC != "hello" {
		t.Errorf("Up at the oldest line moved to %q, want it to hold", d.IC)
	}
	if !d.RecallIC(false) || d.IC != " there" {
		t.Errorf("Down back = %q, want the stashed draft restored", d.IC)
	}
	var empty Draft
	empty.IC = "fresh draft"
	empty.NoteICEcho()
	if empty.IC != "fresh draft" {
		t.Errorf("echo with no pending sent touched the box: %q", empty.IC)
	}
}

func TestDraftICRecallStashAndBounds(t *testing.T) {
	var d Draft
	d.IC = "  first  "
	d.SendIC(SendOptions{})
	d.IC = "   " // blankpost
	d.SendIC(SendOptions{})
	d.IC = "first" // consecutive duplicate
	d.SendIC(SendOptions{})
	d.IC = "second"
	d.SendIC(SendOptions{})

	d.IC = "live draft"
	if !d.RecallIC(true) || d.IC != "second" {
		t.Fatalf("first Up = %q, want newest line", d.IC)
	}
	if !d.RecallIC(true) || d.IC != "first" {
		t.Fatalf("second Up = %q, want oldest line", d.IC)
	}
	if !d.RecallIC(false) || d.IC != "second" {
		t.Fatalf("Down = %q, want newest line", d.IC)
	}
	if !d.RecallIC(false) || d.IC != "live draft" {
		t.Fatalf("Down past newest = %q, want the stashed draft", d.IC)
	}

	var many Draft
	for i := 0; i < SentHistoryCap+extraSent; i++ {
		many.IC = fmt.Sprintf("line %d", i)
		many.SendIC(SendOptions{})
	}
	many.IC = "typing"
	for i := 0; i < SentHistoryCap; i++ {
		many.RecallIC(true)
	}
	if want := fmt.Sprintf("line %d", extraSent); many.IC != want {
		t.Errorf("oldest kept = %q, want %q (history bounded at %d)", many.IC, want, SentHistoryCap)
	}
	many.RecallIC(true)
	if want := fmt.Sprintf("line %d", extraSent); many.IC != want {
		t.Errorf("Up past the cap = %q, want %q", many.IC, want)
	}
	for i := 0; i < SentHistoryCap; i++ {
		many.RecallIC(false)
	}
	if many.IC != "typing" {
		t.Errorf("walking back = %q, want the stashed draft", many.IC)
	}
}

func TestDraftOOCSendAndRecall(t *testing.T) {
	var d Draft
	d.OOC = "one"
	d.SendOOC()
	if d.OOC != "" {
		t.Fatalf("OOC box after send = %q, want empty", d.OOC)
	}
	d.OOC = "two"
	d.SendOOC()
	d.OOC = "   " // blank, nothing to recall
	d.SendOOC()
	if d.RecallIC(true) {
		t.Error("OOC sends landed in the IC recall ring")
	}
	d.OOC = "typing"
	if !d.RecallOOC(true) || d.OOC != "two" {
		t.Fatalf("Up = %q, want newest OOC line", d.OOC)
	}
	if !d.RecallOOC(true) || d.OOC != "one" {
		t.Fatalf("Up = %q, want older OOC line", d.OOC)
	}
	if !d.RecallOOC(false) || d.OOC != "two" {
		t.Fatalf("Down = %q, want newer OOC line", d.OOC)
	}
	if !d.RecallOOC(false) || d.OOC != "typing" {
		t.Fatalf("Down past newest = %q, want the stashed draft", d.OOC)
	}
}

func TestDraftPMDraft(t *testing.T) {
	var d Draft
	d.PMTarget = "Maya"
	d.PM = "meet me in the lobby"
	d.OOC = "ooc line"
	d.SendOOC()
	d.IC = "ic line"
	d.SendIC(SendOptions{})
	if d.PMTarget != "Maya" || d.PM != "meet me in the lobby" {
		t.Errorf("PM draft = %q/%q, want it untouched by OOC and IC sends", d.PMTarget, d.PM)
	}
	d.PM = "" // sent
	if d.PMTarget != "Maya" {
		t.Errorf("PM target = %q, want the conversation kept after a send", d.PMTarget)
	}
}

func TestDraftNextMessageChoicesAndSendReset(t *testing.T) {
	var d Draft
	d.ICColor, d.ICExtColor = wireColor, extColor
	d.ICCustomOn, d.ICCustomRGB = true, customRGB
	d.ICImmediate, d.ICPreanim, d.ICAdditive = true, true, true
	d.ICEffect = textFx
	d.ICSlide, d.ICRealize, d.ICShake = true, true, true
	d.ICShout = shoutHold
	d.SFXChoice, d.OverlayChoice = sfxRow, overlayRow
	d.Flip, d.PairOffX, d.PairOffY = true, pairOffX, pairOffY

	d.IC = "first line"
	d.SendIC(SendOptions{})
	if d.ICSlide || d.ICRealize || d.ICShake || d.ICShout != 0 {
		t.Errorf("one-shot arms after send: slide=%v realize=%v shake=%v shout=%d, want all off",
			d.ICSlide, d.ICRealize, d.ICShake, d.ICShout)
	}
	if d.ICColor != wireColor || d.ICExtColor != extColor || !d.ICCustomOn || d.ICCustomRGB != customRGB ||
		!d.ICImmediate || !d.ICPreanim || !d.ICAdditive || d.ICEffect != textFx ||
		d.SFXChoice != sfxRow || d.OverlayChoice != overlayRow || !d.Flip ||
		d.PairOffX != pairOffX || d.PairOffY != pairOffY {
		t.Errorf("sticky picks changed on a sticky send: %+v", d)
	}
	if !d.OutgoingImmediate() {
		t.Error("Immediate with Pre on must ship")
	}

	d.ICSlide, d.ICRealize, d.ICShake, d.ICShout = true, true, true, shoutObj
	d.IC = "second line"
	d.SendIC(SendOptions{ResetPreanim: true, ResetSFX: true, ResetOverlay: true})
	if d.ICPreanim || d.SFXChoice != 0 || d.OverlayChoice != 0 {
		t.Errorf("non-sticky send left pre=%v sfx=%d overlay=%d, want all reset",
			d.ICPreanim, d.SFXChoice, d.OverlayChoice)
	}
	if d.OutgoingImmediate() {
		t.Error("Immediate without Pre must not ship")
	}
	if d.ICColor != wireColor || d.ICEffect != textFx || !d.ICAdditive {
		t.Errorf("reset touched picks that stay: %+v", d)
	}
	if d.ICShout != 0 || d.ICSlide || d.ICRealize || d.ICShake {
		t.Error("one-shot arms survived the send")
	}
}

func TestDraftCharacterEmotePositionShowname(t *testing.T) {
	var d Draft
	d.Char = "Phoenix"
	if d.ActiveChar() != "Phoenix" {
		t.Fatalf("ActiveChar = %q, want the picked character", d.ActiveChar())
	}
	d.SetIniswap("Godot")
	if d.Iniswap != "Godot" || d.ActiveChar() != "Godot" {
		t.Fatalf("iniswap = %q, ActiveChar = %q, want Godot", d.Iniswap, d.ActiveChar())
	}
	d.SelectEmote(emoteIdx, true)
	if d.EmoteIdx != emoteIdx || !d.ICPreanim {
		t.Fatalf("emote = %d pre = %v, want %d and on", d.EmoteIdx, d.ICPreanim, emoteIdx)
	}
	d.SelectEmote(otherEmote, false)
	if d.EmoteIdx != otherEmote || d.ICPreanim {
		t.Errorf("emote = %d pre = %v, want %d and off", d.EmoteIdx, d.ICPreanim, otherEmote)
	}
	d.SelectEmote(thirdEmote, true)
	d.SetIniswap("Maya")
	if d.EmoteIdx != 0 {
		t.Errorf("emote after iniswap = %d, want the first emote", d.EmoteIdx)
	}
	d.SetIniswap("")
	if d.ActiveChar() != "Phoenix" {
		t.Errorf("ActiveChar after removing the iniswap = %q, want the picked character", d.ActiveChar())
	}

	if d.SideOrDefault() != defaultSide {
		t.Fatalf("SideOrDefault = %q, want %q", d.SideOrDefault(), defaultSide)
	}
	d.SetSideFromINI("Phoenix", "def")
	if d.SideOrDefault() != "def" {
		t.Fatalf("side from char.ini = %q, want def", d.SideOrDefault())
	}
	d.Side = "pro" // the player's own /pos
	d.SetSideFromINI("Phoenix", "def")
	if d.SideOrDefault() != "pro" {
		t.Errorf("reloading the same char.ini overrode /pos: %q", d.SideOrDefault())
	}
	d.SetSideFromINI("Godot", "")
	if d.SideOrDefault() != "pro" {
		t.Errorf("a char.ini declaring no side changed the position: %q", d.SideOrDefault())
	}
	d.SetSideFromINI("Maya", "wit")
	if d.SideOrDefault() != "wit" || d.SideFromINI != "Maya" {
		t.Errorf("a new character's side = %q from %q, want wit from Maya", d.SideOrDefault(), d.SideFromINI)
	}

	if d.EffectiveShowname("Saved") != "Saved" {
		t.Fatalf("EffectiveShowname = %q, want the saved name", d.EffectiveShowname("Saved"))
	}
	d.Showname = "  Nick  "
	if d.EffectiveShowname("Saved") != "Nick" {
		t.Errorf("override showname = %q, want it trimmed and winning", d.EffectiveShowname("Saved"))
	}
	d.Showname = "   "
	if d.EffectiveShowname("Saved") != "Saved" {
		t.Errorf("blank override = %q, want the saved name", d.EffectiveShowname("Saved"))
	}
}

func TestDraftEvidenceArmClearedByEcho(t *testing.T) {
	var d Draft
	d.EvidenceID = evidID
	if d.OutgoingEvidenceID() != 0 {
		t.Fatalf("unarmed evidence shipped id %d, want 0", d.OutgoingEvidenceID())
	}
	d.EvidencePresent = true
	d.EvidenceImage = "evidence/custom.png"
	if d.OutgoingEvidenceID() != evidID {
		t.Fatalf("armed evidence shipped id %d, want %d", d.OutgoingEvidenceID(), evidID)
	}
	d.IC = "take this"
	d.SendIC(SendOptions{})
	if d.EvidenceID != evidID || !d.EvidencePresent || d.EvidenceImage != "evidence/custom.png" {
		t.Fatalf("send cleared the evidence state before the echo: %+v", d)
	}
	d.NoteICEcho()
	if d.EvidencePresent || d.OutgoingEvidenceID() != 0 {
		t.Errorf("echo left evidence armed: present=%v id=%d", d.EvidencePresent, d.OutgoingEvidenceID())
	}
	if d.EvidenceID != evidID || d.EvidenceImage != "evidence/custom.png" {
		t.Errorf("echo cleared the selection or its image: id=%d image=%q", d.EvidenceID, d.EvidenceImage)
	}
	d.EvidenceID = 0
	d.EvidencePresent = true
	if d.OutgoingEvidenceID() != 0 {
		t.Errorf("armed with no selection shipped id %d, want none", d.OutgoingEvidenceID())
	}
}

func TestDraftValuesIndependent(t *testing.T) {
	var a, b Draft
	a.IC = "alpha"
	a.SendIC(SendOptions{})
	a.IC = "alpha draft"
	a.OOC = "ooc a"
	a.SendOOC()
	a.Char, a.Iniswap, a.Side, a.Showname = "Phoenix", "Godot", "def", "Nick"
	a.ICShout, a.SFXChoice, a.EvidenceID, a.EvidencePresent = shoutHold, sfxRow, evidID, true
	a.PMTarget, a.PM = "Maya", "hi"
	a.SelectEmote(emoteIdx, true)

	b.IC = "beta"
	b.SendIC(SendOptions{})
	b.IC = "beta draft"

	if a.IC != "alpha draft" || b.IC != "beta draft" {
		t.Fatalf("boxes mixed: a=%q b=%q", a.IC, b.IC)
	}
	if !a.RecallIC(true) || a.IC != "alpha" {
		t.Fatalf("a's recall = %q, want its own sent line", a.IC)
	}
	if !b.RecallIC(true) || b.IC != "beta" {
		t.Fatalf("b's recall = %q, want its own sent line", b.IC)
	}
	if b.OOC != "" || b.RecallOOC(true) {
		t.Errorf("a's OOC ring leaked into b: %q", b.OOC)
	}
	if b.Char != "" || b.Iniswap != "" || b.SideOrDefault() != defaultSide || b.Showname != "" {
		t.Errorf("a's character choices leaked into b: %+v", b)
	}
	if b.ICShout != 0 || b.SFXChoice != 0 || b.EvidencePresent || b.EvidenceID != 0 || b.ICPreanim {
		t.Errorf("a's picks leaked into b: %+v", b)
	}
	if b.PMTarget != "" || b.PM != "" {
		t.Errorf("a's PM draft leaked into b: %q/%q", b.PMTarget, b.PM)
	}
	if !a.EvidencePresent || a.OutgoingEvidenceID() != evidID || a.EmoteIdx != emoteIdx {
		t.Errorf("b's use changed a: %+v", a)
	}
}
