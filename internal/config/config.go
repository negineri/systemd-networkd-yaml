// Copyright 2026 negineri
// SPDX-License-Identifier: MIT

package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v3"
)

// NetworkConfig はYAMLファイル全体を表す。
type NetworkConfig struct {
	Files []NetworkFile
}

// NetworkFile は1つのsystemd-networkd設定ファイルを表す。
type NetworkFile struct {
	Name     string
	Sections []NetworkSection
}

// NetworkSection は設定ファイルの1セクション（例: [NetDev]）を表す。
type NetworkSection struct {
	Name    string
	Entries []NetworkEntry
}

// NetworkEntry はキーと1つ以上の値のペアを表す。
type NetworkEntry struct {
	Key    string
	Values []string
}

// ParseFile はファイルパスからYAMLを読み込む。
func ParseFile(path string) (*NetworkConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading file %s: %w", path, err)
	}
	return Parse(data)
}

// Parse はYAMLバイト列をNetworkConfigに変換する。
func Parse(data []byte) (*NetworkConfig, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("parsing YAML: %w", err)
	}
	if root.Kind == 0 || len(root.Content) == 0 {
		return &NetworkConfig{}, nil
	}
	if root.Kind != yaml.DocumentNode {
		return nil, fmt.Errorf("expected document node, got %v", root.Kind)
	}
	mapping := root.Content[0]
	if mapping.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("expected mapping at root, got %v", mapping.Kind)
	}

	cfg := &NetworkConfig{}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		fileNameNode := mapping.Content[i]
		sectionsNode := mapping.Content[i+1]

		file := NetworkFile{Name: fileNameNode.Value}

		if sectionsNode.Kind != yaml.MappingNode {
			return nil, fmt.Errorf("file %q: expected mapping for sections", fileNameNode.Value)
		}

		for j := 0; j+1 < len(sectionsNode.Content); j += 2 {
			sectionNameNode := sectionsNode.Content[j]
			entriesNode := sectionsNode.Content[j+1]

			section := NetworkSection{Name: sectionNameNode.Value}

			if entriesNode.Kind != yaml.MappingNode {
				return nil, fmt.Errorf("section %q: expected mapping for entries", sectionNameNode.Value)
			}

			for k := 0; k+1 < len(entriesNode.Content); k += 2 {
				keyNode := entriesNode.Content[k]
				valueNode := entriesNode.Content[k+1]

				entry := NetworkEntry{Key: keyNode.Value}

				switch valueNode.Kind {
				case yaml.ScalarNode:
					entry.Values = []string{valueNode.Value}
				case yaml.SequenceNode:
					for _, item := range valueNode.Content {
						if item.Kind != yaml.ScalarNode {
							return nil, fmt.Errorf("key %q: sequence item must be scalar", keyNode.Value)
						}
						entry.Values = append(entry.Values, item.Value)
					}
				default:
					return nil, fmt.Errorf("key %q: unexpected value type", keyNode.Value)
				}

				section.Entries = append(section.Entries, entry)
			}

			file.Sections = append(file.Sections, section)
		}

		cfg.Files = append(cfg.Files, file)
	}

	return cfg, nil
}
