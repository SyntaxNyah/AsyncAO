package uikit

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/SyntaxNyah/AsyncAO/internal/safepath"
	"golang.org/x/image/font/sfnt"
)

// FontFace is one indexed font face. Path is diagnostic; Load accepts only faces returned by its FontDatabase.
type FontFace struct {
	Family string
	Style  string
	Path   string

	entry *fontDatabaseEntry
}

// FontDatabase indexes font family, style and coverage off the calling goroutine. Find and FindCovering wait for the
// folders queued before them, so callers doing disk work must stay off the render thread. AddFolder and AddFont never
// wait for the index. SDL faces are opened only after a face has been selected and its bytes loaded.
type FontDatabase struct {
	mu     sync.Mutex
	cond   *sync.Cond
	done   chan struct{}
	queue  []fontDatabaseJob
	queued map[string]bool
	active int
	closed bool

	folders map[string]bool
	faces   []*fontDatabaseEntry
	order   uint64
	answers map[fontDatabaseCoverKey]fontDatabaseAnswer
}

type fontDatabaseJob struct {
	path   string
	folder string
	source string
	family string
	key    string
}

type fontDatabaseEntry struct {
	mu         sync.Mutex
	face       FontFace
	source     string
	order      uint64
	size       int64
	faceIndex  int
	explicit   bool
	cover      *sfnt.Font
	file       *os.File
	coverTried bool
	closed     bool
}

type fontDatabaseCoverKey struct {
	rune     rune
	families string
}

type fontDatabaseAnswer struct {
	face FontFace
	ok   bool
}

type fontStyleRank uint8

const (
	fontStyleExact fontStyleRank = iota
	fontStyleRegular
	fontStyleUpright
	fontStyleOther
)

const (
	fontDatabaseMaxDepth       = 3
	fontDatabaseMaxFiles       = 4096
	fontDatabaseFaceCap        = 4096
	fontDatabaseFolderCap      = 64
	fontDatabaseQueueCap       = 64
	fontDatabaseFamilyCap      = 4096
	fontDatabaseAnswerCap      = 4096
	fontDatabaseMaxFileBytes   = 64 << 20
	fontDatabaseRegularStyle   = "Regular"
	fontDatabaseCollectionFace = 0
)

// NewFontDatabase starts an empty index. Close releases its worker and any coverage files it opened.
func NewFontDatabase() *FontDatabase {
	db := &FontDatabase{}
	db.mu.Lock()
	db.initLocked()
	db.mu.Unlock()
	return db
}

func (db *FontDatabase) initLocked() {
	if db.cond != nil {
		return
	}
	db.cond = sync.NewCond(&db.mu)
	db.done = make(chan struct{})
	db.queued = make(map[string]bool)
	db.folders = make(map[string]bool)
	db.answers = make(map[fontDatabaseCoverKey]fontDatabaseAnswer)
	go db.run()
}

