package theme

import (
	"embed"
	"io/fs"
)

//go:embed default
var defaultThemeFiles embed.FS

// LoadDefaultPackage reads the embedded default through the folder loader.
func LoadDefaultPackage() (*Package, error) {
	files, err := fs.Sub(defaultThemeFiles, DefaultThemeName)
	if err != nil {
		return nil, err
	}
	return loadPackage(files, DefaultThemeName)
}
