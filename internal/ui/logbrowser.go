package ui

// Log browser (ScreenLogs): browse and search the per-server transcripts under logs/<server>/<session>.log.
// Hard rules 2 and 4: a scope load runs off the render thread and reads at most maxLogScopeFiles files and
// maxLogScopeLines lines; the text filter runs over that in-memory slice, one pass per query change.

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/logbrowser"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	logBrowserRowH = int32(20)
	logBrowserColW = int32(240) // left column (servers + sessions)

	// Hard caps (hard rule 4); generous, but a heavy logs/ dir can never balloon memory.
	maxLogServers    = 200      // distinct server folders listed
	maxLogSessions   = 500      // session files listed for one server
	maxLogScopeFiles = 400      // files read into one scope load
	maxLogScopeLines = 20000    // parsed lines held in memory for a scope
	maxLogFileBytes  = 16 << 20 // skip a single log bigger than this
	maxLogLineRunes  = 600      // truncate one very long line (display + match)

	// logFilterUnset is a filterKey that never equals a real query, so new scope data forces one refilter.
	logFilterUnset = "\x00unset"
)

// logBrowserState is all the browser's state.
type logBrowserState struct {
	servers    []string // server folders under logs/
	selServer  int      // index into servers; -1 = all servers
	sessions   []logbrowser.Session
	selSession int // index into sessions; -1 = all sessions of the server

	query         string
	useRegex      bool              // treat the query as a regular expression
	charFilter    string            // restrict to one speaker ("" = all)
	regexErr      bool              // the current regex query didn't compile (matched as text)
	chars         []string          // distinct speakers in the loaded scope (the speaker-filter cycle)
	showStats     bool              // results pane shows per-speaker stats instead of lines
	stats         []logbrowser.Stat // per-speaker line/word counts, computed once on load
	statLines     int
	statWords     int
	statSessions  int
	scroll        int32 // results list
	serverScroll  int32
	sessionScroll int32

	lines     []logbrowser.Line // the loaded scope, in memory
	filtered  []int             // indices into lines matching the filter (memoized)
	filterKey string            // the filter (query + regex + speaker) filtered was built for

	loading bool
	gen     int // scope-load generation; a stale async result is dropped
}

// openLogBrowser resets the browser to "all servers" and kicks the first load.
func (a *App) openLogBrowser() {
	lb := &a.logBrowser
	lb.selServer, lb.selSession = -1, -1
	lb.query, lb.charFilter, lb.useRegex, lb.regexErr = "", "", false, false
	lb.showStats = false
	lb.scroll, lb.serverScroll, lb.sessionScroll = 0, 0, 0
	lb.lines, lb.filtered, lb.chars, lb.stats = nil, nil, nil, nil
	lb.filterKey = logFilterUnset
	lb.servers, lb.sessions = nil, nil
	a.kickLogScope()
}

// kickLogScope reads the current scope (selServer/selSession) off-thread.
func (a *App) kickLogScope() {
	lb := &a.logBrowser
	server, session := "", ""
	if lb.selServer >= 0 && lb.selServer < len(lb.servers) {
		server = lb.servers[lb.selServer]
		if lb.selSession >= 0 && lb.selSession < len(lb.sessions) {
			session = lb.sessions[lb.selSession].File
		}
	}
	lb.gen++
	lb.loading = true
	gen := lb.gen
	ch := a.logBrowserRes
	go func() {
		out := logbrowser.Load(logbrowser.RootDir(), server, session, gen)
		// Latest-wins: clear any stale pending result, then post ours.
		select {
		case <-ch:
		default:
		}
		select {
		case ch <- out:
		default:
		}
		uikit.PushWake() // wake the event-driven loop so Background drains this at idle=0
	}()
}

// pollLogBrowser lands an off-thread scope load on the render thread.
func (a *App) pollLogBrowser() {
	select {
	case out := <-a.logBrowserRes:
		lb := &a.logBrowser
		if out.Gen != lb.gen {
			return // a newer request superseded this one
		}
		lb.loading = false
		a.Scheduler.Invalidate(reasonDamage) // the log scope just loaded: force a redraw so the session list + log area appear at idle=0 (not just the chrome)
		lb.servers = out.Servers
		lb.sessions = out.Sessions
		lb.lines = out.Lines
		lb.chars = logbrowser.DistinctChars(out.Lines)
		lb.stats, lb.statLines, lb.statWords, lb.statSessions = logbrowser.ComputeStats(out.Lines)
		lb.charFilter = "" // a new scope resets the speaker filter
		lb.filtered = nil
		lb.filterKey = logFilterUnset // force one refilter against the new data
	default:
	}
}

