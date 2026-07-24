// Package report assembles scan results into a stable, JSON-serializable
// shape and renders it as either a human-readable table or JSON.
package report

import (
	"time"

	"github.com/aishaneeshah/agent-toolbox-checkup/internal/skill"
)

// SchemaVersion is the JSON contract version. Bump on any breaking field
// change — the plugin layer's slash command depends on this shape.
const SchemaVersion = 2

type Report struct {
	SchemaVersion int         `json:"schema_version"`
	GeneratedAt   time.Time   `json:"generated_at"`
	RootsScanned  []string    `json:"roots_scanned"`
	Skills        []SkillJSON `json:"skills"`
	Summary       Summary     `json:"summary"`
}

type SkillJSON struct {
	Name                   string   `json:"name"`
	Description            string   `json:"description"`
	Path                   string   `json:"path"`
	Source                 string   `json:"source"`
	Version                string   `json:"version,omitempty"`
	UserInvocable          bool     `json:"user_invocable"`
	DisableModelInvocation bool     `json:"disable_model_invocation"`
	ModelInvocable         bool     `json:"model_invocable"`
	AllowedTools           []string `json:"allowed_tools,omitempty"`
}

type Summary struct {
	TotalSkills          int `json:"total_skills"`
	ModelInvocableSkills int `json:"model_invocable_skills"`
	ExplicitOnlySkills   int `json:"explicit_only_skills"`
}

// Build assembles a Report — a mechanical inventory of the discovered skills.
// It deliberately makes no judgments: whether any skills overlap enough to
// compete for the same request (routing entropy) is decided in the plugin
// layer, where an agent reads the full Skills list in one pass and reasons
// about intent, not through anything computed here.
func Build(skills []*skill.Skill, roots []string) Report {
	skillsJSON := make([]SkillJSON, len(skills))
	for i, s := range skills {
		skillsJSON[i] = SkillJSON{
			Name:                   s.Name,
			Description:            s.Description,
			Path:                   s.Path,
			Source:                 string(s.Source),
			Version:                s.Version,
			UserInvocable:          s.UserInvocable,
			DisableModelInvocation: s.DisableModelInvocation,
			ModelInvocable:         s.ModelInvocable(),
			AllowedTools:           s.AllowedTools,
		}
	}

	modelInvocable := len(skill.ModelInvocablePool(skills))

	return Report{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   time.Now().UTC(),
		RootsScanned:  roots,
		Skills:        skillsJSON,
		Summary: Summary{
			TotalSkills:          len(skills),
			ModelInvocableSkills: modelInvocable,
			ExplicitOnlySkills:   len(skills) - modelInvocable,
		},
	}
}
