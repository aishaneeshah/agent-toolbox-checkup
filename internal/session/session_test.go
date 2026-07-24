package session

import (
	"reflect"
	"testing"
)

func TestParseInitSkills(t *testing.T) {
	tests := []struct {
		name    string
		line    string
		want    []string
		wantErr bool
	}{
		{
			name: "real-shaped init line",
			// Trimmed but representative of the actual headless init event:
			// the skills field is what we extract; slash_commands/tools are
			// ignored.
			line: `{"type":"system","subtype":"init","model":"claude-opus-4-8","skills":["dataviz","verify","find-skills"],"slash_commands":["clear","dataviz","verify","find-skills"],"tools":["Bash","Read"]}`,
			want: []string{"dataviz", "verify", "find-skills"},
		},
		{
			name: "init with no skills",
			line: `{"type":"system","subtype":"init","skills":[]}`,
			want: []string{},
		},
		{
			name:    "not an init message",
			line:    `{"type":"assistant","message":{}}`,
			wantErr: true,
		},
		{
			name:    "malformed json",
			line:    `{"type":"system",`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseInitSkills([]byte(tt.line))
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got skills %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseInitSkills() = %v, want %v", got, tt.want)
			}
		})
	}
}
