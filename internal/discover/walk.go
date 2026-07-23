package discover

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/aishaneeshah/agent-toolbox-checkup/internal/skill"
)

// DiscoverSkills walks each root in order and parses every SKILL.md found.
// Roots are processed in the order given, and a skill reachable from more
// than one root (e.g. via a symlink) is only reported once, attributed to
// the first root that reached it — so caller-supplied root order is the
// priority order.
//
// A root that doesn't exist is silently skipped (project/user skill dirs
// commonly don't exist). A SKILL.md that fails to parse is reported via
// parseErrs rather than aborting the whole scan.
func DiscoverSkills(roots []Root) (found []*skill.Skill, parseErrs []error) {
	seen := map[string]bool{}

	for _, root := range roots {
		paths, walkErrs, err := walkForSkillFiles(root.Path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			parseErrs = append(parseErrs, fmt.Errorf("discover: walking %s: %w", root.Path, err))
			continue
		}
		parseErrs = append(parseErrs, walkErrs...)
		for _, p := range paths {
			real, err := filepath.EvalSymlinks(p)
			if err != nil {
				parseErrs = append(parseErrs, fmt.Errorf("discover: resolving %s: %w", p, err))
				continue
			}
			if seen[real] {
				continue
			}
			seen[real] = true

			s, err := skill.ParseFile(p)
			if err != nil {
				parseErrs = append(parseErrs, err)
				continue
			}
			s.Source = root.Source
			found = append(found, s)
		}
	}
	return found, parseErrs
}

// walkForSkillFiles recursively finds every SKILL.md under root, following
// symlinked directories. filepath.WalkDir does not follow symlinks, so this
// is a hand-rolled recursive walk with a visited-real-path guard that both
// prevents symlink-cycle infinite recursion and dedups a directory reachable
// via two different symlink chains.
//
// statErr is non-nil only if root itself can't be statted (e.g. doesn't
// exist), matching DiscoverSkills's "missing root is silently skipped"
// contract. A read failure on a SUBdirectory during the walk (a broken
// symlink target, a permissions error) does not abort the walk, but is
// collected into walkErrs rather than dropped, so the caller can report it
// instead of silently returning fewer skills than actually exist on disk.
func walkForSkillFiles(root string) (files []string, walkErrs []error, statErr error) {
	if _, err := os.Stat(root); err != nil {
		return nil, nil, err
	}

	visited := map[string]bool{}
	var out []string
	var errs []error

	var rec func(dir string)
	rec = func(dir string) {
		real, err := filepath.EvalSymlinks(dir)
		if err != nil {
			errs = append(errs, fmt.Errorf("discover: resolving %s: %w", dir, err))
			return
		}
		if visited[real] {
			return
		}
		visited[real] = true

		entries, err := os.ReadDir(dir)
		if err != nil {
			errs = append(errs, fmt.Errorf("discover: reading %s: %w", dir, err))
			return
		}
		for _, e := range entries {
			p := filepath.Join(dir, e.Name())
			if e.Name() == "SKILL.md" && !e.IsDir() {
				out = append(out, p)
				continue
			}
			if e.IsDir() {
				rec(p)
				continue
			}
			if e.Type()&os.ModeSymlink != 0 {
				if info, err := os.Stat(p); err == nil && info.IsDir() {
					rec(p)
				}
			}
		}
	}

	rec(root)
	return out, errs, nil
}
