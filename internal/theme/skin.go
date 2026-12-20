package theme

import (
	"io/fs"
	"strings"
)

const (
	skinMarkupFile = "chatbox.html"
	skinStyleFile  = "chatbox.css"
	skinDefaultDoc = `<chatbox><showname></showname><message></message><arrow></arrow></chatbox>`
)

// Skin is one chatbox document and the media its own folder provides.
type Skin struct {
	Root       *Node
	Sheets     []*Sheet
	Files      map[string][]byte
	Shouts     []SkinShout
	Speedlines []SkinSpeedlines
	Colors     []SkinColor
	Fonts      []SkinFont
	Legacy     bool
	sheetFiles map[string]bool
}

// SkinColor is one AO2 chat colour and its markup behaviour.
type SkinColor struct {
	Index   int
	Color   RGB
	Start   string
	End     string
	Name    string
	Remove  bool
	Talking bool
}

// SkinFont is one local @font-face source and its computed descriptors.
type SkinFont struct {
	Family string
	Style  string
	Weight int
	Data   []byte
}

// SkinSource can mark a folder as server-provided, whose fonts must not load.
type SkinSource interface {
	SkinFromServer() bool
}

// SkinShout is one shout bubble declared outside the chatbox root.
type SkinShout struct {
	Name  string
	Src   string
	Sound string
}

// SkinSpeedlines is one side's speedlines image.
type SkinSpeedlines struct {
	Side string
	Src  string
}

func (s *Skin) addSheet(sheet *Sheet) {
	if sheet != nil {
		s.Sheets = append(s.Sheets, sheet)
	}
}

func (r *documentReader) skinSheet(skin *Skin, name string, data []byte) *Sheet {
	if name != skinMarkupFile {
		if skin.sheetFiles[name] {
			return nil
		}
		skin.sheetFiles[name] = true
	}
	sheet, problems := ReadCSS(name, data)
	r.addProblems(problems)
	if source, ok := r.fsys.(SkinSource); ok && source.SkinFromServer() && len(sheet.FontFaces) != 0 {
		r.probs.add(sheet.FontFaces[0].Pos, ProblemNotice, "fonts in a server skin are not loaded")
		sheet.FontFaces = nil
	}
	r.checkSheetURLs(sheet)
	return sheet
}

// ReadSkin reads chatbox.html, chatbox.css or both from one folder. New skins have no stock fallbacks.
func ReadSkin(fsys fs.FS) (*Skin, []Problem) {
	return readSkin(fsys, maxSkinBytes)
}

func readSkin(fsys fs.FS, byteCap int, preloaded ...map[string][]byte) (*Skin, []Problem) {
	r := newDocumentReader(fsys, byteCap)
	skin := &Skin{Files: r.files, sheetFiles: make(map[string]bool)}
	if len(preloaded) != 0 {
		for name, data := range preloaded[0] {
			r.files[name] = data
			r.bytes += len(data)
		}
	}
	if r.bytes > byteCap {
		r.probs.error(documentPos(skinMarkupFile), "skin exceeds maxSkinBytes")
		return skin, r.probs.list
	}
	htmlData, hasHTML := r.read(skinMarkupFile, false, maxThemeFileBytes)
	cssData, hasCSS := r.read(skinStyleFile, false, maxThemeFileBytes)
	if !hasHTML && !hasCSS && !hasProblemErrors(r.probs.list) {
		r.probs.error(documentPos(skinMarkupFile), "skin needs chatbox.html, chatbox.css or both")
	}
	if hasCSS {
		skin.addSheet(r.skinSheet(skin, skinStyleFile, cssData))
	}
	if !hasHTML {
		htmlData = []byte(skinDefaultDoc)
	}
	document, problems := ReadMarkup(skinMarkupFile, htmlData)
	r.addProblems(problems)
	if countDocumentNodes(document) > maxSkinNodes {
		r.probs.error(documentPos(skinMarkupFile), "skin exceeds maxSkinNodes")
	}
	readSkinDocument(r, skin, document)
	skin.collectFonts()
	return skin, r.probs.list
}

func readSkinDocument(r *documentReader, skin *Skin, document *Node) {
	if document == nil {
		return
	}
	for _, node := range document.Kids {
		switch node.Tag {
		case "link":
			readSkinLink(r, skin, node)
		case "style":
			checkSkinAttributes(r, node)
			skin.addSheet(r.skinSheet(skin, node.Pos.File, []byte(nodeText(node))))
		case "chatbox":
			if skin.Root != nil {
				r.probs.error(node.Pos, "skin has more than one chatbox root")
				continue
			}
			skin.Root = node
			checkSkinTree(r, node, true)
		case "shout":
			readSkinShout(r, skin, node)
		case "speedlines":
			readSkinSpeedlines(r, skin, node)
		case "":
			if strings.TrimSpace(node.Text) != "" {
				r.probs.error(node.Pos, "text is not allowed outside chatbox")
			}
		default:
			r.probs.error(node.Pos, "element <"+node.Tag+"> is not allowed at the skin top level")
		}
	}
	if skin.Root == nil && !hasProblemErrors(r.probs.list) {
		r.probs.error(document.Pos, "skin has no chatbox root")
	}
}

