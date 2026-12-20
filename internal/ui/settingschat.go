package ui

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// drawSettingsChat: message timing, typing, casing alerts, callwords, and the ignore / mod sections.
func (a *App) drawSettingsChat(y, _ int32) int32 {
	c := a.ctx
	pad := a.formX
	w := a.formW2()

	y = a.settingsSection(y, w, "Group chat")
	gcBtn := a.d.Prefs.Load().GroupChatButton
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Show the Group Chat button in the courtroom (ON by default): a main button to open DMs & group chats with other AsyncAO players. It's always in Extras → Group Chat too."), pad, y, "Show the Group Chat button in the courtroom (ON by default): a main button to open DMs & group chats with other AsyncAO players. It's always in Extras → Group Chat too.", gcBtn); next != gcBtn {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				GroupChatButton =

				next

		})
	}
	y += 30

	y = a.settingsSection(y, w, "Text & typing")
	suggest := !a.d.Prefs.Load().HideCommandHints
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Suggest commands and their values while you type a / command in OOC (ON by default)"), pad, y, "Suggest commands and their values while you type a / command in OOC (ON by default)", suggest); next != suggest {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.HideCommandHints = !next })
	}
	y += 28
	// Hold-to-clear: hold a key (default Backspace, rebindable) to wipe a text box at once.
	hcOn, hcKey, hcMs := a.d.Prefs.Load().HoldClear()
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Hold a key to clear a text box (a fast wipe — no holding backspace char-by-char)"), pad, y, "Hold a key to clear a text box (a fast wipe — no holding backspace char-by-char)", hcOn); next != hcOn {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				HoldClearOn =

				next

		})
	}
	y += 28
	if hcOn {
		c.Text.Label(pad+16, y+4, "Clear key:", uikit.ColTextDim)
		keyLabel := hcKey
		if a.holdKeyArmed {
			keyLabel = "press a key…  (Esc cancels)"
		}
		if c.Widgets.Button(uikit.ID("App.drawSettingsChat").With(keyLabel), sdl.Rect{X: pad + 96, Y: y, W: 200, H: btnH}, keyLabel) {
			a.holdKeyArmed = !a.holdKeyArmed
		}
		if a.holdKeyArmed && c.Input.Key() != 0 {
			if c.Input.Key() != sdl.K_ESCAPE {
				a.d.Prefs.SetHoldClearKey(sdl.GetKeyName(c.Input.Key()))
			}
			a.holdKeyArmed = false
			c.Input.TakeKey() // consume — don't let the captured key act elsewhere
		}
		y += btnH + 6
		if next := a.sliderRow(y, uikit.ID("Hold time (ms)"), "  Hold time (ms)", hcMs, 100, config.MinHoldClearMs, config.MaxHoldClearMs); next != hcMs {
			a.d.Prefs.SetHoldClearMs(next)
		}
		c.Text.Label(pad+270, y+4, "how long to hold before it clears (default 1.5 s)", uikit.ColTextDim)
		y += 30
	}

	// Word delete (on by default): Ctrl+Backspace removes the whole preceding word; off, it does nothing in a field.
	wdOn := a.d.Prefs.Load().WordDelete
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Ctrl+Backspace deletes a word"), pad, y, "Ctrl+Backspace deletes a word", wdOn); next != wdOn {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.WordDelete = next })
	}
	y += 24
	c.Text.Label(pad+16, y, "In any text box. Off restores plain-key behavior.", uikit.ColTextDim)
	y += 22

	// Message timing (AO2-Client options.ini parity); applies live.
	c.Text.Label(pad, y, "Text speed — how the IC chatbox plays messages:", uikit.ColTextDim)
	y += 20
	crawl, stay, rate := a.d.Prefs.Load().Timing()
	crawl = a.sliderRow(y, uikit.ID("Text crawl ms"), "Text crawl ms", crawl, 5, config.MinTextCrawlMs, config.MaxTextCrawlMs)
	c.Text.Label(pad+270, y+4, "delay between letters (higher = slower, easier to read)", uikit.ColTextDim)
	y += 26
	stay = a.sliderRow(y, uikit.ID("Text stay ms"), "Text stay ms", stay, 100, 0, config.MaxTextStayMs)
	c.Text.Label(pad+270, y+4, "pause after a message finishes before the next plays", uikit.ColTextDim)
	y += 26
	rate = a.sliderRow(y, uikit.ID("Chat limit ms"), "Chat limit ms", rate, 100, 0, config.MaxChatRateLimitMs)
	c.Text.Label(pad+270, y+4, "smallest gap between YOUR sent messages (anti-spam)", uikit.ColTextDim)
	y += 30
	if c0, s0, r0 := a.d.Prefs.Load().Timing(); c0 != crawl || s0 != stay || r0 != rate {
		a.d.Prefs.SetTiming(crawl, stay, rate)
		a.applyTimingTo(a.activeState().room)
	}

	// Packed-room catch-up vs. the OG-client queue. OFF (default) = the original
	// AO2 client's queue: every line plays in full and in order, nothing cut off.
	// ON = webAO pacing: when 20 people talk at once, backlog messages skip their
	// animations so the stage tracks real-time, at the cost of lines flashing past.
	// The log keeps every line either way.
	cuOn, cuThresh := a.d.Prefs.Load().CatchUp()
	const cuLabel = "Catch up in packed rooms (OFF by default) — check for webAO pacing instead of the OG-client queue"
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat").With(cuLabel), pad, y, cuLabel, cuOn); next != cuOn {
		a.d.Prefs.SetCatchUp(next, cuThresh)
		a.applyTimingTo(a.activeState().room)
	}
	c.Tips.Tooltip(sdl.Rect{X: pad, Y: y, W: 22 + c.Text.Width(cuLabel), H: 16},
		"Off (default): the original AO2 client's queue — every IC message plays in full and in order (nothing cut off), but a roomful of webAO users can leave you minutes behind. On: in a packed room, queued messages skip their animations so chat stays at real-time — like webAO. The IC log keeps every line either way.")
	y += 26
	c.Text.Label(pad+22, y, "Unchecked (default): the original AO2 client's queue — every message plays out in full and in order, nothing skipped (busy webAO rooms may lag you).", uikit.ColTextDim)
	y += 18
	c.Text.Label(pad+22, y, "Checked: webAO pacing — in a busy room, backlog messages skip their animation to keep chat current (they can flash past).", uikit.ColTextDim)
	y += 22
	if cuOn {
		nt := a.numberRow(uikit.ID("App.drawSettingsChat/numberRow/Catch up after"), y, "Catch up after", cuThresh, 1, 1, 50)
		c.Text.Label(pad+270, y+4, "fast-forward once at least this many messages are waiting (1 = stay on the newest)", uikit.ColTextDim)
		if nt != cuThresh {
			a.d.Prefs.SetCatchUp(cuOn, nt)
			a.applyTimingTo(a.activeState().room)
		}
		y += 30
	}
	// Message-send extras shape the messages you type, so they sit with text and typing.
	re := a.d.Prefs.Load().RandomEmote
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Auto-random emote (OFF by default): every message picks a different emote from your character's set — for the lazy, and to show off more sprites"), pad, y, "Auto-random emote (OFF by default): every message picks a different emote from your character's set — for the lazy, and to show off more sprites", re); next != re {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.RandomEmote = next })
	}
	y += 26
	rmc := a.d.Prefs.Load().RandomMessageColor
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Random colour for each IC message (OFF by default): every message you send picks a random text colour — everyone sees it (standard colour field)"), pad, y, "Random colour for each IC message (OFF by default): every message you send picks a random text colour — everyone sees it (standard colour field)", rmc); next != rmc {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.RandomMessageColor = next })
	}
	y += 26
	rbw := a.d.Prefs.Load().RainbowMessages
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Rainbow IC messages (OFF by default): your text cycles the palette per letter (takes priority over random; renders on clients that read inline \\cr colour)"), pad, y, "Rainbow IC messages (OFF by default): your text cycles the palette per letter (takes priority over random; renders on clients that read inline \\cr colour)", rbw); next != rbw {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.RainbowMessages = next })
	}
	y += 26
	// 2.8 additive text (on by default): honour an incoming ADDITIVE=1 line (it appends to the previous message,
	// like AO2's additive_previous) and offer the Additive checkbox on servers that advertise it.
	add := a.d.Prefs.Load().AdditiveText
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Additive text (ON by default): let a message add to the previous one instead of replacing it (2.8 narration RP) — shows the Additive checkbox on servers that support it"), pad, y, "Additive text (ON by default): let a message add to the previous one instead of replacing it (2.8 narration RP) — shows the Additive checkbox on servers that support it", add); next != add {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				AdditiveText =

				next

		})

		if a.activeState().room != nil {
			a.activeState().room.AdditiveText = next // apply live
		}
	}
	y += 26

	y = a.settingsSection(y, w, "Chat log")
	// IC log depth: how many IC lines the on-screen log keeps; type a number, or press the infinity button for no cap.
	c.Text.Label(pad, y+4, "IC log depth:", uikit.ColText)
	depth := a.d.Prefs.Load().ICLogDepthVal
	depthFieldID := uikit.ID("iclogdepth")
	depthField := sdl.Rect{X: pad + 150, Y: y, W: 64, H: fieldH}
	if c.Focus.ID() != depthFieldID {
		switch depth {
		case config.ICLogDepthUnlimited:
			settings.logDepthBuf = ""
		case 0:
			settings.logDepthBuf = strconv.Itoa(icLogCap)
		default:
			settings.logDepthBuf = strconv.Itoa(depth)
		}
	}
	var depthEntered bool
	settings.logDepthBuf, depthEntered = c.Fields.TextField(depthFieldID, depthField, settings.logDepthBuf, "lines")
	if depthEntered {
		if n, err := strconv.Atoi(strings.TrimSpace(settings.logDepthBuf)); err == nil && n > 0 {
			a.d.Prefs.Update(func(
				sn *config.
					Settings) {

				sn.
					ICLogDepthVal =

					n

			})

		} else {
			a.d.Prefs.Update(func(
				sn *config.
					Settings) {

				sn.
					ICLogDepthVal =

					0

			})

			// blank or garbage goes back to the default
		}
		c.Focus.Blur()
	}
	c.Tips.Tooltip(depthField, "How many IC lines the on-screen log keeps before the oldest scrolls away. Type an exact number, or press ∞ to never cap it.")
	depthInf := sdl.Rect{X: depthField.X + depthField.W + 6, Y: y, W: 28, H: btnH}
	if depth == config.ICLogDepthUnlimited {
		c.Draw.Fill(sdl.Rect{X: depthInf.X - 2, Y: depthInf.Y - 2, W: depthInf.W + 4, H: depthInf.H + 4}, uikit.ColAccent)
	}
	if c.Widgets.Button(uikit.ID("App.drawSettingsChat/∞"), depthInf, "∞") {
		if depth == config.ICLogDepthUnlimited {
			a.d.Prefs.Update(func(
				sn *config.
					Settings) {

				sn.
					ICLogDepthVal =

					0

			})

		} else {
			a.d.Prefs.Update(func(
				sn *config.
					Settings) {

				sn.
					ICLogDepthVal =

					config.
						ICLogDepthUnlimited

			})

		}
	}
	c.Tips.Tooltip(depthInf, "Don't cap at all: keep every IC line for the whole session.")
	depthLbl := "default (" + strconv.Itoa(icLogCap) + " lines)"
	if depth == config.ICLogDepthUnlimited {
		depthLbl = "don't cap"
	} else if depth > 0 {
		depthLbl = strconv.Itoa(depth) + " lines"
	}
	c.Text.Label(depthInf.X+depthInf.W+8, y+4, depthLbl, uikit.ColAccent)
	y += 28

	// Per-area IC scrollback (opt-in): each visited area keeps its own log.
	areaScroll := a.d.Prefs.Load().PerAreaScroll
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Per-area chat scrollback (OFF by default): each area keeps its own IC log; switches when you click an area in the Areas list"), pad, y, "Per-area chat scrollback (OFF by default): each area keeps its own IC log; switches when you click an area in the Areas list", areaScroll); next != areaScroll {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				PerAreaScroll =

				next

		})

	}
	y += 26
	// Detailed transcript logging is opt-out. Existing configs are moved once by DetailedLogDefaultMigrated;
	// turning it off here sticks.
	detLog := a.d.Prefs.Load().DetailedLog
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Save the chat log to disk (ON by default): append every IC line to logs/transcript.log with timestamp, server, area, character + showname"), pad, y, "Save the chat log to disk (ON by default): append every IC line to logs/transcript.log with timestamp, server, area, character + showname", detLog); next != detLog {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				DetailedLog =

				next

		})

	}
	y += 26
	// Ghost text: the unreached tail of a message is drawn transparent, so the line keeps its final shape while typing.
	ghost := a.d.Prefs.Load().GhostCrawlText
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Ghost the text a message hasn't typed out yet (ON by default): the rest of the line shows faintly while it crawls, instead of the log growing a word at a time"), pad, y, "Ghost the text a message hasn't typed out yet (ON by default): the rest of the line shows faintly while it crawls, instead of the log growing a word at a time", ghost); next != ghost {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				GhostCrawlText =

				next

		})

	}
	y += 26
	// Auto-clip on modcall (opt-out): save the recent IC log when a modcall fires.
	clipMod := a.d.Prefs.Load().AutoClipModcall
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Auto-clip on modcall (ON by default): when a mod is called, save the last IC lines to logs/<server>/modcalls/ as evidence"), pad, y, "Auto-clip on modcall (ON by default): when a mod is called, save the last IC lines to logs/<server>/modcalls/ as evidence", clipMod); next != clipMod {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				AutoClipModcall =

				next

		})

	}
	y += 26
	// Show the full song URL in the "has played a song" log line instead of just the name.
	songURL := a.d.Prefs.Load().ShowSongURL
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Show the full song URL in the music log line (OFF by default): the whole link instead of just the song name"), pad, y, "Show the full song URL in the music log line (OFF by default): the whole link instead of just the song name", songURL); next != songURL {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.ShowSongURL = next })
	}
	y += 26
	// Smooth log scrolling (off by default, AO2 parity: the log snaps to a new line). It governs the follow only;
	// the wheel and scrollbar keep their own easing.
	const smoothLogLabel = "Smooth log scrolling (OFF by default): when a new IC message arrives the log jumps straight to it, like AO2. Turn on to glide instead."
	smoothLog := a.d.Prefs.Load().SmoothLogScroll
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat").With(smoothLogLabel), pad, y, smoothLogLabel, smoothLog); next != smoothLog {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.SmoothLogScroll = next })
	}
	c.Tips.Tooltip(sdl.Rect{X: pad, Y: y, W: 22 + c.Text.Width(smoothLogLabel), H: 16},
		"Only the automatic follow — the jump that keeps the newest message in view — is affected. Scrolling with the wheel or the scrollbar is unchanged.")
	y += 26

	y = a.settingsSection(y, w, "Area list")
	// Current-area highlight: the row you are in is coloured in the player list and mod dashboard; blank = green.
	c.Text.Label(pad, y+4, "Your area's colour:", uikit.ColTextDim)
	areaHex := a.d.Prefs.Load().AreaHighlightHex
	sw := sdl.Rect{X: pad + 160, Y: y + 1, W: 18, H: 18}
	c.Draw.Fill(sw, a.areaHighlightCol())
	c.Draw.Border(sw, uikit.ColTextDim)
	if next, _ := c.Fields.TextField(uikit.ID("areahicol"), sdl.Rect{X: pad + 186, Y: y, W: 110, H: fieldH}, areaHex, "rrggbb"); next != areaHex {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.AreaHighlightHex = next })
	}
	wheelLbl := "Wheel…"
	if a.activeScreen().showAreaWheel {
		wheelLbl = "Close"
	}
	if c.Widgets.Button(uikit.ID("App.drawSettingsChat").With(wheelLbl), sdl.Rect{X: pad + 306, Y: y - 1, W: 64, H: 22}, wheelLbl) {
		a.activeScreen().showAreaWheel = !a.activeScreen().showAreaWheel
	}
	c.Text.LabelClipped(pad+378, y+4, w-pad-378-uikit.ScrollBarW, "hex like 4ac96c — blank = the stock green; marks the area you're in", uikit.ColTextDim)
	y += 32
	if a.activeScreen().showAreaWheel {
		// The shared inline colour wheel (drawWheelPicker), writing back as hex; the extra button restores green.
		hi := a.areaHighlightCol()
		wheelY := y
		ny, hx := a.drawWheelPicker(uikit.ID("App.drawSettingsChat/areaWheel"), pad, wheelY, int(hi.R)<<16|int(hi.G)<<8|int(hi.B), func(rgb int) {
			{
				pv1 := fmt.Sprintf("%06x", rgb)
				a.d.Prefs.Update(func(sn *config.Settings) {
					sn.AreaHighlightHex = pv1
				})
			}
		})
		if c.Widgets.Button(uikit.ID("App.drawSettingsChat/Stock green"), sdl.Rect{X: hx, Y: wheelY + 42, W: 100, H: btnH}, "Stock green") {
			a.d.Prefs.Update(func(sn *config.Settings) { sn.AreaHighlightHex = "" })
		}
		y = ny
	}

	y = a.settingsSection(y, w, "Case alerts")
	// Case announcements (CASEA, tsuserver-family): subscribe by role.
	y = a.drawCasingRow(y)

	y = a.settingsSection(y, w, "Callwords")
	// Self-mention: treat your own showname / character name as a callword (whole word, never your own messages).
	// Honours the sound/toast/OS options below and the login-grace suppression.
	ms := a.d.Prefs.Load().MentionSelf
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Alert me when someone says my name (OFF by default): treats your showname + character as callwords, matched as whole words and never on your own lines"), pad, y, "Alert me when someone says my name (OFF by default): treats your showname + character as callwords, matched as whole words and never on your own lines", ms); next != ms {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				MentionSelf =

				next

		})

	}
	y += 30
	// Callwords manager: type a word (or paste "a, b, c") and Add; each shows with a x to remove.
	c.Text.Label(pad, y+4, "Add word(s):", uikit.ColTextDim)
	var callCommit bool
	settings.callAddInput, callCommit = c.Fields.TextField(uikit.ID("callwordadd"), sdl.Rect{X: pad + 130, Y: y, W: 400, H: fieldH}, settings.callAddInput, "your name, nickname… (comma-separates; flash + sound when seen in IC/OOC)")
	if c.Widgets.Button(uikit.ID("App.drawSettingsChat/+ Add"), sdl.Rect{X: pad + 540, Y: y, W: 70, H: btnH}, "+ Add") || callCommit {
		if n := a.d.Prefs.AddCallWord(settings.callAddInput); n > 0 {
			settings.callAddInput = ""
			settings.statusLine = fmt.Sprintf("Added %d callword(s).", n)
		} else {
			settings.statusLine = "Nothing added (blank, already listed, or at the 32-word cap)."
		}
	}
	y += 26
	// Whole-word match by default, trailing * for the loose prefix shorthand; one dim line keeps the layout.
	c.Text.Label(pad+130, y, "Matched as whole words — add a trailing * for a loose prefix (e.g. obj* catches \"objection\").", uikit.ColTextDim)
	y += 22
	if words := a.d.Prefs.Load().CallWords(); len(words) > 0 {
		for _, w := range words {
			if c.Widgets.Button(uikit.ID("App.drawSettingsChat/×"), sdl.Rect{X: pad + 28, Y: y, W: 20, H: 18}, "×") {
				a.d.Prefs.RemoveCallWord(w)
			}
			c.Text.LabelClipped(pad+56, y+1, 320, w, uikit.ColText)
			y += 24
		}
	} else {
		c.Text.Label(pad+28, y+1, "No callwords yet — add your name to get pinged when it's said.", uikit.ColTextDim)
		y += 24
	}
	y += 6
	c.Text.Label(pad, y+4, "Callword sound:", uikit.ColTextDim)
	if next, _ := c.Fields.TextField(uikit.ID("cwsound"), sdl.Rect{X: pad + 130, Y: y, W: 480, H: fieldH}, a.d.Prefs.Load().CallwordSoundFile, "custom .wav/.ogg/.mp3/.opus path (blank = built-in ping)"); next != a.d.Prefs.Load().CallwordSoundFile {
		a.d.Prefs.SetCallwordSoundPath(next)
	}
	y += 32
	if c.Widgets.Button(uikit.ID("App.drawSettingsChat/Test sound"), sdl.Rect{X: pad + 120, Y: y, W: 130, H: btnH}, "Test sound") {
		// Play exactly what a callword alert fires: the custom file if set, else the built-in ping.
		if f := a.d.Prefs.Load().CallwordSoundFile; f != "" {
			a.d.Audio.PlayFile(f)
		} else {
			a.d.Audio.PlayAlert()
		}
	}
	c.Text.Label(pad+260, y+6, "play the alert sound now to check it works", uikit.ColTextDim)
	y += 34
	ct := a.d.Prefs.Load().CallwordToast
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Toast when a callword is heard (ON by default): a popup names the word, like the modcall toast."), pad, y, "Toast when a callword is heard (ON by default): a popup names the word, like the modcall toast.", ct); next != ct {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				CallwordToast =

				next

		})

	}
	y += 26
	cot := a.d.Prefs.Load().CallwordOSToast
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Also pop a DESKTOP (OS) notification when AsyncAO is in the background (OFF by default; Windows; rate-limited)"), pad+16, y, "Also pop a DESKTOP (OS) notification when AsyncAO is in the background (OFF by default; Windows; rate-limited)", cot); next != cot {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				CallwordOSToast =

				next

		})

	}
	y += 26
	cooc := a.d.Prefs.Load().CallwordsOOC
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Check OOC messages for callwords too (OFF by default — IC only; on = also ping on OOC, e.g. someone typing your room ID)"), pad, y, "Check OOC messages for callwords too (OFF by default — IC only; on = also ping on OOC, e.g. someone typing your room ID)", cooc); next != cooc {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				CallwordsOOC =

				next

		})

	}
	y += 30

	// AO2's four send-time options with AsyncAO's defaults. The three sticky ones govern Courtroom::reset_ui
	// (courtroom.cpp:2340, :2348, :2356), which clears each pick only when the option is off. AO2 ships them on;
	// AsyncAO ships them off so picks reset after every send, like the one-shot Screenshake/Realization arms.
	y = a.settingsSection(y, w, "Sending a message")
	y = a.settingsDesc(pad, y, "What the IC bar does to itself after you press Enter. These are Attorney Online's own options, shipped with AsyncAO's defaults (reset after every send).", uikit.ColTextDim)
	y += 6
	ssnd := a.d.Prefs.Load().StickySounds
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Sticky sounds (OFF by default): keep the SFX dropdown's pick after sending, instead of returning it to Default"), pad, y, "Sticky sounds (OFF by default): keep the SFX dropdown's pick after sending, instead of returning it to Default", ssnd); next != ssnd {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.StickySounds = next })
	}
	y += 26
	sfxx := a.d.Prefs.Load().StickyEffects
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Sticky effects (OFF by default): keep the effects dropdown's pick after sending. Off, an effect clears unless it declares itself sticky in effects.ini"), pad, y, "Sticky effects (OFF by default): keep the effects dropdown's pick after sending. Off, an effect clears unless it declares itself sticky in effects.ini", sfxx); next != sfxx {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.StickyEffects = next })
	}
	y += 26
	spre := a.d.Prefs.Load().StickyPreanims
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Sticky preanims (OFF by default): leave the Pre checkbox ticked after sending, instead of clearing it"), pad, y, "Sticky preanims (OFF by default): leave the Pre checkbox ticked after sending, instead of clearing it", spre); next != spre {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.StickyPreanims = next })
	}
	y += 26
	soi := a.d.Prefs.Load().SFXOnIdle
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Always send SFX (OFF by default): play a hand-picked sound even with Pre unticked"), pad, y, "Always send SFX (OFF by default): play a hand-picked sound even with Pre unticked", soi); next != soi {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.SFXOnIdle = next })
	}
	y += 26
	y = a.settingsDesc(pad, y, "AO plays a message's sound off its pre-animation stage, so a line sent with Pre unticked is silent at everyone else's client no matter which SFX you picked. On, the message is marked as having a pre-animation with an empty animation name and no delay, which is how the sound gets heard without anything actually playing. This is Attorney Online's own \"Always Send SFX\"; it ships off there too.", uikit.ColTextDim)
	y += 10

	y = a.settingsSection(y, w, "Messages & connection")
	mc := a.d.Prefs.Load().MessageCounter
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Show a character count by the IC box (ON by default): turns red past ~256 chars, where many servers truncate."), pad, y, "Show a character count by the IC box (ON by default): turns red past ~256 chars, where many servers truncate.", mc); next != mc {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				MessageCounter =

				next

		})

	}
	y += 26

	ts := a.d.Prefs.Load().ICTimestamps
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Show local timestamps in the IC log (OFF by default): prefixes each line with the time it arrived, so you can see when people spoke."), pad, y, "Show local timestamps in the IC log (OFF by default): prefixes each line with the time it arrived, so you can see when people spoke.", ts); next != ts {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				ICTimestamps =

				next

		})

	}
	y += 26

	ar := a.d.Prefs.Load().AutoReconnect
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Auto-reconnect after a dropped connection (OFF by default): a drop otherwise returns you to the lobby to click Reconnect. When ON, retries the last server with backoff (which re-runs the join handshake, so you land at character select). A deliberate Disconnect never reconnects; the manual Reconnect button always works."), pad, y, "Auto-reconnect after a dropped connection (OFF by default): a drop otherwise returns you to the lobby to click Reconnect. When ON, retries the last server with backoff (which re-runs the join handshake, so you land at character select). A deliberate Disconnect never reconnects; the manual Reconnect button always works.", ar); next != ar {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				AutoReconnect =

				next

		})
		a.applyAutoReconnectPref(next)
	}
	y += 26

	idc := a.d.Prefs.Load().InstantDisconnect
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Instant disconnect (OFF by default): the Disconnect button asks for confirmation first, since it's easy to hit by accident. Turn this on to disconnect immediately with no prompt."), pad, y, "Instant disconnect (OFF by default): the Disconnect button asks for confirmation first, since it's easy to hit by accident. Turn this on to disconnect immediately with no prompt.", idc); next != idc {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				InstantDisconnect =

				next

		})

	}
	y += 26

	acl := a.d.Prefs.Load().AutoConnectOnLaunch
	lastName, lastURL := a.d.Prefs.Load().LastServer()
	label := "Auto-connect to my last server on launch (OFF by default): opens straight onto the server you last used, even after a disconnect. Also bound to a Connect-to-last-server key (Controls tab)."
	if lastURL != "" {
		label = "Auto-connect on launch to \"" + lastName + "\" (OFF by default): your last server. Reconnect there with the Connect-to-last-server key (Controls tab) too."
	}
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat").With(label), pad, y, label, acl); next != acl {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				AutoConnectOnLaunch =

				next

		})

	}
	y += 30

	y = a.settingsSection(y, w, "Sound effects")
	// Per-SFX mute: silence an emote sound effect by name; the last one heard gets a one-click toggle.
	if a.activeScreen().lastSFXName != "" {
		on := a.d.Prefs.Load().IsSFXMuted(a.activeScreen().lastSFXName)
		lbl := "Mute last SFX: " + a.activeScreen().lastSFXName
		if on {
			lbl = "Unmute last SFX: " + a.activeScreen().lastSFXName
		}
		if c.Widgets.Button(uikit.ID("App.drawSettingsChat").With(lbl), sdl.Rect{X: pad, Y: y, W: c.Text.Width(lbl) + 20, H: btnH}, lbl) {
			if on {
				a.d.Prefs.UnmuteSFX(a.activeScreen().lastSFXName)
			} else {
				a.d.Prefs.MuteSFX(a.activeScreen().lastSFXName)
			}
		}
		y += 30
	} else {
		c.Text.Label(pad, y+2, "Per-SFX mute: the last emote sound effect you hear gets a one-click Mute button here.", uikit.ColTextDim)
		y += 26
	}
	if list := a.d.Prefs.Load().MutedSFXList(); len(list) > 0 {
		c.Text.Label(pad, y+2, "Muted sound effects (× to unmute):", uikit.ColTextDim)
		y += 22
		for _, name := range list {
			if c.Widgets.Button(uikit.ID("App.drawSettingsChat/×"), sdl.Rect{X: pad + 12, Y: y, W: 20, H: 18}, "×") {
				a.d.Prefs.UnmuteSFX(name)
			}
			c.Text.LabelClipped(pad+40, y+1, 360, name, uikit.ColText)
			y += 24
		}
		y += 6
	}

	// Per-character blip volume: the scale multiplies the global blip volume (100% = no change). The last speaker
	// gets a quick slider; adjusted characters are listed below with a x that resets to 100%.
	c.Text.Label(pad, y+2, "Per-character blip volume (typing-sound loudness, 100% = unchanged):", uikit.ColTextDim)
	y += 22
	if a.activeScreen().lastBlipChar != "" {
		cur := a.d.Prefs.Load().BlipVolumeFor(a.activeScreen().lastBlipChar)
		if nv := a.volumeRow(y, uikit.ID("Last speaker volume"), "Last speaker — "+a.activeScreen().lastBlipChar, cur); nv != cur {
			a.d.Prefs.SetBlipVolume(a.activeScreen().lastBlipChar, nv)
		}
		y += 28
	} else {
		c.Text.Label(pad+12, y+1, "The last character to speak gets a quick slider here.", uikit.ColTextDim)
		y += 24
	}
	if vols := a.d.Prefs.Load().BlipVolumes(); len(vols) > 0 {
		names := make([]string, 0, len(vols))
		for name := range vols {
			names = append(names, name)
		}
		sort.Strings(names) // stable row order (map iteration is random)
		for _, name := range names {
			if c.Widgets.Button(uikit.ID("App.drawSettingsChat/×"), sdl.Rect{X: pad + 12, Y: y, W: 20, H: 18}, "×") {
				a.d.Prefs.SetBlipVolume(name, 100) // reset to default (100% = unchanged)
			}
			c.Text.LabelClipped(pad+40, y+1, 124, name, uikit.ColText)
			track := sdl.Rect{X: pad + 170, Y: y + 1, W: 110, H: 16}
			if nv := int(c.Widgets.Slider(uikit.ID("blipvol:").With(name), track, int32(vols[name]), 100)); nv != vols[name] {
				a.d.Prefs.SetBlipVolume(name, nv)
			}
			c.Text.Label(track.X+track.W+8, y+1, fmt.Sprintf("%3d%%", vols[name]), uikit.ColAccent)
			y += 24
		}
		y += 6
	}

	y = a.settingsSection(y, w, "Ignored players")
	if a.activeState().serverKey == "" {
		c.Text.Label(pad, y+4, "Ignored: connect to a server to manage its ignore list.", uikit.ColTextDim)
		y += 30
	} else {
		c.Text.Label(pad, y+4, "Ignored:", uikit.ColText)
		if settings.ignoreKey != a.activeState().serverKey { // reload buffer per server
			settings.ignoreInput = strings.Join(a.d.Prefs.Load().ServerIgnored(a.activeState().serverKey), ", ")
			settings.ignoreKey = a.activeState().serverKey
		}
		var ignoreCommit bool
		settings.ignoreInput, ignoreCommit = c.Fields.TextField(uikit.ID("ignored"), sdl.Rect{X: pad + 130, Y: y, W: 400, H: fieldH}, settings.ignoreInput, "showname1, showname2, ... (saved per server)")
		if c.Widgets.Button(uikit.ID("App.drawSettingsChat/Save"), sdl.Rect{X: pad + 540, Y: y, W: 70, H: btnH}, "Save") || ignoreCommit {
			a.d.Prefs.SetServerIgnored(a.activeState().serverKey, strings.Split(settings.ignoreInput, ","))
			settings.statusLine = "Ignore list saved for this server."
		}
		y += 28
		c.Text.Label(pad+110, y, "Ignored players' IC + OOC are hidden entirely (no log, no sprite, no blip). Edit here to un-ignore someone who's left. Use the Ignore button on player rows too.", uikit.ColTextDim)
		y += 24
	}

	y = a.settingsSection(y, w, "Mod tools")
	// Mod-call desktop toast (for moderators).
	mct := a.d.Prefs.Load().ModcallToast
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat/Desktop notification on mod-call (OFF by default): pop a Windows toast when a modcall comes in — for mods who alt-tabbed away"), pad, y, "Desktop notification on mod-call (OFF by default): pop a Windows toast when a modcall comes in — for mods who alt-tabbed away", mct); next != mct {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				ModcallToast =

				next

		})

	}
	y += 28

	// Mod-command feedback sounds: fire when your own /ban /kick /mute lands in OOC, on mod actions you can see, and
	// when you are kicked or banned. Each has a toggle and optional custom file (blank = built-in).
	c.Text.Label(pad, y, "Mod-command SFX — play a sound when a ban / kick / mute happens (blank file = built-in default):", uikit.ColTextDim)
	y += 24
	type modSFXRow struct {
		label  string
		on     bool
		path   string
		action render.ModAction
		setOn  func(bool)
		setPth func(string)
	}
	for _, r := range []modSFXRow{
		{"Ban", a.d.Prefs.Load().ModBanSFX, a.d.Prefs.Load().ModBanSoundFile, render.ModBan, func(v bool) {
			a.d.Prefs.Update(func(sn *config.Settings) {
				sn.ModBanSFX = v
			})
		}, a.d.Prefs.SetModBanSoundPath},
		{"Kick", a.d.Prefs.Load().ModKickSFX, a.d.Prefs.Load().ModKickSoundFile, render.ModKick, func(v bool) {
			a.d.Prefs.Update(func(sn *config.Settings) {
				sn.ModKickSFX = v
			})
		}, a.d.Prefs.SetModKickSoundPath},
		{"Mute", a.d.Prefs.Load().ModMuteSFX, a.d.Prefs.Load().ModMuteSoundFile, render.ModMute, func(v bool) {
			a.d.Prefs.Update(func(sn *config.Settings) {
				sn.ModMuteSFX = v
			})
		}, a.d.Prefs.SetModMuteSoundPath},
	} {
		if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsChat").With(r.label), pad+16, y, r.label, r.on); next != r.on {
			r.setOn(next)
		}
		if next, _ := c.Fields.TextField(uikit.ID("modsfx:").With(r.label), sdl.Rect{X: pad + 130, Y: y, W: 380, H: fieldH}, r.path, "custom .wav/.ogg/.mp3/.opus (blank = built-in)"); next != r.path {
			r.setPth(next)
		}
		if c.Widgets.Button(uikit.ID("App.drawSettingsChat/Test"), sdl.Rect{X: pad + 520, Y: y, W: 60, H: btnH}, "Test") {
			a.d.Audio.PlayModAction(r.action, r.path)
		}
		y += 28
	}
	return y
}

