package ui

import (
	"context"
	"errors"
	"log"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	maxEffectsCached              = 32
	maxEffectLoads                = 32
	maxEffectRosters              = 16
	maxEffectRosterLoads          = 4
	maxPendingEffects             = 8
	maxEffectSoundRepeatsPerFrame = 8
)

var errEffectNotFound = errors.New("effect not found")

type effectKey struct {
	origin string
	name   string
	folder string
}

type effectLoad struct {
	effect   *theme.Effect
	skin     *theme.Skin
	resolve  func(string) string
	problems []theme.Problem
}

type effectAsset struct {
	effect  *theme.Effect
	doc     *chatboxDocument
	resolve func(string) string
}

type effectRosterLoad struct {
	roster   *overlayRoster
	problems []theme.Problem
}

type effectManager struct {
	app              *App
	assets           map[effectKey]*effectAsset
	loading          map[effectKey]*uikit.AsyncResult[effectLoad]
	rosters          map[string]*overlayRoster
	rosterLoading    map[string]*uikit.AsyncResult[effectRosterLoad]
	running          map[*effectDocument]*render.Viewport
	pending          map[*render.Viewport][]scene.SceneEffect
	lastMessage      map[*render.Viewport]uint64
	lastTrigger      map[*render.Viewport]uint64
	capNotified      map[*render.Viewport]bool
	previewDoc       *effectDocument
	rosterMemoOrigin string
	rosterMemoChar   string
	rosterMemoFolder string
	rosterMemoKey    string
	rosterMemoValid  bool
	missing          map[effectKey]bool
	missingNoticed   map[effectKey]bool
	nameScratch      []string
}

func (a *App) effects() *effectManager {
	if a.effectsMgr == nil {
		a.effectsMgr = &effectManager{
			app: a, assets: make(map[effectKey]*effectAsset, maxEffectsCached),
			loading:       make(map[effectKey]*uikit.AsyncResult[effectLoad], maxEffectLoads),
			rosters:       make(map[string]*overlayRoster, maxEffectRosters),
			rosterLoading: make(map[string]*uikit.AsyncResult[effectRosterLoad], maxEffectRosterLoads),
			running:       make(map[*effectDocument]*render.Viewport), pending: make(map[*render.Viewport][]scene.SceneEffect),
			lastMessage: make(map[*render.Viewport]uint64), lastTrigger: make(map[*render.Viewport]uint64),
			capNotified: make(map[*render.Viewport]bool),
			missing:     make(map[effectKey]bool), missingNoticed: make(map[effectKey]bool),
		}
	}
	return a.effectsMgr
}

func (m *effectManager) lookup(urls courtroom.URLBuilder, name, folder string) (courtroom.EffectResolved, bool) {
	asset := m.asset(urls, name, folder)
	if asset == nil {
		return courtroom.EffectResolved{}, false
	}
	if asset.doc.status == chatboxDocumentLoading {
		return courtroom.EffectResolved{Pending: true}, true
	}
	if asset.doc.status != chatboxDocumentReady {
		return courtroom.EffectResolved{}, false
	}
	return courtroom.EffectResolved{Effect: asset.effect}, true
}

func (m *effectManager) asset(urls courtroom.URLBuilder, name, folder string) *effectAsset {
	name = strings.ToLower(strings.TrimSpace(name))
	folder = strings.TrimSpace(folder)
	if name == "" || courtroom.EffectNameIsNone(name) {
		return nil
	}
	key := effectKey{origin: urls.Origin(), name: name, folder: folder}
	if asset, ok := m.assets[key]; ok {
		return asset
	}
	if len(m.loading) >= maxEffectLoads {
		return &effectAsset{doc: &chatboxDocument{status: chatboxDocumentLoading}}
	}
	if len(m.assets) >= maxEffectsCached {
		m.assets = make(map[effectKey]*effectAsset, maxEffectsCached)
	}
	bindings, err := uikit.NewBindings(nil)
	if err != nil {
		return nil
	}
	asset := &effectAsset{doc: &chatboxDocument{app: m.app, label: "effect", bindings: bindings, compileOnly: true, status: chatboxDocumentLoading}}
	m.assets[key] = asset
	result := uikit.NewAsyncResult[effectLoad](m.app.asyncWake)
	m.loading[key] = result
	manager := m.app.d.Media
	result.Start("effect document", func(ctx context.Context) (effectLoad, error) {
		return readEffectAsset(ctx, manager, urls, name, folder, assets.RawFile)
	})
	return asset
}

