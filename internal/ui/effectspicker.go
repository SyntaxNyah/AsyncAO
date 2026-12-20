package ui

import (
	"strings"
	"time"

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
	overlayNoneRow           = "None"
	overlayIconRowH          = int32(28)
	overlayIconThumbW        = int32(36)
	overlayRealizationEffect = courtroom.OverlayRealizationEffect
)

var overlayEffectsDDID = uikit.ID("effectsdd")
var overlayIconChipColor = sdl.Color{R: 10, G: 10, B: 14, A: 255}

// overlayRosterFor answers the settled config for the active character and folder, or nil while it loads.
func (a *App) overlayRosterFor(folder string) *overlayRoster {
	return a.effects().roster(folder)
}

// overlayInvalidateMemos drops baked choices and icons when char.ini or a config changes.
func (a *App) overlayInvalidateMemos() {
	a.overlayMyFolderValid = false
	a.overlayChoicesValid = false
	a.overlayChoicesRoster = nil
	a.overlayChoicesCache = nil
	a.overlayIconKeys, a.overlayIconPaths = nil, nil
}

// pollOverlayRosters lands effect documents and configs and runs the preview close edge.
func (a *App) pollOverlayRosters() {
	a.emoteGridDrewPreview = false
	a.overlayPreviewCloseEdge()
	if a.effectsMgr != nil {
		a.effectsMgr.poll()
	}
}

func (a *App) overlayResolve(urls courtroom.URLBuilder, name, folder string) *effectAsset {
	return a.effects().asset(urls, name, folder)
}

func (a *App) overlayEffectsFolderFor(char string) string {
	return a.charMetaFor(a.activeState().urls, char).effects
}

// overlayEffectSound returns the legacy wire sound. New-format effects always send it empty.
func (a *App) overlayEffectSound(folder, name string) string {
	if strings.EqualFold(strings.TrimSpace(name), overlayRealizationEffect) {
		if own := a.charMetaFor(a.activeState().urls, a.activeCharName()).realization; own != "" {
			return own
		}
	}
	asset := a.effects().asset(a.activeState().urls, name, folder)
	if asset == nil || asset.doc.status != chatboxDocumentReady || asset.effect.Format != theme.EffectFormatLegacy {
		return ""
	}
	return asset.effect.WireSound
}

func (a *App) myOverlayFolder() string {
	char := a.activeCharName()
	if a.overlayMyFolderValid && a.overlayMyFolderChar == char {
		return a.overlayMyFolder
	}
	a.overlayMyFolderChar, a.overlayMyFolder, a.overlayMyFolderValid = char, a.overlayEffectsFolderFor(char), true
	return a.overlayMyFolder
}

// overlayChoices builds "None" plus the config order and refreshes lazy icon keys without allocating once warm.
func (a *App) overlayChoices() []string {
	folder := a.myOverlayFolder()
	if a.overlayIconFolder != folder {
		a.overlayIconFolder = folder
		a.overlayIconPagesReset()
	}
	roster := a.overlayRosterFor(folder)
	if a.overlayChoicesValid && a.overlayChoicesRoster == roster {
		return a.overlayChoicesCache
	}
	a.overlayChoicesRoster, a.overlayChoicesValid, a.overlayChoicesCache = roster, true, nil
	a.overlayIconKeys, a.overlayIconPaths = nil, nil
	names := a.effects().rosterNames(roster, a.activeState().urls, folder)
	if len(names) == 0 {
		return nil
	}
	out := make([]string, 0, len(names)+1)
	out = append(out, overlayNoneRow)
	a.overlayChoicesCache = append(out, names...)
	a.bakeOverlayIconKeys()
	return a.overlayChoicesCache
}

// bakeOverlayIconKeys sizes the row-key reuse slices; visible rows resolve their own icons.
func (a *App) bakeOverlayIconKeys() {
	choices := a.overlayChoicesCache
	if cap(a.overlayIconKeys) < len(choices) {
		a.overlayIconKeys = make([]string, len(choices))
		a.overlayIconPaths = make([]string, len(choices))
	} else {
		a.overlayIconKeys = a.overlayIconKeys[:len(choices)]
		a.overlayIconPaths = a.overlayIconPaths[:len(choices)]
	}
	for index := 1; index < len(choices); index++ {
		a.overlayIconKeys[index], a.overlayIconPaths[index] = "", ""
	}
}

func (a *App) overlayEffectsVisible() bool {
	if a.activeState().sess == nil || a.activeState().sess.MyCharID < 0 {
		return false
	}
	return len(a.overlayChoices()) > 1
}

