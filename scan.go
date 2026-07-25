package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/aishaneeshah/agent-toolbox-checkup/internal/checkup"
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

	roots := []checkup.Root{
		checkup.ProjectRoot(projectDir),
		checkup.UserRoot(homeDir),
	}
	roots = append(roots, checkup.ExtraRoots(opts.paths)...)
	roots = append(roots, checkup.ExtraRoots(extraArgs)...)

	var sessionSkills *checkup.SessionSkills
	if opts.sessionSkills {
		sessionSkills = fetchSessionSkills()
	}

	r, parseErrs := checkup.Run(checkup.Config{Roots: roots, SessionSkills: sessionSkills})
	for _, e := range parseErrs {
		fmt.Fprintln(os.Stderr, "warning:", e)
	}

	if opts.jsonOutput {
		if err := checkup.WriteJSON(out, r); err != nil {
			return fmt.Errorf("writing report: %w", err)
		}
		return nil
	}
	if err := checkup.WriteTable(out, r); err != nil {
		return fmt.Errorf("writing report: %w", err)
	}
	return nil
}

// fetchSessionSkills runs the headless grounding probe. The list is an
// optional extra data point, so a probe failure (no claude on PATH, a
// timeout) degrades to an unavailable-with-reason result and a stderr warning
// rather than failing the scan.
func fetchSessionSkills() *checkup.SessionSkills {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	names, err := checkup.Fetch(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "warning: --session-skills:", err)
		return &checkup.SessionSkills{Available: false, Error: err.Error()}
	}
	return &checkup.SessionSkills{
		Available: true,
		Names:     names,
		Source:    "claude-code-headless-init",
	}
}
