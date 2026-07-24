package main

import (
	"fmt"
	"io"
	"os"

	"github.com/aishaneeshah/agent-toolbox-checkup/internal/audit"
	"github.com/aishaneeshah/agent-toolbox-checkup/internal/discover"
	"github.com/aishaneeshah/agent-toolbox-checkup/internal/report"
)

func runScan(opts *options, extraArgs []string, out io.Writer) error {
	projectDir := opts.projectDir
	if projectDir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("resolving current directory: %w", err)
		}
		projectDir = wd
	}

	homeDir := opts.homeDir
	if homeDir == "" {
		hd, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("resolving home directory: %w", err)
		}
		homeDir = hd
	}

	roots := []discover.Root{
		discover.ProjectRoot(projectDir),
		discover.UserRoot(homeDir),
	}
	roots = append(roots, discover.ExtraRoots(opts.paths)...)
	roots = append(roots, discover.ExtraRoots(extraArgs)...)

	r, parseErrs := audit.Run(audit.Config{Roots: roots})
	for _, e := range parseErrs {
		fmt.Fprintln(os.Stderr, "warning:", e)
	}

	if opts.jsonOutput {
		if err := report.WriteJSON(out, r); err != nil {
			return fmt.Errorf("writing report: %w", err)
		}
		return nil
	}
	if err := report.WriteTable(out, r); err != nil {
		return fmt.Errorf("writing report: %w", err)
	}
	return nil
}
