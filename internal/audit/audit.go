// Package audit ties discovery, lint, similarity, and volume together into
// a single Report.
package audit

import (
	"github.com/aishaneeshah/skill-auditor/internal/discover"
	"github.com/aishaneeshah/skill-auditor/internal/lint"
	"github.com/aishaneeshah/skill-auditor/internal/report"
	"github.com/aishaneeshah/skill-auditor/internal/similarity"
	"github.com/aishaneeshah/skill-auditor/internal/volume"
)

type Config struct {
	Roots               []discover.Root
	SimilarityThreshold float64
	VolumeThreshold     int
}

// Run discovers skills under cfg.Roots and builds a Report. Returns any
// per-skill parse errors alongside the report — a malformed SKILL.md never
// aborts the scan of the rest.
func Run(cfg Config) (report.Report, []error) {
	skills, parseErrs := discover.DiscoverSkills(cfg.Roots)

	issues := lint.Run(skills)
	pairs := similarity.ScorePairs(skills, similarity.Options{Threshold: cfg.SimilarityThreshold})
	alert := volume.Evaluate(skills, cfg.VolumeThreshold)

	roots := make([]string, len(cfg.Roots))
	for i, r := range cfg.Roots {
		roots[i] = r.Path
	}

	r := report.Build(skills, issues, pairs, alert, roots)
	return r, parseErrs
}