// AddFolder queues dir for indexing. Re-adding a folder refreshes it, which is how a theme reload sees new files.
func (db *FontDatabase) AddFolder(dir string) {
	path, ok := fontDatabasePath(dir)
	if !ok {
		return
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	db.initLocked()
	if db.closed {
		return
	}
	key := "folder\x00" + path
	if db.queued[key] {
		return
	}
	if len(db.queue) >= fontDatabaseQueueCap {
		return
	}
	if !db.folders[path] && len(db.folders) >= fontDatabaseFolderCap {
		return
	}
	db.folders[path] = true
	db.queued[key] = true
	db.queue = append(db.queue, fontDatabaseJob{path: path, folder: path, key: key})
	db.cond.Signal()
}

// AddFont registers path under family for @font-face. The file must be inside a folder already supplied to AddFolder;
// this keeps a theme or skin from registering a file elsewhere on the machine. It returns false when the path is
// outside those folders or the bounded queue is full.
func (db *FontDatabase) AddFont(family, path string) bool {
	path, ok := fontDatabasePath(path)
	if !ok || strings.TrimSpace(family) == "" {
		return false
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	db.initLocked()
	source := db.fontFolderForPathLocked(path)
	if db.closed || source == "" {
		return false
	}
	key := "font\x00" + path + "\x00" + strings.ToLower(family)
	if db.queued[key] {
		return true
	}
	if len(db.queue) >= fontDatabaseQueueCap {
		return false
	}
	db.queued[key] = true
	db.queue = append(db.queue, fontDatabaseJob{path: path, source: source, family: strings.TrimSpace(family), key: key})
	db.cond.Signal()
	return true
}

func fontDatabasePath(path string) (string, bool) {
	if strings.TrimSpace(path) == "" {
		return "", false
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", false
	}
	return filepath.Clean(absolute), true
}

func (db *FontDatabase) fontFolderForPathLocked(path string) string {
	best := ""
	for folder := range db.folders {
		if len(folder) > len(best) && fontDatabaseWithin(folder, path) {
			best = folder
		}
	}
	return best
}

func fontDatabaseWithin(folder, path string) bool {
	if !fontDatabasePathWithin(folder, path) {
		return false
	}
	// EvalSymlinks closes the case where a directory inside the root points out of it.
	rootReal, rootErr := filepath.EvalSymlinks(folder)
	pathReal, pathErr := filepath.EvalSymlinks(path)
	if rootErr != nil || pathErr != nil {
		return false
	}
	return fontDatabasePathWithin(rootReal, pathReal)
}

func (db *FontDatabase) run() {
	defer close(db.done)
	for {
		db.mu.Lock()
		for len(db.queue) == 0 && !db.closed {
			db.cond.Wait()
		}
		if db.closed {
			db.mu.Unlock()
			return
		}
		job := db.queue[0]
		db.queue = db.queue[1:]
		delete(db.queued, job.key)
		db.active++
		db.mu.Unlock()

		entries := db.scan(job)

		db.mu.Lock()
		if job.folder != "" {
			kept := db.faces[:0]
			for _, entry := range db.faces {
				if entry.source == job.folder && !entry.explicit {
					entry.close()
					continue
				}
				kept = append(kept, entry)
			}
			db.faces = kept
		}
		if !db.closed {
			room := fontDatabaseFaceCap - len(db.faces)
			if room < 0 {
				room = 0
			}
			if len(entries) > room {
				for _, entry := range entries[room:] {
					entry.close()
				}
				entries = entries[:room]
			}
			db.faces = append(db.faces, entries...)
			clear(db.answers)
		} else {
			for _, entry := range entries {
				entry.close()
			}
		}
		db.active--
		db.cond.Broadcast()
		db.mu.Unlock()
	}
}

func (db *FontDatabase) scan(job fontDatabaseJob) []*fontDatabaseEntry {
	if job.folder == "" {
		if entry := db.scanFile(job.path, job.family, job.source); entry != nil {
			entry.explicit = true
			return []*fontDatabaseEntry{entry}
		}
		return nil
	}
	var entries []*fontDatabaseEntry
	budget := fontDatabaseMaxFiles
	_ = safepath.WalkFiles(job.folder, fontDatabaseMaxDepth, func(rel string) bool {
		if budget <= 0 {
			return false
		}
		if !isFontDatabaseFile(rel) {
			return true
		}
		budget--
		path := filepath.Join(job.folder, filepath.FromSlash(rel))
		if entry := db.scanFile(path, "", job.folder); entry != nil {
			entries = append(entries, entry)
		}
		return budget > 0
	})
	return entries
}

func isFontDatabaseFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".ttf", ".otf", ".ttc", ".otc":
		return true
	}
	return false
}

