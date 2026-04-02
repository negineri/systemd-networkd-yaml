// Copyright 2026 negineri
// SPDX-License-Identifier: MIT

package cmd

import (
	"fmt"
	"os"

	"github.com/negineri/systemd-networkd-yaml/internal/network"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "networkctl-yaml",
	Short: "systemd-networkd 設定ファイルを YAML から生成するツール",
	Long: `systemd-networkd の設定ファイル群を単一の YAML ファイルから生成します。

使い方:
  networkctl-yaml diff network.yaml    # /etc/systemd/network/ との差分表示
  networkctl-yaml apply network.yaml   # YAML を適用
  networkctl-yaml apply --sync network.yaml  # 既存ファイルを削除してから適用`,
}

// Execute はルートコマンドを実行する。
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().String("dir", network.DefaultDir, "対象ディレクトリ")
}

// SetVersion はバージョン情報を rootCmd に設定する。main から呼ぶ。
func SetVersion(version, commit, date string) {
	rootCmd.Version = fmt.Sprintf("%s (commit: %s, built: %s)", version, commit, date)
}