// logFiltered returns the indices of lines matching the query, recomputed only when the query or scope data changed.
func (a *App) logFiltered() []int {
	lb := &a.logBrowser
	key := fmt.Sprintf("%t\x00%s\x00%s", lb.useRegex, lb.charFilter, lb.query)
	if lb.filterKey != key {
		lb.regexErr = lb.useRegex && strings.TrimSpace(lb.query) != "" && !logbrowser.ValidRegex(lb.query)
		lb.filtered = logbrowser.FilterLines(lb.lines, lb.query, lb.useRegex, lb.charFilter)
		lb.filterKey = key
	}
	return lb.filtered
}

// exportLogView writes the filtered result lines to a timestamped file under logs/exports/ off the render thread.
// Each line carries its server and session so a mixed-scope export stays attributable.
func (a *App) exportLogView(idx []int) {
	lb := &a.logBrowser
	if len(idx) == 0 {
		a.warnLine = "Log export: nothing to export."
		a.warnAt = a.now()
		return
	}
	lines := make([]string, 0, len(idx))
	for _, i := range idx {
		ln := lb.lines[i]
		lines = append(lines, "["+ln.Server+" · "+ln.Session+"] "+ln.Text)
	}
	stamp := time.Now().Format("2006-01-02_15-04-05")
	a.warnLine = clampLine("Exported " + strconv.Itoa(len(lines)) + " lines -> logs/exports/search-" + stamp + ".txt")
	a.warnAt = a.now()
	root := logbrowser.RootDir()
	go func() {
		if root == "" {
			return
		}
		dir := filepath.Join(root, "exports")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return
		}
		_ = os.WriteFile(filepath.Join(dir, "search-"+stamp+".txt"), []byte(strings.Join(lines, "\n")+"\n"), 0o644)
	}()
}

// modcallClipLines is how many recent IC lines a modcall clip captures.
const modcallClipLines = 60

// modcallClipRoot and writeModcallClip are the clip writer's seams: production uses the logs directory beside the
// executable and writes off the render thread; tests point the root at a temp dir and count/record writes.
var (
	modcallClipRoot  = logbrowser.RootDir
	writeModcallClip = func(root, folder, stamp string, lines []string) {
		go func() {
			dir := filepath.Join(root, folder, "modcalls")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return
			}
			_ = os.WriteFile(filepath.Join(dir, stamp+"-modcall.txt"), []byte(strings.Join(lines, "\n")+"\n"), 0o644)
		}()
	}
)

// modcallClipFromLog flattens the newest modcallClipLines IC entries into fresh timestamped strings, so the alert
// recorder and clip writer never alias the live IC log.
func modcallClipFromLog(log []tab.ICLine) []string {
	if len(log) > modcallClipLines {
		log = log[len(log)-modcallClipLines:]
	}
	out := make([]string, 0, len(log))
	for _, e := range log {
		if e.Stamp != "" {
			out = append(out, "["+e.Stamp+"] "+e.Text)
		} else {
			out = append(out, e.Text)
		}
	}
	return out
}

// autoClipModcall snapshots the recent IC clip when a modcall fires and writes logs/<server>/modcalls/<ts>-modcall.txt
// off the render thread. clip holds fresh strings so the writer never races the live IC log. Opt-out via the
// AutoClipModcall pref (default ON).
func (a *App) autoClipModcall(server string, clip []string, notice string) {
	if !a.d.Prefs.Load().AutoClipModcall {
		return
	}
	root := modcallClipRoot()
	if root == "" {
		return
	}
	now := time.Now()
	lines := buildModcallClip(server, notice, clip, modcallClipLines, now)
	folder := sanitizeLogFolder(server)
	stamp := now.Format("2006-01-02_15-04-05")
	a.warnLine = clampLine("Modcall clip saved -> logs/" + folder + "/modcalls/" + stamp + "-modcall.txt")
	a.warnAt = a.now()
	writeModcallClip(root, folder, stamp, lines)
}

