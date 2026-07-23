package discover

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aishaneeshah/agent-toolbox-checkup/internal/skill"
)

func writeSkill(t *testing.T, dir, name, description string) string {
	t.Helper()
	skillDir := filepath.Join(dir, name)
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	content := "---\nname: " + name + "\ndescription: " + description + "\n---\n\nbody\n"
	path := filepath.Join(skillDir, "SKILL.md")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	return path
}

func TestDiscoverSkills_Basic(t *testing.T) {
	tmp := t.TempDir()
	projectRoot := filepath.Join(tmp, "project", ".claude", "skills")
	userRoot := filepath.Join(tmp, "user", ".claude", "skills")
	writeSkill(t, projectRoot, "proj-skill", "a project skill")
	writeSkill(t, userRoot, "user-skill", "a user skill")

	found, errs := DiscoverSkills([]Root{
		{Path: projectRoot, Source: skill.SourceProject},
		{Path: userRoot, Source: skill.SourceUser},
	})
	if len(errs) != 0 {
		t.Fatalf("unexpected parse errors: %v", errs)
	}
	if len(found) != 2 {
		t.Fatalf("found %d skills, want 2: %+v", len(found), found)
	}

	byName := map[string]*skill.Skill{}
	for _, s := range found {
		byName[s.Name] = s
	}
	if byName["proj-skill"].Source != skill.SourceProject {
		t.Errorf("proj-skill Source = %s, want project", byName["proj-skill"].Source)
	}
	if byName["user-skill"].Source != skill.SourceUser {
		t.Errorf("user-skill Source = %s, want user", byName["user-skill"].Source)
	}
}

func TestDiscoverSkills_MissingRoot(t *testing.T) {
	tmp := t.TempDir()
	found, errs := DiscoverSkills([]Root{
		{Path: filepath.Join(tmp, "does-not-exist"), Source: skill.SourceProject},
	})
	if len(errs) != 0 {
		t.Errorf("missing root should not produce errors, got: %v", errs)
	}
	if len(found) != 0 {
		t.Errorf("found %d skills, want 0", len(found))
	}
}

func TestDiscoverSkills_Symlink(t *testing.T) {
	tmp := t.TempDir()
	realDir := filepath.Join(tmp, "real-skills")
	writeSkill(t, realDir, "linked-skill", "reached via symlink")

	root := filepath.Join(tmp, "root", ".claude", "skills")
	if err := os.MkdirAll(filepath.Dir(root), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.Symlink(realDir, root); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	found, errs := DiscoverSkills([]Root{{Path: root, Source: skill.SourceUser}})
	if len(errs) != 0 {
		t.Fatalf("unexpected parse errors: %v", errs)
	}
	if len(found) != 1 || found[0].Name != "linked-skill" {
		t.Fatalf("found = %+v, want one skill named linked-skill", found)
	}
}

func TestDiscoverSkills_SymlinkCycle(t *testing.T) {
	tmp := t.TempDir()
	root := filepath.Join(tmp, ".claude", "skills")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	writeSkill(t, root, "cycle-visible-skill", "should still be found")

	// A symlink inside root pointing back at root itself.
	cyclePath := filepath.Join(root, "loop")
	if err := os.Symlink(root, cyclePath); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	done := make(chan struct{})
	var found []*skill.Skill
	var errs []error
	go func() {
		found, errs = DiscoverSkills([]Root{{Path: root, Source: skill.SourceProject}})
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("DiscoverSkills did not terminate — symlink cycle guard failed")
	}
	if len(errs) != 0 {
		t.Fatalf("unexpected parse errors: %v", errs)
	}
	if len(found) != 1 || found[0].Name != "cycle-visible-skill" {
		t.Fatalf("found = %+v, want one skill named cycle-visible-skill", found)
	}
}

func TestDiscoverSkills_DedupPriorityOrder(t *testing.T) {
	tmp := t.TempDir()
	realDir := filepath.Join(tmp, "real-skills")
	writeSkill(t, realDir, "shared-skill", "reachable two ways")

	projectRoot := filepath.Join(tmp, "project", ".claude", "skills")
	if err := os.MkdirAll(filepath.Dir(projectRoot), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.Symlink(realDir, projectRoot); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	userRoot := filepath.Join(tmp, "user", ".claude", "skills")
	if err := os.MkdirAll(filepath.Dir(userRoot), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.Symlink(realDir, userRoot); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	// project listed first -> should win priority over user.
	found, errs := DiscoverSkills([]Root{
		{Path: projectRoot, Source: skill.SourceProject},
		{Path: userRoot, Source: skill.SourceUser},
	})
	if len(errs) != 0 {
		t.Fatalf("unexpected parse errors: %v", errs)
	}
	if len(found) != 1 {
		t.Fatalf("found %d skills, want exactly 1 (deduped): %+v", len(found), found)
	}
	if found[0].Source != skill.SourceProject {
		t.Errorf("Source = %s, want project (first root wins)", found[0].Source)
	}
}

func TestDiscoverSkills_ParseErrorDoesNotAbortScan(t *testing.T) {
	tmp := t.TempDir()
	root := filepath.Join(tmp, ".claude", "skills")
	writeSkill(t, root, "good-skill", "this one parses fine")

	badDir := filepath.Join(root, "bad-skill")
	if err := os.MkdirAll(badDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(badDir, "SKILL.md"), []byte("not frontmatter at all"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	found, errs := DiscoverSkills([]Root{{Path: root, Source: skill.SourceProject}})
	if len(errs) != 1 {
		t.Fatalf("errs = %v, want exactly 1 parse error", errs)
	}
	if len(found) != 1 || found[0].Name != "good-skill" {
		t.Fatalf("found = %+v, want one skill named good-skill", found)
	}
}

func TestDiscoverSkills_UnreadableSubdirectoryIsReportedNotSilentlyDropped(t *testing.T) {
	tmp := t.TempDir()
	root := filepath.Join(tmp, ".claude", "skills")
	writeSkill(t, root, "visible-skill", "reachable fine")

	blockedDir := filepath.Join(root, "blocked")
	if err := os.MkdirAll(blockedDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(blockedDir, "SKILL.md"), []byte("---\nname: hidden\ndescription: never reached\n---\nbody\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := os.Chmod(blockedDir, 0o000); err != nil {
		t.Fatalf("Chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(blockedDir, 0o755) }) // TempDir cleanup needs to be able to remove it

	if _, err := os.ReadDir(blockedDir); err == nil {
		t.Skip("skipping: current user can read a chmod 0000 directory (likely running as root)")
	}

	found, errs := DiscoverSkills([]Root{{Path: root, Source: skill.SourceProject}})
	if len(errs) != 1 {
		t.Fatalf("errs = %v, want exactly 1 error for the unreadable subdirectory (previously silently swallowed)", errs)
	}
	if len(found) != 1 || found[0].Name != "visible-skill" {
		t.Fatalf("found = %+v, want only visible-skill (hidden's SKILL.md is unreachable, not silently counted)", found)
	}
}
