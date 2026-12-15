package tab

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/text"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

const (
	defaultEmoteAnim = "normal"
	noPreanim        = "-"
	silentSFX        = "1"
	blankpostText    = " "
	defaultOOCName   = "AsyncAO"
	mutedOOCLine     = "[SERVER] You're muted — that message wasn't sent."
	modcallOOCLine   = "CLIENT: Moderator called."
	pmCommandPrefix  = "/pm "
	hexColorMask     = 0xFFFFFF
	hexColorWidth    = 6
)

// SendICOptions are the caller-resolved values SendIC needs beyond the tab's Draft and session state.
type SendICOptions struct {
	// Emote is the selected emote's char.ini data; an empty Anim sends the default normal idle emote.
	Emote courtroom.Emote
	// SFXChoices is the IC-bar sound picker, row 0 being "auto" as Draft.SFXChoice assumes.
	SFXChoices []string
	// Blip is the character's default blip set, used when the emote names none.
	Blip string
	// SavedShowname is the saved showname used when Draft.Showname is blank.
	SavedShowname string
	// PairWith and PairOrder are the pairing fields the caller resolved from the tab's pairing state.
	PairWith  int
	PairOrder int
	// Look and TextEffects are the caller-resolved MEX values; empty Look/TextEffects are sent unset.
	Look        string
	TextEffects string
	// Effects is the caller-resolved Effects wire field ("" for none).
	Effects string
	// CustomShoutFile is the picked custom interjection's filename for protocol.ShoutCustom.
	CustomShoutFile string
	// ColorMarkup and WireColor are the caller-resolved colour wrapper and wire text_colour; an empty ColorMarkup
	// leaves Draft.ICColor in charge, except Draft.ICCustomOn's hex markup.
	ColorMarkup string
	WireColor   int
	// ResolveMidEmote expands :emote: shortcodes in the draft text; nil leaves them literal.
	ResolveMidEmote func(stem string) (courtroom.MidEmote, bool)
	// SFXOnIdle promotes an idle or zoom emote when a sound pick is armed, as AO2's sfx_on_idle does.
	SFXOnIdle bool
	// Reset says which sticky picks the send clears; it is applied to Draft by Draft.SendIC.
	Reset SendOptions
}

// SendIC builds and sends the outgoing MS from Draft and session state, then records the send in Draft.
func (t *Tab) SendIC(opts SendICOptions) bool {
	if t.Session == nil {
		return false
	}
	shout := t.Draft.ICShout
	text := strings.TrimSpace(t.Draft.IC)
	text = courtroom.ExpandMidTextShortcodes(text, opts.ResolveMidEmote)
	if text == "" && shout == 0 {
		text = blankpostText
	}
	if t.Session.MyCharID < 0 {
		return false
	}
	if t.Session.Muted {
		t.appendOOC(mutedOOCLine, "", false)
		return false
	}
	emote := opts.Emote
	if emote.Anim == "" {
		emote = defaultEmote()
	}
	hasPre := emoteHasPreanim(&emote)
	sfxName := outgoingSFXName(&emote, t.Draft.ICPreanim, t.Draft.SFXChoice, opts.SFXChoices)
	emoteMod := protocol.NormalizeOutgoingEmoteMod(emote.Mod, hasPre, t.Draft.ICPreanim, false, t.Session.Features)
	preEmote, sfxDelay := emote.Preanim, emote.SFXDelay
	if m, promoted := sfxIdlePromotion(emoteMod, t.Draft.SFXChoice, opts.SFXOnIdle, t.Session.Features.Has(protocol.FeaturePrezoom)); promoted {
		emoteMod, preEmote, sfxDelay = m, "", 0
	}
	blip := emote.Blip
	if blip == "" {
		blip = opts.Blip
	}
	text = applyStickyEffect(text, t.Draft.ICEffect)
	text, effectSpans := courtroom.ParseTextEffects(text)
	if strings.TrimSpace(text) == "" && shout == 0 {
		text, effectSpans = blankpostText, nil
	}
	msgColor := t.Draft.ICColor
	if opts.ColorMarkup != "" {
		text = opts.ColorMarkup + text
		msgColor = opts.WireColor
	} else if t.Draft.ICCustomOn {
		text = fmt.Sprintf("\\c#%0*x%s", hexColorWidth, t.Draft.ICCustomRGB&hexColorMask, text)
	}
	if t.Draft.ICAdditive {
		text = courtroom.AdditiveOutgoingLeadingSpace(text)
	}
	textEffects := opts.TextEffects
	if textEffects == "" && t.Session.Features.Has(protocol.FeatureMessageExtras) && len(effectSpans) > 0 {
		textEffects = courtroom.WriteTextEffects(text, courtroom.SentSpans(text, effectSpans))
	}
	showname := t.Draft.EffectiveShowname(firstNonEmpty(opts.SavedShowname, t.Rules.Showname))
	out := protocol.OutgoingMS{
		DeskMod:      emote.DeskMod,
		PreEmote:     preEmote,
		CharName:     t.activeCharName(),
		Emote:        emote.Anim,
		Message:      text,
		Side:         t.Draft.SideOrDefault(),
		SFXName:      sfxName,
		EmoteMod:     emoteMod,
		CharID:       t.Session.MyCharID,
		SFXDelay:     sfxDelay,
		Objection:    shout,
		EvidenceID:   t.Draft.OutgoingEvidenceID(),
		Flip:         t.Draft.Flip,
		Realization:  t.Draft.ICRealize,
		TextColor:    msgColor,
		Showname:     showname,
		PairWith:     opts.PairWith,
		PairOrder:    opts.PairOrder,
		OffsetX:      t.Draft.PairOffX,
		OffsetY:      t.Draft.PairOffY,
		Immediate:    t.Draft.OutgoingImmediate(),
		LoopingSFX:   emote.SFXLoop,
		Screenshake:  t.Draft.ICShake,
		FrameShake:   emote.FrameShake,
		FrameRealize: emote.FrameRealize,
		FrameSFX:     emote.FrameSFX,
		Additive:     t.Draft.ICAdditive,
		Effects:      opts.Effects,
		Blipname:     blip,
		Slide:        t.Draft.ICSlide,
		Look:         opts.Look,
		TextEffects:  textEffects,
		KFOCompat:    t.Session.KFOCompat(),
	}
	if shout == protocol.ShoutCustom && opts.CustomShoutFile != "" {
		out.CustomShout = opts.CustomShoutFile
	}
	t.Session.SendChat(out)
	t.Draft.SendIC(opts.Reset)
	return true
}

