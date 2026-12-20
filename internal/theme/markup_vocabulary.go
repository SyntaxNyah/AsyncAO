package theme

import (
	"net/url"
	"path"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/safepath"
)

// checkVocabulary rejects the rules that are independent of the screen's
// registered bindings. Template params and binding names are checked when the
// package and its bindings are assembled.
func checkVocabulary(root *Node, probs *problemCollector) {
	templates := make(map[string]bool)
	collectTemplateNames(root, templates)
	var walk func(*Node)
	walk = func(n *Node) {
		if n.Tag == "" {
			return
		}
		if n.Tag == "script" {
			probs.error(n.Pos, "element <script> is not allowed")
		} else if !knownMarkupTag(n.Tag) && !templates[n.Tag] && !strings.Contains(n.Tag, "-") {
			probs.error(n.Pos, "unknown element <"+n.Tag+">")
		}
		for _, a := range n.Attrs {
			checkMarkupAttr(n, a, probs)
		}
		for _, kid := range n.Kids {
			walk(kid)
		}
	}
	for _, n := range root.Kids {
		walk(n)
	}
}

func collectTemplateNames(n *Node, out map[string]bool) {
	if n.Tag == "template" {
		for _, a := range n.Attrs {
			if a.Name == "name" {
				out[a.Value] = true
			}
		}
	}
	for _, kid := range n.Kids {
		collectTemplateNames(kid, out)
	}
}

func checkMarkupAttr(n *Node, a Attr, probs *problemCollector) {
	name := a.Name
	if deferredElementTag(n.Tag) && !knownMarkupAttr(n.Tag, name) {
		// Go-drawn elements declare their attributes and events with their bindings.
		if name == "src" || name == "href" {
			checkMarkupURL(a, probs)
		}
		return
	}
	if strings.HasPrefix(name, "on") && !allowedMarkupEvent(name) && !(n.Tag == "chat-log" && name == "on-name-click") {
		probs.error(a.Pos, "unknown attribute "+name)
		return
	}
	if name == "href" && n.Tag != "link" {
		probs.error(a.Pos, "href is allowed only on <link>")
		return
	}
	if strings.HasPrefix(name, "class.") && len(name) == len("class.") {
		probs.error(a.Pos, "empty class binding name")
		return
	}
	if knownMarkupTag(n.Tag) && !knownMarkupAttr(n.Tag, name) {
		probs.error(a.Pos, "unknown attribute "+name+" on <"+n.Tag+">")
		return
	}
	if name == "src" || name == "href" {
		checkMarkupURL(a, probs)
	}
}

func deferredElementTag(tag string) bool {
	switch tag {
	case "viewport", "chat-log", "mascot":
		return true
	default:
		return false
	}
}

func allowedMarkupEvent(name string) bool {
	switch name {
	case "on-click", "on-right-click", "on-submit", "on-wheel":
		return true
	default:
		return false
	}
}

func knownMarkupTag(tag string) bool {
	switch tag {
	case "html", "head", "body", "screen", "module", "template", "slot", "repeat",
		"tabs", "tab", "dialog", "div", "span", "img", "button", "option", "link",
		"meta", "title", "style", "input", "textarea", "select", "viewport", "chat-log",
		"mascot", "chatbox", "showname", "message", "arrow", "char-icon", "evidence",
		"shout", "speedlines", "br", "col", "area", "hr", "source", "wbr":
		return true
	default:
		return false
	}
}

func knownMarkupAttr(tag, name string) bool {
	switch name {
	case "id", "class", "style", "if", "disabled", "title",
		"on-click", "on-right-click", "on-submit", "on-wheel":
		return true
	}
	if strings.HasPrefix(name, "class.") {
		return true
	}
	switch tag {
	case "screen":
		return name == "name" || name == "server" || name == "area" || name == "subtheme"
	case "module":
		return name == "src"
	case "template":
		return name == "name" || name == "params"
	case "repeat":
		return name == "model" || name == "as"
	case "tab":
		return name == "title"
	case "dialog":
		return name == "close"
	case "img":
		return name == "src"
	case "shout":
		return name == "name" || name == "src" || name == "sound"
	case "speedlines":
		return name == "side" || name == "src"
	case "input":
		return name == "type" || name == "bind" || name == "value"
	case "textarea", "select":
		return name == "bind" || name == "value"
	case "option":
		return name == "value"
	case "link":
		return name == "rel" || name == "href" || name == "name" || name == "title"
	case "meta":
		return name == "name" || name == "content"
	case "chat-log":
		return name == "source" || name == "on-name-click"
	case "chatbox":
		return name == "side" || name == "pair"
	}
	return false
}

func checkMarkupURL(a Attr, probs *problemCollector) {
	if _, msg := cleanPackageURL(a.Value); msg != "" {
		probs.error(a.Pos, msg)
	}
}

func cleanPackageURL(value string) (string, string) {
	u, err := url.Parse(value)
	if err != nil {
		return "", "invalid URL " + value
	}
	if u.IsAbs() || u.Host != "" {
		return "", "URL scheme is not allowed: " + value
	}
	if strings.HasPrefix(u.Path, "/") {
		return "", "absolute URL path is not allowed: " + value
	}
	if safepath.UnsafeRel(u.Path) || safepath.TooDeep(u.Path, safepath.MaxDepth) {
		return "", "URL leaves its folder: " + value
	}
	file := path.Clean(u.Path)
	if file == "." || file == ".." || strings.HasPrefix(file, "../") {
		return "", "URL leaves its folder: " + value
	}
	return file, ""
}
