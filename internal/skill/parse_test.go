package skill

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
		check   func(t *testing.T, s *Skill)
	}{
		{
			name: "valid full frontmatter",
			input: `---
name: my-skill
description: "This skill should be used when the user asks to \"do X\"."
version: 1.2.0
license: MIT
user-invocable: false
allowed-tools:
  - Read
  - Bash(ls *)
disable-model-invocation: true
---

# Body

Some instructions here.
`,
			check: func(t *testing.T, s *Skill) {
				if s.Name != "my-skill" {
					t.Errorf("Name = %q, want my-skill", s.Name)
				}
				if s.Version != "1.2.0" || s.License != "MIT" {
					t.Errorf("Version/License = %q/%q", s.Version, s.License)
				}
				if s.UserInvocable {
					t.Errorf("UserInvocable = true, want false")
				}
				if !s.DisableModelInvocation {
					t.Errorf("DisableModelInvocation = false, want true")
				}
				if s.ModelInvocable() {
					t.Errorf("ModelInvocable() = true, want false")
				}
				want := []string{"Read", "Bash(ls *)"}
				if len(s.AllowedTools) != 2 || s.AllowedTools[0] != want[0] || s.AllowedTools[1] != want[1] {
					t.Errorf("AllowedTools = %v, want %v", s.AllowedTools, want)
				}
				if !strings.Contains(s.Body, "Some instructions here.") {
					t.Errorf("Body missing expected content: %q", s.Body)
				}
			},
		},
		{
			name: "missing description is a valid parse",
			input: `---
name: bare
---

body
`,
			check: func(t *testing.T, s *Skill) {
				if s.Description != "" {
					t.Errorf("Description = %q, want empty", s.Description)
				}
				if s.Name != "bare" {
					t.Errorf("Name = %q, want bare", s.Name)
				}
			},
		},
		{
			name: "user-invocable omitted defaults to true",
			input: `---
name: x
description: y
---
body
`,
			check: func(t *testing.T, s *Skill) {
				if !s.UserInvocable {
					t.Errorf("UserInvocable = false, want true (default)")
				}
				if !s.ModelInvocable() {
					t.Errorf("ModelInvocable() = false, want true (default)")
				}
			},
		},
		{
			name: "unknown fields tolerated via Extra",
			input: `---
name: x
description: y
category: productivity
homepage: https://example.com
---
body
`,
			check: func(t *testing.T, s *Skill) {
				if got, ok := s.Extra["category"]; !ok || got != "productivity" {
					t.Errorf("Extra[category] = %v, ok=%v, want productivity, true", got, ok)
				}
				if got, ok := s.Extra["homepage"]; !ok || got != "https://example.com" {
					t.Errorf("Extra[homepage] = %v, ok=%v", got, ok)
				}
			},
		},
		{
			name: "allowed-tools argument patterns preserved verbatim",
			input: `---
name: x
description: y
allowed-tools:
  - "Bash(gh pr view:*)"
  - "Bash(gh pr comment:*)"
---
body
`,
			check: func(t *testing.T, s *Skill) {
				want := []string{"Bash(gh pr view:*)", "Bash(gh pr comment:*)"}
				if len(s.AllowedTools) != 2 || s.AllowedTools[0] != want[0] || s.AllowedTools[1] != want[1] {
					t.Errorf("AllowedTools = %v, want %v", s.AllowedTools, want)
				}
			},
		},
		{
			name: "body preserved exactly (trimmed)",
			input: `---
name: x
description: y
---

Line one.
Line two.

`,
			check: func(t *testing.T, s *Skill) {
				want := "Line one.\nLine two."
				if s.Body != want {
					t.Errorf("Body = %q, want %q", s.Body, want)
				}
			},
		},
		{
			name:    "missing leading delimiter is an error",
			input:   "name: x\ndescription: y\n",
			wantErr: true,
		},
		{
			name: "unterminated frontmatter is an error",
			input: `---
name: x
description: y
body without closing delimiter
`,
			wantErr: true,
		},
		{
			name: "malformed YAML is an error",
			input: `---
name: x
  bad indent: [unclosed
---
body
`,
			wantErr: true,
		},
		{
			name:    "empty file is an error",
			input:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := Parse(strings.NewReader(tt.input), "test.md")
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Parse() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse() unexpected error: %v", err)
			}
			if tt.check != nil {
				tt.check(t, s)
			}
		})
	}
}

func TestWordCount(t *testing.T) {
	s := &Skill{Body: "one two three\nfour   five"}
	if got := s.WordCount(); got != 5 {
		t.Errorf("WordCount() = %d, want 5", got)
	}
}

func TestModelInvocablePool(t *testing.T) {
	on := &Skill{Name: "on", Description: "a routable skill"}
	off := &Skill{Name: "off", Description: "a gated skill", DisableModelInvocation: true}
	noDescription := &Skill{Name: "no-description"}
	got := ModelInvocablePool([]*Skill{on, off, noDescription})
	if len(got) != 1 || got[0].Name != "on" {
		t.Errorf("ModelInvocablePool() = %+v, want only [on] (off is gated, no-description has nothing to route against)", got)
	}
}
