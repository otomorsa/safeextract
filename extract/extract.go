// Package extract unpacks tar archives while refusing entries that would
// escape the destination directory.
package extract

import (
	"archive/tar"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Errors reported for archives that cannot be extracted safely.
var (
	ErrUnsafePath = errors.New("extract: unsafe path")
	ErrTooLarge   = errors.New("extract: limit exceeded")
	ErrBadArchive = errors.New("extract: malformed archive")
)

// Options controls a single extraction run.
type Options struct {
	Dir        string
	MaxBytes   int64
	MaxEntries int
	DryRun     bool
}

// Result summarises what a run wrote or would have written.
type Result struct {
	Files       int
	Directories int
	Bytes       int64
	Skipped     []string
}

// SafeJoin resolves name beneath root. It rejects empty names, NUL bytes,
// absolute paths, and any name that walks above root after cleaning.
func SafeJoin(root, name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("%w: empty member name", ErrUnsafePath)
	}
	if strings.ContainsRune(name, 0) {
		return "", fmt.Errorf("%w: NUL byte in %q", ErrUnsafePath, name)
	}
	slash := strings.ReplaceAll(name, `\`, "/")
	if path.IsAbs(slash) || filepath.IsAbs(name) {
		return "", fmt.Errorf("%w: absolute path %q", ErrUnsafePath, name)
	}
	clean := path.Clean(slash)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("%w: parent path %q", ErrUnsafePath, name)
	}
	target := filepath.Join(root, filepath.FromSlash(clean))
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrUnsafePath, err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%w: escapes destination %q", ErrUnsafePath, name)
	}
	return target, nil
}

// Extract reads a tar stream and materialises it under opts.Dir. Directory
// and regular-file members are written; every other type is skipped.
func Extract(r io.Reader, opts Options) (Result, error) {
	var res Result
	if opts.Dir == "" {
		return res, errors.New("extract: destination directory required")
	}
	maxBytes := opts.MaxBytes
	if maxBytes <= 0 {
		maxBytes = 64 << 20
	}
	maxEntries := opts.MaxEntries
	if maxEntries <= 0 {
		maxEntries = 4096
	}
	if !opts.DryRun {
		if err := os.MkdirAll(opts.Dir, 0o755); err != nil {
			return res, err
		}
	}

	tr := tar.NewReader(r)
	for seen := 0; ; seen++ {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return res, nil
		}
		if err != nil {
			return res, fmt.Errorf("%w: %v", ErrBadArchive, err)
		}
		if seen >= maxEntries {
			return res, fmt.Errorf("%w: more than %d members", ErrTooLarge, maxEntries)
		}
		target, err := SafeJoin(opts.Dir, hdr.Name)
		if err != nil {
			return res, err
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if !opts.DryRun {
				if err := os.MkdirAll(target, 0o755); err != nil {
					return res, err
				}
			}
			res.Directories++
		case tar.TypeReg:
			if hdr.Size > maxBytes {
				return res, fmt.Errorf("%w: %q is %d bytes", ErrTooLarge, hdr.Name, hdr.Size)
			}
			if !opts.DryRun {
				if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
					return res, err
				}
				if err := writeFile(target, tr, hdr.Size); err != nil {
					return res, err
				}
			}
			res.Files++
			res.Bytes += hdr.Size
		default:
			res.Skipped = append(res.Skipped, hdr.Name)
		}
	}
}

func writeFile(target string, r io.Reader, size int64) error {
	f, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	written, copyErr := io.Copy(f, io.LimitReader(r, size))
	closeErr := f.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if written != size {
		return fmt.Errorf("%w: short entry %q", ErrBadArchive, target)
	}
	return nil
}
