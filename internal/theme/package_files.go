package theme

import (
	"io/fs"
	"path"

	"github.com/SyntaxNyah/AsyncAO/internal/safepath"
)

func (l *packageLoader) scanFiles() error {
	return fs.WalkDir(l.fsys, ".", func(file string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if file == "." {
				return walkErr
			}
			l.error(Pos{File: file, Line: 1, Col: 1}, walkErr.Error())
			return nil
		}
		if file == "." {
			return nil
		}
		pos := Pos{File: file, Line: 1, Col: 1}
		if safepath.UnsafeRel(file) || safepath.TooDeep(file, safepath.MaxDepth) {
			l.error(pos, "path leaves the theme folder: "+file)
			l.blocked[file] = true
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		l.present[file] = true
		if entry.Type()&fs.ModeSymlink != 0 {
			l.error(pos, "symbolic link is not allowed: "+file)
			l.blocked[file] = true
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			l.error(pos, err.Error())
			l.blocked[file] = true
			return nil
		}
		if !info.Mode().IsRegular() {
			l.error(pos, "not a regular file: "+file)
			l.blocked[file] = true
			return nil
		}
		if l.files >= maxThemeFiles {
			l.blocked[file] = true
			if !l.fileCap {
				l.fileCap = true
				l.error(pos, "theme exceeds maxThemeFiles")
			}
			return nil
		}
		l.files++
		l.sizes[file] = info.Size()
		l.pkg.versions[file] = fileVersion{ModUnix: info.ModTime().UnixNano(), Size: info.Size()}
		if isPackageTextFile(file) {
			if info.Size() > int64(maxThemeFileBytes) {
				l.error(pos, file+" exceeds maxThemeFileBytes")
				l.blocked[file] = true
			}
			return nil
		}
		if l.byteCap || info.Size() > int64(maxThemeBytes)-l.bytes {
			l.blocked[file] = true
			if !l.byteCap {
				l.byteCap = true
				l.error(pos, "theme files exceed maxThemeBytes")
			}
			return nil
		}
		l.bytes += info.Size()
		return nil
	})
}

func isPackageTextFile(file string) bool {
	switch path.Ext(file) {
	case ".html", ".css":
		return true
	default:
		return false
	}
}

func (l *packageLoader) readFile(file string, pos Pos) ([]byte, bool) {
	if l.blocked[file] {
		return nil, false
	}
	if _, ok := l.sizes[file]; !ok {
		l.error(packageProblemPos(file, pos), "file is missing or not a regular file: "+file)
		return nil, false
	}
	data, err := fs.ReadFile(l.fsys, file)
	if err != nil {
		l.error(packageProblemPos(file, pos), err.Error())
		return nil, false
	}
	if isPackageTextFile(file) && len(data) > maxThemeFileBytes {
		l.error(packageProblemPos(file, pos), file+" exceeds maxThemeFileBytes")
		l.blocked[file] = true
		return nil, false
	}
	return data, true
}

func (l *packageLoader) readAsset(file string, pos Pos) {
	if _, ok := l.pkg.Files[file]; ok {
		return
	}
	data, ok := l.readFile(file, pos)
	if !ok {
		return
	}
	if int64(len(data)) > int64(maxThemeBytes)-l.fileData {
		l.error(packageProblemPos(file, pos), file+" exceeds maxThemeBytes")
		l.blocked[file] = true
		return
	}
	l.fileData += int64(len(data))
	l.pkg.Files[file] = data
}

func packageProblemPos(file string, pos Pos) Pos {
	if pos.File == "" {
		pos.File = file
	}
	if pos.Line == 0 {
		pos.Line = 1
		pos.Col = 1
	}
	return pos
}
