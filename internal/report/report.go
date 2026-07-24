// Package report assembles scan results into a stable, JSON-serializable
// shape and renders it as either a human-readable table or JSON.
package report

import (
	"time"

	"github.com/aishaneeshah/agent-toolbox-checkup/internal/skill"
)

// SchemaVersion is the JSON contract version. Bump on any change to the JSON
// shape a consumer might depend on (added, removed, or renamed fields) — the
// plugin layer's slash command reads this output.
const SchemaVersion = 3

type Report struct {
	SchemaVersion int            `json:"schema_version"`
	GeneratedAt   time.Time      `json:"generated_at"`
	RootsScanned  []string       `json:"roots_scanned"`
	Skills        []SkillJSON    `json:"skills"`
	SessionSkills *SessionSkills `json:"session_skills,omitempty"`
	Summary       Summary        `json:"summary"`
}

// SessionSkills is the grounding list: the skills loaded in a live Claude Code
// session — built-ins included — fetched via a headless probe. It is present
// only when --session-skills is requested.
//
// It is names only: it says WHICH skills compete for routing this session, not
// what each one does. A name appearing here without a matching on-disk skill
// (e.g. a built-in) means the agent must supply that skill's behavior from its
// own knowledge — the absence of a description here is not evidence of no
// routing overlap.
type SessionSkills struct {
	Available bool     `json:"available"`
	Names     []string `json:"names,omitempty"`
	Source    string   `json:"source,omitempty"`
	Error     string   `json:"error,omitempty"`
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
func Build(skills []*skill.Skill, roots []string, sessionSkills *SessionSkills) Report {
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
		SessionSkills: sessionSkills,
		Summary: Summary{
			TotalSkills:          len(skills),
			ModelInvocableSkills: modelInvocable,
			ExplicitOnlySkills:   len(skills) - modelInvocable,
		},
	}
}
