// Package audit ties discovery, lint, and volume together into a single
// Report.
package audit

import (
	"github.com/aishaneeshah/agent-toolbox-checkup/internal/discover"
	"github.com/aishaneeshah/agent-toolbox-checkup/internal/lint"
	"github.com/aishaneeshah/agent-toolbox-checkup/internal/report"
	"github.com/aishaneeshah/agent-toolbox-checkup/internal/volume"
)

type Config struct {
	Roots           []discover.Root
	VolumeThreshold int
}

// Run discovers skills under cfg.Roots and builds a Report. Returns any
// per-skill parse errors alongside the report — a malformed SKILL.md never
// aborts the scan of the rest.
func Run(cfg Config) (report.Report, []error) {
	skills, parseErrs := discover.DiscoverSkills(cfg.Roots)

	issues := lint.Run(skills)
	alert := volume.Evaluate(skills, cfg.VolumeThreshold)

	roots := make([]string, len(cfg.Roots))
	for i, r := range cfg.Roots {
		roots[i] = r.Path
	}

	r := report.Build(skills, issues, alert, roots)
	return r, parseErrs
}
