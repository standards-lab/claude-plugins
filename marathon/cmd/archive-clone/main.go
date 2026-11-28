package main

import (
	"os"

	"github.com/standards-lab/claude-plugins/marathon/internal/archive"
	"github.com/standards-lab/claude-plugins/marathon/internal/version"
)

func main() {
	if version.Report("archive-clone", os.Args[1:], os.Stdout) {
		return
	}
	os.Exit(archive.Run(os.Args[1:], os.Stdout, os.Stderr))
}