func skinAttribute(node *Node, name string) string {
	attr, _ := markupAttr(node, name)
	return attr.Value
}

func readSkinLink(r *documentReader, skin *Skin, node *Node) {
	checkSkinAttributes(r, node, "rel", "href")
	if skinAttribute(node, "rel") != "stylesheet" {
		r.probs.error(node.Pos, "skin link rel must be stylesheet")
	}
	href := skinAttribute(node, "href")
	if href == "" {
		r.probs.error(node.Pos, "skin stylesheet link has no href")
		return
	}
	name, msg := cleanPackageURL(href)
	if msg != "" {
		r.probs.error(node.Pos, msg)
		return
	}
	data, ok := r.read(name, true, maxThemeFileBytes)
	if ok {
		skin.addSheet(r.skinSheet(skin, name, data))
	}
}

func readSkinShout(r *documentReader, skin *Skin, node *Node) {
	checkSkinAttributes(r, node, "name", "src", "sound")
	shout := SkinShout{Name: skinAttribute(node, "name"), Src: skinAttribute(node, "src"), Sound: skinAttribute(node, "sound")}
	if shout.Name == "" || shout.Src == "" {
		r.probs.error(node.Pos, "shout needs name and src")
	}
	for _, attr := range node.Attrs {
		if attr.Name == "src" || attr.Name == "sound" && attr.Value != "" {
			r.reference(attr.Value, attr.Pos)
		}
	}
	skin.Shouts = append(skin.Shouts, shout)
}

func readSkinSpeedlines(r *documentReader, skin *Skin, node *Node) {
	checkSkinAttributes(r, node, "side", "src")
	lines := SkinSpeedlines{Side: skinAttribute(node, "side"), Src: skinAttribute(node, "src")}
	if lines.Side == "" || lines.Src == "" {
		r.probs.error(node.Pos, "speedlines needs side and src")
	}
	for _, attr := range node.Attrs {
		if attr.Name == "src" {
			r.reference(attr.Value, attr.Pos)
		}
	}
	skin.Speedlines = append(skin.Speedlines, lines)
}

func checkSkinTree(r *documentReader, node *Node, root bool) {
	if node.Tag == "" {
		r.probs.error(node.Pos, "text is not allowed in a chatbox skin")
		return
	}
	if !root && node.Tag == "chatbox" {
		r.probs.error(node.Pos, "chatbox is allowed only as the skin root")
		return
	}
	allowed := []string{"id", "class", "style"}
	switch node.Tag {
	case "chatbox":
		allowed = append(allowed, "side", "pair")
	case "img":
		allowed = append(allowed, "src")
	case "div", "showname", "message", "arrow", "char-icon", "evidence":
	default:
		r.probs.error(node.Pos, "element <"+node.Tag+"> is not allowed in a chatbox skin")
		return
	}
	checkSkinAttributes(r, node, allowed...)
	for _, attr := range node.Attrs {
		if attr.Name == "src" {
			r.reference(attr.Value, attr.Pos)
		}
	}
	for _, child := range node.Kids {
		checkSkinTree(r, child, false)
	}
}

func checkSkinAttributes(r *documentReader, node *Node, allowed ...string) {
	for _, attr := range node.Attrs {
		ok := false
		for _, name := range allowed {
			if attr.Name == name {
				ok = true
				break
			}
		}
		if !ok {
			r.probs.error(attr.Pos, "attribute "+attr.Name+" is not allowed on <"+node.Tag+"> in a skin")
		}
		if strings.ContainsAny(attr.Value, "{}") {
			r.probs.error(attr.Pos, "bindings are not allowed in a skin")
		}
		if attr.Name == "style" {
			checkSkinVariables(r, attr)
		}
	}
}

func checkSkinVariables(r *documentReader, attr Attr) {
	sheet, problems := ReadCSS(attr.Pos.File, []byte("* { "+attr.Value+" }"))
	r.addProblems(problems)
	for _, rule := range sheet.Rules {
		for _, decl := range rule.Decls {
			if !strings.HasPrefix(decl.Prop, "--") {
				r.probs.error(decl.Pos, "style may set custom properties only")
			}
		}
	}
}
