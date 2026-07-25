package checkup

import (
	"path/filepath"
)

// Root is a directory to search for skills, tagged with where it came from.
type Root struct {
	Path   string
	Source Source
}

// ProjectRoot is the project-level skills directory: <cwd>/.claude/skills.
func ProjectRoot(cwd string) Root {
	return Root{Path: filepath.Join(cwd, ".claude", "skills"), Source: SourceProject}
}

// UserRoot is the user-level skills directory: <home>/.claude/skills.
func UserRoot(homeDir string) Root {
	return Root{Path: filepath.Join(homeDir, ".claude", "skills"), Source: SourceUser}
}

// ExtraRoots turns caller-supplied paths (e.g. --path flags) into Roots.
func ExtraRoots(paths []string) []Root {
	roots := make([]Root, 0, len(paths))
	for _, p := range paths {
		roots = append(roots, Root{Path: p, Source: SourceExtra})
	}
	return roots
}
