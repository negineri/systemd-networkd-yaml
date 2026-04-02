// Copyright 2026 negineri
// SPDX-License-Identifier: MIT

package cmd

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/sergi/go-diff/diffmatchpatch"
	"github.com/spf13/cobra"

	"github.com/negineri/systemd-networkd-yaml/internal/config"
	"github.com/negineri/systemd-networkd-yaml/internal/generator"
	"github.com/negineri/systemd-networkd-yaml/internal/network"
)

var diffCmd = &cobra.Command{
	Use:   "diff [YAMLファイル]",
	Short: "/etc/systemd/network/ との差分表示",
	Args:  cobra.ExactArgs(1),
	RunE:  runDiff,
}

func init() {
	rootCmd.AddCommand(diffCmd)
}

func runDiff(cmd *cobra.Command, args []string) error {
	dir, _ := cmd.Flags().GetString("dir")

	cfg, err := config.ParseFile(args[0])
	if err != nil {
		return err
	}

	generated := generator.Generate(cfg)
	existing, err := network.ReadDir(dir)
	if err != nil {
		return err
	}

	names := make(map[string]struct{})
	for name := range generated {
		names[name] = struct{}{}
	}
	for name := range existing {
		names[name] = struct{}{}
	}

	sorted := make([]string, 0, len(names))
	for name := range names {
		sorted = append(sorted, name)
	}
	sort.Strings(sorted)

	dmp := diffmatchpatch.New()
	hasDiff := false

	for _, name := range sorted {
		gen := generated[name]
		exist := existing[name]
		if gen == exist {
			continue
		}
		hasDiff = true

		wrapA, wrapB, lineArray := dmp.DiffLinesToChars(exist, gen)
		diffs := dmp.DiffMain(wrapA, wrapB, false)
		diffs = dmp.DiffCharsToLines(diffs, lineArray)

		fmt.Printf("--- %s/%s\n", dir, name)
		fmt.Printf("+++ (generated) %s\n", name)
		for _, d := range diffs {
			switch d.Type {
			case diffmatchpatch.DiffEqual:
				fmt.Print(prefixLines(" ", d.Text))
			case diffmatchpatch.DiffDelete:
				fmt.Print(prefixLines("-", d.Text))
			case diffmatchpatch.DiffInsert:
				fmt.Print(prefixLines("+", d.Text))
			}
		}
	}

	if hasDiff {
		os.Exit(1)
	}
	return nil
}

// prefixLines は複数行テキストの各行にprefixを付与する。
func prefixLines(prefix, text string) string {
	var sb strings.Builder
	for _, line := range strings.SplitAfter(text, "\n") {
		if line == "" {
			continue
		}
		sb.WriteString(prefix)
		sb.WriteString(line)
		if line[len(line)-1] != '\n' {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}
