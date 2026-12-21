package ui

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const maxSkinsCached = 32

var errChatboxNotFound = errors.New("chatbox skin not found")

type chatboxSkinLoad struct {
	skin     *theme.Skin
	problems []theme.Problem
}

type chatboxDocumentKey struct {
	origin string
	name   string
	pane   *pane
	pkg    *theme.Package
}

type chatboxSkinManager struct {
	app       *App
	documents map[chatboxDocumentKey]*chatboxDocument
	loading   map[chatboxDocumentKey]*uikit.AsyncResult[chatboxSkinLoad]
}

func (a *App) skins() *chatboxSkinManager {
	if a.chatboxSkins == nil {
		a.chatboxSkins = &chatboxSkinManager{
			app: a, documents: make(map[chatboxDocumentKey]*chatboxDocument, maxSkinsCached),
			loading: make(map[chatboxDocumentKey]*uikit.AsyncResult[chatboxSkinLoad], maxSkinsCached),
		}
	}
	return a.chatboxSkins
}

func (m *chatboxSkinManager) document(p *pane, sc *scene.Scene) *chatboxDocument {
	if sc != nil && sc.ChatSkinName != "" {
		doc := m.namedDocument(p, sc.ChatSkinOrigin, sc.ChatSkinName)
		switch doc.status {
		case chatboxDocumentReady:
			return doc
		case chatboxDocumentBroken:
			return nil
		}
	}
	return m.defaultDocument(p)
}

func (m *chatboxSkinManager) namedDocument(p *pane, origin, name string) *chatboxDocument {
	key := chatboxDocumentKey{origin: origin, name: name, pane: p}
	if doc, ok := m.documents[key]; ok {
		return doc
	}
	if len(m.documents) >= maxSkinsCached {
		m.resetDocuments()
	}
	doc := newChatboxDocument(m.app, origin+"/"+name)
	m.documents[key] = doc
	if len(m.loading) >= maxSkinsCached || m.app.d.Media == nil {
		doc.status = chatboxDocumentMissing
		return doc
	}
	result := uikit.NewAsyncResult[chatboxSkinLoad](m.app.async, m.app.asyncWake)
	m.loading[key] = result
	manager := m.app.d.Media
	urls := courtroom.NewURLBuilder(origin)
	result.Start("chatbox skin", func(ctx context.Context) (chatboxSkinLoad, error) {
		return readNamedChatbox(ctx, manager, urls, name, assets.RawFile)
	})
	return doc
}

func readNamedChatbox(ctx context.Context, manager *media.Manager, urls courtroom.URLBuilder, name string, readFile rawFileReader) (chatboxSkinLoad, error) {
	newFiles := newMediaDocumentFS(ctx, manager, func(file string) string { return urls.ChatboxDocument(name, file) }, readFile)
	htmlFile, htmlErr := newFiles.Open("chatbox.html")
	if htmlErr == nil {
		_ = htmlFile.Close()
	}
	_, cssErr := newFiles.Stat("chatbox.css")
	hasNew := htmlErr == nil || cssErr == nil
	skin, problems := theme.ReadSkin(newFiles)
	if hasNew {
		return chatboxSkinLoad{skin: skin.WithURLs(newFiles.DocumentURL), problems: problems}, nil
	}
	legacyFiles := newMediaDocumentFS(ctx, manager, func(file string) string { return urls.MiscChatboxDocument(name, file) }, readFile)
	skin, problems = theme.ReadLegacySkin(legacyFiles)
	if !legacyFiles.any() {
		return chatboxSkinLoad{}, errChatboxNotFound
	}
	return chatboxSkinLoad{skin: skin.WithURLs(legacyFiles.DocumentURL), problems: problems}, nil
}

func (m *chatboxSkinManager) defaultDocument(p *pane) *chatboxDocument {
	pkg := m.app.d.Markup.Package()
	key := chatboxDocumentKey{name: "default", pane: p, pkg: pkg}
	if doc, ok := m.documents[key]; ok {
		return doc
	}
	if len(m.documents) >= maxSkinsCached {
		m.resetDocuments()
	}
	doc := newChatboxDocument(m.app, "default")
	m.documents[key] = doc
	if len(m.loading) >= maxSkinsCached {
		doc.status = chatboxDocumentMissing
		return doc
	}
	result := uikit.NewAsyncResult[chatboxSkinLoad](m.app.async, m.app.asyncWake)
	m.loading[key] = result
	result.Start("default chatbox", func(context.Context) (chatboxSkinLoad, error) {
		return readDefaultChatbox(pkg)
	})
	return doc
}

func readDefaultChatbox(pkg *theme.Package) (chatboxSkinLoad, error) {
	if pkg == nil {
		var err error
		pkg, err = theme.LoadDefaultPackage()
		if err != nil {
			return chatboxSkinLoad{}, err
		}
	}
	if pkg.Chatbox == nil {
		return chatboxSkinLoad{}, errChatboxNotFound
	}
	resolve := func(name string) string {
		if name == "" {
			return ""
		}
		return uikit.ThemeImageKey(pkg.Name, "chatbox/"+name)
	}
	return chatboxSkinLoad{skin: pkg.Chatbox.WithURLs(resolve)}, nil
}

func (m *chatboxSkinManager) poll() {
	for key, result := range m.loading {
		load, err, ok := result.Take()
		if !ok {
			continue
		}
		delete(m.loading, key)
		if doc := m.documents[key]; doc != nil {
			doc.assign(load, err)
		}
	}
}

func (m *chatboxSkinManager) nextDue(now time.Time) (time.Time, bool) {
	var earliest time.Time
	found := false
	for _, doc := range m.documents {
		if !doc.isActive() {
			continue
		}
		if due, ok := doc.nextDue(now); ok && (!found || due.Before(earliest)) {
			earliest, found = due, true
		}
	}
	return earliest, found
}

func (m *chatboxSkinManager) resetDocuments() {
	for _, doc := range m.documents {
		doc.close()
	}
	m.documents = make(map[chatboxDocumentKey]*chatboxDocument, maxSkinsCached)
}

func (m *chatboxSkinManager) close() {
	for _, result := range m.loading {
		result.Cancel()
	}
	for _, doc := range m.documents {
		doc.close()
	}
}

func (d *chatboxDocument) assign(load chatboxSkinLoad, err error) {
	if d.status == chatboxDocumentBroken {
		return
	}
	if err != nil {
		if errors.Is(err, errChatboxNotFound) {
			d.status = chatboxDocumentMissing
			return
		}
		d.fail(err)
		return
	}
	if chatboxProblemsFail(load.problems) {
		d.fail(errors.New("chatbox document has load problems"))
		log.Printf("ui: chatbox %s: %v", d.key, load.problems)
		return
	}
	d.skin = load.skin
	if d.app.d.Markup == nil {
		d.fail(errors.New("markup services are unavailable"))
		return
	}
	d.app.d.Markup.CompileFragment(d.skin.Root, d.skin.Sheets, d.bindings, d.compiled)
}
