package theme

import (
	"sort"
	"strings"
)

const (
	maxReportOneOffs = 200
	userCSSFileName  = "user.css"
)

var reportElementNames = [...]string{"viewport", "chat-log", "mascot"}

// BuildReport combines load problems with the authoring notices a package can
// derive without laying out a screen. The returned slice is independent of pkg.
func BuildReport(pkg *Package, userCSS []byte) []Problem {
	var out problemCollector
	if pkg == nil {
		out.add(Pos{}, ProblemError, "nil theme package")
		return out.list
	}
	for _, problem := range pkg.Problems {
		out.add(problem.Pos, problem.Kind, problem.Msg)
	}
	presentScreens := make(map[string]bool)
	presentElements := make(map[string]bool)
	oneOffs := make(map[string]int, maxReportOneOffs)
	oneOffPos := make(map[string]Pos, maxReportOneOffs)
	walkNodes(pkg.Layout, func(n *Node) {
		collectReportNode(n, presentScreens, presentElements, oneOffs, oneOffPos)
	})
	for _, file := range sortedModuleNames(pkg.Modules) {
		walkNodes(pkg.Modules[file], func(n *Node) {
			collectReportNode(n, presentScreens, presentElements, oneOffs, oneOffPos)
		})
	}
	layoutPos := Pos{}
	if pkg.Layout != nil {
		layoutPos = pkg.Layout.Pos
	}
	for _, name := range knownScreenNames {
		if !presentScreens[name] {
			out.add(layoutPos, ProblemNotice, "screen is not in the theme: "+name)
		}
	}
	for _, name := range reportElementNames {
		if !presentElements[name] {
			out.add(layoutPos, ProblemNotice, "Go-drawn element is not in the theme: "+name)
		}
	}
	if !pkg.defaultChatbox {
		out.add(layoutPos, ProblemNotice, "default chatbox is not in the theme")
	}
	oneOffKeys := make([]string, 0, len(oneOffs))
	for key := range oneOffs {
		oneOffKeys = append(oneOffKeys, key)
	}
	sort.Strings(oneOffKeys)
	for _, key := range oneOffKeys {
		if oneOffs[key] > 1 {
			out.add(oneOffPos[key], ProblemNotice, "repeated one-off; consider a template")
		}
	}
	usedVars := make(map[string]bool)
	for _, sheet := range pkg.Sheets {
		collectSheetVars(sheet, usedVars)
	}
	walkNodes(pkg.Layout, func(n *Node) { collectNodeVars(n, usedVars) })
	for _, file := range sortedModuleNames(pkg.Modules) {
		walkNodes(pkg.Modules[file], func(n *Node) { collectNodeVars(n, usedVars) })
	}
	reportSlowRepeats(pkg, &out)
	if len(userCSS) != 0 {
		reportUserCSS(userCSS, usedVars, &out)
	}
	return out.list
}

