package main

import (
	"archive/tar"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeBundle(t *testing.T, dir string, names []string) string {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, name := range names {
		body := []byte("payload for " + name)
		hdr := &tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("header %q: %v", name, err)
		}
		if _, err := tw.Write(body); err != nil {
			t.Fatalf("body %q: %v", name, err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("close archive: %v", err)
	}
	path := filepath.Join(dir, "bundle.tar")
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatalf("write bundle: %v", err)
	}
	return path
}

func TestRunReportsCounts(t *testing.T) {
	work := t.TempDir()
	bundle := writeBundle(t, work, []string{"bin/tool", "conf/app.conf"})
	out := filepath.Join(work, "out")

	var stdout strings.Builder
	if err := run([]string{bundle, "--dir", out}, &stdout); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(stdout.String(), "wrote 2 files") {
		t.Fatalf("output = %q", stdout.String())
	}
	if _, err := os.Stat(filepath.Join(out, "conf", "app.conf")); err != nil {
		t.Fatalf("missing extracted file: %v", err)
	}
}

func TestRunRejectsTraversal(t *testing.T) {
	work := t.TempDir()
	bundle := writeBundle(t, work, []string{"../escape.txt"})

	var stdout strings.Builder
	err := run([]string{bundle, "--dir", filepath.Join(work, "out")}, &stdout)
	if err == nil || !strings.Contains(err.Error(), "unsafe path") {
		t.Fatalf("error = %v, want unsafe path", err)
	}
}

func TestRunNeedsArchive(t *testing.T) {
	var stdout strings.Builder
	if err := run(nil, &stdout); err == nil {
		t.Fatal("expected an error when no archive is given")
	}
}