// buildModcallClip builds the file header plus the last min(n, len(clip)) lines. Now is injected for tests.
func buildModcallClip(server, notice string, clip []string, n int, now time.Time) []string {
	if n > len(clip) {
		n = len(clip)
	}
	lines := make([]string, 0, n+5)
	lines = append(lines, "AsyncAO modcall clip")
	lines = append(lines, "Server : "+server)
	lines = append(lines, "When   : "+now.Format("2006-01-02 15:04:05"))
	lines = append(lines, "Notice : "+notice)
	lines = append(lines, "--- last "+strconv.Itoa(n)+" IC lines ---")
	lines = append(lines, clip[len(clip)-n:]...)
	return lines
}

// drawLogBrowser paints the log browser: server and session pickers on the left, a main pane with a live text filter
// (click a line to copy it). Back / Esc returns to prevScreen.
func (a *App) drawLogBrowser(w, h int32) {
	c := a.ctx
	lb := &a.logBrowser
	a.drawScreenBackdrop(w, h, "lobbybackground")
	c.Draw.Fill(sdl.Rect{X: 0, Y: 0, W: w, H: h}, sdl.Color{R: 0, G: 0, B: 0, A: 150}) // dim for readability

	// Content starts below the app-chrome band (chrometop.go).
	hdrY := a.topChromeH() + pad
	c.Text.Heading(pad, hdrY, "Logs — search your saved transcripts", uikit.ColText)
	if c.Widgets.Button(uikit.ID("App.drawLogBrowser/Back"), sdl.Rect{X: w - 110 - pad, Y: hdrY, W: 110, H: btnH}, "Back") {
		a.screen = a.prevScreen
		return
	}

	idx := a.logFiltered()
	if c.Widgets.Button(uikit.ID("App.drawLogBrowser/Export"), sdl.Rect{X: w - 230 - pad, Y: hdrY, W: 110, H: btnH}, "Export") {
		a.exportLogView(idx)
	}
	statsLabel := "Stats"
	if lb.showStats {
		statsLabel = "Hide stats"
	}
	if c.Widgets.Button(uikit.ID("App.drawLogBrowser/Stats"), sdl.Rect{X: w - 350 - pad, Y: hdrY, W: 110, H: btnH}, statsLabel) {
		lb.showStats = !lb.showStats
	}
	scope := "All servers"
	if lb.selServer >= 0 && lb.selServer < len(lb.servers) {
		scope = lb.servers[lb.selServer]
		if lb.selSession >= 0 && lb.selSession < len(lb.sessions) {
			scope += " · " + lb.sessions[lb.selSession].Label
		}
	}
	status := fmt.Sprintf("%s — %d / %d lines", scope, len(idx), len(lb.lines))
	switch {
	case lb.loading:
		status = "loading…"
	case len(lb.lines) >= logbrowser.MaxScopeLines:
		status += fmt.Sprintf(" (showing the first %d — narrow the scope or filter)", maxLogScopeLines)
	}
	c.Text.Label(pad, hdrY+30, status, uikit.ColTextDim)

	top := hdrY + 58
	bottom := h - pad
	leftX := pad
	mainX := leftX + logBrowserColW + 16
	mainW := w - mainX - pad
	if mainW < 200 {
		mainW = 200
	}

	// LEFT COLUMN: servers (top) then sessions (bottom).
	colH := bottom - top
	c.Text.Label(leftX, top, "Server", uikit.ColTextDim)
	srvR := sdl.Rect{X: leftX, Y: top + 20, W: logBrowserColW, H: colH/2 - 30}
	srvLabels := make([]string, 0, len(lb.servers)+1)
	srvLabels = append(srvLabels, "All servers")
	srvLabels = append(srvLabels, lb.servers...)
	if clicked := a.drawLogList(uikit.ID("logsrv"), srvR, srvLabels, lb.selServer+1, &lb.serverScroll); clicked >= 0 {
		if ns := clicked - 1; ns != lb.selServer {
			lb.selServer, lb.selSession = ns, -1
			lb.sessionScroll, lb.scroll = 0, 0
			a.kickLogScope()
		}
	}

	sesLabelY := srvR.Y + srvR.H + 12
	c.Text.Label(leftX, sesLabelY, "Session", uikit.ColTextDim)
	sesR := sdl.Rect{X: leftX, Y: sesLabelY + 20, W: logBrowserColW, H: bottom - (sesLabelY + 20)}
	if lb.selServer < 0 {
		c.Draw.Border(sesR, uikit.ColPanelHi)
		c.Text.LabelClipped(sesR.X+6, sesR.Y+6, sesR.W-12, "Pick a server to list its sessions.", uikit.ColTextDim)
	} else {
		sesLabels := make([]string, 0, len(lb.sessions)+1)
		sesLabels = append(sesLabels, "All sessions")
		for _, s := range lb.sessions {
			sesLabels = append(sesLabels, s.Label)
		}
		if clicked := a.drawLogList(uikit.ID("logses"), sesR, sesLabels, lb.selSession+1, &lb.sessionScroll); clicked >= 0 {
			if ns := clicked - 1; ns != lb.selSession {
				lb.selSession, lb.scroll = ns, 0
				a.kickLogScope()
			}
		}
	}

	// MAIN PANE: live filter (text / regex / speaker) + results.
	lb.query, _ = c.Fields.TextField(uikit.ID("logquery"), sdl.Rect{X: mainX, Y: top, W: mainW, H: fieldH}, lb.query, "filter — name, word, phrase, or a regex…")
	fy := top + fieldH + 6
	lb.useRegex = c.Widgets.Checkbox(uikit.ID("App.drawLogBrowser/Regex"), mainX, fy, "Regex", lb.useRegex)
	charLabel := "Speaker: All"
	if lb.charFilter != "" {
		charLabel = "Speaker: " + lb.charFilter
	}
	cbW := c.Text.Width(charLabel) + 24
	if cbW > 220 {
		cbW = 220
	}
	if c.Widgets.Button(uikit.ID("App.drawLogBrowser/Speaker"), sdl.Rect{X: mainX + 90, Y: fy - 2, W: cbW, H: btnH}, charLabel) {
		lb.charFilter = logbrowser.CycleChar(lb.chars, lb.charFilter)
	}
	if lb.regexErr {
		c.Text.LabelClipped(mainX+96+cbW, fy, mainW-96-cbW, "invalid regex — matching as text", uikit.ColDanger)
	}
	resTop := fy + btnH + 8
	resBox := sdl.Rect{X: mainX, Y: resTop, W: mainW, H: bottom - resTop}
	if lb.showStats {
		a.drawLogStats(resBox)
	} else {
		a.drawLogResults(resBox, idx)
	}
}

