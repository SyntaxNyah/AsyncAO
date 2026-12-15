package tab

import "strings"

// SentHistoryCap bounds each recall ring (IC and OOC), matching the client's recall depth.
const SentHistoryCap = 30

// defaultSide is the side AO falls back to when nothing has set one (AO2-Client current_or_default_side).
const defaultSide = "wit"

// SendOptions says which sticky picks a send drops, resolved by the caller from the player's preferences and the
// picked overlay effect. The zero value keeps every pick, AO2's sticky defaults.
type SendOptions struct {
	ResetPreanim bool
	ResetSFX     bool
	ResetOverlay bool
}

// Draft is one player-tab's drafts and the player's choices for the next message: the IC, OOC and private-message
// boxes, their sent history and recall, the message's colour and effects, the character, iniswap, position, showname
// and selected emote. The zero value is a fresh tab: empty boxes, no history, and row 0 of every picker, which is
// "auto"/"None". Preferences stay in config.Prefs; panels and scrolls stay with the screen.
type Draft struct {
	// IC is the IC box's live text. ICPendingSent is the IC text at send time: the box clears only when the server
	// echoes our message, since servers may swallow an MS sent inside a delay window.
	IC            string
	ICPendingSent string
	// OOC is shared by every OOC field; OOCName is this tab's OOC name.
	OOC     string
	OOCName string
	// PMTarget and PM are the private-message composer: the player being written to and the line being typed.
	PMTarget string
	PM       string

	// Char is the picked character folder; Iniswap is the worn override ("" = Char).
	Char    string
	Iniswap string
	// Side is our position from char.ini or /pos; SideFromINI is the character whose char.ini last set it, so a
	// reload of that same char.ini keeps the player's /pos.
	Side        string
	SideFromINI string
	// Showname is the in-courtroom showname box, which wins over the saved showname when non-blank.
	Showname string

	// ICColor is the outgoing MS text colour, ICExtColor a 1-based extended colour (0 = none) and ICCustomOn with
	// ICCustomRGB the free hex colour sent as inline \c#RRGGBB markup. Rainbow and Random stay in config.Prefs.
	ICColor     int
	ICExtColor  int
	ICCustomOn  bool
	ICCustomRGB int
	// ICImmediate is MS Immediate, shipped only together with ICPreanim (Pre): the emote's preanimation plays
	// without holding the text. ICPreanim follows each emote pick and the player may override it.
	ICImmediate bool
	ICPreanim   bool
	ICAdditive  bool
	// ICEffect is the sticky Text FX that wraps every message (0 = off).
	ICEffect uint8
	// ICSlide rides the next message; ICRealize and ICShake are the one-shot realization and screen-shake arms.
	ICSlide   bool
	ICRealize bool
	ICShake   bool
	// ICShout is the armed interjection on the next message (protocol.Shout*, 0 = none).
	ICShout int
	// SFXChoice and OverlayChoice are picker rows: row 0 is "auto" and "None" in both. The sound choice overrides
	// the emote's own sound on every send until set back to auto.
	SFXChoice     int
	OverlayChoice int
	// EvidenceID is the evidence to present, 1-based as on the wire (0 = none); EvidencePresent arms it for the
	// next message and EvidenceImage overrides the picture presenting shows.
	EvidenceID      int
	EvidencePresent bool
	EvidenceImage   string
	// EmoteIdx is the selected emote; Flip and the pair offsets ride the next message.
	EmoteIdx int
	Flip     bool
	PairOffX int
	PairOffY int

	icRing  sentRing
	oocRing sentRing
}

// sentRing is one recall ring: the sent lines oldest first, the position walked back from the newest (0 = the live
// draft) and the live draft stashed when the walk entered history.
type sentRing struct {
	hist  []string
	pos   int
	stash string
}

// record pushes a sent line onto the ring, skipping blank lines and consecutive duplicates, capping the ring at
// SentHistoryCap, and returns the walk to the live draft.
func (r *sentRing) record(raw string) {
	r.pos = 0
	t := strings.TrimSpace(raw)
	if t == "" {
		return // a blankpost has nothing to recall
	}
	if n := len(r.hist); n > 0 && r.hist[n-1] == t {
		return // don't stack the same line twice in a row
	}
	r.hist = appendBounded(r.hist, t, SentHistoryCap)
}

