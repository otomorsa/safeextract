package extract

import (
	"archive/tar"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func buildTar(t *testing.T, entries []tar.Header, bodies map[string]string) *bytes.Reader {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, entry := range entries {
		hdr := entry
		if body, ok := bodies[hdr.Name]; ok {
			hdr.Size = int64(len(body))
		}
		if err := tw.WriteHeader(&hdr); err != nil {
			t.Fatalf("header %q: %v", hdr.Name, err)
		}
		if body, ok := bodies[hdr.Name]; ok {
			if _, err := tw.Write([]byte(body)); err != nil {
				t.Fatalf("body %q: %v", hdr.Name, err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("close archive: %v", err)
	}
	return bytes.NewReader(buf.Bytes())
}

func TestSafeJoin(t *testing.T) {
	root := t.TempDir()
	cases := []struct {
		name    string
		wantErr bool
	}{
		{name: "bin/tool"},
		{name: "conf/../conf/app.conf"},
		{name: "/etc/passwd", wantErr: true},
		{name: "../escape.txt", wantErr: true},
		{name: "a/../../b", wantErr: true},
		{name: "", wantErr: true},
	}
	for _, tc := range cases {
		got, err := SafeJoin(root, tc.name)
		if tc.wantErr {
			if !errors.Is(err, ErrUnsafePath) {
				t.Fatalf("SafeJoin(%q) error = %v, want ErrUnsafePath", tc.name, err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("SafeJoin(%q) error = %v", tc.name, err)
		}
		if rel, err := filepath.Rel(root, got); err != nil || rel == ".." {
			t.Fatalf("SafeJoin(%q) = %q, outside root", tc.name, got)
		}
	}
}

func TestExtractWritesFiles(t *testing.T) {
	dir := t.TempDir()
	archive := buildTar(t, []tar.Header{
		{Name: "conf/", Typeflag: tar.TypeDir, Mode: 0o755},
		{Name: "conf/app.conf", Typeflag: tar.TypeReg, Mode: 0o644},
	}, map[string]string{"conf/app.conf": "port = 8080\n"})

	res, err := Extract(archive, Options{Dir: dir})
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if res.Files != 1 || res.Directories != 1 {
		t.Fatalf("counts = %+v", res)
	}
	body, err := os.ReadFile(filepath.Join(dir, "conf", "app.conf"))
	if err != nil {
		t.Fatalf("read extracted file: %v", err)
	}
	if string(body) != "port = 8080\n" {
		t.Fatalf("content = %q", body)
	}
}

func TestExtractRejectsTraversal(t *testing.T) {
	dir := t.TempDir()
	archive := buildTar(t, []tar.Header{
		{Name: "../escape.txt", Typeflag: tar.TypeReg, Mode: 0o644},
	}, map[string]string{"../escape.txt": "nope"})

	if _, err := Extract(archive, Options{Dir: dir}); !errors.Is(err, ErrUnsafePath) {
		t.Fatalf("error = %v, want ErrUnsafePath", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "..", "escape.txt")); err == nil {
		t.Fatal("traversal file was written")
	}
}

func TestExtractDryRun(t *testing.T) {
	dir := t.TempDir()
	archive := buildTar(t, []tar.Header{
		{Name: "bin/tool", Typeflag: tar.TypeReg, Mode: 0o755},
	}, map[string]string{"bin/tool": "#!/bin/sh\n"})

	res, err := Extract(archive, Options{Dir: dir, DryRun: true})
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if res.Files != 1 || res.Bytes == 0 {
		t.Fatalf("counts = %+v", res)
	}
	if _, err := os.Stat(filepath.Join(dir, "bin")); !os.IsNotExist(err) {
		t.Fatalf("dry run created %q", filepath.Join(dir, "bin"))
	}
}

func TestExtractSkipsLinks(t *testing.T) {
	archive := buildTar(t, []tar.Header{
		{Name: "link", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd"},
	}, nil)

	res, err := Extract(archive, Options{Dir: t.TempDir()})
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if len(res.Skipped) != 1 || res.Skipped[0] != "link" {
		t.Fatalf("skipped = %v", res.Skipped)
	}
}

func TestExtractSizeLimit(t *testing.T) {
	archive := buildTar(t, []tar.Header{
		{Name: "big.bin", Typeflag: tar.TypeReg, Mode: 0o644},
	}, map[string]string{"big.bin": "0123456789"})

	if _, err := Extract(archive, Options{Dir: t.TempDir(), MaxBytes: 4}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("error = %v, want ErrTooLarge", err)
	}
}
