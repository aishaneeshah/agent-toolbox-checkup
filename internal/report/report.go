// Package report assembles scan results into a stable, JSON-serializable
// shape and renders it as either a human-readable table or JSON.
package report

import (
	"time"

	"github.com/aishaneeshah/skill-auditor/internal/lint"
	"github.com/aishaneeshah/skill-auditor/internal/similarity"
	"github.com/aishaneeshah/skill-auditor/internal/skill"
	"github.com/aishaneeshah/skill-auditor/internal/volume"
)

// SchemaVersion is the JSON contract version. Bump on any breaking field
// change — the plugin layer's slash command depends on this shape.
const SchemaVersion = 1

// unconfirmedNote is always attached to every candidate pair verbatim, so
// downstream consumers (a human, or an agent's prompt) can quote it back
// rather than accidentally treating a lexical match as a confirmed finding.
const unconfirmedNote = "unconfirmed lexical candidate — requires semantic review, not a confirmed routing collision"

type Report struct {
	SchemaVersion  int                 `json:"schema_version"`
	GeneratedAt    time.Time           `json:"generated_at"`
	RootsScanned   []string            `json:"roots_scanned"`
	Skills         []SkillJSON         `json:"skills"`
	LintIssues     []IssueJSON         `json:"lint_issues"`
	CandidatePairs []CandidatePairJSON `json:"candidate_pairs"`
	VolumeAlert    VolumeJSON          `json:"volume_alert"`
	Summary        Summary             `json:"summary"`
}

type SkillJSON struct {
	Name                   string   `json:"name"`
	Description            string   `json:"description"`
	Path                   string   `json:"path"`
	Source                 string   `json:"source"`
	Version                string   `json:"version,omitempty"`
	UserInvocable          bool     `json:"user_invocable"`
	DisableModelInvocation bool     `json:"disable_model_invocation"`
	ModelInvocable         bool     `json:"model_invocable"`
	AllowedTools           []string `json:"allowed_tools,omitempty"`
	WordCount              int      `json:"word_count"`
}

type IssueJSON struct {
	Skill    string `json:"skill"`
	Path     string `json:"path"`
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

type CandidatePairJSON struct {
	SkillA               string   `json:"skill_a"`
	SkillAPath           string   `json:"skill_a_path"`
	SkillB               string   `json:"skill_b"`
	SkillBPath           string   `json:"skill_b_path"`
	CosineScore          float64  `json:"cosine_score"`
	JaccardScore         float64  `json:"jaccard_score"`
	CombinedScore        float64  `json:"combined_score"`
	SharedTriggerPhrases []string `json:"shared_trigger_phrases,omitempty"`
	Note                 string   `json:"note"`
}

type VolumeJSON struct {
	ModelInvocableCount int      `json:"model_invocable_count"`
	Threshold           int      `json:"threshold"`
	Triggered           bool     `json:"triggered"`
	ExplicitOnlyCount   int      `json:"explicit_only_count"`
	ExplicitOnlySkills  []string `json:"explicit_only_skills,omitempty"`
}

type Summary struct {
	TotalSkills          int `json:"total_skills"`
	ModelInvocableSkills int `json:"model_invocable_skills"`
	ExplicitOnlySkills   int `json:"explicit_only_skills"`
	ErrorCount           int `json:"error_count"`
	WarningCount         int `json:"warning_count"`
	CandidatePairCount   int `json:"candidate_pair_count"`
}

// Build assembles a Report from the outputs of discovery, lint, similarity,
// and volume.
func Build(skills []*skill.Skill, issues []lint.Issue, pairs []similarity.Pair, alert volume.Alert, roots []string) Report {
	skillsJSON := make([]SkillJSON, len(skills))
	for i, s := range skills {
		skillsJSON[i] = SkillJSON{
			Name:                   s.Name,
			Description:            s.Description,
			Path:                   s.Path,
			Source:                 string(s.Source),
			Version:                s.Version,
			UserInvocable:          s.UserInvocable,
			DisableModelInvocation: s.DisableModelInvocation,
			ModelInvocable:         s.ModelInvocable(),
			AllowedTools:           s.AllowedTools,
			WordCount:              s.WordCount(),
		}
	}

	issuesJSON := make([]IssueJSON, len(issues))
	var errCount, warnCount int
	for i, iss := range issues {
		issuesJSON[i] = IssueJSON{
			Skill:    iss.SkillName,
			Path:     iss.SkillPath,
			Rule:     iss.Rule,
			Severity: string(iss.Severity),
			Message:  iss.Message,
		}
		switch iss.Severity {
		case lint.SeverityError:
			errCount++
		case lint.SeverityWarning:
			warnCount++
		}
	}

	pairsJSON := make([]CandidatePairJSON, len(pairs))
	for i, p := range pairs {
		pairsJSON[i] = CandidatePairJSON{
			SkillA:               p.A.Name,
			SkillAPath:           p.A.Path,
			SkillB:               p.B.Name,
			SkillBPath:           p.B.Path,
			CosineScore:          p.CosineScore,
			JaccardScore:         p.JaccardScore,
			CombinedScore:        p.CombinedScore,
			SharedTriggerPhrases: p.SharedTriggerPhrases,
			Note:                 unconfirmedNote,
		}
	}

	return Report{
		SchemaVersion:  SchemaVersion,
		GeneratedAt:    time.Now().UTC(),
		RootsScanned:   roots,
		Skills:         skillsJSON,
		LintIssues:     issuesJSON,
		CandidatePairs: pairsJSON,
		VolumeAlert: VolumeJSON{
			ModelInvocableCount: alert.ModelInvocableCount,
			Threshold:           alert.Threshold,
			Triggered:           alert.Triggered,
			ExplicitOnlyCount:   alert.ExplicitOnlyCount,
			ExplicitOnlySkills:  alert.ExplicitOnlySkills,
		},
		Summary: Summary{
			TotalSkills:          len(skills),
			ModelInvocableSkills: alert.ModelInvocableCount,
			ExplicitOnlySkills:   alert.ExplicitOnlyCount,
			ErrorCount:           errCount,
			WarningCount:         warnCount,
			CandidatePairCount:   len(pairs),
		},
	}
}
