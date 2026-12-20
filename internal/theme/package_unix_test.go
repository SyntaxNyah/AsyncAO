//go:build unix

package theme

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadPackageRefusesSymlinkOut(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "secret.png")
	if err := os.WriteFile(outside, []byte("secret"), testThemeFileMode); err != nil {
		t.Fatal(err)
	}
	writeThemeFile(t, dir, LayoutFileName, []byte(packageLayout("", `<img src="images/linked.png">`)))
	link := filepath.Join(dir, "images", "linked.png")
	if err := os.MkdirAll(filepath.Dir(link), testThemeDirMode); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	pkg, err := LoadPackage(dir)
	if err == nil {
		t.Fatal("symlink out loaded without an error")
	}
	if pkg == nil || !hasProblemContaining(pkg.Problems, "symbolic link") {
		t.Fatalf("symlink problem = %+v, err = %v", pkg, err)
	}
}
