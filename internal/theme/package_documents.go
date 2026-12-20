package theme

import (
	"maps"
	"slices"
	"strconv"
	"strings"
)

func (l *packageLoader) loadDocument(file string, pos Pos) *Node {
	if doc, ok := l.docs[file]; ok {
		return doc
	}
	if l.loading[file] {
		l.error(packageProblemPos(file, pos), "cyclic module reference: "+file)
		return nil
	}
	l.loading[file] = true
	data, ok := l.readFile(file, pos)
	if !ok {
		delete(l.loading, file)
		l.blocked[file] = true
		return nil
	}
	doc, problems := ReadMarkup(file, data)
	l.addProblems(problems)
	walkNodes(doc, func(n *Node) {
		if n.Tag != "module" {
			return
		}
		attr, ok := markupAttr(n, "src")
		if !ok {
			return
		}
		if ref, ok := l.requiredReference(attr.Value, attr.Pos, true); ok {
			l.loadDocument(ref, attr.Pos)
		}
	})
	delete(l.loading, file)
	l.docs[file] = doc
	return doc
}

func (l *packageLoader) readLayoutHead() {
	if l.pkg.Layout == nil {
		return
	}
	info, problems := readPackageInfo(l.pkg.Layout)
	l.pkg.Info = info
	l.addProblems(problems)
	if head := findNode(l.pkg.Layout, "head"); head != nil {
		walkNodes(head, func(n *Node) {
			if n.Tag == "link" {
				l.readLink(n)
			}
		})
	}
	walkNodes(l.pkg.Layout, func(n *Node) {
		if n.Tag != "screen" {
			return
		}
		attr, ok := markupAttr(n, "name")
		if !ok {
			l.error(n.Pos, "screen has no name")
			return
		}
		if !knownScreenName(attr.Value) {
			l.error(attr.Pos, "unknown screen "+attr.Value)
		}
	})
}

// ReadInfo reads layout.html's metadata without loading the files it references.
func ReadInfo(file string, src []byte) (Info, []Problem) {
	layout, problems := ReadMarkup(file, src)
	info, infoProblems := readPackageInfo(layout)
	var out problemCollector
	for _, problem := range append(problems, infoProblems...) {
		out.add(problem.Pos, problem.Kind, problem.Msg)
	}
	return info, out.list
}

func readPackageInfo(layout *Node) (Info, []Problem) {
	var info Info
	var out problemCollector
	head := findNode(layout, "head")
	if head == nil {
		pos := Pos{Line: 1, Col: 1}
		if layout != nil {
			pos = layout.Pos
		}
		out.error(pos, "layout.html has no head")
		return info, out.list
	}
	titleSeen, formatSeen := false, false
	walkNodes(head, func(n *Node) {
		switch n.Tag {
		case "title":
			if !titleSeen {
				titleSeen = true
				info.Title = strings.TrimSpace(nodeText(n))
			}
		case "meta":
			readInfoMeta(n, &info, &formatSeen, &out)
		}
	})
	if !titleSeen {
		out.error(head.Pos, "layout.html has no title")
	}
	if !formatSeen {
		out.error(head.Pos, "layout.html has no format metadata")
	}
	return info, out.list
}

func readInfoMeta(n *Node, info *Info, formatSeen *bool, out *problemCollector) {
	name, ok := markupAttr(n, "name")
	if !ok {
		out.error(n.Pos, "meta has no name")
		return
	}
	content, ok := markupAttr(n, "content")
	if !ok {
		out.error(n.Pos, "meta "+name.Value+" has no content")
		return
	}
	switch name.Value {
	case "author":
		info.Author = content.Value
	case "license":
		info.License = content.Value
	case "version":
		info.Version = content.Value
	case "description":
		info.Description = content.Value
	case "format":
		*formatSeen = true
		format, err := strconv.Atoi(content.Value)
		if err != nil {
			out.error(content.Pos, "invalid theme format "+content.Value)
			return
		}
		info.Format = format
		if format != themeFormatMajor {
			out.error(content.Pos, "unsupported theme format "+content.Value)
		}
	default:
		out.error(name.Pos, "unknown metadata name "+name.Value)
	}
}