// drawEffectsPicker draws the existing picker; only its lookup changed.
func (a *App) drawEffectsPicker(rect sdl.Rect) {
	c := a.ctx
	if !a.overlayEffectsVisible() {
		return
	}
	choices := a.overlayChoices()
	if len(choices) <= 1 {
		return
	}
	if a.draftRef().OverlayChoice < 0 || a.draftRef().OverlayChoice >= len(choices) {
		a.draftRef().OverlayChoice = 0
	}
	if a.overlayThumbFn == nil {
		a.overlayThumbFn = a.overlayIconDraw
	}
	rowH, thumbW := overlayIconRowH, overlayIconThumbW
	if a.overlayIconSize[0] > 0 && a.overlayIconSize[1] > 0 {
		thumbW = int32(a.overlayIconSize[0]) + 4
		if h := int32(a.overlayIconSize[1]) + 6; h > rowH {
			rowH = h
		}
	}
	next, changed := c.Dropdowns.ShowThumbs(overlayEffectsDDID, rect, choices, a.draftRef().OverlayChoice, rowH, thumbW, a.overlayThumbFn)
	if changed {
		a.draftRef().OverlayChoice = next
		a.bounceFocusToIC()
	}
	if row, ok := c.Dropdowns.RowRightClicked(overlayEffectsDDID); ok {
		a.previewOverlayRow(choices, row)
	}
	c.Tips.TooltipAfter(overlayEffectsDDID.With("-tip"), rect, "Screen effect sent with your messages. It stays picked until you set it back to None. Right-click a row to preview it without picking it.")
}

func (a *App) overlayIconKey(index int) string {
	if index <= 0 || index >= len(a.overlayChoicesCache) {
		return ""
	}
	name := a.overlayChoicesCache[index]
	folder := a.myOverlayFolder()
	urls := a.activeState().urls
	asset := a.effects().asset(urls, name, folder)
	if asset == nil {
		return ""
	}
	if asset.doc.status == chatboxDocumentMissing || asset.doc.status == chatboxDocumentBroken {
		a.effects().noteMissing(urls, name, folder)
		a.overlayChoicesValid = false
		return ""
	}
	if asset.doc.status != chatboxDocumentReady || asset.effect.Icon == "" || asset.resolve == nil {
		return ""
	}
	key := asset.resolve(asset.effect.Icon)
	a.overlayIconKeys[index] = key
	return key
}

// overlayIconDraw paints one visible row and demands its exact icon file only when visible.
func (a *App) overlayIconDraw(i int, tr sdl.Rect) {
	c := a.ctx
	n := len(a.overlayChoices())
	if i < 0 || i >= n || i >= len(a.overlayIconKeys) {
		return
	}
	base := a.overlayIconKey(i)
	if base == "" {
		c.Draw.Fill(tr, overlayIconChipColor)
		c.Draw.Border(tr, uikit.ColPanelHi)
		return
	}
	if page, ok := a.cachedPage(&a.overlayIconPages, &a.overlayIconGen, n, i, base); ok && len(page.Frames) > 0 {
		c.Draw.Texture(page.Frames[0], render.FitRect(tr, page.W, page.H))
	} else {
		c.Draw.Fill(tr, overlayIconChipColor)
		if a.d.Media != nil {
			a.d.Media.Get(assets.ExactKey(base, assets.AssetTypeEffect), media.Later, media.Quiet) // AssetType: Effect (visible picker icon)
		}
	}
	c.Draw.Border(tr, uikit.ColPanelHi)
}

// previewOverlayRow starts the document on the viewport and auditions its resolved sound.
func (a *App) previewOverlayRow(choices []string, row int) {
	if row <= 0 || row >= len(choices) {
		return
	}
	name := choices[row]
	folder := a.myOverlayFolder()
	urls := a.activeState().urls
	asset := a.overlayResolve(urls, name, folder)
	if asset == nil || asset.doc.status != chatboxDocumentReady {
		return
	}
	trigger := scene.SceneEffect{Name: name, Origin: urls.Origin(), Folder: folder, CharName: a.activeCharName(), Visible: true, Gen: uint64(time.Now().UnixNano())}
	a.overlayPreviewBase = name
	a.effects().startPreview(a.d.Viewport, asset, trigger)
	if sound := a.effects().effectSound(asset, trigger, urls); sound != "" && a.d.Audio != nil {
		a.d.Audio.PlaySFX(sound, 0) // AssetType: SFX (effect preview)
	}
}

// outgoingEffectsField builds the MS EFFECTS value. New-format sound stays empty; legacy keeps AO2's anti-overlap zero.
func (a *App) outgoingEffectsField() string {
	choices := a.overlayChoices()
	if a.draftRef().OverlayChoice <= 0 || a.draftRef().OverlayChoice >= len(choices) {
		return ""
	}
	name := choices[a.draftRef().OverlayChoice]
	folder := a.myOverlayFolder()
	sound := a.overlayEffectSound(folder, name)
	asset := a.effects().asset(a.activeState().urls, name, folder)
	if asset != nil && asset.doc.status == chatboxDocumentReady && asset.effect.Format == theme.EffectFormatLegacy && !a.draftRef().ICPreanim && a.draftRef().SFXChoice > 0 {
		sound = "0"
	}
	return courtroom.BuildEffectsField(name, folder, sound)
}

func (a *App) overlayIconPagesReset() {
	a.overlayIconPages = nil
	a.overlayIconAsk = nil
}
