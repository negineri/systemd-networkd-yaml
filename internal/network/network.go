// Copyright 2026 negineri
// SPDX-License-Identifier: MIT

package network

import (
	"fmt"
	"os"
	"path/filepath"
)

const DefaultDir = "/etc/systemd/network"

// ReadDir はディレクトリ内のファイルをファイル名→内容のマップとして読み込む。
// ディレクトリが存在しない場合は空のマップを返す。
func ReadDir(dir string) (map[string]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, fmt.Errorf("reading directory %s: %w", dir, err)
	}

	result := make(map[string]string)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("reading file %s: %w", path, err)
		}
		result[entry.Name()] = string(data)
	}
	return result, nil
}

// WriteFiles はファイル名→内容のマップをディレクトリに書き込む。
func WriteFiles(dir string, files map[string]string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating directory %s: %w", dir, err)
	}
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return fmt.Errorf("writing file %s: %w", path, err)
		}
	}
	return nil
}

// ClearDir はディレクトリ内のファイルをすべて削除する。
// ディレクトリが存在しない場合は何もしない。
func ClearDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("reading directory %s: %w", dir, err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		if err := os.Remove(path); err != nil {
			return fmt.Errorf("removing file %s: %w", path, err)
		}
	}
	return nil
}
