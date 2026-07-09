package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/aishaneeshah/skill-auditor/internal/report"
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

func TestScan_JSONOutput_NearDuplicateAndVolume(t *testing.T) {
	tmp := t.TempDir()

	writeFixtureSkill(t, tmp, "dup-a", "",
		`This skill should be used when the user asks to "rotate a pdf" or "merge pdfs".`)
	writeFixtureSkill(t, tmp, "dup-b", "",
		`This skill should be used when the user wants to "rotate a pdf" or "merge pdfs".`)
	writeFixtureSkill(t, tmp, "disabled", "disable-model-invocation: true\n",
		`Reference doc, never auto-triggered.`)

	// 16 more trivial, mutually unrelated, model-invocable skills to trip
	// the default volume threshold of 15, without themselves colliding
	// pairwise (each references a distinct multi-letter topic word, since
	// single-letter tokens are dropped by the tokenizer).
	fillerTopics := []string{
		"weather", "calendar", "invoices", "spreadsheets", "translations",
		"recipes", "playlists", "budgets", "itineraries", "contracts",
		"resumes", "flashcards", "podcasts", "workouts", "gardening", "genealogy",
	}
	for _, topic := range fillerTopics {
		writeFixtureSkill(t, tmp, "filler-"+topic, "",
			`This skill should be used when the user asks about "`+topic+`".`)
	}

	emptyHome := t.TempDir()
	out, err := execute(t, []string{"--json", "--path", tmp, "--project-dir", emptyHome, "--home-dir", emptyHome})
	// Default --fail-on is "error", and none of these fixtures have lint
	// errors (only a triggered volume alert, which doesn't gate at the
	// "error" level), so this run should succeed.
	if err != nil {
		t.Fatalf("unexpected error under default --fail-on=error: %v\n%s", err, out.String())
	}

	var r report.Report
	if jsonErr := json.Unmarshal(out.Bytes(), &r); jsonErr != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", jsonErr, out.String())
	}

	if r.Summary.TotalSkills != 19 {
		t.Errorf("TotalSkills = %d, want 19", r.Summary.TotalSkills)
	}
	if r.Summary.ExplicitOnlySkills != 1 {
		t.Errorf("ExplicitOnlySkills = %d, want 1", r.Summary.ExplicitOnlySkills)
	}
	if len(r.CandidatePairs) != 1 {
		t.Fatalf("CandidatePairs = %+v, want exactly 1", r.CandidatePairs)
	}
	names := map[string]bool{r.CandidatePairs[0].SkillA: true, r.CandidatePairs[0].SkillB: true}
	if !names["dup-a"] || !names["dup-b"] {
		t.Errorf("candidate pair = %s/%s, want dup-a/dup-b", r.CandidatePairs[0].SkillA, r.CandidatePairs[0].SkillB)
	}
	if !r.VolumeAlert.Triggered {
		t.Errorf("VolumeAlert.Triggered = false, want true (18 model-invocable skills > default threshold 15)")
	}
	for _, s := range r.Skills {
		if s.Name == "disabled" && s.ModelInvocable {
			t.Errorf("disabled skill reported as model_invocable")
		}
	}
}

func TestScan_FailOnWarning_TriggersOnVolumeAlert(t *testing.T) {
	tmp := t.TempDir()
	fillerTopics := []string{
		"weather", "calendar", "invoices", "spreadsheets", "translations",
		"recipes", "playlists", "budgets", "itineraries", "contracts",
		"resumes", "flashcards", "podcasts", "workouts", "gardening", "genealogy",
	}
	for _, topic := range fillerTopics {
		writeFixtureSkill(t, tmp, "filler-"+topic, "",
			`This skill should be used when the user asks about "`+topic+`".`)
	}
	emptyHome := t.TempDir()

	_, err := execute(t, []string{"--json", "--path", tmp, "--project-dir", emptyHome, "--home-dir", emptyHome, "--fail-on", "warning"})
	var fe *findingsError
	if !errors.As(err, &fe) {
		t.Fatalf("expected findingsError from triggered volume alert under --fail-on warning, got: %v", err)
	}
}

func TestScan_FailOnNever_NeverFails(t *testing.T) {
	tmp := t.TempDir()
	writeFixtureSkill(t, tmp, "broken", "", "") // empty description -> lint error
	emptyHome := t.TempDir()

	_, err := execute(t, []string{"--json", "--path", tmp, "--project-dir", emptyHome, "--home-dir", emptyHome, "--fail-on", "never"})
	if err != nil {
		t.Fatalf("--fail-on never should never fail, got: %v", err)
	}
}

func TestScan_InvalidFailOn_IsUsageError(t *testing.T) {
	_, err := execute(t, []string{"--fail-on", "bogus"})
	if err == nil {
		t.Fatal("expected a usage error for invalid --fail-on value")
	}
	var fe *findingsError
	if errors.As(err, &fe) {
		t.Fatal("invalid --fail-on should be a usage error, not a findingsError")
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

	var r report.Report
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

	var r report.Report
	if jsonErr := json.Unmarshal(out.Bytes(), &r); jsonErr != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", jsonErr, out.String())
	}
	if r.Summary.TotalSkills != 1 {
		t.Fatalf("TotalSkills = %d, want 1 (skill found under a directory literally named \"scan\")", r.Summary.TotalSkills)
	}
}