func sortedModuleNames(modules map[string]*Node) []string {
	names := make([]string, 0, len(modules))
	for name := range modules {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func collectReportNode(n *Node, screens, elements map[string]bool, oneOffs map[string]int, positions map[string]Pos) {
	if n == nil {
		return
	}
	if n.Tag == "screen" {
		if attr, ok := markupAttr(n, "name"); ok {
			screens[attr.Value] = true
		}
	}
	for _, name := range reportElementNames {
		if n.Tag == name {
			elements[name] = true
		}
	}
	if n.Tag != "" && n.Tag != "html" && n.Tag != "head" && n.Tag != "body" && n.Tag != "screen" && n.Tag != "template" {
		key := reportNodeKey(n)
		if len(oneOffs) < maxReportOneOffs || oneOffs[key] != 0 {
			oneOffs[key]++
			if oneOffs[key] == 1 {
				positions[key] = n.Pos
			}
		}
	}
}

func reportNodeKey(n *Node) string {
	var out strings.Builder
	out.WriteString(n.Tag)
	out.WriteByte(0)
	out.WriteString(n.Text)
	attrs := append([]Attr(nil), n.Attrs...)
	sort.Slice(attrs, func(i, j int) bool {
		if attrs[i].Name == attrs[j].Name {
			return attrs[i].Value < attrs[j].Value
		}
		return attrs[i].Name < attrs[j].Name
	})
	for _, attr := range attrs {
		out.WriteByte(0)
		out.WriteString(attr.Name)
		out.WriteByte('=')
		out.WriteString(attr.Value)
	}
	for _, kid := range n.Kids {
		out.WriteByte(0)
		out.WriteString(reportNodeKey(kid))
	}
	return out.String()
}

func collectSheetVars(sheet *Sheet, used map[string]bool) {
	for _, rule := range sheet.Rules {
		collectDeclVars(rule.Decls, used)
	}
	for _, face := range sheet.FontFaces {
		collectDeclVars(face.Decls, used)
	}
	for _, frames := range sheet.Keyframes {
		for _, frame := range frames.Frames {
			collectDeclVars(frame.Decls, used)
		}
	}
	for _, block := range sheet.Media {
		for _, rule := range block.Rules {
			collectDeclVars(rule.Decls, used)
		}
	}
	for _, block := range sheet.Supports {
		for _, rule := range block.Rules {
			collectDeclVars(rule.Decls, used)
		}
	}
}

func collectDeclVars(decls []Decl, used map[string]bool) {
	for _, decl := range decls {
		collectTokenVars(decl.Value, used)
	}
}

func collectTokenVars(tokens []Token, used map[string]bool) {
	for index, token := range tokens {
		if token.Kind == TokenFunction && strings.EqualFold(token.Text, "var(") && index+1 < len(tokens) {
			name := tokens[index+1].Text
			if strings.HasPrefix(name, "--") {
				used[name] = true
			}
		}
	}
}

func collectNodeVars(n *Node, used map[string]bool) {
	if n == nil {
		return
	}
	for _, attr := range n.Attrs {
		if attr.Name == "style" {
			collectTextVars(attr.Value, used)
		}
	}
}

func collectTextVars(text string, used map[string]bool) {
	for offset := 0; offset < len(text); {
		index := strings.Index(text[offset:], "var(")
		if index < 0 {
			return
		}
		start := offset + index + len("var(")
		end := start
		for end < len(text) && text[end] != ')' && text[end] != ',' && text[end] != ';' && text[end] != ' ' && text[end] != '\t' {
			end++
		}
		if strings.HasPrefix(text[start:end], "--") {
			used[text[start:end]] = true
		}
		offset = end
	}
}

func reportUserCSS(src []byte, used map[string]bool, out *problemCollector) {
	sheet, problems := ReadCSS(userCSSFileName, src)
	for _, problem := range problems {
		out.add(problem.Pos, ProblemNotice, problem.Msg)
	}
	if sheet == nil {
		return
	}
	defined := make(map[string]Pos)
	for _, rule := range sheet.Rules {
		for _, decl := range rule.Decls {
			if strings.HasPrefix(decl.Prop, "--") {
				defined[decl.Prop] = decl.Pos
				continue
			}
			if decl.Prop != "display" || len(decl.Value) != 1 || decl.Value[0].Text != "none" {
				out.add(decl.Pos, ProblemNotice, "user.css declaration is not applied: "+decl.Prop)
			}
		}
	}
	names := make([]string, 0, len(defined))
	for name := range defined {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if !used[name] {
			out.add(defined[name], ProblemNotice, "user.css custom property is not read by the theme: "+name)
		}
	}
}

func reportSlowRepeats(pkg *Package, out *problemCollector) {
	walkNodes(pkg.Layout, func(n *Node) {
		if n.Tag == "repeat" && len(n.Kids) != 0 && !repeatBodyFixed(pkg, n.Kids[0]) {
			out.add(n.Pos, ProblemNotice, "repeat body has no fixed size found; all rows may be laid out")
		}
	})
	for _, file := range sortedModuleNames(pkg.Modules) {
		walkNodes(pkg.Modules[file], func(n *Node) {
			if n.Tag == "repeat" && len(n.Kids) != 0 && !repeatBodyFixed(pkg, n.Kids[0]) {
				out.add(n.Pos, ProblemNotice, "repeat body has no fixed size found; all rows may be laid out")
			}
		})
	}
}

func repeatBodyFixed(pkg *Package, body *Node) bool {
	if attr, ok := markupAttr(body, "style"); ok && inlineFixedBody(attr.Value) {
		return true
	}
	for _, sheet := range pkg.Sheets {
		for _, rule := range sheet.Rules {
			fixed := false
			for _, decl := range rule.Decls {
				if decl.Prop == "height" || decl.Prop == "aspect-ratio" {
					fixed = true
					break
				}
			}
			if !fixed {
				continue
			}
			for _, selector := range rule.Selectors {
				if len(selector.Parts) != 0 && reportSelectorMatches(selector.Parts[len(selector.Parts)-1], body) {
					return true
				}
			}
		}
	}
	return false
}

func inlineFixedBody(style string) bool {
	for _, declaration := range strings.Split(style, ";") {
		property, _, ok := strings.Cut(declaration, ":")
		if !ok {
			continue
		}
		switch strings.TrimSpace(property) {
		case "height", "aspect-ratio":
			return true
		}
	}
	return false
}

func reportSelectorMatches(part SelectorPart, node *Node) bool {
	classes := make(map[string]bool)
	id := ""
	if attr, ok := markupAttr(node, "class"); ok {
		for _, class := range strings.Fields(attr.Value) {
			classes[class] = true
		}
	}
	if attr, ok := markupAttr(node, "id"); ok {
		id = attr.Value
	}
	for _, item := range part.Items {
		switch item.Kind {
		case SelectorItemTag:
			if item.Name != node.Tag {
				return false
			}
		case SelectorItemClass:
			if !classes[item.Name] {
				return false
			}
		case SelectorItemID:
			if item.Name != id {
				return false
			}
		case SelectorItemUniversal:
		default:
			return false
		}
	}
	return true
}