func (l *packageLoader) readLink(n *Node) {
	rel, ok := markupAttr(n, "rel")
	if !ok {
		l.error(n.Pos, "link has no rel")
		return
	}
	href, hasHref := markupAttr(n, "href")
	if !hasHref {
		l.error(n.Pos, "link "+rel.Value+" has no href")
		return
	}
	switch rel.Value {
	case "stylesheet":
		if file, ok := l.requiredReference(href.Value, href.Pos, true); ok {
			if sheet := l.loadSheet(file, href.Pos); sheet != nil {
				l.pkg.Sheets = append(l.pkg.Sheets, sheet)
			}
		}
	case "templates":
		if file, ok := l.requiredReference(href.Value, href.Pos, true); ok {
			l.loadDocument(file, href.Pos)
		}
	case "sound":
		name, ok := markupAttr(n, "name")
		if !ok || !knownThemeSound(name.Value) {
			l.error(n.Pos, "unknown theme sound "+name.Value)
			return
		}
		if file, ok := l.requiredReference(href.Value, href.Pos, true); ok {
			l.readAsset(file, href.Pos)
		}
	case "subtheme":
		if hasHref {
			l.requiredReference(href.Value, href.Pos, true)
		}
	default:
		l.error(rel.Pos, "unknown link rel "+rel.Value)
	}
}

var knownScreenNames = [...]string{"servers", "charselect", "courtroom", "settings", "about", "wardrobe"}

func knownScreenName(name string) bool {
	return slices.Contains(knownScreenNames[:], name)
}

func knownThemeSound(name string) bool {
	switch name {
	case "witness_testimony", "cross_examination", "not_guilty", "guilty",
		"evidence_present", "penalty_up", "penalty_down":
		return true
	default:
		return false
	}
}

func (l *packageLoader) loadSheet(file string, pos Pos) *Sheet {
	if sheet, ok := l.sheets[file]; ok {
		return sheet
	}
	data, ok := l.readFile(file, pos)
	if !ok {
		l.blocked[file] = true
		return nil
	}
	sheet, problems := ReadCSS(file, data)
	l.addProblems(problems)
	l.sheets[file] = sheet
	l.readSheetAssets(sheet)
	return sheet
}

func (l *packageLoader) readSheetAssets(sheet *Sheet) {
	for _, rule := range sheet.Rules {
		l.readDeclAssets(rule.Decls)
	}
	for _, face := range sheet.FontFaces {
		l.readDeclAssets(face.Decls)
	}
	for _, keyframes := range sheet.Keyframes {
		for _, frame := range keyframes.Frames {
			l.readDeclAssets(frame.Decls)
		}
	}
	for _, media := range sheet.Media {
		for _, rule := range media.Rules {
			l.readDeclAssets(rule.Decls)
		}
	}
}

func (l *packageLoader) readDeclAssets(decls []Decl) {
	for _, decl := range decls {
		tokens := decl.Value
		for i := 0; i < len(tokens); i++ {
			if tokens[i].Kind != TokenFunction || !strings.EqualFold(tokens[i].Text, "url(") || i+1 >= len(tokens) {
				continue
			}
			value := strings.Trim(tokens[i+1].Text, `"'`)
			l.assetReference(value, tokens[i].Pos, false)
			i++
		}
	}
}

func (l *packageLoader) readDocumentAssets() {
	for _, file := range slices.Sorted(maps.Keys(l.docs)) {
		walkNodes(l.docs[file], func(n *Node) {
			for _, attr := range n.Attrs {
				if n.Tag == "module" && attr.Name == "src" || n.Tag == "link" {
					continue
				}
				switch attr.Name {
				case "src":
					l.assetReference(attr.Value, attr.Pos, true)
				case "sound":
					if n.Tag == "shout" {
						l.assetReference(attr.Value, attr.Pos, false)
					}
				}
			}
		})
	}
}

func (l *packageLoader) requiredReference(value string, pos Pos, reported bool) (string, bool) {
	if strings.Contains(value, "{") {
		l.error(pos, "a binding is not allowed in a required file path: "+value)
		return "", false
	}
	file, msg := cleanPackageURL(value)
	if msg != "" {
		if !reported {
			l.error(pos, msg)
		}
		return "", false
	}
	return file, true
}

func (l *packageLoader) assetReference(value string, pos Pos, reported bool) {
	if strings.Contains(value, "{") {
		return
	}
	file, msg := cleanPackageURL(value)
	if msg != "" {
		if !reported {
			l.error(pos, msg)
		}
		return
	}
	l.readAsset(file, pos)
}

func markupAttr(n *Node, name string) (Attr, bool) {
	for _, attr := range n.Attrs {
		if attr.Name == name {
			return attr, true
		}
	}
	return Attr{}, false
}

func findNode(root *Node, tag string) *Node {
	if root.Tag == tag {
		return root
	}
	for _, kid := range root.Kids {
		if found := findNode(kid, tag); found != nil {
			return found
		}
	}
	return nil
}

func walkNodes(root *Node, fn func(*Node)) {
	if root == nil {
		return
	}
	fn(root)
	for _, kid := range root.Kids {
		walkNodes(kid, fn)
	}
}

func nodeText(n *Node) string {
	if n.Tag == "" {
		return n.Text
	}
	var text strings.Builder
	for _, kid := range n.Kids {
		text.WriteString(nodeText(kid))
	}
	return text.String()
}
