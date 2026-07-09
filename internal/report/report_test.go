package report

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/aishaneeshah/skill-auditor/internal/lint"
	"github.com/aishaneeshah/skill-auditor/internal/similarity"
	"github.com/aishaneeshah/skill-auditor/internal/skill"
	"github.com/aishaneeshah/skill-auditor/internal/volume"
)

func TestBuild(t *testing.T) {
	a := &skill.Skill{Name: "a", Description: "desc a", Path: "/path/a/SKILL.md", Source: skill.SourceProject}
	b := &skill.Skill{Name: "b", Description: "desc b", Path: "/path/b/SKILL.md", Source: skill.SourceUser, DisableModelInvocation: true}

	issues := []lint.Issue{
		{SkillName: "a", SkillPath: a.Path, Rule: "missing-fields", Severity: lint.SeverityError, Message: "bad"},
		{SkillName: "a", SkillPath: a.Path, Rule: "body-length", Severity: lint.SeverityWarning, Message: "long"},
	}
	pairs := []similarity.Pair{
		{A: a, B: b, CosineScore: 0.5, JaccardScore: 0.4, CombinedScore: 0.46, SharedTriggerPhrases: []string{"do x"}},
	}
	alert := volume.Alert{ModelInvocableCount: 1, Threshold: 15, Triggered: false, ExplicitOnlyCount: 1, ExplicitOnlySkills: []string{"b"}}

	r := Build([]*skill.Skill{a, b}, issues, pairs, alert, []string{"/roots/x"})

	if r.SchemaVersion != SchemaVersion {
		t.Errorf("SchemaVersion = %d, want %d", r.SchemaVersion, SchemaVersion)
	}
	if r.Summary.TotalSkills != 2 {
		t.Errorf("Summary.TotalSkills = %d, want 2", r.Summary.TotalSkills)
	}
	if r.Summary.ModelInvocableSkills != 1 {
		t.Errorf("Summary.ModelInvocableSkills = %d, want 1", r.Summary.ModelInvocableSkills)
	}
	if r.Summary.ErrorCount != 1 || r.Summary.WarningCount != 1 {
		t.Errorf("ErrorCount/WarningCount = %d/%d, want 1/1", r.Summary.ErrorCount, r.Summary.WarningCount)
	}
	if len(r.CandidatePairs) != 1 {
		t.Fatalf("CandidatePairs = %+v, want 1 entry", r.CandidatePairs)
	}
	if r.CandidatePairs[0].Note != unconfirmedNote {
		t.Errorf("CandidatePairs[0].Note = %q, want fixed unconfirmed note", r.CandidatePairs[0].Note)
	}
	if r.VolumeAlert.ModelInvocableCount != 1 {
		t.Errorf("VolumeAlert.ModelInvocableCount = %d, want 1", r.VolumeAlert.ModelInvocableCount)
	}
}

func TestWriteJSON_RoundTrips(t *testing.T) {
	a := &skill.Skill{Name: "a", Description: "desc a", Path: "/path/a/SKILL.md", Source: skill.SourceProject}
	r := Build([]*skill.Skill{a}, nil, nil, volume.Alert{Threshold: 15}, []string{"/roots/x"})

	var buf bytes.Buffer
	if err := WriteJSON(&buf, r); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}

	var got Report
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}

	if got.SchemaVersion != r.SchemaVersion {
		t.Errorf("round-tripped SchemaVersion = %d, want %d", got.SchemaVersion, r.SchemaVersion)
	}
	if len(got.Skills) != 1 || got.Skills[0].Name != "a" {
		t.Errorf("round-tripped Skills = %+v, want one skill named a", got.Skills)
	}
	if got.Summary != r.Summary {
		t.Errorf("round-tripped Summary = %+v, want %+v", got.Summary, r.Summary)
	}
}

func TestWriteTable_DoesNotError(t *testing.T) {
	a := &skill.Skill{Name: "a", Description: "desc a", Path: "/path/a/SKILL.md", Source: skill.SourceProject}
	issues := []lint.Issue{{SkillName: "a", Rule: "missing-fields", Severity: lint.SeverityError, Message: "bad"}}
	pairs := []similarity.Pair{{A: a, B: a, CombinedScore: 0.5}}
	alert := volume.Alert{ModelInvocableCount: 20, Threshold: 15, Triggered: true}

	r := Build([]*skill.Skill{a}, issues, pairs, alert, []string{"/roots/x"})

	var buf bytes.Buffer
	if err := WriteTable(&buf, r); err != nil {
		t.Fatalf("WriteTable: %v", err)
	}
	if buf.Len() == 0 {
		t.Error("WriteTable produced no output")
	}
}
