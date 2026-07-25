// Package checkup is the deterministic engine behind the audit skill: it
// discovers Claude Code Agent Skills on disk, parses and inventories them, and
// grounds the inventory against the live session's full skill list. Deciding
// which skills overlap is the agent's job, not this package's.
package checkup

// Source identifies where a Skill was discovered from.
type Source string

const (
	SourceProject Source = "project"
	SourceUser    Source = "user"
	SourceExtra   Source = "extra"
)

// Skill is a parsed SKILL.md: YAML frontmatter plus the markdown body.
type Skill struct {
	Name                   string
	Description            string
	Version                string
	License                string
	UserInvocable          bool
	AllowedTools           []string
	DisableModelInvocation bool
	Extra                  map[string]any
	Body                   string

	Path   string
	Dir    string
	Source Source
}

// ModelInvocable reports whether this skill can be auto-triggered by the
// model, as opposed to only being reachable via an explicit command.
func (s *Skill) ModelInvocable() bool {
	return !s.DisableModelInvocation
}

// ModelInvocablePool returns the subset of skills that can actually be
// auto-triggered by the model: DisableModelInvocation == false, and a
// non-empty Description (an empty description gives the model nothing to
// route against, so it can never really be invoked regardless of the flag).
// Every consumer that needs "the set of skills competing for routing" should
// use this, so they can't drift on what "in the pool" means.
func ModelInvocablePool(skills []*Skill) []*Skill {
	pool := make([]*Skill, 0, len(skills))
	for _, s := range skills {
		if s.ModelInvocable() && s.Description != "" {
			pool = append(pool, s)
		}
	}
	return pool
}