func (db *FontDatabase) scanFile(path, familyOverride, source string) *fontDatabaseEntry {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > fontDatabaseMaxFileBytes {
		return nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	face, faceIndex, parseErr := parseFontDatabaseFace(file)
	if parseErr != nil {
		_ = file.Close()
		return nil
	}
	family, style := fontDatabaseNames(face)
	_ = file.Close()
	if familyOverride != "" {
		family = familyOverride
	}
	if family == "" {
		return nil
	}
	db.mu.Lock()
	db.order++
	order := db.order
	db.mu.Unlock()
	return &fontDatabaseEntry{
		face:      FontFace{Family: family, Style: style, Path: path},
		source:    source,
		order:     order,
		size:      info.Size(),
		faceIndex: faceIndex,
	}
}

func parseFontDatabaseFace(file *os.File) (*sfnt.Font, int, error) {
	if face, err := sfnt.ParseReaderAt(file); err == nil {
		return face, fontDatabaseCollectionFace, nil
	}
	collection, err := sfnt.ParseCollectionReaderAt(file)
	if err != nil || collection.NumFonts() == 0 {
		return nil, 0, errors.New("font database: unreadable font")
	}
	// The renderer currently opens collection face zero; index that same face rather than offering a face it cannot draw.
	face, err := collection.Font(fontDatabaseCollectionFace)
	return face, fontDatabaseCollectionFace, err
}

func fontDatabaseNames(face *sfnt.Font) (family, style string) {
	var buf sfnt.Buffer
	family, _ = face.Name(&buf, sfnt.NameIDTypographicFamily)
	if family == "" {
		family, _ = face.Name(&buf, sfnt.NameIDFamily)
	}
	style, _ = face.Name(&buf, sfnt.NameIDTypographicSubfamily)
	if style == "" {
		style, _ = face.Name(&buf, sfnt.NameIDSubfamily)
	}
	if family == "" {
		family, _ = face.Name(&buf, sfnt.NameIDFull)
	}
	if family == "" {
		family, _ = face.Name(&buf, sfnt.NameIDPostScript)
	}
	if style == "" {
		style = fontDatabaseRegularStyle
	}
	return strings.TrimSpace(family), strings.TrimSpace(style)
}

// Find returns the requested family and style. An empty style prefers Regular, then other upright cuts. Optional
// folders are priority tiers: their faces win ties before faces from the rest of the index. It waits for the index and
// is therefore for workers, not the render thread.
func (db *FontDatabase) Find(family, style string, folders ...string) (FontFace, bool) {
	priority := make([]string, len(folders))
	for i, folder := range folders {
		if path, ok := fontDatabasePath(folder); ok {
			priority[i] = path
		}
	}
	db.wait()
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.closed {
		return FontFace{}, false
	}
	wantFamily := normalizeFontDatabaseKey(family)
	wantStyle := normalizeFontDatabaseKey(style)
	var candidates []*fontDatabaseEntry
	for _, entry := range db.faces {
		if normalizeFontDatabaseKey(entry.face.Family) == wantFamily {
			candidates = append(candidates, entry)
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		si := fontDatabaseStyleRank(candidates[i].face.Style, wantStyle, style != "")
		sj := fontDatabaseStyleRank(candidates[j].face.Style, wantStyle, style != "")
		if si != sj {
			return si < sj
		}
		ri := fontDatabaseFolderRank(candidates[i].face.Path, priority)
		rj := fontDatabaseFolderRank(candidates[j].face.Path, priority)
		if ri != rj {
			return ri < rj
		}
		return candidates[i].order < candidates[j].order
	})
	if len(candidates) == 0 {
		return FontFace{}, false
	}
	best := candidates[0]
	if style != "" && normalizeFontDatabaseKey(best.face.Style) != wantStyle {
		return FontFace{}, false
	}
	return db.faceLocked(best), true
}

func fontDatabaseFolderRank(path string, folders []string) int {
	for i, folder := range folders {
		if folder != "" && fontDatabasePathWithin(folder, path) {
			return i
		}
	}
	return len(folders)
}

func fontDatabasePathWithin(folder, path string) bool {
	rel, err := filepath.Rel(folder, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

func fontDatabaseStyleRank(style, want string, exact bool) fontStyleRank {
	got := normalizeFontDatabaseKey(style)
	if exact && got == want {
		return fontStyleExact
	}
	switch {
	case got == normalizeFontDatabaseKey(fontDatabaseRegularStyle), got == "normal", got == "roman":
		return fontStyleRegular
	case !fontDatabaseStyled(style):
		return fontStyleUpright
	default:
		return fontStyleOther
	}
}

func fontDatabaseStyled(style string) bool {
	style = normalizeFontDatabaseKey(style)
	for _, word := range []string{"bold", "italic", "oblique", "light", "thin", "black", "semibold", "medium", "condensed"} {
		if strings.Contains(style, word) {
			return true
		}
	}
	return false
}

// FindCovering returns a face containing r. Optional family names are preference order, not a restriction: later faces
// remain available when none of the preferred families covers the rune.
func (db *FontDatabase) FindCovering(r rune, families ...string) (FontFace, bool) {
	db.wait()
	key := fontDatabaseCoverKey{rune: r, families: strings.Join(families, "\x00")}
	db.mu.Lock()
	if db.closed {
		db.mu.Unlock()
		return FontFace{}, false
	}
	if answer, ok := db.answers[key]; ok {
		db.mu.Unlock()
		return answer.face, answer.ok
	}
	entries := append([]*fontDatabaseEntry(nil), db.faces...)
	db.mu.Unlock()

	sort.SliceStable(entries, func(i, j int) bool {
		ri, rj := fontDatabaseFamilyRank(entries[i].face.Family, families), fontDatabaseFamilyRank(entries[j].face.Family, families)
		if ri != rj {
			return ri < rj
		}
		si, sj := fontDatabaseStyleRank(entries[i].face.Style, "", false), fontDatabaseStyleRank(entries[j].face.Style, "", false)
		if si != sj {
			return si < sj
		}
		if entries[i].size != entries[j].size {
			return entries[i].size < entries[j].size
		}
		return entries[i].order < entries[j].order
	})
	var found FontFace
	ok := false
	for _, entry := range entries {
		cover := entry.coverage()
		if cover == nil {
			continue
		}
		var buf sfnt.Buffer
		glyph, err := cover.GlyphIndex(&buf, r)
		if err == nil && glyph != 0 {
			db.mu.Lock()
			found = db.faceLocked(entry)
			db.mu.Unlock()
			ok = found.Path != ""
			break
		}
	}
	db.mu.Lock()
	if db.closed {
		db.mu.Unlock()
		return FontFace{}, false
	}
	if len(db.answers) >= fontDatabaseAnswerCap {
		clear(db.answers)
	}
	db.answers[key] = fontDatabaseAnswer{face: found, ok: ok}
	db.mu.Unlock()
	return found, ok
}

func fontDatabaseFamilyRank(family string, preferred []string) int {
	want := normalizeFontDatabaseKey(family)
	for i, candidate := range preferred {
		if want == normalizeFontDatabaseKey(candidate) {
			return i
		}
	}
	return len(preferred)
}

func (db *FontDatabase) faceLocked(entry *fontDatabaseEntry) FontFace {
	face := entry.face
	face.entry = entry
	return face
}

func (entry *fontDatabaseEntry) coverage() *sfnt.Font {
	entry.mu.Lock()
	defer entry.mu.Unlock()
	if entry.closed {
		return nil
	}
	if entry.coverTried {
		return entry.cover
	}
	entry.coverTried = true
	file, err := os.Open(entry.face.Path)
	if err != nil {
		return nil
	}
	face, _, err := parseFontDatabaseFace(file)
	if err != nil {
		_ = file.Close()
		return nil
	}
	entry.file = file
	entry.cover = face
	return face
}

func (entry *fontDatabaseEntry) close() {
	entry.mu.Lock()
	entry.closed = true
	if entry.file != nil {
		_ = entry.file.Close()
		entry.file = nil
	}
	entry.cover = nil
	entry.mu.Unlock()
}

// Families returns the indexed family names, sorted and deduplicated, for font-field suggestions. It waits for the index.
func (db *FontDatabase) Families() []string {
	db.wait()
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.closed {
		return nil
	}
	seen := make(map[string]string)
	for _, entry := range db.faces {
		key := strings.ToLower(entry.face.Family)
		if _, ok := seen[key]; !ok && len(seen) < fontDatabaseFamilyCap {
			seen[key] = entry.face.Family
		}
	}
	out := make([]string, 0, len(seen))
	for _, family := range seen {
		out = append(out, family)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i]) < strings.ToLower(out[j]) })
	return out
}

