package utils

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func makeTree(t *testing.T) string {
	t.Helper()
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "tdata", "A1B2"), 0o700); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"tdata/key_datas":     "not-a-real-key",
		"tdata/A1B2/maps":     "data-data-data",
		"log.txt":             "hello log",
	}
	for rel, content := range files {
		if err := os.WriteFile(filepath.Join(src, filepath.FromSlash(rel)), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return src
}

func TestZipDirManifestAndUnzip(t *testing.T) {
	src := makeTree(t)
	zipPath := filepath.Join(t.TempDir(), "backup.zip")

	manifest, err := ZipDir(src, zipPath)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.TotalFiles != 3 {
		t.Errorf("manifest TotalFiles = %d, want 3", manifest.TotalFiles)
	}
	if manifest.TotalSize == 0 {
		t.Error("manifest TotalSize must be > 0")
	}
	for _, f := range manifest.Files {
		if f.SHA256 == "" || f.Size == 0 {
			t.Errorf("manifest entry %q missing hash/size", f.Path)
		}
		if filepath.IsAbs(f.Path) {
			t.Errorf("manifest paths must be relative, got %q", f.Path)
		}
	}

	// Manifest from ZipDir must match an independent walk.
	walk, err := GenerateChecksumManifest(src)
	if err != nil {
		t.Fatal(err)
	}
	if walk.TotalFiles != manifest.TotalFiles || walk.TotalSize != manifest.TotalSize {
		t.Errorf("walk manifest (%d/%d) != zip manifest (%d/%d)",
			walk.TotalFiles, walk.TotalSize, manifest.TotalFiles, manifest.TotalSize)
	}

	dst := filepath.Join(t.TempDir(), "restored")
	if err := Unzip(zipPath, dst); err != nil {
		t.Fatal(err)
	}
	restored, err := GenerateChecksumManifest(dst)
	if err != nil {
		t.Fatal(err)
	}
	if restored.TotalFiles != manifest.TotalFiles || restored.TotalSize != manifest.TotalSize {
		t.Error("restored tree differs from source")
	}
	got, err := os.ReadFile(filepath.Join(dst, "tdata", "key_datas"))
	if err != nil || string(got) != "not-a-real-key" {
		t.Errorf("restored file content mismatch: %q, %v", got, err)
	}
}

func TestUnzipRejectsZipSlip(t *testing.T) {
	// Build a malicious archive by hand.
	evil := filepath.Join(t.TempDir(), "evil.zip")
	f, err := os.Create(evil)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, err := zw.Create("../escape.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("pwned")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	dst := t.TempDir()
	if err := Unzip(evil, dst); err == nil {
		t.Fatal("Unzip must reject entries escaping the target directory")
	}
	if FileExists(filepath.Join(filepath.Dir(dst), "escape.txt")) {
		t.Fatal("zip-slip file must not be written")
	}
}

func TestEncryptDecryptRoundtrip(t *testing.T) {
	dir := t.TempDir()
	plain := filepath.Join(dir, "data.zip")
	content := make([]byte, 3_000_000) // spans multiple chunks? (1 MiB chunks → 3 chunks)
	for i := range content {
		content[i] = byte(i % 251)
	}
	if err := os.WriteFile(plain, content, 0o600); err != nil {
		t.Fatal(err)
	}

	enc := filepath.Join(dir, "data.zip.enc")
	if err := EncryptFile(plain, enc, "correct horse"); err != nil {
		t.Fatal(err)
	}

	dec := filepath.Join(dir, "data.dec")
	if err := DecryptFile(enc, dec, "correct horse"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dec)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(content) {
		t.Fatalf("decrypted size %d != original %d", len(got), len(content))
	}
	for i := range got {
		if got[i] != content[i] {
			t.Fatalf("decrypted content differs at byte %d", i)
		}
	}

	if err := DecryptFile(enc, filepath.Join(dir, "bad.dec"), "wrong password"); err == nil {
		t.Fatal("decryption with wrong password must fail")
	}

	if err := EncryptFile(plain, filepath.Join(dir, "e2.enc"), ""); err == nil {
		t.Fatal("empty password must be rejected")
	}
}