// drawLogStats renders the cached per-speaker tallies: a totals line, then each speaker's line-count bar and counts.
func (a *App) drawLogStats(box sdl.Rect) {
	c := a.ctx
	lb := &a.logBrowser
	c.Draw.Border(box, uikit.ColPanelHi)
	if lb.statLines == 0 {
		c.Text.LabelClipped(box.X+6, box.Y+6, box.W-12, "No lines in this scope.", uikit.ColTextDim)
		return
	}
	y := box.Y + 6
	c.Text.LabelClipped(box.X+8, y, box.W-16,
		fmt.Sprintf("%d lines · %d words · %d session(s)", lb.statLines, lb.statWords, lb.statSessions), uikit.ColAccent)
	y += 22
	maxLines := 1
	if len(lb.stats) > 0 && lb.stats[0].Lines > 0 {
		maxLines = lb.stats[0].Lines
	}
	const rowH = int32(18)
	clipPrev := c.Draw.PushClip(box)
	defer c.Draw.PopClip(clipPrev)
	barX := box.X + 170
	barMaxW := box.W - 170 - 96
	for _, s := range lb.stats {
		if y > box.Y+box.H-rowH {
			break
		}
		c.Text.LabelClipped(box.X+8, y, 158, s.Name, uikit.ColText)
		if barMaxW > 0 {
			if bw := int32(s.Lines) * barMaxW / int32(maxLines); bw > 0 {
				c.Draw.Fill(sdl.Rect{X: barX, Y: y + 2, W: bw, H: rowH - 6}, uikit.ColAccent)
			}
		}
		c.Text.LabelClipped(box.X+box.W-90, y, 84, fmt.Sprintf("%dL  %dW", s.Lines, s.Words), uikit.ColTextDim)
		y += rowH
	}
}

