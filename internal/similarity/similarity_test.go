package similarity

import (
	"reflect"
	"testing"

	"github.com/aishaneeshah/skill-auditor/internal/skill"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []string
	}{
		{"lowercases and strips punctuation", "Rotate a PDF!", []string{"rotate", "pdf"}},
		{"drops stopwords", "This skill should be used when the", nil},
		{"drops single-char tokens", "a b go", []string{"go"}},
		{"empty input", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Tokenize(tt.text)
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Tokenize(%q) = %v, want %v", tt.text, got, tt.want)
			}
		})
	}
}

func TestExtractTriggerPhrases(t *testing.T) {
	tests := []struct {
		name        string
		description string
		want        []string
	}{
		{
			name:        "quoted phrases",
			description: `This skill should be used when the user asks to "rotate a pdf" or "merge pdfs".`,
			want:        []string{"rotate a pdf", "merge pdfs"},
		},
		{
			name:        "backticked phrase",
			description: "Use when `go test` fails.",
			want:        []string{"go test"},
		},
		{
			name:        "dedups case-insensitively",
			description: `Triggers on "Format Code" and "format code".`,
			want:        []string{"Format Code"},
		},
		{
			name:        "no phrases",
			description: "Provides guidance for working with hooks.",
			want:        nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExtractTriggerPhrases(tt.description)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ExtractTriggerPhrases(%q) = %v, want %v", tt.description, got, tt.want)
			}
		})
	}
}

func TestCosineSimilarity(t *testing.T) {
	identical := map[string]float64{"a": 1, "b": 2}
	disjoint := map[string]float64{"c": 1, "d": 2}

	if got := CosineSimilarity(identical, identical); got < 0.999 || got > 1.001 {
		t.Errorf("CosineSimilarity(identical, identical) = %v, want ~1.0", got)
	}
	if got := CosineSimilarity(identical, disjoint); got != 0 {
		t.Errorf("CosineSimilarity(identical, disjoint) = %v, want 0", got)
	}
	if got := CosineSimilarity(map[string]float64{}, identical); got != 0 {
		t.Errorf("CosineSimilarity(empty, x) = %v, want 0", got)
	}
}

func TestJaccardSimilarity(t *testing.T) {
	if got := JaccardSimilarity([]string{"a", "b"}, []string{"a", "b"}); got != 1.0 {
		t.Errorf("JaccardSimilarity(identical) = %v, want 1.0", got)
	}
	if got := JaccardSimilarity([]string{"a", "b"}, []string{"c", "d"}); got != 0 {
		t.Errorf("JaccardSimilarity(disjoint) = %v, want 0", got)
	}
	// {a,b} ∩ {b,c} = {b}, union = {a,b,c} -> 1/3
	got := JaccardSimilarity([]string{"a", "b"}, []string{"b", "c"})
	want := 1.0 / 3.0
	if got < want-0.001 || got > want+0.001 {
		t.Errorf("JaccardSimilarity(partial overlap) = %v, want %v", got, want)
	}
}

func TestScorePairs(t *testing.T) {
	dupeA := &skill.Skill{
		Name:        "pdf-rotator",
		Description: `This skill should be used when the user asks to "rotate a pdf" or "rotate pdf pages".`,
	}
	dupeB := &skill.Skill{
		Name:        "pdf-rotate-helper",
		Description: `This skill should be used when the user wants to "rotate a pdf" or "rotate pdf pages".`,
	}
	unrelated := &skill.Skill{
		Name:        "bigquery-helper",
		Description: `This skill should be used when the user asks about "database schema" or "sql query".`,
	}
	disabled := &skill.Skill{
		Name:                   "explicit-only-pdf-rotator",
		Description:            `This skill should be used when the user asks to "rotate a pdf" or "rotate pdf pages".`,
		DisableModelInvocation: true,
	}

	pairs := ScorePairs([]*skill.Skill{dupeA, dupeB, unrelated, disabled}, Options{Threshold: DefaultThreshold})

	if len(pairs) != 1 {
		t.Fatalf("got %d pairs, want exactly 1 (the near-duplicate pair): %+v", len(pairs), pairs)
	}
	got := pairs[0]
	names := map[string]bool{got.A.Name: true, got.B.Name: true}
	if !names["pdf-rotator"] || !names["pdf-rotate-helper"] {
		t.Errorf("pair = %s/%s, want pdf-rotator/pdf-rotate-helper", got.A.Name, got.B.Name)
	}

	for _, p := range pairs {
		if p.A.Name == "explicit-only-pdf-rotator" || p.B.Name == "explicit-only-pdf-rotator" {
			t.Errorf("disable-model-invocation skill appeared in a pair: %+v", p)
		}
	}
}

func TestModelInvocablePool(t *testing.T) {
	on := &skill.Skill{Name: "on", Description: "a routable skill"}
	off := &skill.Skill{Name: "off", Description: "a gated skill", DisableModelInvocation: true}
	noDescription := &skill.Skill{Name: "no-description"}
	got := ModelInvocablePool([]*skill.Skill{on, off, noDescription})
	if len(got) != 1 || got[0].Name != "on" {
		t.Errorf("ModelInvocablePool() = %+v, want only [on] (off is gated, no-description has nothing to route against)", got)
	}
}
