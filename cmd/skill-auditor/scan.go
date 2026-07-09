package main

import (
	"fmt"
	"io"
	"os"

	"github.com/aishaneeshah/skill-auditor/internal/audit"
	"github.com/aishaneeshah/skill-auditor/internal/discover"
	"github.com/aishaneeshah/skill-auditor/internal/report"
)

func runScan(opts *options, extraArgs []string, out io.Writer) error {
	switch opts.failOn {
	case "error", "warning", "never":
	default:
		return fmt.Errorf("invalid --fail-on value %q: must be one of error, warning, never", opts.failOn)
	}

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

	r, parseErrs := audit.Run(audit.Config{
		Roots:               roots,
		SimilarityThreshold: opts.threshold,
		VolumeThreshold:     opts.volumeThreshold,
	})
	for _, e := range parseErrs {
		fmt.Fprintln(os.Stderr, "warning:", e)
	}

	var writeErr error
	if opts.jsonOutput {
		writeErr = report.WriteJSON(out, r)
	} else {
		writeErr = report.WriteTable(out, r)
	}
	if writeErr != nil {
		return fmt.Errorf("writing report: %w", writeErr)
	}

	if shouldFail(r, opts.failOn) {
		return &findingsError{msg: "findings at or above --fail-on level"}
	}
	return nil
}

func shouldFail(r report.Report, failOn string) bool {
	switch failOn {
	case "never":
		return false
	case "warning":
		return r.Summary.ErrorCount > 0 || r.Summary.WarningCount > 0 || r.VolumeAlert.Triggered
	default: // "error"
		return r.Summary.ErrorCount > 0
	}
}
