// Copyright 2026 negineri
// SPDX-License-Identifier: MIT

package generator_test

import (
	"testing"

	"github.com/negineri/systemd-networkd-yaml/internal/config"
	"github.com/negineri/systemd-networkd-yaml/internal/generator"
)

func TestGenerateFile_basic(t *testing.T) {
	file := config.NetworkFile{
		Name: "10-br0.netdev",
		Sections: []config.NetworkSection{
			{
				Name: "NetDev",
				Entries: []config.NetworkEntry{
					{Key: "Name", Values: []string{"br0"}},
					{Key: "Kind", Values: []string{"bridge"}},
				},
			},
		},
	}
	got := generator.GenerateFile(file)
	want := "[NetDev]\nName=br0\nKind=bridge\n"
	if got != want {
		t.Errorf("got:\n%q\nwant:\n%q", got, want)
	}
}

func TestGenerateFile_listValue(t *testing.T) {
	file := config.NetworkFile{
		Name: "10-br0.network",
		Sections: []config.NetworkSection{
			{
				Name: "Network",
				Entries: []config.NetworkEntry{
					{Key: "Address", Values: []string{"192.168.1.1/24", "192.168.1.2/24"}},
				},
			},
		},
	}
	got := generator.GenerateFile(file)
	want := "[Network]\nAddress=192.168.1.1/24\nAddress=192.168.1.2/24\n"
	if got != want {
		t.Errorf("got:\n%q\nwant:\n%q", got, want)
	}
}

func TestGenerateFile_multipleSections(t *testing.T) {
	file := config.NetworkFile{
		Name: "10-br0.network",
		Sections: []config.NetworkSection{
			{
				Name: "Match",
				Entries: []config.NetworkEntry{
					{Key: "Name", Values: []string{"br0"}},
				},
			},
			{
				Name: "Network",
				Entries: []config.NetworkEntry{
					{Key: "Address", Values: []string{"192.168.1.1/24"}},
				},
			},
		},
	}
	got := generator.GenerateFile(file)
	want := "[Match]\nName=br0\n\n[Network]\nAddress=192.168.1.1/24\n"
	if got != want {
		t.Errorf("got:\n%q\nwant:\n%q", got, want)
	}
}

func TestGenerate(t *testing.T) {
	cfg := &config.NetworkConfig{
		Files: []config.NetworkFile{
			{
				Name: "10-br0.netdev",
				Sections: []config.NetworkSection{
					{Name: "NetDev", Entries: []config.NetworkEntry{
						{Key: "Name", Values: []string{"br0"}},
					}},
				},
			},
			{
				Name: "10-br0.network",
				Sections: []config.NetworkSection{
					{Name: "Match", Entries: []config.NetworkEntry{
						{Key: "Name", Values: []string{"br0"}},
					}},
				},
			},
		},
	}
	result := generator.Generate(cfg)
	if len(result) != 2 {
		t.Fatalf("expected 2 files, got %d", len(result))
	}
	if _, ok := result["10-br0.netdev"]; !ok {
		t.Error("missing 10-br0.netdev")
	}
	if _, ok := result["10-br0.network"]; !ok {
		t.Error("missing 10-br0.network")
	}
}
