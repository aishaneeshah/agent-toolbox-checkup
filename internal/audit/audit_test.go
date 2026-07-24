package audit

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/aishaneeshah/agent-toolbox-checkup/internal/discover"
	"github.com/aishaneeshah/agent-toolbox-checkup/internal/skill"
)

func writeSkillFile(t *testing.T, dir, name, frontmatterExtra, description string) {
	t.Helper()
	skillDir := filepath.Join(dir, name)
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	content := "---\nname: " + name + "\ndescription: " + description + "\n" + frontmatterExtra + "---\n\nbody\n"
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

func TestRun_EndToEnd(t *testing.T) {
	tmp := t.TempDir()
	root := filepath.Join(tmp, ".claude", "skills")

	writeSkillFile(t, root, "pdf-rotate", "",
		`This skill should be used when the user asks to "rotate a pdf" or "rotate pdf pages".`)
	writeSkillFile(t, root, "unrelated", "",
		`This skill should be used when the user asks about "database schema" or "sql query".`)
	writeSkillFile(t, root, "explicit-only", "disable-model-invocation: true\n",
		`Reference material, never auto-triggered.`)
	writeSkillFile(t, root, "no-description", "", "") // empty description -> excluded from the model-invocable pool (nothing to route against)

	r, parseErrs := Run(Config{
		Roots: []discover.Root{{Path: root, Source: skill.SourceProject}},
	})
	if len(parseErrs) != 0 {
		t.Fatalf("unexpected parse errors: %v", parseErrs)
	}

	if r.Summary.TotalSkills != 4 {
		t.Errorf("TotalSkills = %d, want 4", r.Summary.TotalSkills)
	}
	if r.Summary.ExplicitOnlySkills != 2 {
		t.Errorf("ExplicitOnlySkills = %d, want 2 (explicit-only via the gate flag, no-description via having no description)", r.Summary.ExplicitOnlySkills)
	}
	if r.Summary.ModelInvocableSkills != 2 {
		t.Errorf("ModelInvocableSkills = %d, want 2", r.Summary.ModelInvocableSkills)
	}
}
