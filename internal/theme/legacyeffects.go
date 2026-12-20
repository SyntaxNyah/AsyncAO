package theme

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"
)

const (
	legacyEffectsFile      = "effects.ini"
	maxLegacyEffectFolders = 2
)

// ReadLegacyEffects converts AO2 effects.ini folders without writing files. Keys come from the first folder that sets them.
func ReadLegacyEffects(fsys fs.FS, fallback ...fs.FS) ([]*Effect, *EffectConfig, []Problem) {
	folders := append([]fs.FS{fsys}, fallback...)
	r := newDocumentReader(fsys, maxEffectBytes)
	config := &EffectConfig{}
	if len(folders) > maxLegacyEffectFolders {
		r.probs.error(documentPos(legacyEffectsFile), "too many legacy effect folders")
		return nil, nil, r.probs.list
	}
	merged := make(map[string]OverlayFX)
	origins := make(map[string]fs.FS)
	sources := make(map[string]int)
	var order []string
	for source, folder := range folders {
		data, err := readLegacyFile(folder, legacyEffectsFile, maxThemeFileBytes)
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				r.probs.error(documentPos(legacyEffectsFile), err.Error())
			}
			continue
		}
		if !r.addBytes(len(data)) {
			break
		}
		parsed, err := ParseOverlayFX(bytes.NewReader(data))
		if err != nil {
			r.probs.error(documentPos(legacyEffectsFile), err.Error())
			continue
		}
		for _, fx := range parsed {
			key := strings.ToLower(strings.TrimSpace(fx.Name))
			if !validEffectName(key) {
				r.probs.error(documentPos(legacyEffectsFile), "invalid effect name: "+fx.Name)
				continue
			}
			if len(config.Effects) < maxConfigEntries {
				config.Effects = append(config.Effects, key)
			}
			current := merged[key]
			if current.Name == "" {
				current.Name = fx.Name
				origins[key] = folder
				sources[key] = source
				order = append(order, key)
			}
			for prop := overlayFXProp(0); prop < overlayFXPropCount; prop++ {
				if current.raw[prop] == "" {
					current.raw[prop] = fx.raw[prop]
				}
			}
			merged[key] = current
		}
	}
	effects := make([]*Effect, 0, len(order))
	seen := make(map[string]bool, len(order))
	for _, key := range order {
		seen[key] = true
		fx := merged[key].coerce()
		if effect := readLegacyEffect(r, origins[key], fx, true, sources[key]); effect != nil {
			effects = append(effects, effect)
		}
	}
	for source, folder := range folders {
		for _, name := range legacyUnlistedImages(folder, seen) {
			fx := OverlayFX{Name: name, Layer: OverlayLayerChat}.coerce()
			if effect := readLegacyEffect(r, folder, fx, false, source); effect != nil {
				effects = append(effects, effect)
			}
		}
	}
	return effects, config, r.probs.list
}

// ReadLegacyEffect converts one image with AO2's empty-key defaults when no effects.ini names it.
func ReadLegacyEffect(fsys fs.FS, name string) (*Effect, []Problem) {
	r := newDocumentReader(fsys, maxEffectBytes)
	if !validEffectName(strings.ToLower(strings.TrimSpace(name))) {
		r.probs.error(documentPos(legacyEffectsFile), "invalid effect name: "+name)
		return nil, r.probs.list
	}
	fx := OverlayFX{Name: name, Layer: OverlayLayerChat}.coerce()
	effect := readLegacyEffect(r, fsys, fx, false, 0)
	return effect, r.probs.list
}

func (r *documentReader) addBytes(count int) bool {
	if r.bytes+count > r.cap {
		r.probs.error(documentPos(legacyEffectsFile), "legacy effects exceed maxEffectBytes")
		return false
	}
	r.bytes += count
	return true
}

func readLegacyFile(fsys fs.FS, name string, limit int) ([]byte, error) {
	if limit < 0 {
		limit = 0
	}
	if fsys == nil {
		return nil, fs.ErrNotExist
	}
	file, err := fsys.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, errors.New(name + " exceeds its byte cap")
	}
	return data, nil
}

func readLegacyEffect(r *documentReader, fsys fs.FS, fx OverlayFX, listed bool, source int) *Effect {
	name := strings.ToLower(strings.TrimSpace(fx.Name))
	image := findLegacyImage(fsys, fx.Name)
	icon := findLegacyImage(fsys, overlayFXIconDir+"/"+fx.Name)
	metadata, err := json.Marshal(effectJSON{Title: fx.Name, Icon: icon, Loop: fx.Loop})
	if err != nil {
		r.probs.error(documentPos(legacyEffectsFile), err.Error())
		return nil
	}
	html := ""
	if image != "" {
		html = `<img class="effect" src="` + image + `">`
	}
	css := legacyEffectCSS(fx)
	files := map[string][]byte{effectJSONFile: metadata, effectMarkupFile: []byte(html), effectStyleFile: []byte(css)}
	for _, name := range []string{image, icon} {
		if name == "" {
			continue
		}
		data, err := readLegacyFile(fsys, name, r.cap-r.bytes)
		if err == nil {
			r.addBytes(len(data))
			files[name] = data
		}
	}
	effect := &Effect{Name: name, Title: fx.Name, Icon: icon, Loop: fx.Loop, Cull: fx.Cull,
		Files: files, Format: EffectFormatLegacy, WireSound: fx.Sound, Source: source}
	if image == "" {
		if listed {
			r.probs.add(documentPos(legacyEffectsFile), ProblemNotice, "effect has no image: "+fx.Name)
		}
		return effect
	}
	document, problems := ReadMarkup(effectMarkupFile, []byte(html))
	r.addProblems(problems)
	effect.Root = document
	sheet, problems := ReadCSS(effectStyleFile, []byte(css))
	r.addProblems(problems)
	effect.Sheets = []*Sheet{sheet}
	return effect
}

func legacyEffectCSS(fx OverlayFX) string {
	layer := fx.Layer.String()
	var css strings.Builder
	fmt.Fprintf(&css, ":root { position: absolute; inset: 0; z-index: var(--%s); translate: ", layer)
	if fx.RespectOffset {
		css.WriteString("var(--speaker-x) 0; ")
	} else {
		css.WriteString("0 0; ")
	}
	if fx.RespectFlip {
		css.WriteString("scale: var(--speaker-flip) 1; ")
	}
	css.WriteString("} .effect { position: absolute; ")
	if fx.Stretch {
		css.WriteString("inset: 0; width: 100%; height: 100%; object-fit: fill; ")
	} else {
		css.WriteString("top: 0; bottom: 0; left: 50%; height: 100%; width: auto; translate: -50% 0; object-fit: contain; ")
	}
	switch strings.ToLower(strings.TrimSpace(fx.Scaling)) {
	case "pixel", "fast":
		css.WriteString("image-rendering: pixelated; ")
	case "smooth":
		css.WriteString("image-rendering: auto; ")
	}
	css.WriteString("}")
	return css.String()
}

func legacyUnlistedImages(fsys fs.FS, seen map[string]bool) []string {
	if fsys == nil {
		return nil
	}
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		ext := path.Ext(name)
		if !legacyImageExtension(ext) {
			continue
		}
		stem := strings.TrimSuffix(name, ext)
		key := strings.ToLower(stem)
		if !seen[key] && validEffectName(key) {
			names = append(names, stem)
			seen[key] = true
		}
	}
	return names
}

func legacyImageExtension(ext string) bool {
	for _, candidate := range overlayImageExts {
		if strings.EqualFold(ext, candidate) {
			return true
		}
	}
	return false
}