func (m *effectManager) noteMissing(urls courtroom.URLBuilder, name, folder string) {
	key := effectKey{origin: urls.Origin(), name: strings.ToLower(strings.TrimSpace(name)), folder: strings.TrimSpace(folder)}
	m.missing[key] = true
	if !m.missingNoticed[key] {
		m.missingNoticed[key] = true
		log.Printf("ui: effect %s was not found; leaving it out of the picker", key.name)
	}
}

func (m *effectManager) isMissing(urls courtroom.URLBuilder, name, folder string) bool {
	key := effectKey{origin: urls.Origin(), name: strings.ToLower(strings.TrimSpace(name)), folder: strings.TrimSpace(folder)}
	return m.missing[key]
}

func (m *effectManager) poll() {
	for key, result := range m.loading {
		load, err, ok := result.Take()
		if !ok {
			continue
		}
		delete(m.loading, key)
		asset := m.assets[key]
		if asset == nil {
			continue
		}
		if err != nil {
			asset.doc.status = chatboxDocumentMissing
			m.noteMissing(courtroom.NewURLBuilder(key.origin), key.name, key.folder)
			continue
		}
		asset.effect = load.effect
		asset.resolve = load.resolve
		if chatboxProblemsFail(load.problems) {
			m.noteMissing(courtroom.NewURLBuilder(key.origin), key.name, key.folder)
			asset.doc.fail(errors.New("effect document has load problems"))
			log.Printf("ui: effect %s: %v", key.name, load.problems)
			continue
		}
		asset.doc.skin = load.skin
		if m.app.d.Markup == nil {
			asset.doc.status = chatboxDocumentBroken
			continue
		}
		m.app.d.Markup.CompileFragment(load.skin.Root, load.skin.Sheets, asset.doc.bindings, asset.doc.compiled)
	}
	for key, result := range m.rosterLoading {
		load, _, ok := result.Take()
		if !ok {
			continue
		}
		delete(m.rosterLoading, key)
		if chatboxProblemsFail(load.problems) {
			log.Printf("ui: effect config %s: %v", key, load.problems)
		}
		if load.roster != nil {
			m.rosters[key] = load.roster
		}
	}
}

func readEffectAsset(ctx context.Context, manager *media.Manager, urls courtroom.URLBuilder, name, folder string, readFile rawFileReader) (effectLoad, error) {
	newFiles := &effectMediaFS{mediaDocumentFS: newMediaDocumentFS(ctx, manager, func(file string) string { return urls.EffectDocument(name, file) }, readFile), name: name}
	found := false
	for _, file := range []string{"effect.json", "effect.html", "effect.css"} {
		opened, err := newFiles.Open(file)
		if err == nil {
			found = true
			_ = opened.Close()
		}
	}
	if found {
		effect, problems := theme.ReadEffect(newFiles)
		skin, skinProblems := prepareEffectSkin(effect, newFiles.DocumentURL)
		return effectLoad{effect: effect, skin: skin, resolve: newFiles.DocumentURL, problems: append(problems, skinProblems...)}, nil
	}
	defaultFiles := &effectMediaFS{mediaDocumentFS: newMediaDocumentFS(ctx, manager, func(file string) string { return urls.LegacyEffectDocument("", name, file) }, readFile), name: name}
	miscFiles := &effectMediaFS{mediaDocumentFS: newMediaDocumentFS(ctx, manager, func(file string) string { return urls.LegacyEffectDocument(folder, name, file) }, readFile), name: name}
	effects, _, problems := theme.ReadLegacyEffects(defaultFiles, miscFiles)
	for _, effect := range effects {
		if effect.Name != name {
			continue
		}
		resolve := defaultFiles.DocumentURL
		if effect.Source != 0 {
			resolve = miscFiles.DocumentURL
		}
		skin, skinProblems := prepareEffectSkin(effect, resolve)
		return effectLoad{effect: effect, skin: skin, resolve: resolve, problems: append(problems, skinProblems...)}, nil
	}
	if effect, legacyProblems := theme.ReadLegacyEffect(defaultFiles, name); effect != nil && effect.Root != nil {
		skin, skinProblems := prepareEffectSkin(effect, defaultFiles.DocumentURL)
		return effectLoad{effect: effect, skin: skin, resolve: defaultFiles.DocumentURL, problems: append(legacyProblems, skinProblems...)}, nil
	}
	if effect, legacyProblems := theme.ReadLegacyEffect(miscFiles, name); effect != nil && effect.Root != nil {
		skin, skinProblems := prepareEffectSkin(effect, miscFiles.DocumentURL)
		return effectLoad{effect: effect, skin: skin, resolve: miscFiles.DocumentURL, problems: append(legacyProblems, skinProblems...)}, nil
	}
	effect, problems := theme.ReadStockEffect(name)
	if effect == nil {
		return effectLoad{}, errEffectNotFound
	}
	skin, skinProblems := prepareEffectSkin(effect, func(file string) string { return file })
	return effectLoad{effect: effect, skin: skin, resolve: func(file string) string { return file }, problems: append(problems, skinProblems...)}, nil
}

