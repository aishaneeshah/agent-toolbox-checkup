// Package audit ties discovery and reporting together into a single Report.
package audit

import (
	"github.com/aishaneeshah/agent-toolbox-checkup/internal/discover"
	"github.com/aishaneeshah/agent-toolbox-checkup/internal/report"
)

type Config struct {
	Roots []discover.Root
	// SessionSkills, when non-nil, is the grounding list fetched by the CLI
	// (built-ins included) and is threaded straight into the report.
	SessionSkills *report.SessionSkills
}

// Run discovers skills under cfg.Roots and builds a Report. Returns any
// per-skill parse errors alongside the report — a malformed SKILL.md never
// aborts the scan of the rest.
func Run(cfg Config) (report.Report, []error) {
	skills, parseErrs := discover.DiscoverSkills(cfg.Roots)

	roots := make([]string, len(cfg.Roots))
	for i, r := range cfg.Roots {
		roots[i] = r.Path
	}

	return report.Build(skills, roots, cfg.SessionSkills), parseErrs
}
