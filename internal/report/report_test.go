package report

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/aishaneeshah/agent-toolbox-checkup/internal/skill"
)

func TestBuild(t *testing.T) {
	a := &skill.Skill{Name: "a", Description: "desc a", Path: "/path/a/SKILL.md", Source: skill.SourceProject}
	b := &skill.Skill{Name: "b", Description: "desc b", Path: "/path/b/SKILL.md", Source: skill.SourceUser, DisableModelInvocation: true}

	r := Build([]*skill.Skill{a, b}, []string{"/roots/x"})

	if r.SchemaVersion != SchemaVersion {
		t.Errorf("SchemaVersion = %d, want %d", r.SchemaVersion, SchemaVersion)
	}
	if r.Summary.TotalSkills != 2 {
		t.Errorf("Summary.TotalSkills = %d, want 2", r.Summary.TotalSkills)
	}
	if r.Summary.ModelInvocableSkills != 1 {
		t.Errorf("Summary.ModelInvocableSkills = %d, want 1", r.Summary.ModelInvocableSkills)
	}
	if r.Summary.ExplicitOnlySkills != 1 {
		t.Errorf("Summary.ExplicitOnlySkills = %d, want 1", r.Summary.ExplicitOnlySkills)
	}
}

func TestWriteJSON_RoundTrips(t *testing.T) {
	a := &skill.Skill{Name: "a", Description: "desc a", Path: "/path/a/SKILL.md", Source: skill.SourceProject}
	r := Build([]*skill.Skill{a}, []string{"/roots/x"})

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
	r := Build([]*skill.Skill{a}, []string{"/roots/x"})

	var buf bytes.Buffer
	if err := WriteTable(&buf, r); err != nil {
		t.Fatalf("WriteTable: %v", err)
	}
	if buf.Len() == 0 {
		t.Error("WriteTable produced no output")
	}
}
