package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"

	"tgmanager/internal/models"
)

// HashFile returns the hex-encoded SHA-256 of a file's contents.
func HashFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// GenerateChecksumManifest walks root and produces a manifest with relative
// paths (forward slashes), sizes and SHA-256 hashes, sorted by path.
func GenerateChecksumManifest(root string) (models.ChecksumManifest, error) {
	manifest := models.ChecksumManifest{GeneratedAt: time.Now().UTC()}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		sum, size, err := HashFile(path)
		if err != nil {
			return err
		}
		manifest.Files = append(manifest.Files, models.ChecksumFileEntry{
			Path:   filepath.ToSlash(rel),
			Size:   size,
			SHA256: sum,
		})
		manifest.TotalFiles++
		manifest.TotalSize += size
		return nil
	})
	if err != nil {
		return manifest, err
	}
	sort.Slice(manifest.Files, func(i, j int) bool { return manifest.Files[i].Path < manifest.Files[j].Path })
	return manifest, nil
}

// WriteJSONFile marshals v with indentation and writes it atomically-ish
// (write to temp, rename).
func WriteJSONFile(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
