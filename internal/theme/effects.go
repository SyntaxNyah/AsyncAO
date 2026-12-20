package theme

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"strings"
)

const (
	effectJSONFile   = "effect.json"
	effectMarkupFile = "effect.html"
	effectStyleFile  = "effect.css"
	effectConfigFile = "effects.json"
)

// EffectFormat identifies the wire behaviour of an effect's source format.
type EffectFormat uint8

const (
	EffectFormatNew EffectFormat = iota
	EffectFormatLegacy
)

// Effect is one self-contained effect folder. Root contains only img and div parts.
type Effect struct {
	Name      string
	Title     string
	Icon      string
	Sound     string
	Loop      bool
	Cull      bool
	Root      *Node
	Sheets    []*Sheet
	Files     map[string][]byte
	Format    EffectFormat
	WireSound string
	Source    int
}

// EffectSource can supply the folder name, which is the effect's lookup name.
type EffectSource interface {
	EffectName() string
}

// EffectConfig is the ordered picker list in effects.json.
type EffectConfig struct {
	Title   string
	Effects []string
}

type effectJSON struct {
	Title string `json:"title"`
	Icon  string `json:"icon"`
	Sound string `json:"sound"`
	Loop  bool   `json:"loop"`
}

type effectConfigJSON struct {
	Title   string   `json:"title"`
	Effects []string `json:"effects"`
}

// ReadEffect reads the three required files from one effect folder.
func ReadEffect(fsys fs.FS) (*Effect, []Problem) {
	r := newDocumentReader(fsys, maxEffectBytes)
	effect := &Effect{Files: r.files}
	if source, ok := fsys.(EffectSource); ok {
		effect.Name = strings.ToLower(strings.TrimSpace(source.EffectName()))
		if !validEffectName(effect.Name) {
			r.probs.error(documentPos(effectJSONFile), "invalid effect folder name: "+effect.Name)
		}
	}
	jsonData, hasJSON := r.read(effectJSONFile, true, maxThemeFileBytes)
	htmlData, hasHTML := r.read(effectMarkupFile, true, maxThemeFileBytes)
	cssData, hasCSS := r.read(effectStyleFile, true, maxThemeFileBytes)
	if hasJSON {
		var value effectJSON
		if err := decodeDocumentJSON(effectJSONFile, jsonData, &value); err != nil {
			r.probs.error(documentPos(effectJSONFile), err.Error())
		} else {
			effect.Title, effect.Icon, effect.Sound, effect.Loop = value.Title, value.Icon, value.Sound, value.Loop
		}
	}
	if strings.TrimSpace(effect.Title) == "" && hasJSON {
		r.probs.error(documentPos(effectJSONFile), "effect.json key title is required")
	}
	for _, value := range []string{effect.Icon, effect.Sound} {
		if value != "" {
			r.reference(value, documentPos(effectJSONFile))
		}
	}
	if hasHTML {
		document, problems := ReadMarkup(effectMarkupFile, htmlData)
		r.addProblems(problems)
		effect.Root = document
		checkEffectParts(r, document)
	}
	if hasCSS {
		effect.Sheets = append(effect.Sheets, r.sheet(effectStyleFile, cssData))
	}
	if hasProblemErrors(r.probs.list) {
		return nil, r.probs.list
	}
	return effect, r.probs.list
}

// ReadEffectConfig reads one ordered effects.json picker config.
func ReadEffectConfig(fsys fs.FS) (*EffectConfig, []Problem) {
	r := newDocumentReader(fsys, maxThemeFileBytes)
	data, ok := r.read(effectConfigFile, true, maxThemeFileBytes)
	if !ok {
		return nil, r.probs.list
	}
	var value effectConfigJSON
	if err := decodeDocumentJSON(effectConfigFile, data, &value); err != nil {
		r.probs.error(documentPos(effectConfigFile), err.Error())
		return nil, r.probs.list
	}
	if len(value.Effects) > maxConfigEntries {
		r.probs.error(documentPos(effectConfigFile), "effects.json exceeds maxConfigEntries")
		return nil, r.probs.list
	}
	config := &EffectConfig{Title: value.Title, Effects: make([]string, 0, len(value.Effects))}
	for _, name := range value.Effects {
		name = strings.ToLower(strings.TrimSpace(name))
		if !validEffectName(name) {
			r.probs.error(documentPos(effectConfigFile), "invalid effect name in effects.json: "+name)
			continue
		}
		config.Effects = append(config.Effects, name)
	}
	if hasProblemErrors(r.probs.list) {
		return nil, r.probs.list
	}
	return config, r.probs.list
}

func decodeDocumentJSON(name string, data []byte, dst any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return errors.New(name + ": " + err.Error())
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New(name + ": multiple JSON values")
		}
		return errors.New(name + ": " + err.Error())
	}
	return nil
}

func validEffectName(name string) bool {
	if name == "" || name == "." || name == ".." || strings.Contains(name, "/") || strings.Contains(name, `\`) {
		return false
	}
	cleaned, msg := cleanPackageURL(name)
	return msg == "" && cleaned == name
}

func checkEffectParts(r *documentReader, root *Node) {
	if root == nil {
		return
	}
	parts := 0
	for _, node := range root.Kids {
		checkEffectPart(r, node, &parts)
	}
	if parts > maxEffectParts {
		r.probs.error(root.Pos, "effect.html exceeds maxEffectParts")
	}
}

func checkEffectPart(r *documentReader, node *Node, parts *int) {
	if node.Tag == "" {
		if strings.TrimSpace(node.Text) != "" {
			r.probs.error(node.Pos, "text is not allowed in effect.html")
		}
		return
	}
	*parts++
	if *parts > maxEffectParts {
		return
	}
	if node.Tag != "img" && node.Tag != "div" {
		r.probs.error(node.Pos, "element <"+node.Tag+"> is not allowed in effect.html")
		return
	}
	for _, attr := range node.Attrs {
		if attr.Name != "class" && attr.Name != "style" && !(node.Tag == "img" && attr.Name == "src") {
			r.probs.error(attr.Pos, "attribute "+attr.Name+" is not allowed on <"+node.Tag+"> in an effect")
		}
		if strings.ContainsAny(attr.Value, "{}") {
			r.probs.error(attr.Pos, "bindings are not allowed in an effect")
		}
		if attr.Name == "src" {
			r.reference(attr.Value, attr.Pos)
		}
		if attr.Name == "style" {
			checkSkinVariables(r, attr)
		}
	}
	for _, child := range node.Kids {
		checkEffectPart(r, child, parts)
	}
}
