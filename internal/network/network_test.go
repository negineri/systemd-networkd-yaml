// Copyright 2026 negineri
// SPDX-License-Identifier: MIT

package network_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/negineri/systemd-networkd-yaml/internal/network"
)

func TestWriteAndReadFiles(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"10-br0.netdev":   "[NetDev]\nName=br0\n",
		"10-br0.network":  "[Match]\nName=br0\n",
	}

	if err := network.WriteFiles(dir, files); err != nil {
		t.Fatalf("WriteFiles: %v", err)
	}

	got, err := network.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("expected 2 files, got %d", len(got))
	}
	for name, content := range files {
		if got[name] != content {
			t.Errorf("file %s: got %q, want %q", name, got[name], content)
		}
	}
}

func TestReadDir_nonExistent(t *testing.T) {
	got, err := network.ReadDir("/nonexistent/path/xyz")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty map, got %v", got)
	}
}

func TestClearDir(t *testing.T) {
	dir := t.TempDir()

	// Write some files
	for _, name := range []string{"a.network", "b.netdev"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("content"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	if err := network.ClearDir(dir); err != nil {
		t.Fatalf("ClearDir: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("expected empty dir, got %d entries", len(entries))
	}
}

func TestClearDir_nonExistent(t *testing.T) {
	if err := network.ClearDir("/nonexistent/path/xyz"); err != nil {
		t.Errorf("unexpected error for non-existent dir: %v", err)
	}
}

func TestReadDir_skipsSubdirs(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "subdir"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.network"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	got, err := network.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(got) != 1 {
		t.Errorf("expected 1 file, got %d", len(got))
	}
}
