// Copyright 2026 negineri
// SPDX-License-Identifier: MIT

package main

import "github.com/negineri/systemd-networkd-yaml/cmd"

// ldflags で注入されるバージョン情報。
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	cmd.SetVersion(version, commit, date)
	cmd.Execute()
}