// drawLogList draws a bordered scrollable single-select list in r and returns the index clicked this frame, or -1.
// id namespaces the scrollbar; the caller owns scroll.
func (a *App) drawLogList(id uikit.WidgetID, r sdl.Rect, labels []string, sel int, scroll *int32) int {
	c := a.ctx
	c.Draw.Border(r, uikit.ColPanelHi)
	if !c.Input.Ctrl() {
		*scroll -= c.Input.WheelIn(r) * uikit.ScrollStepPx
	}
	rowH := logBrowserRowH
	track := sdl.Rect{X: r.X + r.W - uikit.ScrollBarW, Y: r.Y, W: uikit.ScrollBarW, H: r.H}
	*scroll = c.Widgets.VScrollbar(id, track, *scroll, int32(len(labels))*rowH, r.H)
	clipPrev := c.Draw.PushClip(r)
	defer c.Draw.PopClip(clipPrev)
	rowW := r.W - uikit.ScrollBarW - 2
	rowY := r.Y - *scroll
	clicked := -1
	for i, lab := range labels {
		if rowY > r.Y+r.H {
			break
		}
		if rowY >= r.Y-rowH {
			rr := sdl.Rect{X: r.X, Y: rowY, W: rowW, H: rowH}
			col := uikit.ColText
			if i == sel {
				c.Draw.Fill(rr, uikit.ColPanelHi)
				col = uikit.ColAccent
			} else if c.Input.Hovering(rr) {
				c.Draw.Fill(rr, uikit.ColPanelHi)
			}
			a.ctx.Text.LabelName(rr.X+6, rr.Y+(rowH-14)/2, rowW-12, lab, col) // CJK-safe (chat-list peer/group names)
			if c.Input.Pressable(id.With("rr").At(i), rr, uikit.PressOpts{}).Clicked {
				clicked = i
			}
		}
		rowY += rowH
	}
	return clicked
}

// drawLogResults paints the filtered transcript lines in r with a dim scope prefix; clicking a line copies it.
func (a *App) drawLogResults(r sdl.Rect, idx []int) {
	c := a.ctx
	lb := &a.logBrowser
	c.Draw.Border(r, uikit.ColPanelHi)
	if len(idx) == 0 {
		msg := "No lines yet — pick a server, or enable detailed logging (Settings → Audio & Chat)."
		if len(lb.lines) > 0 {
			msg = "No lines match your filter."
		}
		c.Text.LabelClipped(r.X+6, r.Y+6, r.W-12, msg, uikit.ColTextDim)
		return
	}
	rowH := logBrowserRowH
	if !c.Input.Ctrl() {
		lb.scroll -= c.Input.WheelIn(r) * uikit.ScrollStepPx
	}
	track := sdl.Rect{X: r.X + r.W - uikit.ScrollBarW, Y: r.Y, W: uikit.ScrollBarW, H: r.H}
	lb.scroll = c.Widgets.VScrollbar(uikit.ID("logresults"), track, lb.scroll, int32(len(idx))*rowH, r.H)
	clipPrev := c.Draw.PushClip(r)
	defer c.Draw.PopClip(clipPrev)
	rowW := r.W - uikit.ScrollBarW - 4

	var gutter int32 // dim scope prefix width (0 = single session, no prefix)
	switch {
	case lb.selServer < 0:
		gutter = 190 // all servers: "server · session"
	case lb.selSession < 0:
		gutter = 120 // one server: "session"
	}

	rowY := r.Y - lb.scroll
	for _, li := range idx {
		if rowY > r.Y+r.H {
			break
		}
		if rowY >= r.Y-rowH {
			ln := lb.lines[li]
			rr := sdl.Rect{X: r.X, Y: rowY, W: rowW, H: rowH}
			press := c.Input.Pressable(uikit.ID("App.drawLogResults/row").At(li), rr, uikit.PressOpts{})
			if press.Hover {
				c.Draw.Fill(rr, uikit.ColPanelHi)
				if press.Clicked {
					if strings.TrimSpace(lb.query) != "" || lb.charFilter != "" {
						// Jump to context: clear the filter and scroll to this line.
						lb.query, lb.charFilter, lb.useRegex = "", "", false
						lb.filterKey = logFilterUnset
						lb.scroll = int32(li)*rowH - r.H/2 // Widgets.VScrollbar clamps next frame
						a.warnLine = clampLine("Jumped to context")
						a.warnAt = a.now()
					} else {
						_ = sdl.SetClipboardText(ln.Text)
						a.warnLine = clampLine("Copied: " + ln.Text)
						a.warnAt = a.now()
					}
				}
			}
			tx := rr.X + 6
			if gutter > 0 {
				prefix := ln.Session
				if lb.selServer < 0 {
					prefix = ln.Server + " · " + ln.Session
				}
				c.Text.LabelClipped(tx, rr.Y+(rowH-14)/2, gutter-10, prefix, uikit.ColTextDim)
				tx += gutter
			}
			a.ctx.Text.LabelName(tx, rr.Y+(rowH-14)/2, rr.X+rr.W-tx-4, ln.Text, uikit.ColText) // CJK-safe transcript (showname + message)
		}
		rowY += rowH
	}
}