// Load reads a face returned by Find or FindCovering. The bytes are read only now, when the face is used.
func (db *FontDatabase) Load(face FontFace) ([]byte, error) {
	if face.entry == nil {
		return nil, errors.New("font database: face was not returned by this index")
	}
	db.mu.Lock()
	registered := false
	for _, entry := range db.faces {
		if entry == face.entry {
			registered = true
			break
		}
	}
	closed := db.closed
	db.mu.Unlock()
	if closed || !registered {
		return nil, errors.New("font database: face is no longer registered")
	}
	data, err := os.ReadFile(face.Path)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > fontDatabaseMaxFileBytes {
		return nil, errors.New("font database: font is empty or too large")
	}
	return data, nil
}

func (db *FontDatabase) wait() {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.initLocked()
	for (db.active > 0 || len(db.queue) > 0) && !db.closed {
		db.cond.Wait()
	}
}

// Close stops the worker and releases coverage files. It is safe to call more than once.
func (db *FontDatabase) Close() {
	db.mu.Lock()
	db.initLocked()
	if db.closed {
		done := db.done
		db.mu.Unlock()
		<-done
		return
	}
	db.closed = true
	db.queue = nil
	db.cond.Broadcast()
	done := db.done
	db.mu.Unlock()
	<-done
	db.mu.Lock()
	for _, entry := range db.faces {
		entry.close()
	}
	db.faces = nil
	db.mu.Unlock()
}

func normalizeFontDatabaseKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch r {
		case ' ', '_', '-':
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
