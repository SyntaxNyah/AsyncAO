package theme

import (
	"io/fs"
	"strings"
)

// ReadStockEffect reads one embedded stock effect by its lowercase folder name.
func ReadStockEffect(name string) (*Effect, []Problem) {
	name = strings.ToLower(strings.TrimSpace(name))
	var probs problemCollector
	if !validEffectName(name) {
		probs.error(documentPos(effectJSONFile), "invalid stock effect name: "+name)
		return nil, probs.list
	}
	files, err := fs.Sub(defaultThemeFiles, "default/effects/"+name)
	if err != nil {
		probs.error(documentPos(effectJSONFile), err.Error())
		return nil, probs.list
	}
	return ReadEffect(stockEffectFS{FS: files, name: name})
}

// ReadStockEffectConfig reads the embedded stock picker config.
func ReadStockEffectConfig() (*EffectConfig, []Problem) {
	files, err := fs.Sub(defaultThemeFiles, "default")
	if err != nil {
		var probs problemCollector
		probs.error(documentPos(effectConfigFile), err.Error())
		return nil, probs.list
	}
	return ReadEffectConfig(files)
}

type stockEffectFS struct {
	fs.FS
	name string
}

func (f stockEffectFS) EffectName() string { return f.name }