// SendOOC sends the OOC draft over Session and records it in the OOC recall ring.
func (t *Tab) SendOOC() bool {
	if t.Session == nil || strings.TrimSpace(t.Draft.OOC) == "" {
		return false
	}
	t.Session.SendOOC(t.oocName(), t.Draft.OOC)
	t.Draft.SendOOC()
	return true
}

// SendPM sends the private-message draft as "/pm <uid-or-name> <message>" and mirrors it into its thread.
func (t *Tab) SendPM() bool {
	if t.Session == nil {
		return false
	}
	msg := strings.TrimSpace(t.Draft.PM)
	target := strings.TrimSpace(t.Draft.PMTarget)
	if msg == "" || target == "" {
		return false
	}
	to := t.pmTargetUID(target)
	if to == "" {
		to = target
	}
	t.Session.SendOOC(t.oocName(), pmCommandPrefix+to+blankpostText+msg)
	key := t.pmThreadKey(target)
	if key != "" {
		t.Logs.AppendPM(key, PMLine{FromMe: true, Text: courtroom.StripSpriteStyle(msg), At: t.nowTime()})
	}
	t.Draft.PM = ""
	return true
}

// SendMusic requests a track with the given caller-resolved flags and the draft's showname.
func (t *Tab) SendMusic(track string, flags int) bool {
	if t.Session == nil || strings.TrimSpace(track) == "" {
		return false
	}
	t.Session.RequestMusicWithFlags(track, t.Draft.EffectiveShowname(t.Rules.Showname), flags)
	return true
}

// SendModCall calls a moderator with reason and logs the client confirmation line.
func (t *Tab) SendModCall(reason string) bool {
	if t.Session == nil {
		return false
	}
	t.Session.CallMod(strings.TrimSpace(reason))
	t.appendOOC(modcallOOCLine, "", false)
	return true
}

// defaultEmote is AO's fallback normal idle emote.
func defaultEmote() courtroom.Emote {
	return courtroom.Emote{Anim: defaultEmoteAnim, Preanim: noPreanim, DeskMod: protocol.DeskShow}
}

// emoteHasPreanim reports whether an emote has a usable pre-animation ("-" and "" mean none).
func emoteHasPreanim(e *courtroom.Emote) bool {
	return e.Preanim != "" && e.Preanim != noPreanim
}

// outgoingSFXName is the MS SFX_NAME field: silence sentinel unless Pre is on or a picker row overrides it.
func outgoingSFXName(emote *courtroom.Emote, pre bool, pickIdx int, picks []string) string {
	name := silentSFX
	if pre {
		name = emote.SFXName
	}
	if pickIdx > 0 && pickIdx < len(picks) {
		name = picks[pickIdx]
	}
	if name == "" {
		return silentSFX
	}
	return name
}

