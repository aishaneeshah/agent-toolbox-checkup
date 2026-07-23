package lint

import (
	"strings"
	"testing"

	"github.com/aishaneeshah/agent-toolbox-checkup/internal/skill"
)

func words(n int) string {
	return strings.TrimSpace(strings.Repeat("word ", n))
}

func TestCheckMissingFields(t *testing.T) {
	tests := []struct {
		name     string
		s        *skill.Skill
		wantRule []string
	}{
		{"missing both", &skill.Skill{}, []string{"missing-fields", "missing-fields"}},
		{"missing name only", &skill.Skill{Description: "d"}, []string{"missing-fields"}},
		{"missing description only", &skill.Skill{Name: "n"}, []string{"missing-fields"}},
		{"neither missing", &skill.Skill{Name: "n", Description: "d"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CheckMissingFields(tt.s)
			if len(got) != len(tt.wantRule) {
				t.Fatalf("got %d issues, want %d: %+v", len(got), len(tt.wantRule), got)
			}
			for _, iss := range got {
				if iss.Severity != SeverityError {
					t.Errorf("Severity = %s, want error", iss.Severity)
				}
			}
		})
	}
}

func TestCheckDescriptionVoice(t *testing.T) {
	tests := []struct {
		name        string
		description string
		wantIssue   bool
	}{
		{"second person: use this skill when you", `Use this skill when you need to format code.`, true},
		{"second person: you should", `You should use this when working with hooks.`, true},
		{"second person: mid-string, not just an opener", `This skill helps refactor Go code. You should run it whenever you touch a *_test.go file.`, true},
		{"third person: recommended phrasing", `This skill should be used when the user asks to "format code" or "lint files".`, false},
		{"empty description", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &skill.Skill{Name: "x", Description: tt.description}
			got := CheckDescriptionVoice(s)
			if tt.wantIssue && len(got) != 1 {
				t.Fatalf("got %d issues, want 1: %+v", len(got), got)
			}
			if !tt.wantIssue && len(got) != 0 {
				t.Fatalf("got %d issues, want 0: %+v", len(got), got)
			}
			if tt.wantIssue && got[0].Severity != SeverityWarning {
				t.Errorf("Severity = %s, want warning", got[0].Severity)
			}
		})
	}
}

func TestCheckDescriptionTriggerPhrases(t *testing.T) {
	tests := []struct {
		name        string
		description string
		wantIssue   bool
	}{
		{"has quoted phrase", `This skill should be used when the user asks to "rotate a pdf".`, false},
		{"has backticked phrase", "Use when running `go test` fails.", false},
		{"vague, no trigger phrases", "Provides guidance for working with hooks.", true},
		{"quoted phrase longer than the old 120-char cap", `This skill should be used when the user asks to "` + strings.Repeat("x", 150) + `".`, false},
		{"empty description", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &skill.Skill{Name: "x", Description: tt.description}
			got := CheckDescriptionTriggerPhrases(s)
			if tt.wantIssue && len(got) != 1 {
				t.Fatalf("got %d issues, want 1: %+v", len(got), got)
			}
			if !tt.wantIssue && len(got) != 0 {
				t.Fatalf("got %d issues, want 0: %+v", len(got), got)
			}
		})
	}
}

func TestCheckBodyLength(t *testing.T) {
	tests := []struct {
		name      string
		wordCount int
		wantIssue bool
		wantMsg   string
		wantSev   Severity
	}{
		{"well under limit", 500, false, "", ""},
		{"at soft limit exactly", bodyWordsSoft, false, "", ""},
		{"over soft, under hard", bodyWordsSoft + 500, true, "ideal", SeverityWarning},
		{"over hard max", bodyWordsHard + 100, true, "hard max", SeverityError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &skill.Skill{Name: "x", Body: words(tt.wordCount)}
			got := CheckBodyLength(s)
			if tt.wantIssue && len(got) != 1 {
				t.Fatalf("got %d issues, want 1: %+v", len(got), got)
			}
			if !tt.wantIssue && len(got) != 0 {
				t.Fatalf("got %d issues, want 0: %+v", len(got), got)
			}
			if tt.wantIssue && !strings.Contains(got[0].Message, tt.wantMsg) {
				t.Errorf("Message = %q, want substring %q", got[0].Message, tt.wantMsg)
			}
			if tt.wantIssue && got[0].Severity != tt.wantSev {
				t.Errorf("Severity = %s, want %s (crossing the hard max must gate under default --fail-on=error)", got[0].Severity, tt.wantSev)
			}
		})
	}
}

func TestRun_CleanSkillProducesZeroIssues(t *testing.T) {
	s := &skill.Skill{
		Name:        "clean-skill",
		Description: `This skill should be used when the user asks to "do the thing" or "do the other thing".`,
		Body:        words(500),
	}
	got := Run([]*skill.Skill{s})
	if len(got) != 0 {
		t.Fatalf("Run() = %+v, want zero issues", got)
	}
}

func TestRun_ConcatenatesAcrossSkills(t *testing.T) {
	dirty := &skill.Skill{Name: "", Description: ""}
	clean := &skill.Skill{
		Name:        "clean",
		Description: `This skill should be used when the user asks to "do X".`,
		Body:        words(100),
	}
	got := Run([]*skill.Skill{dirty, clean})
	if len(got) != 2 {
		t.Fatalf("Run() = %+v, want 2 issues from the dirty skill only", got)
	}
}
