package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/aishaneeshah/agent-toolbox-checkup/internal/checkup"
)

func writeFixtureSkill(t *testing.T, dir, name, extraFrontmatter, description string) {
	t.Helper()
	skillDir := filepath.Join(dir, name)
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	content := "---\nname: " + name + "\ndescription: " + description + "\n" + extraFrontmatter + "---\n\nbody\n"
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

func execute(t *testing.T, args []string) (out bytes.Buffer, err error) {
	t.Helper()
	root := newRootCmd(&out)
	root.SetArgs(args)
	err = root.Execute()
	return out, err
}

func TestScan_JSONOutput_Inventory(t *testing.T) {
	tmp := t.TempDir()

	writeFixtureSkill(t, tmp, "disabled", "disable-model-invocation: true\n",
		`Reference doc, never auto-triggered.`)
	writeFixtureSkill(t, tmp, "weather", "",
		`This skill should be used when the user asks about "weather".`)
	writeFixtureSkill(t, tmp, "calendar", "",
		`This skill should be used when the user asks about "calendar".`)

	emptyHome := t.TempDir()
	out, err := execute(t, []string{"--json", "--path", tmp, "--project-dir", emptyHome, "--home-dir", emptyHome})
	if err != nil {
		t.Fatalf("unexpected error: %v\n%s", err, out.String())
	}

	var r checkup.Report
	if jsonErr := json.Unmarshal(out.Bytes(), &r); jsonErr != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", jsonErr, out.String())
	}

	if r.Summary.TotalSkills != 3 {
		t.Errorf("TotalSkills = %d, want 3", r.Summary.TotalSkills)
	}
	if r.Summary.ModelInvocableSkills != 2 {
		t.Errorf("ModelInvocableSkills = %d, want 2", r.Summary.ModelInvocableSkills)
	}
	if r.Summary.ExplicitOnlySkills != 1 {
		t.Errorf("ExplicitOnlySkills = %d, want 1", r.Summary.ExplicitOnlySkills)
	}
	for _, s := range r.Skills {
		if s.Name == "disabled" && s.ModelInvocable {
			t.Errorf("disabled skill reported as model_invocable")
		}
	}
}

func TestScan_PositionalPathArgument_Works(t *testing.T) {
	tmp := t.TempDir()
	writeFixtureSkill(t, tmp, "positional-arg-skill", "",
		`This skill should be used when the user asks to "do the positional thing".`)
	emptyHome := t.TempDir()

	// A bare positional path (no --path flag) must actually reach the scan —
	// this previously failed entirely because cobra's default Args
	// validator rejected any positional argument once a "scan" subcommand
	// was registered alongside root.
	out, err := execute(t, []string{tmp, "--json", "--project-dir", emptyHome, "--home-dir", emptyHome})
	if err != nil {
		t.Fatalf("unexpected error: %v\n%s", err, out.String())
	}

	var r checkup.Report
	if jsonErr := json.Unmarshal(out.Bytes(), &r); jsonErr != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", jsonErr, out.String())
	}
	if r.Summary.TotalSkills != 1 {
		t.Fatalf("TotalSkills = %d, want 1 (positional-arg-skill found via bare positional path)", r.Summary.TotalSkills)
	}
}

func TestScan_PositionalPathArgument_NamedLikeFormerSubcommand(t *testing.T) {
	tmp := t.TempDir()
	scanDir := filepath.Join(tmp, "scan")
	writeFixtureSkill(t, scanDir, "named-scan-dir-skill", "",
		`This skill should be used when the user asks to "prove the scan name collision is fixed".`)
	emptyHome := t.TempDir()

	// A directory literally named "scan" must work as a positional path now
	// that there is no "scan" subcommand to collide with.
	out, err := execute(t, []string{scanDir, "--json", "--project-dir", emptyHome, "--home-dir", emptyHome})
	if err != nil {
		t.Fatalf("unexpected error: %v\n%s", err, out.String())
	}

	var r checkup.Report
	if jsonErr := json.Unmarshal(out.Bytes(), &r); jsonErr != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", jsonErr, out.String())
	}
	if r.Summary.TotalSkills != 1 {
		t.Fatalf("TotalSkills = %d, want 1 (skill found under a directory literally named \"scan\")", r.Summary.TotalSkills)
	}
}