func prepareEffectSkin(effect *theme.Effect, resolve func(string) string) (*theme.Skin, []theme.Problem) {
	if effect == nil {
		return nil, []theme.Problem{{Msg: "missing effect", Kind: theme.ProblemError}}
	}
	root := &theme.Node{Tag: "div"}
	if effect.Root != nil {
		root.Pos = effect.Root.Pos
		root.Kids = effect.Root.Kids
	}
	skin := (&theme.Skin{Root: root, Sheets: effect.Sheets, Files: effect.Files}).WithURLs(resolve)
	defaultSheet, problems := theme.ReadCSS("effect-default.css", []byte(`:root { position: absolute; inset: 0; z-index: var(--over); }`))
	skin.Sheets = append([]*theme.Sheet{defaultSheet}, skin.Sheets...)
	return skin, problems
}

type effectMediaFS struct {
	*mediaDocumentFS
	name string
}

func (f *effectMediaFS) EffectName() string { return f.name }

func (m *effectManager) sync(viewport *render.Viewport, vp sdl.Rect, sc *scene.Scene, room *courtroom.Courtroom) {
	if viewport == nil || sc == nil {
		return
	}
	now := m.app.now()
	if m.lastMessage[viewport] != sc.MessageGen {
		m.lastMessage[viewport] = sc.MessageGen
		m.stopMessage(viewport)
	}
	if sc.Effect.Gen != 0 && m.lastTrigger[viewport] != sc.Effect.Gen {
		m.lastTrigger[viewport] = sc.Effect.Gen
		trigger := sc.Effect
		if courtroom.EffectNameIsNone(trigger.Name) {
			m.stopMessage(viewport)
		} else {
			m.start(viewport, vp, sc, trigger, room)
		}
	}
	m.startPending(viewport, vp, sc, room)
	for doc, owner := range m.running {
		if owner != viewport {
			continue
		}
		sound, repeats, finished := doc.update(now, vp, sc)
		m.playSound(room, sound, repeats)
		if finished {
			m.stop(doc)
		}
	}
}

func (m *effectManager) start(viewport *render.Viewport, vp sdl.Rect, sc *scene.Scene, trigger scene.SceneEffect, room *courtroom.Courtroom) {
	urls := courtroom.NewURLBuilder(trigger.Origin)
	asset := m.asset(urls, trigger.Name, trigger.Folder)
	if asset == nil || asset.doc.status != chatboxDocumentReady {
		m.deferTrigger(viewport, trigger)
		return
	}
	doc := newEffectDocument(m.app, asset, trigger)
	doc.viewport = viewport
	doc.soundBase = m.effectSound(asset, trigger, urls)
	if !trigger.Visible {
		if room != nil && doc.soundBase != "" {
			room.PlayEffectSound(doc.soundBase)
		}
		doc.close()
		return
	}
	sound, repeats, finished := doc.update(m.app.now(), vp, sc)
	m.playSound(room, sound, repeats)
	if finished {
		doc.close()
		return
	}
	if !viewport.StartEffect(doc) {
		if !m.capNotified[viewport] {
			m.capNotified[viewport] = true
			log.Printf("ui: %d effects are running; the new effect was not started", render.MaxRunningEffects)
		}
		doc.close()
		return
	}
	m.running[doc] = viewport
}

