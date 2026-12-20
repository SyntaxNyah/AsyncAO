package theme

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Info is the metadata in layout.html's head.
type Info struct {
	Title       string
	Author      string
	License     string
	Version     string
	Description string
	Format      int
}

// Package is one loaded theme, read on the worker; never changed after load.
type Package struct {
	Name           string
	Info           Info
	Layout         *Node
	Sheets         []*Sheet
	Modules        map[string]*Node
	Files          map[string][]byte
	Chatbox        *Skin
	Problems       []Problem
	defaultChatbox bool
	versions       map[string]fileVersion
}

var (
	// ErrNotV2Theme reports a folder without the version 2 top file.
	ErrNotV2Theme = errors.New("theme: not a version 2 theme (no layout.html)")
	// ErrThemeLoad reports parse problems that refuse a theme.
	ErrThemeLoad = errors.New("theme: load problems refuse the theme")
)

// LoadPackage reads a version 2 theme folder. Parse failures return the partial
// package with its problems and an error; notices alone do not refuse it.
func LoadPackage(dir string) (*Package, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	return loadPackage(os.DirFS(root), filepath.Base(root))
}

type packageLoader struct {
	fsys     fs.FS
	pkg      *Package
	probs    problemCollector
	failed   bool
	present  map[string]bool
	sizes    map[string]int64
	blocked  map[string]bool
	docs     map[string]*Node
	sheets   map[string]*Sheet
	loading  map[string]bool
	files    int
	fileCap  bool
	bytes    int64
	byteCap  bool
	fileData int64
}

func loadPackage(fsys fs.FS, name string) (*Package, error) {
	l := packageLoader{
		fsys:    fsys,
		pkg:     &Package{Name: name, Modules: make(map[string]*Node), Files: make(map[string][]byte), versions: make(map[string]fileVersion)},
		present: make(map[string]bool),
		sizes:   make(map[string]int64),
		blocked: make(map[string]bool),
		docs:    make(map[string]*Node),
		sheets:  make(map[string]*Sheet),
		loading: make(map[string]bool),
	}
	if err := l.scanFiles(); err != nil {
		return nil, err
	}
	if !l.present[LayoutFileName] {
		if l.hasAO2Files() && !l.present[SidecarFileName] {
			return nil, ErrNotAsyncAOTheme
		}
		return nil, ErrNotV2Theme
	}
	l.pkg.defaultChatbox = l.present["chatbox/chatbox.html"] || l.present["chatbox/chatbox.css"]

	l.pkg.Layout = l.loadDocument(LayoutFileName, Pos{})
	l.readLayoutHead()
	l.readDocumentAssets()
	l.loadChatbox()
	for file, doc := range l.docs {
		if file != LayoutFileName {
			l.pkg.Modules[file] = doc
		}
	}
	l.pkg.Problems = l.probs.list
	if l.failed {
		return l.pkg, ErrThemeLoad
	}
	return l.pkg, nil
}

func (l *packageLoader) hasAO2Files() bool {
	for _, file := range []string{DesignFileName, FontsFileName, SoundsFileName, PenaltyFileName} {
		if l.present[filepath.ToSlash(file)] {
			return true
		}
	}
	return false
}

func (l *packageLoader) error(pos Pos, msg string) {
	l.failed = true
	l.probs.error(pos, msg)
}

func (l *packageLoader) addProblems(problems []Problem) {
	for _, problem := range problems {
		if problem.Kind == ProblemError {
			l.failed = true
		}
		l.probs.add(problem.Pos, problem.Kind, problem.Msg)
	}
}
