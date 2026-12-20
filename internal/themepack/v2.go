package themepack

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/SyntaxNyah/AsyncAO/internal/safepath"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

// Pack writes one version 2 theme folder as a new .aotheme file. It refuses a
// broken or old folder and never overwrites an existing file.
func Pack(dir, output string) (manifest *Manifest, err error) {
	pkg, err := theme.LoadPackage(dir)
	if err != nil {
		return nil, err
	}
	root := SanitizeName(filepath.Base(dir))
	if root == "" {
		return nil, fmt.Errorf("%w: no usable folder name", ErrPackNotABundle)
	}
	file, err := os.OpenFile(output, os.O_WRONLY|os.O_CREATE|os.O_EXCL, packFilePerm)
	if err != nil {
		return nil, err
	}
	complete := false
	defer func() {
		if !complete {
			_ = file.Close()
			_ = os.Remove(output)
		}
	}()
	manifest, err = writeV2Pack(file, dir, root, pkg)
	if err != nil {
		return nil, err
	}
	if err := file.Close(); err != nil {
		return nil, err
	}
	complete = true
	if info, err := os.Stat(output); err == nil {
		manifest.ZipBytes = info.Size()
	}
	return manifest, nil
}

func writeV2Pack(file *os.File, dir, root string, pkg *theme.Package) (*Manifest, error) {
	zw := zip.NewWriter(file)
	manifest := &Manifest{Root: root, Dir: dir, Name: pkg.Info.Title, Author: pkg.Info.Author, License: pkg.Info.License, Format: pkg.Info.Format, v2: true}
	entries := make([]packEntry, 0, PackEntryCap)
	var total int64
	var walkErr error
	err := safepath.WalkFiles(dir, packMaxDepth, func(rel string) bool {
		if len(entries) >= PackEntryCap {
			walkErr = capErr("entry count", int64(len(entries)+1), PackEntryCap, rel)
			return false
		}
		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			walkErr = err
			return false
		}
		if info.Size() > PackEntryBytesCap {
			walkErr = capErr("one entry's size in bytes", info.Size(), PackEntryBytesCap, rel)
			return false
		}
		if total+info.Size() > PackTotalBytesCap {
			walkErr = capErr("uncompressed total in bytes", total+info.Size(), PackTotalBytesCap, rel)
			return false
		}
		header := &zip.FileHeader{Name: root + "/" + rel, Method: zip.Deflate}
		header.SetMode(packFilePerm)
		writer, err := zw.CreateHeader(header)
		if err != nil {
			walkErr = err
			return false
		}
		source, err := os.Open(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			walkErr = err
			return false
		}
		written, copyErr := io.Copy(writer, io.LimitReader(source, PackEntryBytesCap+1))
		closeErr := source.Close()
		if copyErr != nil {
			walkErr = copyErr
			return false
		}
		if closeErr != nil {
			walkErr = closeErr
			return false
		}
		if written != info.Size() {
			walkErr = fmt.Errorf("%s changed while it was being packed", rel)
			return false
		}
		entries = append(entries, packEntry{idx: len(entries), rel: rel, size: written})
		total += written
		return true
	})
	if err != nil {
		_ = zw.Close()
		return nil, err
	}
	if walkErr != nil {
		_ = zw.Close()
		return nil, walkErr
	}
	if len(entries) == 0 {
		_ = zw.Close()
		return nil, ErrPackEmpty
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	manifest.Files = len(entries)
	manifest.Bytes = total
	describeContents(manifest, entries)
	return manifest, nil
}

func readPackMetadata(manifest *Manifest, zr *zip.Reader, entries []packEntry) error {
	for _, entry := range entries {
		if entry.rel != theme.LayoutFileName {
			continue
		}
		if entry.size > theme.MaxThemeFileBytes {
			return capErr("layout.html's size in bytes", entry.size, theme.MaxThemeFileBytes, entry.rel)
		}
		reader, err := zr.File[entry.idx].Open()
		if err != nil {
			return err
		}
		src, readErr := io.ReadAll(io.LimitReader(reader, theme.MaxThemeFileBytes+1))
		closeErr := reader.Close()
		if readErr != nil {
			return readErr
		}
		if closeErr != nil {
			return closeErr
		}
		if len(src) > theme.MaxThemeFileBytes {
			return capErr("layout.html's size in bytes", int64(len(src)), theme.MaxThemeFileBytes, entry.rel)
		}
		info, problems := theme.ReadInfo(entry.rel, src)
		for _, problem := range problems {
			if problem.Kind == theme.ProblemError {
				return fmt.Errorf("%w: %s:%d:%d: %s", theme.ErrThemeLoad, problem.Pos.File, problem.Pos.Line, problem.Pos.Col, problem.Msg)
			}
		}
		manifest.Name = info.Title
		manifest.v2 = true
		manifest.Author = info.Author
		manifest.License = info.License
		manifest.Format = info.Format
		return nil
	}
	readPackSidecar(manifest, zr, entries)
	return nil
}
