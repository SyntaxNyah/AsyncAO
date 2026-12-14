package assets

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// TestAnEditedFolderFileIsReadAgain: an edited folder file is reported once, the next read gets the new copy, and
// a file set aside after a failed decode is tried again.
func TestAnEditedFolderFileIsReadAgain(t *testing.T) {
	const before, after = "[Options]\nshowname = Old\n", "[Options]\nshowname = New\n"
	pr := newPackRig(t, nil, map[string]string{"characters/witch/char.ini": before})
	m, folders := pr.rig.manager, pr.rig.folders
	url := pr.base("characters/witch/char.ini")
	if data, err := Raw(context.Background(), m.Media(), url); err != nil || string(data) != before {
		t.Fatalf("first read = %q, %v", data, err)
	}
	if got := folders.ChangedURLs(); len(got) != 0 {
		t.Fatalf("nothing was edited, ChangedURLs() = %v", got)
	}

	p := filepath.Join(pr.dir, "characters", "witch", "char.ini")
	if err := os.WriteFile(p, []byte(after), packFileMode); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(packLater)
	if err := os.Chtimes(p, later, later); err != nil {
		t.Fatal(err)
	}
	if !folders.SetAside(url) {
		t.Fatal("the folder file could not be set aside")
	}
	if got := folders.ChangedURLs(); !slices.Equal(got, []string{url}) {
		t.Fatalf("ChangedURLs() = %v, want [%s]", got, url)
	}
	if data, err := Raw(context.Background(), m.Media(), url); err != nil || string(data) != after {
		t.Errorf("read after the edit = %q, %v; want the new copy", data, err)
	}
}
