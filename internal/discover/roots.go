// Package discover locates SKILL.md files on disk under a fixed set of
// roots (project, user, and caller-supplied extra paths) and parses them.
package discover

import (
	"path/filepath"

	"github.com/aishaneeshah/agent-toolbox-checkup/internal/skill"
)

// Root is a directory to search for skills, tagged with where it came from.
type Root struct {
	Path   string
	Source skill.Source
}

// ProjectRoot is the project-level skills directory: <cwd>/.claude/skills.
func ProjectRoot(cwd string) Root {
	return Root{Path: filepath.Join(cwd, ".claude", "skills"), Source: skill.SourceProject}
}

// UserRoot is the user-level skills directory: <home>/.claude/skills.
func UserRoot(homeDir string) Root {
	return Root{Path: filepath.Join(homeDir, ".claude", "skills"), Source: skill.SourceUser}
}

// ExtraRoots turns caller-supplied paths (e.g. --path flags) into Roots.
func ExtraRoots(paths []string) []Root {
	roots := make([]Root, 0, len(paths))
	for _, p := range paths {
		roots = append(roots, Root{Path: p, Source: skill.SourceExtra})
	}
	return roots
}