// formatWaitMs renders a millisecond knob compactly ("850 ms", "1.5 s").
func formatWaitMs(ms int) string {
	if ms < 1000 {
		return strconv.Itoa(ms) + " ms"
	}
	return strconv.FormatFloat(float64(ms)/1000, 'f', -1, 64) + " s"
}

// spriteLoadModeLabel is the cycle-button label for the power-user loading mode.
func spriteLoadModeLabel(mode int) string {
	switch mode {
	case config.SpriteLoadDefault:
		return "Loading mode: Default — wait for every asset before each message plays"
	case config.SpriteLoadHoldPrev:
		return "Loading mode: webAO — keep the previous sprite until the new one loads"
	case config.SpriteLoadWait:
		return "Loading mode: Hold the message — wait for the speaker sprite (timeout)"
	}
	return "Loading mode: Show nothing — blank until the sprite loads"
}

// spriteLoadModeDesc is the per-mode WHAT-IT-DOES shown under the cycle button.
func spriteLoadModeDesc(mode int) string {
	switch mode {
	case config.SpriteLoadDefault:
		return "Default: every message holds until ALL its assets have loaded — character sprites (speaker, pair, group), the background + desk, the custom chatbox, zoom speedlines, the emote SFX + blip, and any screen-effect art or realization/effect sound. Nothing pops in mid-ceremony. Shouts still skip the queue (toggle below), and catch-up (AO2's skip-to-newest, above) still fast-forwards a backlog."
	case config.SpriteLoadHoldPrev:
		return "webAO: a message waits a brief moment for its sprite, then plays regardless. While an uncached sprite is still downloading, the layer's last drawn sprite stays on screen until the new sprite's first frame lands. A long animation can still be cut short, as nothing waits for it to finish loading."
	case config.SpriteLoadWait:
		return "Hold the message: the message stays off-stage until its speaker sprite decodes, capped by the timeout below (a broken sprite only ever delays it)."
	}
	return "Show nothing: blank until the sprite lands (the original behaviour, the cold-load flash)."
}

// powerUserToggleLabel is the reveal-button label for the advanced (power-user) settings.
func powerUserToggleLabel(on bool) string {
	if on {
		return "Hide advanced options"
	}
	return "Show advanced (power-user) options"
}
