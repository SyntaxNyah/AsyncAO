package ui

import (
	"context"
	"errors"
	"io/fs"
	"testing/fstest"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/network"
	"github.com/SyntaxNyah/AsyncAO/internal/safepath"
)

var _ fs.FS = (*mediaDocumentFS)(nil)
var _ fs.StatFS = (*mediaDocumentFS)(nil)

type mediaDocumentFile struct {
	data       []byte
	url        string
	fromServer bool
}

// mediaDocumentFS answers one document folder through exact, off-thread media reads.
type rawFileReader func(context.Context, *media.Manager, string) (assets.Found, error)

type mediaDocumentFS struct {
	ctx      context.Context
	media    *media.Manager
	urlFor   func(string) string
	readFile rawFileReader
	files    map[string]mediaDocumentFile
	server   bool
}

func newMediaDocumentFS(ctx context.Context, manager *media.Manager, urlFor func(string) string, readFile rawFileReader) *mediaDocumentFS {
	return &mediaDocumentFS{ctx: ctx, media: manager, urlFor: urlFor, readFile: readFile, files: make(map[string]mediaDocumentFile)}
}

func (f *mediaDocumentFS) load(name string) (mediaDocumentFile, error) {
	if file, ok := f.files[name]; ok {
		return file, nil
	}
	if name == "" || safepath.UnsafeRel(name) || f.urlFor == nil || f.media == nil || f.readFile == nil {
		return mediaDocumentFile{}, fs.ErrNotExist
	}
	requested := f.urlFor(name)
	if requested == "" {
		return mediaDocumentFile{}, fs.ErrNotExist
	}
	found, err := f.readFile(f.ctx, f.media, requested) // AssetType: Misc (skin document)
	if errors.Is(err, network.ErrAssetNotFound) {
		return mediaDocumentFile{}, fs.ErrNotExist
	}
	if err != nil {
		return mediaDocumentFile{}, err
	}
	file := mediaDocumentFile{data: found.Data, url: found.URL, fromServer: !found.FromPack}
	f.files[name] = file
	f.server = f.server || file.fromServer
	return file, nil
}

func (f *mediaDocumentFS) Open(name string) (fs.File, error) {
	file, err := f.load(name)
	if err != nil {
		return nil, err
	}
	return fstest.MapFS{name: &fstest.MapFile{Data: file.data}}.Open(name)
}

func (f *mediaDocumentFS) Stat(name string) (fs.FileInfo, error) {
	file, err := f.load(name)
	if err != nil {
		return nil, err
	}
	return fstest.MapFS{name: &fstest.MapFile{Data: file.data}}.Stat(name)
}

// DocumentURL returns the exact location that answered for name.
func (f *mediaDocumentFS) DocumentURL(name string) string {
	if file, ok := f.files[name]; ok {
		return file.url
	}
	if f.urlFor == nil {
		return ""
	}
	return f.urlFor(name)
}

func (f *mediaDocumentFS) SkinFromServer() bool { return f.server }

func (f *mediaDocumentFS) any() bool { return len(f.files) != 0 }