func (m *effectManager) deferTrigger(viewport *render.Viewport, trigger scene.SceneEffect) {
	queue := m.pending[viewport]
	for _, pending := range queue {
		if pending.Gen == trigger.Gen {
			return
		}
	}
	if len(queue) >= maxPendingEffects {
		return
	}
	m.pending[viewport] = append(queue, trigger)
}

func (m *effectManager) startPending(viewport *render.Viewport, vp sdl.Rect, sc *scene.Scene, room *courtroom.Courtroom) {
	queue := m.pending[viewport]
	for index := 0; index < len(queue); {
		trigger := queue[index]
		asset := m.asset(courtroom.NewURLBuilder(trigger.Origin), trigger.Name, trigger.Folder)
		if asset == nil || asset.doc.status == chatboxDocumentLoading {
			index++
			continue
		}
		queue = append(queue[:index], queue[index+1:]...)
		if asset.doc.status == chatboxDocumentReady {
			m.start(viewport, vp, sc, trigger, room)
		}
	}
	if len(queue) == 0 {
		delete(m.pending, viewport)
	} else {
		m.pending[viewport] = queue
	}
}

func (m *effectManager) effectSound(asset *effectAsset, trigger scene.SceneEffect, urls courtroom.URLBuilder) string {
	effect := asset.effect
	if trigger.Realization {
		if meta := m.app.charMetaFor(urls, trigger.CharName); meta.realization != "" {
			return urls.SFX(meta.realization)
		}
		if effect.Format == theme.EffectFormatLegacy && courtroom.OverlaySoundPlayable(effect.WireSound) {
			return urls.SFX(effect.WireSound)
		}
	} else if effect.Format == theme.EffectFormatLegacy {
		if !courtroom.OverlaySoundPlayable(trigger.WireSound) {
			return ""
		}
		return urls.SFX(trigger.WireSound)
	}
	if effect.Sound != "" && asset.resolve != nil {
		return asset.resolve(effect.Sound)
	}
	return ""
}

func (m *effectManager) stopMessage(viewport *render.Viewport) {
	viewport.StopMessageEffects()
	for doc, owner := range m.running {
		if owner == viewport && doc.EffectStopOnMessage() {
			delete(m.running, doc)
			doc.close()
			if m.previewDoc == doc {
				m.previewDoc = nil
			}
		}
	}
}

func (m *effectManager) playSound(room *courtroom.Courtroom, base string, repeats int) {
	if room == nil || base == "" {
		return
	}
	for index := 0; index < repeats && index < maxEffectSoundRepeatsPerFrame; index++ {
		room.PlayEffectSound(base)
	}
}

func (m *effectManager) stop(doc *effectDocument) {
	if owner := m.running[doc]; owner != nil {
		owner.StopEffect(doc)
	}
	delete(m.running, doc)
	doc.close()
	if m.previewDoc == doc {
		m.previewDoc = nil
	}
}

func (m *effectManager) startPreview(viewport *render.Viewport, asset *effectAsset, trigger scene.SceneEffect) {
	m.closePreview()
	doc := newEffectDocument(m.app, asset, trigger)
	doc.viewport = viewport
	if !viewport.StartEffect(doc) {
		doc.close()
		return
	}
	m.running[doc] = viewport
	m.previewDoc = doc
}

func (m *effectManager) closePreview() {
	if m.previewDoc != nil {
		m.stop(m.previewDoc)
	}
}

func (m *effectManager) close() {
	for _, result := range m.loading {
		result.Cancel()
	}
	for _, result := range m.rosterLoading {
		result.Cancel()
	}
	for doc, owner := range m.running {
		owner.ClearEffects()
		doc.close()
	}
	for _, asset := range m.assets {
		asset.doc.close()
	}
}
