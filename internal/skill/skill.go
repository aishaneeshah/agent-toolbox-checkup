// Package skill models a Claude Code Agent Skill (a SKILL.md file with YAML
// frontmatter) and parses it from disk.
package skill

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
