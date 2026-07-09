package audit

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/aishaneeshah/skill-auditor/internal/discover"
	"github.com/aishaneeshah/skill-auditor/internal/similarity"
	"github.com/aishaneeshah/skill-auditor/internal/skill"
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
	writeSkillFile(t, root, "pdf-rotate-helper", "",
		`This skill should be used when the user wants to "rotate a pdf" or "rotate pdf pages".`)
	writeSkillFile(t, root, "unrelated", "",
		`This skill should be used when the user asks about "database schema" or "sql query".`)
	writeSkillFile(t, root, "explicit-only", "disable-model-invocation: true\n",
		`Reference material, never auto-triggered.`)
	writeSkillFile(t, root, "broken-desc", "", "") // empty description -> lint error, and excluded from the model-invocable pool (nothing to route against)

	r, parseErrs := Run(Config{
		Roots:               []discover.Root{{Path: root, Source: skill.SourceProject}},
		SimilarityThreshold: similarity.DefaultThreshold,
		VolumeThreshold:     15,
	})
	if len(parseErrs) != 0 {
		t.Fatalf("unexpected parse errors: %v", parseErrs)
	}

	if r.Summary.TotalSkills != 5 {
		t.Errorf("TotalSkills = %d, want 5", r.Summary.TotalSkills)
	}
	if r.Summary.ExplicitOnlySkills != 2 {
		t.Errorf("ExplicitOnlySkills = %d, want 2 (explicit-only via the gate flag, broken-desc via having no description)", r.Summary.ExplicitOnlySkills)
	}
	if r.Summary.ErrorCount == 0 {
		t.Errorf("ErrorCount = 0, want at least 1 (broken-desc has empty description)")
	}
	if len(r.CandidatePairs) != 1 {
		t.Fatalf("CandidatePairs = %+v, want exactly 1 (the near-duplicate pdf pair)", r.CandidatePairs)
	}
	names := map[string]bool{r.CandidatePairs[0].SkillA: true, r.CandidatePairs[0].SkillB: true}
	if !names["pdf-rotate"] || !names["pdf-rotate-helper"] {
		t.Errorf("candidate pair = %s/%s, want pdf-rotate/pdf-rotate-helper", r.CandidatePairs[0].SkillA, r.CandidatePairs[0].SkillB)
	}
	if r.VolumeAlert.Triggered {
		t.Errorf("VolumeAlert.Triggered = true, want false (only 3 model-invocable skills)")
	}
	if r.Summary.ModelInvocableSkills != 3 {
		t.Errorf("ModelInvocableSkills = %d, want 3", r.Summary.ModelInvocableSkills)
	}
}
