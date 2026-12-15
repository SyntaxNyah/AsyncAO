package tab

import (
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

const (
	testSendColor  = 4
	testEvidenceID = 2
	testPairUID    = 1
	testPairOrder  = 1
	testOffsetX    = 10
	testOffsetY    = -5
	testSFXDelay   = 100
	testRGB        = 0xAABBCC
	testWireColor  = 3
	testMusicFlags = 1
	testReason     = "  spam  "
)

// Outgoing MS field indices once cccc_ic_support, looping_sfx, additive, effects and custom_blips are advertised:
// the outgoing wire is asymmetric to the incoming MS layout.
const (
	outShownameField     = protocol.MSMinimum
	outPairField         = outShownameField + 1
	outOffsetField       = outPairField + 1
	outImmediateField    = outOffsetField + 1
	outLoopingField      = outImmediateField + 1
	outScreenshakeField  = outLoopingField + 1
	outFrameShakeField   = outScreenshakeField + 1
	outFrameRealizeField = outFrameShakeField + 1
	outFrameSFXField     = outFrameRealizeField + 1
	outAdditiveField     = outFrameSFXField + 1
	outEffectsField      = outAdditiveField + 1
	outBlipField         = outEffectsField + 1
	outSlideField        = outBlipField + 1
)

func TestSendICBuildsPacketAndUpdatesDraft(t *testing.T) {
	tb, wire := newTestTab(AlertRules{Showname: "Saved"}, nil)
	tb.Session.Features = protocol.ParseFeatures([]string{
		protocol.FeatureCCCCIC, protocol.FeatureEffects, protocol.FeatureLoopingSFX,
		protocol.FeatureAdditive, protocol.FeatureCustomBlips,
	})
	tb.Session.MyCharID = 0
	tb.Draft.Char = "Phoenix"
	tb.Draft.Side = "def"
	tb.Draft.IC = "Hello"
	tb.Draft.ICColor = testSendColor
	tb.Draft.ICPreanim = true
	tb.Draft.ICShout = protocol.ShoutObjection
	tb.Draft.ICSlide, tb.Draft.ICRealize, tb.Draft.ICShake = true, true, true
	tb.Draft.SFXChoice = 1
	tb.Draft.EvidenceID, tb.Draft.EvidencePresent = testEvidenceID, true
	tb.Draft.Flip = true
	tb.Draft.PairOffX, tb.Draft.PairOffY = testOffsetX, testOffsetY

	opts := SendICOptions{
		Emote: courtroom.Emote{
			Anim: "point", Preanim: "point", Mod: protocol.EmoteModPreanim, DeskMod: protocol.DeskShow,
			SFXName: "slam", SFXDelay: testSFXDelay, SFXLoop: true, Blip: "blip1",
			FrameShake: "fs", FrameRealize: "fr", FrameSFX: "fx",
		},
		SFXChoices:    []string{"", "custom.wav"},
		SavedShowname: "Nick",
		PairWith:      testPairUID,
		PairOrder:     testPairOrder,
		Look:          "look",
		TextEffects:   "effect",
		Effects:       "fx|folder|0",
		Reset:         SendOptions{ResetPreanim: true, ResetSFX: true, ResetOverlay: true},
	}
	if !tb.SendIC(opts) {
		t.Fatal("SendIC refused a valid send")
	}
	if len(wire.packets) != 1 || wire.packets[0].Header != "MS" {
		t.Fatalf("sent = %+v, want one MS", wire.packets)
	}
	p := wire.packets[0]
	checks := map[int]string{
		protocol.MSDeskMod:      strconv.Itoa(protocol.DeskShow),
		protocol.MSPreEmote:     "point",
		protocol.MSCharName:     "Phoenix",
		protocol.MSEmote:        "point",
		protocol.MSMessage:      "Hello",
		protocol.MSSide:         "def",
		protocol.MSSFXName:      "custom.wav",
		protocol.MSEmoteMod:     strconv.Itoa(protocol.EmoteModPreanim),
		protocol.MSCharID:       "0",
		protocol.MSSFXDelay:     strconv.Itoa(testSFXDelay),
		protocol.MSObjectionMod: strconv.Itoa(protocol.ShoutObjection),
		protocol.MSEvidenceID:   strconv.Itoa(testEvidenceID),
		protocol.MSFlip:         "1",
		protocol.MSRealization:  "1",
		protocol.MSTextColor:    strconv.Itoa(testSendColor),
		outShownameField:        "Nick",
		outPairField:            "1^1",
		outEffectsField:         "fx|folder|0",
		outBlipField:            "blip1",
		outSlideField:           "1",
	}
	for idx, want := range checks {
		if got := p.Field(idx); got != want {
			t.Errorf("MS field %d = %q, want %q", idx, got, want)
		}
	}
	if tb.Draft.ICPendingSent != "Hello" || tb.Draft.IC != "Hello" {
		t.Errorf("draft pending/box = %q/%q, want kept until echo", tb.Draft.ICPendingSent, tb.Draft.IC)
	}
	if tb.Draft.ICSlide || tb.Draft.ICRealize || tb.Draft.ICShake || tb.Draft.ICShout != 0 {
		t.Errorf("one-shot arms = %v/%v/%v/%d, want cleared", tb.Draft.ICSlide, tb.Draft.ICRealize, tb.Draft.ICShake, tb.Draft.ICShout)
	}
	if tb.Draft.ICPreanim || tb.Draft.SFXChoice != 0 || !tb.Draft.EvidencePresent {
		t.Errorf("sticky/evidence after send = pre %v sfx %d evidence %v", tb.Draft.ICPreanim, tb.Draft.SFXChoice, tb.Draft.EvidencePresent)
	}
}

func TestSendICMutedBlankpostAndColours(t *testing.T) {
	t.Run("muted keeps the draft and logs", func(t *testing.T) {
		tb, wire := newTestTab(AlertRules{}, nil)
		tb.Session.MyCharID = 0
		tb.Session.Muted = true
		tb.Draft.IC = "hello"
		if tb.SendIC(SendICOptions{PairWith: protocol.UnpairedCharID}) {
			t.Fatal("muted SendIC reported sent")
		}
		if len(wire.packets) != 0 || tb.Draft.IC != "hello" || tb.Draft.ICPendingSent != "" {
			t.Errorf("muted send = packets %d box %q pending %q", len(wire.packets), tb.Draft.IC, tb.Draft.ICPendingSent)
		}
		if ooc := tb.Logs.OOC(); len(ooc) != 1 || !strings.Contains(ooc[0].Text, "muted") {
			t.Errorf("muted OOC log = %+v", ooc)
		}
	})

	t.Run("blankpost and default emote", func(t *testing.T) {
		tb, wire := newTestTab(AlertRules{}, nil)
		tb.Session.MyCharID = 0
		tb.Draft.Char = "Phoenix"
		if !tb.SendIC(SendICOptions{PairWith: protocol.UnpairedCharID}) {
			t.Fatal("blankpost send refused")
		}
		p := wire.packets[0]
		if p.Field(protocol.MSMessage) != blankpostText || p.Field(protocol.MSPreEmote) != noPreanim ||
			p.Field(protocol.MSEmote) != defaultEmoteAnim || p.Field(protocol.MSSFXName) != silentSFX ||
			p.Field(protocol.MSSide) != defaultSide {
			t.Errorf("blankpost fields = msg %q pre %q emote %q sfx %q side %q",
				p.Field(protocol.MSMessage), p.Field(protocol.MSPreEmote), p.Field(protocol.MSEmote),
				p.Field(protocol.MSSFXName), p.Field(protocol.MSSide))
		}
	})

	t.Run("caller colour and custom hex", func(t *testing.T) {
		tb, wire := newTestTab(AlertRules{}, nil)
		tb.Session.MyCharID = 0
		tb.Draft.Char = "Phoenix"
		tb.Draft.IC = "coloured"
		tb.SendIC(SendICOptions{PairWith: protocol.UnpairedCharID, ColorMarkup: "\\cr", WireColor: testWireColor})
		if p := wire.packets[0]; p.Field(protocol.MSMessage) != "\\crcoloured" || p.Field(protocol.MSTextColor) != strconv.Itoa(testWireColor) {
			t.Errorf("colour wrap = %q/%q", p.Field(protocol.MSMessage), p.Field(protocol.MSTextColor))
		}
		tb.Draft.IC = "hexed"
		tb.Draft.ICCustomOn = true
		tb.Draft.ICCustomRGB = testRGB
		tb.Draft.ICColor = testSendColor
		tb.SendIC(SendICOptions{PairWith: protocol.UnpairedCharID})
		p := wire.packets[1]
		if !strings.HasPrefix(p.Field(protocol.MSMessage), "\\c#aabbcc") || p.Field(protocol.MSTextColor) != strconv.Itoa(testSendColor) {
			t.Errorf("custom hex = %q/%q", p.Field(protocol.MSMessage), p.Field(protocol.MSTextColor))
		}
	})

	t.Run("sfx idle promotion", func(t *testing.T) {
		tb, wire := newTestTab(AlertRules{}, nil)
		tb.Session.MyCharID = 0
		tb.Draft.Char = "Phoenix"
		tb.Draft.IC = "ding"
		tb.Draft.SFXChoice = 1
		opts := SendICOptions{
			PairWith:   protocol.UnpairedCharID,
			SFXChoices: []string{"", "ding.wav"},
			SFXOnIdle:  true,
			Emote:      courtroom.Emote{Anim: "normal", Preanim: "normal", Mod: protocol.EmoteModIdle, DeskMod: protocol.DeskShow},
		}
		tb.SendIC(opts)
		p := wire.packets[0]
		if p.Field(protocol.MSEmoteMod) != strconv.Itoa(protocol.EmoteModPreanim) ||
			p.Field(protocol.MSPreEmote) != "" || p.Field(protocol.MSSFXDelay) != "0" || p.Field(protocol.MSSFXName) != "ding.wav" {
			t.Errorf("promoted fields = mod %q pre %q delay %q sfx %q",
				p.Field(protocol.MSEmoteMod), p.Field(protocol.MSPreEmote), p.Field(protocol.MSSFXDelay), p.Field(protocol.MSSFXName))
		}
	})
}

func TestSendOOCSendsAndRecalls(t *testing.T) {
	tb, wire := newTestTab(AlertRules{}, nil)
	tb.Draft.OOCName = "Mod"
	tb.Draft.OOC = "hello"
	if !tb.SendOOC() {
		t.Fatal("SendOOC refused a non-blank line")
	}
	if len(wire.packets) != 1 || wire.packets[0].Header != "CT" ||
		wire.packets[0].Field(0) != "Mod" || wire.packets[0].Field(1) != "hello" {
		t.Fatalf("OOC packet = %+v", wire.packets)
	}
	if tb.Draft.OOC != "" {
		t.Errorf("OOC box after send = %q, want empty", tb.Draft.OOC)
	}
	if !tb.Draft.RecallOOC(true) || tb.Draft.OOC != "hello" {
		t.Errorf("OOC recall = %q", tb.Draft.OOC)
	}
	tb.Draft.OOC = "   "
	if tb.SendOOC() || len(wire.packets) != 1 {
		t.Error("blank OOC was sent")
	}
	tb.Draft.OOCName = ""
	tb.Draft.OOC = "named"
	tb.SendOOC()
	if got := wire.packets[1].Field(0); got != defaultOOCName {
		t.Errorf("blank OOC name sent as %q, want %q", got, defaultOOCName)
	}
}

func TestSendPMSendsAndMirrorsThread(t *testing.T) {
	tb, wire := newTestTab(AlertRules{}, nil)
	tb.Draft.OOCName = "Mod"
	tb.Draft.PMTarget = "Maya"
	tb.Draft.PM = "hi"
	if !tb.SendPM() {
		t.Fatal("SendPM refused a valid message")
	}
	p := wire.packets[0]
	if p.Header != "CT" || p.Field(1) != "/pm Maya hi" {
		t.Fatalf("fallback-name PM packet = %+v", p)
	}
	if pms := tb.Logs.PM("maya"); len(pms) != 1 || !pms[0].FromMe || pms[0].Text != "hi" {
		t.Errorf("PM thread = %+v", pms)
	}
	if tb.Draft.PM != "" || tb.Draft.PMTarget != "Maya" {
		t.Errorf("PM draft after send = %q/%q", tb.Draft.PMTarget, tb.Draft.PM)
	}

	tb2, wire2 := newTestTab(AlertRules{}, nil)
	tb2.Draft.OOCName = "Mod"
	tb2.Session.HandlePacket(protocol.NewPacket("PU", "7", "2", "Maya"))
	tb2.Draft.PMTarget = "Maya"
	tb2.Draft.PM = "yo"
	if !tb2.SendPM() {
		t.Fatal("SendPM with roster refused")
	}
	if got := wire2.packets[0].Field(1); got != "/pm 7 yo" {
		t.Errorf("roster-resolved PM = %q, want /pm 7 yo", got)
	}
}

func TestSendMusicBuildsMC(t *testing.T) {
	tb, wire := newTestTab(AlertRules{Showname: "Saved"}, nil)
	tb.Session.Features = protocol.ParseFeatures([]string{protocol.FeatureCCCCIC, protocol.FeatureEffects})
	tb.Session.MyCharID = 0
	if !tb.SendMusic("trial.opus", testMusicFlags) {
		t.Fatal("SendMusic refused a non-empty track")
	}
	p := wire.packets[0]
	if p.Header != "MC" || p.Field(0) != "trial.opus" || p.Field(1) != "0" ||
		p.Field(2) != "Saved" || p.Field(3) != strconv.Itoa(testMusicFlags) {
		t.Fatalf("MC packet = %+v", p)
	}
	if tb.SendMusic("   ", 0) || len(wire.packets) != 1 {
		t.Error("blank track was requested")
	}
}

func TestSendModCallBuildsZZAndLogs(t *testing.T) {
	tb, wire := newTestTab(AlertRules{DetailedLog: true}, nil)
	tb.Session.Features = protocol.ParseFeatures([]string{protocol.FeatureModcallReason})
	if !tb.SendModCall(testReason) {
		t.Fatal("SendModCall refused")
	}
	p := wire.packets[0]
	if p.Header != "ZZ" || p.Field(0) != strings.TrimSpace(testReason) || p.Field(1) != strconv.Itoa(protocol.UnpairedCharID) {
		t.Errorf("reasoned ZZ = %+v", p)
	}
	if ooc := tb.Logs.OOC(); len(ooc) != 1 || ooc[0].Text != modcallOOCLine {
		t.Errorf("modcall confirmation = %+v", ooc)
	}

	tb2, wire2 := newTestTab(AlertRules{}, nil)
	if !tb2.SendModCall("") {
		t.Fatal("bare SendModCall refused")
	}
	if p := wire2.packets[0]; p.Header != "ZZ" || len(p.Fields) != 0 {
		t.Errorf("bare ZZ = %+v, want no fields", p)
	}
}

func TestSendICCustomShoutAndEffectsField(t *testing.T) {
	tb, wire := newTestTab(AlertRules{}, nil)
	tb.Session.Features = protocol.ParseFeatures([]string{
		protocol.FeatureCustomObjections, protocol.FeatureEffects, protocol.FeatureCCCCIC,
		protocol.FeatureLoopingSFX, protocol.FeatureAdditive, protocol.FeatureCustomBlips,
	})
	tb.Session.MyCharID = 0
	tb.Draft.Char = "Phoenix"
	tb.Draft.IC = "Take this!"
	tb.Draft.ICShout = protocol.ShoutCustom
	tb.Draft.ICEffect = courtroom.TextEffectShake
	opts := SendICOptions{
		PairWith:        protocol.UnpairedCharID,
		CustomShoutFile: "custom.wav",
		Effects:         "fx|folder|0",
	}
	tb.SendIC(opts)
	p := wire.packets[0]
	if p.Field(protocol.MSObjectionMod) != "4&custom.wav" {
		t.Errorf("custom shout = %q, want 4&custom.wav", p.Field(protocol.MSObjectionMod))
	}
	if p.Field(protocol.MSMessage) != "Take this!" {
		t.Errorf("effect markup was not stripped into the wire text: %q", p.Field(protocol.MSMessage))
	}
	if p.Field(outEffectsField) != "fx|folder|0" {
		t.Errorf("effects field = %q", p.Field(outEffectsField))
	}
}

// appendOOC must strip the display sidechannel and cap a long line in runes, as the IC log path does.
func TestAppendOOCCapsLongLineAndStripsTail(t *testing.T) {
	tb, _ := newTestTab(AlertRules{}, nil)
	long := strings.Repeat("é", oocLineCap*2)
	tb.appendOOC(long, "Nick", false)
	got := tb.Logs.OOC()
	if len(got) != 1 {
		t.Fatalf("OOC entries = %d, want 1", len(got))
	}
	if n := utf8.RuneCountInString(got[0].Text); n > oocLineCap+1 {
		t.Errorf("stored line = %d runes, want at most %d plus ellipsis", n, oocLineCap)
	}
	if !utf8.ValidString(got[0].Text) {
		t.Error("capping split a UTF-8 rune")
	}
}
