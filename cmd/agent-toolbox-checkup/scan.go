package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/aishaneeshah/agent-toolbox-checkup/internal/audit"
	"github.com/aishaneeshah/agent-toolbox-checkup/internal/discover"
	"github.com/aishaneeshah/agent-toolbox-checkup/internal/report"
	"github.com/aishaneeshah/agent-toolbox-checkup/internal/session"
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

	var sessionSkills *report.SessionSkills
	if opts.sessionSkills {
		sessionSkills = fetchSessionSkills()
	}

	r, parseErrs := audit.Run(audit.Config{Roots: roots, SessionSkills: sessionSkills})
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

// fetchSessionSkills runs the headless grounding probe. The list is an
// optional extra data point, so a probe failure (no claude on PATH, a
// timeout) degrades to an unavailable-with-reason result and a stderr warning
// rather than failing the scan.
func fetchSessionSkills() *report.SessionSkills {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	names, err := session.Fetch(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "warning: --session-skills:", err)
		return &report.SessionSkills{Available: false, Error: err.Error()}
	}
	return &report.SessionSkills{
		Available: true,
		Names:     names,
		Source:    "claude-code-headless-init",
	}
}
