package theme

import (
	"bytes"
	"io"
	"path/filepath"
	"strings"

	"golang.org/x/net/html"
)

// Node is one element or text node in a markup fragment.
type Node struct {
	Tag   string // "" for a text node
	Text  string
	Attrs []Attr
	Kids  []*Node
	Pos   Pos
}

// Attr is one source attribute and its position.
type Attr struct {
	Name, Value string
	Pos         Pos
}

// ReadMarkup reads strict HTML into a tree. Invalid HTML is reported, never repaired.
func ReadMarkup(file string, src []byte) (*Node, []Problem) {
	root := &Node{Tag: "#root", Pos: Pos{File: file, Line: 1, Col: 1}}
	var probs problemCollector
	if len(src) > maxThemeFileBytes {
		probs.error(root.Pos, "markup file exceeds maxThemeFileBytes")
		return root, probs.list
	}

	b := markupBuilder{
		file:     file,
		root:     root,
		stack:    []*Node{root},
		cursor:   newSourceCursor(file),
		document: isMarkupDocument(file),
	}
	z := html.NewTokenizer(bytes.NewReader(src))
	z.SetMaxBuf(maxThemeFileBytes + 1)
	b.z = z

	for {
		tt := z.Next()
		raw := append([]byte(nil), z.Raw()...)
		pos := b.cursor.pos()
		b.cursor.advance(raw)

		switch tt {
		case html.ErrorToken:
			if z.Err() != io.EOF {
				probs.error(pos, z.Err().Error())
				return root, probs.list
			}
			b.finish(&probs)
			b.normalizeDocument()
			enforceMarkupDepth(root, &probs)
			checkVocabulary(root, &probs)
			return root, probs.list
		case html.DoctypeToken:
			// The file name, not a doctype in a fragment, selects document mode.
		case html.CommentToken:
			// Comments and doctypes are not document nodes.
		case html.StartTagToken, html.SelfClosingTagToken:
			n := b.startNode(pos, raw)
			if b.depthExceeded() {
				probs.error(n.Pos, "maximum markup nesting exceeded")
				return root, probs.list
			}
			b.addStart(n, tt == html.SelfClosingTagToken, &probs)
		case html.EndTagToken:
			name, _ := z.TagName()
			b.addEnd(string(name), pos, &probs)
		case html.TextToken:
			text := string(z.Text())
			b.addText(text, pos)
		}
	}
}

const htmlWhitespace = " \t\r\n\f"

type markupBuilder struct {
	file     string
	z        *html.Tokenizer
	root     *Node
	stack    []*Node
	cursor   sourceCursor
	document bool
}

func isMarkupDocument(file string) bool {
	return strings.EqualFold(filepath.Base(file), "layout.html")
}

func (b *markupBuilder) startNode(pos Pos, raw []byte) *Node {
	name, more := b.z.TagName()
	n := &Node{Tag: string(name), Pos: pos}
	for more {
		key, value, next := b.z.TagAttr()
		n.Attrs = append(n.Attrs, Attr{Name: string(key), Value: string(value), Pos: pos})
		more = next
	}
	positions := markupAttrPositions(raw, pos, len(n.Attrs))
	for i := range n.Attrs {
		if positions[i].Line != 0 {
			n.Attrs[i].Pos = positions[i]
		}
	}
	return n
}

