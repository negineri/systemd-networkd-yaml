// Copyright 2026 negineri
// SPDX-License-Identifier: MIT

package generator

import (
	"fmt"
	"strings"

	"github.com/negineri/systemd-networkd-yaml/internal/config"
)

// Generate はNetworkConfigをファイル名→内容のマップに変換する。
func Generate(cfg *config.NetworkConfig) map[string]string {
	result := make(map[string]string, len(cfg.Files))
	for _, file := range cfg.Files {
		result[file.Name] = GenerateFile(file)
	}
	return result
}

// GenerateFile は1つのNetworkFileをINI形式の文字列に変換する。
func GenerateFile(file config.NetworkFile) string {
	var sb strings.Builder
	for i, section := range file.Sections {
		if i > 0 {
			sb.WriteString("\n")
		}
		fmt.Fprintf(&sb, "[%s]\n", section.Name)
		for _, entry := range section.Entries {
			for _, value := range entry.Values {
				fmt.Fprintf(&sb, "%s=%s\n", entry.Key, value)
			}
		}
	}
	return sb.String()
}