// sfxIdlePromotion is AO2's sfx_on_idle rewrite: a picked sound on an idle or zoom emote promotes the mod and
// blanks the pre name and delay so the sound is heard without an animation.
func sfxIdlePromotion(mod, pickIdx int, sfxOnIdle, prezoom bool) (int, bool) {
	if !sfxOnIdle || pickIdx <= 0 {
		return mod, false
	}
	switch mod {
	case protocol.EmoteModIdle:
		return protocol.EmoteModPreanim, true
	case protocol.EmoteModZoom:
		if !prezoom {
			return mod, false
		}
		return protocol.EmoteModPreanimZoom, true
	}
	return mod, false
}

// applyStickyEffect wraps text in the selected sticky Text FX tag when it can.
func applyStickyEffect(text string, effect uint8) string {
	tag := effectTagName(effect)
	if tag == "" || text == "" || text == blankpostText || strings.ContainsRune(text, '[') {
		return text
	}
	return "[" + tag + "]" + text + "[/" + tag + "]"
}

// effectTagName maps a sticky effect to its markup tag name, "" for none or unknown.
func effectTagName(e uint8) string {
	switch e {
	case courtroom.TextEffectShake:
		return "shake"
	case courtroom.TextEffectWave:
		return "wave"
	case courtroom.TextEffectRainbow:
		return "rainbow"
	case courtroom.TextEffectBounce:
		return "bounce"
	case courtroom.TextEffectSway:
		return "sway"
	case courtroom.TextEffectShiver:
		return "shiver"
	case courtroom.TextEffectWobble:
		return "wobble"
	case courtroom.TextEffectTremble:
		return "tremble"
	case courtroom.TextEffectFloat:
		return "float"
	case courtroom.TextEffectPulse:
		return "pulse"
	case courtroom.TextEffectGradient:
		return "gradient"
	case courtroom.TextEffectBlink:
		return "blink"
	case courtroom.TextEffectSparkle:
		return "sparkle"
	}
	return ""
}

// firstNonEmpty returns a when non-empty, else b.
func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// oocName is the OOC name outgoing commands carry, falling back to a stable default.
func (t *Tab) oocName() string {
	if name := strings.TrimSpace(t.Draft.OOCName); name != "" {
		return name
	}
	return defaultOOCName
}

// activeCharName is the character folder outgoing messages carry.
func (t *Tab) activeCharName() string {
	if name := t.Draft.ActiveChar(); name != "" {
		return name
	}
	return t.sessionCharName()
}

// oocLineCap is the rune cap of one stored OOC line.
const oocLineCap = 1024

// appendOOC appends one OOC log line (capped in runes, display tail stripped) and, when the detailed transcript is
// on, its transcript line.
func (t *Tab) appendOOC(line, speaker string, fromServer bool) {
	line = capOOCLine(line)
	t.Logs.AppendOOC(OOCLine{Text: line, Speaker: speaker, FromServer: fromServer})
	if t.Rules.DetailedLog && t.transcript != nil {
		t.transcript.WriteOOC(line)
	}
}

// capOOCLine strips the sprite-style display tail and caps the line at oocLineCap runes without splitting one.
func capOOCLine(line string) string {
	line = courtroom.StripSpriteStyle(line)
	if len(line) <= oocLineCap || utf8.RuneCountInString(line) <= oocLineCap {
		return line
	}
	return text.Truncate(line, oocLineCap) + "…"
}

// pmThreadKey canonicalises a PM partner to a lowercased thread key.
func (t *Tab) pmThreadKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// nowTime is the tab's clock, defaulting to the wall clock.
func (t *Tab) nowTime() time.Time {
	if t.now != nil {
		return t.now()
	}
	return time.Now()
}

// sessionCharName returns the character this tab is playing, or "" when none is selected.
func (t *Tab) sessionCharName() string {
	if t.Session == nil || t.Session.MyCharID < 0 || t.Session.MyCharID >= len(t.Session.Chars) {
		return ""
	}
	return t.Session.Chars[t.Session.MyCharID].Name
}

// pmTargetUID finds a target player's live UID by showname or character name, "" when not visible.
func (t *Tab) pmTargetUID(name string) string {
	if t.Session == nil {
		return ""
	}
	want := strings.ToLower(strings.TrimSpace(name))
	for _, p := range t.Session.Players() {
		if strings.ToLower(p.Showname) == want || strings.ToLower(p.Char) == want {
			return strconv.Itoa(p.ID)
		}
	}
	return ""
}
