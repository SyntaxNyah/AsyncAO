package theme

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
)

const (
	maxSkinNodes     = 256
	maxSkinBytes     = 16 << 20
	maxEffectParts   = 64
	maxConfigEntries = 256
	maxEffectBytes   = 16 << 20
	documentPosLine  = 1
	documentPosCol   = 1
)

// documentReader reads one self-contained skin or effect folder within fixed byte caps.
type documentReader struct {
	fsys  fs.FS
	files map[string][]byte
	bytes int
	cap   int
	probs problemCollector
}

func newDocumentReader(fsys fs.FS, cap int) *documentReader {
	return &documentReader{fsys: fsys, files: make(map[string][]byte), cap: cap}
}

func documentPos(file string) Pos {
	return Pos{File: file, Line: documentPosLine, Col: documentPosCol}
}

func (r *documentReader) read(name string, required bool, limit int) ([]byte, bool) {
	if data, ok := r.files[name]; ok {
		return data, true
	}
	pos := documentPos(name)
	if r.fsys == nil {
		if required {
			r.probs.error(pos, "missing file "+name)
		}
		return nil, false
	}
	file, err := r.fsys.Open(name)
	if err != nil {
		if required || !errors.Is(err, fs.ErrNotExist) {
			r.probs.error(pos, fmt.Sprintf("read %s: %v", name, err))
		}
		return nil, false
	}
	defer file.Close()
	if limit <= 0 || limit > r.cap-r.bytes {
		limit = r.cap - r.bytes
	}
	if limit < 0 {
		limit = 0
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(limit)+1))
	if err != nil {
		r.probs.error(pos, fmt.Sprintf("read %s: %v", name, err))
		return nil, false
	}
	if len(data) > limit {
		r.probs.error(pos, name+" exceeds its file or folder byte cap")
		return nil, false
	}
	r.bytes += len(data)
	r.files[name] = data
	return data, true
}

func (r *documentReader) reference(value string, pos Pos) {
	if strings.ContainsAny(value, "{}") {
		r.probs.error(pos, "bindings are not allowed in a document file path: "+value)
		return
	}
	name, msg := cleanPackageURL(value)
	if msg != "" {
		r.probs.error(pos, msg)
		return
	}
	r.read(name, true, r.cap-r.bytes)
}

func (r *documentReader) sheet(name string, data []byte) *Sheet {
	sheet, problems := ReadCSS(name, data)
	r.addProblems(problems)
	r.checkSheetURLs(sheet)
	return sheet
}

func (r *documentReader) addProblems(problems []Problem) {
	for _, problem := range problems {
		r.probs.add(problem.Pos, problem.Kind, problem.Msg)
	}
}

func (r *documentReader) checkSheetURLs(sheet *Sheet) {
	if sheet == nil {
		return
	}
	for _, rule := range sheet.Rules {
		r.checkDeclURLs(rule.Decls)
	}
	for _, face := range sheet.FontFaces {
		r.checkDeclURLs(face.Decls)
	}
	for _, keyframes := range sheet.Keyframes {
		for _, frame := range keyframes.Frames {
			r.checkDeclURLs(frame.Decls)
		}
	}
	for _, block := range sheet.Media {
		for _, rule := range block.Rules {
			r.checkDeclURLs(rule.Decls)
		}
	}
	for _, block := range sheet.Supports {
		for _, rule := range block.Rules {
			r.checkDeclURLs(rule.Decls)
		}
	}
}

func (r *documentReader) checkDeclURLs(decls []Decl) {
	for _, decl := range decls {
		for index := 0; index+1 < len(decl.Value); index++ {
			token := decl.Value[index]
			if token.Kind != TokenFunction || !strings.EqualFold(token.Text, "url(") {
				continue
			}
			value := strings.Trim(decl.Value[index+1].Text, `"'`)
			r.reference(value, token.Pos)
			index++
		}
	}
}

func countDocumentNodes(root *Node) int {
	if root == nil {
		return 0
	}
	count := 0
	walkNodes(root, func(*Node) { count++ })
	return count
}

func hasProblemErrors(problems []Problem) bool {
	for _, problem := range problems {
		if problem.Kind == ProblemError {
			return true
		}
	}
	return false
}
