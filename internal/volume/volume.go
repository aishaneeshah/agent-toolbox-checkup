// Package volume evaluates whether the sheer count of concurrently
// model-invocable skills has grown large enough to degrade routing quality
// on its own, independent of any pairwise description overlap.
package volume

import (
	"github.com/aishaneeshah/skill-auditor/internal/similarity"
	"github.com/aishaneeshah/skill-auditor/internal/skill"
)

// DefaultThreshold mirrors the well-known "too many tools" degradation seen
// in function-calling/tool-selection setups: once a model has to
// disambiguate among roughly a dozen-plus concurrently competing
// candidates, routing accuracy measurably drops even absent pairwise
// overlap. This is a conservative, explicitly-a-heuristic default — the
// right number depends on the underlying model and how distinct the skill
// descriptions actually are.
const DefaultThreshold = 15

type Alert struct {
	ModelInvocableCount int
	Threshold           int
	Triggered           bool
	ExplicitOnlyCount   int
	ExplicitOnlySkills  []string
}

// Evaluate counts model-invocable skills against threshold, using the same
// pool definition similarity.ScorePairs uses so the two subsystems can't
// drift on what counts as "in the pool". Every skill not in that pool —
// whether explicitly gated via disable-model-invocation, or unroutable
// because it has no description to match against — is excluded from the
// count and reported separately as explicit-only, since neither ever
// competes for auto-routing. ExplicitOnlyCount + ModelInvocableCount always
// equals len(skills): explicitOnly is derived as the pool's exact
// complement, not recomputed from a separate predicate, so the two counts
// can't drift apart.
func Evaluate(skills []*skill.Skill, threshold int) Alert {
	pool := similarity.ModelInvocablePool(skills)
	inPool := make(map[*skill.Skill]bool, len(pool))
	for _, s := range pool {
		inPool[s] = true
	}

	var explicitOnly []string
	for _, s := range skills {
		if !inPool[s] {
			explicitOnly = append(explicitOnly, s.Name)
		}
	}

	return Alert{
		ModelInvocableCount: len(pool),
		Threshold:           threshold,
		Triggered:           len(pool) > threshold,
		ExplicitOnlyCount:   len(explicitOnly),
		ExplicitOnlySkills:  explicitOnly,
	}
}