// walk steps input one line older (up) or newer (down), stashing the live draft on entry and putting it back when
// the walk passes the newest line. It reports whether the key was consumed, which needs a non-empty ring.
func (r *sentRing) walk(input *string, up bool) bool {
	if len(r.hist) == 0 {
		return false
	}
	if up {
		if r.pos == 0 {
			r.stash = *input
			r.pos = 1
		} else if r.pos < len(r.hist) {
			r.pos++
		}
	} else if r.pos > 0 {
		r.pos--
	}
	if r.pos == 0 {
		*input = r.stash
		return true
	}
	*input = r.hist[len(r.hist)-r.pos]
	return true
}

// SendIC records the IC draft as sent: it snapshots ICPendingSent for the echo, adds the line to the IC recall
// ring, clears the one-shot arms the message carried (slide, realization, screen shake, shout) and applies the
// sticky resets in o. The box keeps its text until the echo, and armed evidence stays armed until then too.
func (d *Draft) SendIC(o SendOptions) {
	d.icRing.record(d.IC)
	d.ICPendingSent = d.IC
	d.ICSlide, d.ICRealize, d.ICShake = false, false, false
	d.ICShout = 0
	if o.ResetPreanim {
		d.ICPreanim = false
	}
	if o.ResetSFX {
		d.SFXChoice = 0
	}
	if o.ResetOverlay {
		d.OverlayChoice = 0
	}
}

// NoteICEcho handles the server's echo of our own IC message: it strips the sent line from the head of the box,
// keeping anything typed during the round trip, and disarms evidence, which presenting consumes.
func (d *Draft) NoteICEcho() {
	d.IC = strings.TrimPrefix(d.IC, d.ICPendingSent)
	d.ICPendingSent = ""
	d.EvidencePresent = false
}

// SendOOC records the OOC line in its recall ring and clears the box; OOC has no echo, so it clears at once.
func (d *Draft) SendOOC() {
	d.oocRing.record(d.OOC)
	d.OOC = ""
}

// RecallIC walks the IC sent history on Up (older) or Down (newer), restoring the stashed live draft when the walk
// passes the newest line. It reports whether the key was consumed, so fields sharing an input act only once.
func (d *Draft) RecallIC(up bool) bool { return d.icRing.walk(&d.IC, up) }

// RecallOOC walks the OOC sent history, which is separate from the IC ring and shared by every OOC field.
func (d *Draft) RecallOOC(up bool) bool { return d.oocRing.walk(&d.OOC, up) }

// ActiveChar is the character folder outgoing messages use: the iniswap folder when one is worn, else the picked
// character.
func (d *Draft) ActiveChar() string {
	if d.Iniswap != "" {
		return d.Iniswap
	}
	return d.Char
}

// SetIniswap wears another character's folder ("" returns to the picked character) and starts again at the first
// emote, since a new folder brings a new emote list.
func (d *Draft) SetIniswap(name string) {
	d.Iniswap = name
	d.EmoteIdx = 0
}

// SelectEmote picks emote idx and lets Pre follow the pick: it turns on only when that emote has a usable
// preanimation, as AO2-Client's ui_pre does. The caller checks idx against the emote list.
func (d *Draft) SelectEmote(idx int, hasPreanim bool) {
	d.EmoteIdx = idx
	d.ICPreanim = hasPreanim
}

// SideOrDefault is the position outgoing messages carry: the player's side, or the wit side AO falls back to.
func (d *Draft) SideOrDefault() string {
	if d.Side != "" {
		return d.Side
	}
	return defaultSide
}

// SetSideFromINI takes the side a character's char.ini declares and remembers which character set it, keeping the
// player's /pos when the same character's char.ini is loaded again as a tab comes back to the screen.
func (d *Draft) SetSideFromINI(char, side string) {
	if side != "" && char != d.SideFromINI {
		d.Side = side
	}
	d.SideFromINI = char
}

// EffectiveShowname is the name outgoing messages carry: the courtroom override when filled, else the saved one.
func (d *Draft) EffectiveShowname(saved string) string {
	if s := strings.TrimSpace(d.Showname); s != "" {
		return s
	}
	return saved
}

// OutgoingImmediate is the MS Immediate field: on only when Immediate and Pre are both on, since the flag only
// qualifies a preanimation.
func (d *Draft) OutgoingImmediate() bool { return d.ICImmediate && d.ICPreanim }

// OutgoingEvidenceID is the evidence id the next message presents, 1-based as on the wire (0 = none): the armed
// selection, or 0 when nothing is armed.
func (d *Draft) OutgoingEvidenceID() int {
	if !d.EvidencePresent || d.EvidenceID <= 0 {
		return 0
	}
	return d.EvidenceID
}