func markupAttrPositions(raw []byte, start Pos, count int) []Pos {
	positions := make([]Pos, count)
	if count == 0 || len(raw) < 2 {
		return positions
	}
	i := 1
	for i < len(raw) && !isHTMLSpace(raw[i]) && raw[i] != '>' && raw[i] != '/' {
		i++
	}
	for attr := 0; attr < count && i < len(raw); attr++ {
		for i < len(raw) && (isHTMLSpace(raw[i]) || raw[i] == '/') {
			i++
		}
		if i >= len(raw) || raw[i] == '>' {
			break
		}
		nameStart := i
		for i < len(raw) && !isHTMLSpace(raw[i]) && raw[i] != '=' && raw[i] != '>' && raw[i] != '/' {
			i++
		}
		positions[attr] = posAfter(start, raw[:nameStart])
		for i < len(raw) && isHTMLSpace(raw[i]) {
			i++
		}
		if i >= len(raw) || raw[i] != '=' {
			continue
		}
		i++
		for i < len(raw) && isHTMLSpace(raw[i]) {
			i++
		}
		if i < len(raw) && (raw[i] == '\'' || raw[i] == '"') {
			quote := raw[i]
			i++
			for i < len(raw) && raw[i] != quote {
				i++
			}
			if i < len(raw) {
				i++
			}
			continue
		}
		for i < len(raw) && !isHTMLSpace(raw[i]) && raw[i] != '>' {
			i++
		}
	}
	return positions
}

func isHTMLSpace(b byte) bool {
	switch b {
	case ' ', '\t', '\r', '\n', '\f':
		return true
	default:
		return false
	}
}

func (b *markupBuilder) depthExceeded() bool {
	return len(b.stack) > maxMarkupDepth
}

func (b *markupBuilder) addStart(n *Node, selfClosing bool, probs *problemCollector) {
	if b.document && n.Tag == "body" {
		b.closeImplicit("head", probs)
	}
	if n.Tag == "option" {
		b.closeImplicit("option", probs)
	}
	top := b.stack[len(b.stack)-1]
	top.Kids = append(top.Kids, n)
	if selfClosing && !isVoidElement(n.Tag) {
		probs.error(n.Pos, "self-closing non-void element <"+n.Tag+">")
	}
	if !selfClosing && !isVoidElement(n.Tag) {
		b.stack = append(b.stack, n)
	}
}

func (b *markupBuilder) addEnd(name string, pos Pos, probs *problemCollector) {
	if name == "select" {
		b.closeImplicit("option", probs)
	}
	b.closeInnermost(name, pos, probs)
}

// closeImplicit closes an optional end tag, but still reports any ordinary
// elements that would have to be skipped to reach it.
func (b *markupBuilder) closeImplicit(name string, probs *problemCollector) {
	index := b.findOpen(name)
	if index < 0 {
		return
	}
	for i := len(b.stack) - 1; i > index; i-- {
		n := b.stack[i]
		if n.Tag != name && !b.optionalDocumentTag(n.Tag) {
			probs.error(n.Pos, "element <"+n.Tag+"> is not closed")
		}
	}
	b.stack = b.stack[:index]
}

func (b *markupBuilder) closeInnermost(name string, pos Pos, probs *problemCollector) {
	index := b.findOpen(name)
	if index < 0 {
		probs.error(pos, "end tag </"+name+"> has no open element")
		return
	}
	for i := len(b.stack) - 1; i > index; i-- {
		n := b.stack[i]
		if !b.optionalDocumentTag(n.Tag) {
			probs.error(n.Pos, "element <"+n.Tag+"> is not closed before </"+name+">")
		}
	}
	b.stack = b.stack[:index]
}

func (b *markupBuilder) findOpen(name string) int {
	for i := len(b.stack) - 1; i > 0; i-- {
		if b.stack[i].Tag == name {
			return i
		}
	}
	return -1
}

func (b *markupBuilder) optionalDocumentTag(tag string) bool {
	if !b.document {
		return false
	}
	switch tag {
	case "html", "head", "body":
		return true
	default:
		return false
	}
}

func (b *markupBuilder) finish(probs *problemCollector) {
	for i := len(b.stack) - 1; i > 0; i-- {
		n := b.stack[i]
		if !b.optionalDocumentTag(n.Tag) {
			probs.error(n.Pos, "element <"+n.Tag+"> is not closed at end of file")
		}
	}
}

