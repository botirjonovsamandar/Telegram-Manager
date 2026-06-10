package utils

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"tgmanager/internal/models"
)

// ZipDir compresses the directory tree at srcDir into a zip archive at
// dstZip. While writing it also computes per-file SHA-256 hashes so the
// checksum manifest is produced in a single pass over the data.
func ZipDir(srcDir, dstZip string) (models.ChecksumManifest, error) {
	manifest := models.ChecksumManifest{GeneratedAt: time.Now().UTC()}

	out, err := os.OpenFile(dstZip, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return manifest, fmt.Errorf("cannot create archive: %w", err)
	}
	zw := zip.NewWriter(out)

	walkErr := filepath.WalkDir(srcDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		relSlash := filepath.ToSlash(rel)
		if d.IsDir() {
			_, err := zw.Create(relSlash + "/")
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		hdr, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		hdr.Name = relSlash
		hdr.Method = zip.Deflate
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		h := sha256.New()
		n, err := io.Copy(io.MultiWriter(w, h), f)
		if err != nil {
			return err
		}
		manifest.Files = append(manifest.Files, models.ChecksumFileEntry{
			Path:   relSlash,
			Size:   n,
			SHA256: hex.EncodeToString(h.Sum(nil)),
		})
		manifest.TotalFiles++
		manifest.TotalSize += n
		return nil
	})

	if cerr := zw.Close(); walkErr == nil {
		walkErr = cerr
	}
	if cerr := out.Close(); walkErr == nil {
		walkErr = cerr
	}
	if walkErr != nil {
		os.Remove(dstZip)
		return manifest, walkErr
	}
	return manifest, nil
}

// Unzip extracts an archive into dstDir with zip-slip protection: any entry
// that would land outside dstDir aborts the extraction.
func Unzip(srcZip, dstDir string) error {
	r, err := zip.OpenReader(srcZip)
	if err != nil {
		return fmt.Errorf("cannot open archive: %w", err)
	}
	defer r.Close()

	dstAbs, err := NormalizePath(dstDir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dstAbs, 0o700); err != nil {
		return err
	}

	for _, f := range r.File {
		name := filepath.FromSlash(f.Name)
		if strings.Contains(f.Name, "..") {
			// Cheap pre-check; the authoritative check is below.
			if !withinDir(dstAbs, filepath.Join(dstAbs, name)) {
				return fmt.Errorf("archive entry escapes target directory: %s", f.Name)
			}
		}
		target := filepath.Join(dstAbs, name)
		if !withinDir(dstAbs, target) {
			return fmt.Errorf("archive entry escapes target directory: %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o700); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return err
		}
		if err := extractFile(f, target); err != nil {
			return fmt.Errorf("extracting %s: %w", f.Name, err)
		}
	}
	return nil
}

func withinDir(dir, target string) bool {
	return SamePath(dir, target) || IsSubPath(dir, target)
}

func extractFile(f *zip.File, target string) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, rc); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
