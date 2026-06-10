package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizePath(t *testing.T) {
	if _, err := NormalizePath(""); err == nil {
		t.Error("empty path must be rejected")
	}
	if _, err := NormalizePath("   "); err == nil {
		t.Error("blank path must be rejected")
	}
	got, err := NormalizePath(`C:\Users\..\Temp\profile`)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(got) != "profile" {
		t.Errorf("unexpected normalization result: %q", got)
	}
}

func TestIsSubPathAndOverlap(t *testing.T) {
	a := `C:\data\profiles\TG_001`
	inside := `C:\data\profiles\TG_001\tdata`
	sibling := `C:\data\profiles\TG_002`
	siblingPrefix := `C:\data\profiles\TG_0011` // shares string prefix, NOT nested

	if !IsSubPath(a, inside) {
		t.Error("tdata inside profile must be a subpath")
	}
	if IsSubPath(a, sibling) {
		t.Error("sibling must not be a subpath")
	}
	if IsSubPath(a, siblingPrefix) {
		t.Error("string-prefix sibling must not be a subpath")
	}
	if IsSubPath(a, a) {
		t.Error("a path is not strictly inside itself")
	}

	if !PathsOverlap(a, inside) || !PathsOverlap(inside, a) {
		t.Error("nested paths must overlap (both directions)")
	}
	if !PathsOverlap(a, `c:\DATA\Profiles\tg_001`) {
		t.Error("Windows paths must compare case-insensitively")
	}
	if PathsOverlap(a, sibling) || PathsOverlap(a, siblingPrefix) {
		t.Error("siblings must not overlap")
	}
}

func TestScanDirAndCopyMove(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "a.bin"), []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "sub", "b.bin"), []byte("world!"), 0o600); err != nil {
		t.Fatal(err)
	}

	stats, err := ScanDir(src)
	if err != nil {
		t.Fatal(err)
	}
	if stats.FileCount != 2 || stats.SizeBytes != 11 {
		t.Errorf("ScanDir = %+v, want 2 files / 11 bytes", stats)
	}

	dst := filepath.Join(t.TempDir(), "copy")
	if err := CopyDir(src, dst); err != nil {
		t.Fatal(err)
	}
	if !FileExists(filepath.Join(dst, "sub", "b.bin")) {
		t.Error("copied tree is missing nested file")
	}

	moved := filepath.Join(t.TempDir(), "moved")
	if err := MoveDir(dst, moved); err != nil {
		t.Fatal(err)
	}
	if DirExists(dst) {
		t.Error("source must be gone after move")
	}
	if !FileExists(filepath.Join(moved, "a.bin")) {
		t.Error("moved tree is missing file")
	}
}