func (b *markupBuilder) addText(text string, pos Pos) {
	if strings.Trim(text, htmlWhitespace) == "" {
		return
	}
	text = collapseHTMLSpace(text)
	if text == "" {
		return
	}
	top := b.stack[len(b.stack)-1]
	if len(top.Kids) > 0 && top.Kids[len(top.Kids)-1].Tag == "" {
		last := top.Kids[len(top.Kids)-1]
		last.Text = collapseHTMLSpace(last.Text + text)
		return
	}
	top.Kids = append(top.Kids, &Node{Text: text, Pos: pos})
}

func collapseHTMLSpace(text string) string {
	var out strings.Builder
	out.Grow(len(text))
	space := false
	for i := 0; i < len(text); i++ {
		if isHTMLSpace(text[i]) {
			if !space {
				out.WriteByte(' ')
				space = true
			}
			continue
		}
		out.WriteByte(text[i])
		space = false
	}
	return out.String()
}

func isVoidElement(tag string) bool {
	switch tag {
	case "img", "input", "link", "meta", "br", "col", "area", "hr", "source", "wbr":
		return true
	default:
		return false
	}
}

// normalizeDocument applies only the optional html/head/body tags. The token
// builder above deliberately knows nothing about HTML's repair rules.
func (b *markupBuilder) normalizeDocument() {
	if !b.document {
		return
	}
	var htmlNode *Node
	others := make([]*Node, 0, len(b.root.Kids))
	for _, n := range b.root.Kids {
		if n.Tag == "html" && htmlNode == nil {
			htmlNode = n
		} else {
			others = append(others, n)
		}
	}
	if htmlNode == nil {
		htmlNode = &Node{Tag: "html", Pos: b.root.Pos}
	}
	htmlNode.Kids = append(htmlNode.Kids, others...)
	b.root.Kids = []*Node{htmlNode}

	var head, body *Node
	remaining := make([]*Node, 0, len(htmlNode.Kids))
	for _, n := range htmlNode.Kids {
		switch n.Tag {
		case "head":
			if head == nil {
				head = n
				continue
			}
		case "body":
			if body == nil {
				body = n
				continue
			}
		}
		remaining = append(remaining, n)
	}
	if head == nil {
		head = &Node{Tag: "head", Pos: htmlNode.Pos}
	}
	if body == nil {
		body = &Node{Tag: "body", Pos: htmlNode.Pos}
	}

	headKids := make([]*Node, 0, len(head.Kids)+len(remaining))
	bodyKids := make([]*Node, 0, len(body.Kids)+len(remaining))
	bodyKids = append(bodyKids, body.Kids...)
	for _, n := range head.Kids {
		if isHeadMarkupNode(n.Tag) {
			headKids = append(headKids, n)
		} else {
			bodyKids = append(bodyKids, n)
		}
	}
	for _, n := range remaining {
		if isHeadMarkupNode(n.Tag) {
			headKids = append(headKids, n)
		} else {
			bodyKids = append(bodyKids, n)
		}
	}
	head.Kids = headKids
	body.Kids = bodyKids
	htmlNode.Kids = []*Node{head, body}
}

func enforceMarkupDepth(root *Node, probs *problemCollector) {
	var walk func(*Node, int) bool
	walk = func(n *Node, depth int) bool {
		if n.Tag != "" && depth > maxMarkupDepth {
			probs.error(n.Pos, "maximum markup nesting exceeded")
			return false
		}
		kids := n.Kids[:0]
		for _, kid := range n.Kids {
			kidDepth := depth
			if kid.Tag != "" {
				kidDepth++
			}
			if walk(kid, kidDepth) {
				kids = append(kids, kid)
			}
		}
		n.Kids = kids
		return true
	}
	kids := root.Kids[:0]
	for _, n := range root.Kids {
		if walk(n, 1) {
			kids = append(kids, n)
		}
	}
	root.Kids = kids
}

func isHeadMarkupNode(tag string) bool {
	switch tag {
	case "title", "meta", "link", "style":
		return true
	default:
		return false
	}
}
