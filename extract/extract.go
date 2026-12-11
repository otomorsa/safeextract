// Package extract unpacks tar archives while refusing entries that would
// escape the destination directory.
package extract

import (
	"errors"
	"fmt"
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
