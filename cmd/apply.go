// Copyright 2026 negineri
// SPDX-License-Identifier: MIT

package cmd

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"

	"github.com/negineri/systemd-networkd-yaml/internal/config"
	"github.com/negineri/systemd-networkd-yaml/internal/generator"
	"github.com/negineri/systemd-networkd-yaml/internal/network"
)

var applyCmd = &cobra.Command{
	Use:   "apply [YAMLファイル]",
	Short: "YAMLファイルを /etc/systemd/network/ へ適用",
	Args:  cobra.ExactArgs(1),
	RunE:  runApply,
}

func init() {
	rootCmd.AddCommand(applyCmd)
	applyCmd.Flags().Bool("sync", false, "適用前に既存ファイルを全て削除する")
}

func runApply(cmd *cobra.Command, args []string) error {
	dir, _ := cmd.Flags().GetString("dir")
	sync, _ := cmd.Flags().GetBool("sync")

	cfg, err := config.ParseFile(args[0])
	if err != nil {
		return err
	}

	generated := generator.Generate(cfg)

	if sync {
		if err := network.ClearDir(dir); err != nil {
			return err
		}
	}

	if err := network.WriteFiles(dir, generated); err != nil {
		return err
	}

	names := make([]string, 0, len(generated))
	for name := range generated {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		fmt.Printf("written: %s/%s\n", dir, name)
	}

	return nil
}
