package theme

import (
	"testing"
	"testing/fstest"
)

type serverSkinFS struct {
	fstest.MapFS
}

func (serverSkinFS) SkinFromServer() bool { return true }

const defaultSkinPartCount = 3

func TestReadSkinCSSOnlyUsesDefaultDocument(t *testing.T) {
	skin, problems := ReadSkin(fstest.MapFS{
		"chatbox.css": {Data: []byte("chatbox { position: absolute; inset: 50% 0 0 0; }")},
	})
	if len(problems) != 0 {
		t.Fatalf("ReadSkin problems: %v", problems)
	}
	if skin.Root == nil || skin.Root.Tag != "chatbox" || len(skin.Root.Kids) != defaultSkinPartCount {
		t.Fatalf("default document = %+v", skin.Root)
	}
	want := []string{"showname", "message", "arrow"}
	for index, tag := range want {
		if skin.Root.Kids[index].Tag != tag {
			t.Errorf("child %d = %q, want %q", index, skin.Root.Kids[index].Tag, tag)
		}
	}
}

func TestReadSkinOneFileCollectsPartsAndMedia(t *testing.T) {
	skin, problems := ReadSkin(fstest.MapFS{
		"chatbox.html": {Data: []byte(`<style>chatbox { background: url("body.png"); }</style>
<chatbox><div class="body"><message></message></div></chatbox>
<shout name="objection" src="shouts/objection.webp" sound="objection.opus"></shout>
<speedlines side="pro" src="lines/pro.webp"></speedlines>`)},
		"body.png":              {Data: []byte("body")},
		"shouts/objection.webp": {Data: []byte("shout")},
		"objection.opus":        {Data: []byte("sound")},
		"lines/pro.webp":        {Data: []byte("lines")},
	})
	if len(problems) != 0 {
		t.Fatalf("ReadSkin problems: %v", problems)
	}
	if len(skin.Sheets) != 1 || len(skin.Shouts) != 1 || len(skin.Speedlines) != 1 {
		t.Fatalf("skin parts = %+v", skin)
	}
	if skin.Shouts[0].Name != "objection" || skin.Speedlines[0].Side != "pro" {
		t.Errorf("collected parts = %+v %+v", skin.Shouts, skin.Speedlines)
	}
	for _, name := range []string{"body.png", "shouts/objection.webp", "objection.opus", "lines/pro.webp"} {
		if len(skin.Files[name]) == 0 {
			t.Errorf("media %q was not read", name)
		}
	}
}

func TestReadSkinNewFormatHasNoFallbacks(t *testing.T) {
	skin, problems := ReadSkin(fstest.MapFS{
		"chatbox.html": {Data: []byte(`<chatbox><message></message></chatbox>`)},
	})
	if len(problems) != 0 {
		t.Fatalf("ReadSkin problems: %v", problems)
	}
	if len(skin.Root.Kids) != 1 || skin.Root.Kids[0].Tag != "message" {
		t.Fatalf("new skin gained fallback elements: %+v", skin.Root)
	}
}

func TestSkinURLStaysInFolder(t *testing.T) {
	for _, test := range []struct {
		name  string
		files fstest.MapFS
	}{
		{"markup parent", fstest.MapFS{"chatbox.html": {Data: []byte(`<chatbox><img src="../x.png"></chatbox>`)}}},
		{"markup absolute", fstest.MapFS{"chatbox.html": {Data: []byte(`<chatbox><img src="/x.png"></chatbox>`)}}},
		{"CSS parent", fstest.MapFS{"chatbox.css": {Data: []byte(`chatbox { background: url("../x.png"); }`)}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, problems := ReadSkin(test.files)
			if !hasProblemContaining(problems, "URL leaves its folder") && !hasProblemContaining(problems, "absolute URL path") {
				t.Fatalf("problems = %v, want an escaping URL error", problems)
			}
		})
	}
}

func TestSkinRejectsActionsBindingsAndTemplates(t *testing.T) {
	for _, source := range []string{
		`<chatbox onclick="act()"></chatbox>`,
		`<chatbox><div if="{ready}"></div></chatbox>`,
		`<template name="x"></template><chatbox></chatbox>`,
		`<chatbox><div style="color: red"></div></chatbox>`,
	} {
		_, problems := ReadSkin(fstest.MapFS{"chatbox.html": {Data: []byte(source)}})
		if !hasProblemErrors(problems) {
			t.Errorf("ReadSkin(%q) problems = %v, want an error", source, problems)
		}
	}
}

func TestServerSkinFontNotLoaded(t *testing.T) {
	const css = `@font-face { font-family: "Skin"; src: url("skin.ttf"); }`
	local, localProblems := ReadSkin(fstest.MapFS{
		"chatbox.css": {Data: []byte(css)},
		"skin.ttf":    {Data: []byte("font")},
	})
	if len(localProblems) != 0 || len(local.Sheets) != 1 || len(local.Sheets[0].FontFaces) != 1 {
		t.Fatalf("local font = %+v, %v", local.Sheets, localProblems)
	}
	if len(local.Fonts) != 1 || local.Fonts[0].Family != "Skin" || string(local.Fonts[0].Data) != "font" {
		t.Fatalf("local font data = %+v", local.Fonts)
	}
	server, serverProblems := ReadSkin(serverSkinFS{MapFS: fstest.MapFS{
		"chatbox.css": {Data: []byte(css)},
	}})
	if hasProblemErrors(serverProblems) || !hasProblemContaining(serverProblems, "not loaded") {
		t.Fatalf("server font problems = %v", serverProblems)
	}
	if len(server.Sheets) != 1 || len(server.Sheets[0].FontFaces) != 0 || len(server.Fonts) != 0 {
		t.Fatalf("server font face was kept: %+v, fonts %+v", server.Sheets, server.Fonts)
	}
}

func TestReadSkinDeduplicatesLinkedDefaultSheet(t *testing.T) {
	skin, problems := ReadSkin(fstest.MapFS{
		"chatbox.html": {Data: []byte(`<link rel="stylesheet" href="chatbox.css"><chatbox></chatbox>`)},
		"chatbox.css":  {Data: []byte(`chatbox { opacity: 1; }`)},
	})
	if len(problems) != 0 || len(skin.Sheets) != 1 {
		t.Fatalf("sheets = %d, problems = %v", len(skin.Sheets), problems)
	}
}
