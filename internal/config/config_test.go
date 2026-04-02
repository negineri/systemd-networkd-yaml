// Copyright 2026 negineri
// SPDX-License-Identifier: MIT

package config_test

import (
	"testing"

	"github.com/negineri/systemd-networkd-yaml/internal/config"
)

func TestParse_basic(t *testing.T) {
	input := []byte(`
10-br0.netdev:
  NetDev:
    Name: br0
    Kind: bridge
`)
	cfg, err := config.Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.Files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(cfg.Files))
	}
	f := cfg.Files[0]
	if f.Name != "10-br0.netdev" {
		t.Errorf("expected name 10-br0.netdev, got %s", f.Name)
	}
	if len(f.Sections) != 1 {
		t.Fatalf("expected 1 section, got %d", len(f.Sections))
	}
	s := f.Sections[0]
	if s.Name != "NetDev" {
		t.Errorf("expected section NetDev, got %s", s.Name)
	}
	if len(s.Entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(s.Entries))
	}
	if s.Entries[0].Key != "Name" || len(s.Entries[0].Values) != 1 || s.Entries[0].Values[0] != "br0" {
		t.Errorf("unexpected entry[0]: %+v", s.Entries[0])
	}
	if s.Entries[1].Key != "Kind" || len(s.Entries[1].Values) != 1 || s.Entries[1].Values[0] != "bridge" {
		t.Errorf("unexpected entry[1]: %+v", s.Entries[1])
	}
}

func TestParse_listValue(t *testing.T) {
	input := []byte(`
10-br0.network:
  Network:
    Address:
      - 192.168.1.1/24
      - 192.168.1.2/24
`)
	cfg, err := config.Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	entry := cfg.Files[0].Sections[0].Entries[0]
	if entry.Key != "Address" {
		t.Errorf("expected key Address, got %s", entry.Key)
	}
	if len(entry.Values) != 2 {
		t.Fatalf("expected 2 values, got %d", len(entry.Values))
	}
	if entry.Values[0] != "192.168.1.1/24" || entry.Values[1] != "192.168.1.2/24" {
		t.Errorf("unexpected values: %v", entry.Values)
	}
}

func TestParse_multipleFiles(t *testing.T) {
	input := []byte(`
10-br0.netdev:
  NetDev:
    Name: br0
    Kind: bridge
10-br0.network:
  Match:
    Name: br0
  Network:
    Address:
      - 192.168.1.1/24
20-eth0.network:
  Match:
    Name: eth0
  Network:
    Bridge: br0
`)
	cfg, err := config.Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.Files) != 3 {
		t.Fatalf("expected 3 files, got %d", len(cfg.Files))
	}
	// order must be preserved
	if cfg.Files[0].Name != "10-br0.netdev" {
		t.Errorf("unexpected file[0]: %s", cfg.Files[0].Name)
	}
	if cfg.Files[1].Name != "10-br0.network" {
		t.Errorf("unexpected file[1]: %s", cfg.Files[1].Name)
	}
	if cfg.Files[2].Name != "20-eth0.network" {
		t.Errorf("unexpected file[2]: %s", cfg.Files[2].Name)
	}
	// 10-br0.network has 2 sections
	if len(cfg.Files[1].Sections) != 2 {
		t.Fatalf("expected 2 sections in 10-br0.network, got %d", len(cfg.Files[1].Sections))
	}
}

func TestParse_empty(t *testing.T) {
	cfg, err := config.Parse([]byte(""))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.Files) != 0 {
		t.Errorf("expected 0 files, got %d", len(cfg.Files))
	}
}
