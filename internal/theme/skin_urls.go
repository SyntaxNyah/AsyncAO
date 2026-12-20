package theme

import (
	"slices"
	"strings"
)

// WithURLs returns an immutable copy whose media references are resolved to texture keys or exact URLs.
func (s *Skin) WithURLs(resolve func(string) string) *Skin {
	if s == nil {
		return nil
	}
	if resolve == nil {
		resolve = func(value string) string { return value }
	}
	out := &Skin{
		Root:       cloneSkinNode(s.Root, resolve),
		Files:      s.Files,
		Colors:     s.Colors,
		Fonts:      slices.Clone(s.Fonts),
		Legacy:     s.Legacy,
		Shouts:     slices.Clone(s.Shouts),
		Speedlines: slices.Clone(s.Speedlines),
		Sheets:     make([]*Sheet, 0, len(s.Sheets)),
	}
	for index := range out.Shouts {
		out.Shouts[index].Src = resolve(out.Shouts[index].Src)
		out.Shouts[index].Sound = resolve(out.Shouts[index].Sound)
	}
	for index := range out.Speedlines {
		out.Speedlines[index].Src = resolve(out.Speedlines[index].Src)
	}
	for _, sheet := range s.Sheets {
		out.Sheets = append(out.Sheets, cloneSkinSheet(sheet, resolve))
	}
	return out
}

func cloneSkinNode(node *Node, resolve func(string) string) *Node {
	if node == nil {
		return nil
	}
	clone := *node
	clone.Attrs = slices.Clone(node.Attrs)
	for index := range clone.Attrs {
		if clone.Attrs[index].Name == "src" {
			clone.Attrs[index].Value = resolve(clone.Attrs[index].Value)
		}
	}
	clone.Kids = make([]*Node, 0, len(node.Kids))
	for _, child := range node.Kids {
		clone.Kids = append(clone.Kids, cloneSkinNode(child, resolve))
	}
	return &clone
}

func cloneSkinSheet(sheet *Sheet, resolve func(string) string) *Sheet {
	if sheet == nil {
		return nil
	}
	clone := *sheet
	clone.Rules = cloneSkinRules(sheet.Rules, resolve)
	clone.FontFaces = slices.Clone(sheet.FontFaces)
	for index := range clone.FontFaces {
		clone.FontFaces[index].Decls = cloneSkinDecls(sheet.FontFaces[index].Decls, resolve)
	}
	clone.Keyframes = slices.Clone(sheet.Keyframes)
	for index := range clone.Keyframes {
		clone.Keyframes[index].Frames = slices.Clone(sheet.Keyframes[index].Frames)
		for frame := range clone.Keyframes[index].Frames {
			clone.Keyframes[index].Frames[frame].Decls = cloneSkinDecls(sheet.Keyframes[index].Frames[frame].Decls, resolve)
		}
	}
	clone.Media = cloneSkinMedia(sheet.Media, resolve)
	clone.Supports = cloneSkinMedia(sheet.Supports, resolve)
	return &clone
}

func cloneSkinMedia(blocks []MediaBlock, resolve func(string) string) []MediaBlock {
	out := slices.Clone(blocks)
	for index := range out {
		out[index].Rules = cloneSkinRules(blocks[index].Rules, resolve)
	}
	return out
}

func cloneSkinRules(rules []Rule, resolve func(string) string) []Rule {
	out := slices.Clone(rules)
	for index := range out {
		out[index].Selectors = slices.Clone(rules[index].Selectors)
		out[index].Decls = cloneSkinDecls(rules[index].Decls, resolve)
	}
	return out
}

func cloneSkinDecls(decls []Decl, resolve func(string) string) []Decl {
	out := slices.Clone(decls)
	for index := range out {
		out[index].Value = slices.Clone(decls[index].Value)
		for token := 0; token+1 < len(out[index].Value); token++ {
			current := &out[index].Value[token]
			if current.Kind != TokenFunction || !strings.EqualFold(current.Text, "url(") {
				continue
			}
			value := &out[index].Value[token+1]
			value.Text = resolve(strings.Trim(value.Text, `"'`))
			token++
		}
	}
	return out
}
