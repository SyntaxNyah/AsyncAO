package ui

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/platform"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// fontDatabase returns the app's one index, with the user's folder before the OS folders. Initialization only queues
// work; the index worker does the disk reads.
func (a *App) fontDatabase() *uikit.FontDatabase {
	a.fontDBOnce.Do(func() {
		db := uikit.NewFontDatabase()
		a.fontDB = db
		if dir := config.UserFontsDir(); dir != "" {
			db.AddFolder(dir)
		}
		fonts := platform.SystemFonts()
		for _, dir := range fonts.ScanDirs {
			db.AddFolder(dir)
		}
		for _, dir := range fonts.ThemeDirs {
			db.AddFolder(dir)
		}
	})
	return a.fontDB
}

// CloseFontDatabase stops the index worker and releases its coverage files during app shutdown.
func (a *App) CloseFontDatabase() {
	a.fontDBOnce.Do(func() {})
	if a.fontDB != nil {
		a.fontDB.Close()
	}
}

// resolveFontFaces resolves family names through the index. Explicit paths are handled by the caller, which keeps the
// user's full-path override independent of the theme-folder restriction on @font-face.
func resolveFontFaces(db *uikit.FontDatabase, families []string, contentDirs []string) map[string]uikit.FontFace {
	out := make(map[string]uikit.FontFace, len(families))
	if db == nil {
		return out
	}
	if dir := config.UserFontsDir(); dir != "" {
		db.AddFolder(dir)
	}
	for _, dir := range contentDirs {
		db.AddFolder(dir)
	}
	for _, family := range families {
		family = strings.TrimSpace(family)
		if family == "" || looksLikeFontPath(family) {
			continue
		}
		if face, ok := db.Find(family, "", contentDirs...); ok {
			out[family] = face
		}
	}
	return out
}

// looksLikeFontPath reports an explicit font path rather than a family name.
func looksLikeFontPath(s string) bool {
	if strings.ContainsAny(s, `/\\`) {
		return true
	}
	switch strings.ToLower(filepath.Ext(s)) {
	case ".ttf", ".otf", ".ttc", ".otc":
		return true
	}
	return false
}

// existingFontPath returns an explicit readable font path, or "" for a family name or a miss. Disk access is off-thread.
func existingFontPath(family string) string {
	family = strings.TrimSpace(family)
	if !looksLikeFontPath(family) {
		return ""
	}
	info, err := os.Stat(family)
	if err != nil || info.IsDir() {
		return ""
	}
	return family
}

// loadFontFamilies resolves and reads the preferred families, preserving their order in the delivered chain.
// Callers run it off the render thread because resolution waits for the index and reading touches disk.
func loadFontFamilies(db *uikit.FontDatabase, families []string) [][]byte {
	faces := resolveFontFaces(db, families, nil)
	var data [][]byte
	seen := make(map[string]bool, len(faces))
	for _, family := range families {
		face, ok := faces[strings.TrimSpace(family)]
		if !ok || seen[face.Path] {
			continue
		}
		bytes, err := db.Load(face)
		if err != nil {
			continue
		}
		seen[face.Path] = true
		data = append(data, bytes)
	}
	return data
}

const fontDiscoveryResultCap = 2

// startFontDiscovery launches the missing-rune worker on first need. A dropped request is retried on a later frame;
// the rune remains uncovered until a face lands.
func (a *App) startFontDiscovery() {
	if a.discoveryStarted {
		return
	}
	a.discoveryStarted = true
	a.discoveryReq = make(chan rune, uikit.DiscoveredQueueCap)
	a.discoveryRes = make(chan []byte, fontDiscoveryResultCap)
	req, res := a.discoveryReq, a.discoveryRes
	go func() {
		db := a.fontDatabase()
		sent := make(map[string]bool, uikit.DiscoveredFaceCap)
		delivered := 0
		for r := range req {
			face, ok := db.FindCovering(r)
			if !ok || sent[face.Path] {
				continue
			}
			data, err := db.Load(face)
			if err != nil {
				continue
			}
			select {
			case res <- data:
				sent[face.Path] = true
				delivered++
				uikit.PushWake()
			default:
				continue
			}
			if delivered >= uikit.DiscoveredFaceCap {
				return
			}
		}
	}()
}

// drainMissingRunes hands the frame's uncovered runes to the index, whose worker starts on the first miss.
func (a *App) drainMissingRunes() {
	a.missingBuf = a.ctx.Fonts.TakeMissingRunes(a.missingBuf)
	if len(a.missingBuf) == 0 {
		return
	}
	if !a.d.Prefs.Load().FontDiscovery {
		return
	}
	if a.ctx.Fonts.DiscoveredFaceCount() >= uikit.DiscoveredFaceCap {
		return
	}
	a.startFontDiscovery()
	for _, r := range a.missingBuf {
		select {
		case a.discoveryReq <- r:
		default:
		}
	}
}

// pollFontDiscovery installs a found face on the render thread and forces a re-raster so tofu repaints.
func (a *App) pollFontDiscovery() {
	if !a.discoveryStarted {
		return
	}
	select {
	case data := <-a.discoveryRes:
		a.ctx.Fonts.AddDiscoveredFace(data)
		a.stage().InvalidateChatText()
	default:
	}
}
