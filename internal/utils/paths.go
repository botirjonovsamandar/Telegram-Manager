package utils

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// NormalizePath cleans a path and makes it absolute. Comparison of Windows
// paths is done case-insensitively (see PathsOverlap).
func NormalizePath(p string) (string, error) {
	p = strings.TrimSpace(p)
	if p == "" {
		return "", fmt.Errorf("path is empty")
	}
	abs, err := filepath.Abs(filepath.Clean(p))
	if err != nil {
		return "", fmt.Errorf("invalid path %q: %w", p, err)
	}
	return abs, nil
}

// comparable returns a canonical form used only for overlap/equality checks.
func comparable(p string) string {
	p = filepath.Clean(p)
	p = strings.ReplaceAll(p, "/", string(filepath.Separator))
	return strings.ToLower(p)
}

// SamePath reports whether two paths refer to the same location (lexically).
func SamePath(a, b string) bool {
	return comparable(a) == comparable(b)
}

// IsSubPath reports whether child is located inside parent (strictly).
func IsSubPath(parent, child string) bool {
	p := comparable(parent)
	c := comparable(child)
	if p == c {
		return false
	}
	rel, err := filepath.Rel(p, c)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// PathsOverlap reports whether two paths are equal or one contains the other.
// Used to prevent two profiles from sharing (or nesting) storage folders.
func PathsOverlap(a, b string) bool {
	return SamePath(a, b) || IsSubPath(a, b) || IsSubPath(b, a)
}

// DirExists reports whether path exists and is a directory.
func DirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// FileExists reports whether path exists and is a regular file.
func FileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// EnsureDir creates the directory (and parents) if missing.
func EnsureDir(path string) error {
	return os.MkdirAll(path, 0o700)
}

// DirStats holds aggregate information about a directory tree.
type DirStats struct {
	SizeBytes    int64
	FileCount    int64
	LastModified time.Time
}

// ScanDir walks a directory tree collecting size/count/mtime. It reads only
// metadata, never file contents.
func ScanDir(path string) (DirStats, error) {
	var stats DirStats
	err := filepath.WalkDir(path, func(_ string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		stats.FileCount++
		stats.SizeBytes += info.Size()
		if info.ModTime().After(stats.LastModified) {
			stats.LastModified = info.ModTime()
		}
		return nil
	})
	return stats, err
}

// CopyDir recursively copies src into dst. dst must not already exist or must
// be empty. Symlinks are not followed (skipped) to avoid escaping the tree.
func CopyDir(src, dst string) error {
	srcInfo, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("source not accessible: %w", err)
	}
	if !srcInfo.IsDir() {
		return fmt.Errorf("source is not a directory: %s", src)
	}
	if err := os.MkdirAll(dst, 0o700); err != nil {
		return err
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range entries {
		s := filepath.Join(src, e.Name())
		d := filepath.Join(dst, e.Name())
		if e.Type()&os.ModeSymlink != 0 {
			continue
		}
		if e.IsDir() {
			if err := CopyDir(s, d); err != nil {
				return err
			}
			continue
		}
		if err := copyFile(s, d); err != nil {
			return err
		}
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// MoveDir moves src to dst: fast rename when possible, otherwise copy+delete.
// The delete happens only after a successful full copy.
func MoveDir(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	if err := CopyDir(src, dst); err != nil {
		return fmt.Errorf("copy phase of move failed (source left untouched): %w", err)
	}
	if err := os.RemoveAll(src); err != nil {
		return fmt.Errorf("copied successfully but failed to remove source %s: %w", src, err)
	}
	return nil
}

// IsDirEmpty reports whether a directory has no entries.
func IsDirEmpty(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	_, err = f.Readdirnames(1)
	if err == io.EOF {
		return true, nil
	}
	return false, err
}
