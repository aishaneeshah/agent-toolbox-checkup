// Package lint runs deterministic quality checks against parsed skills,
// sourced from Anthropic's own published skill-authoring guidance (see
// skill-development plugin skill's "Description Quality" and "Progressive
// Disclosure" sections).
package lint

import (
	"fmt"
	"regexp"

	"github.com/aishaneeshah/agent-toolbox-checkup/internal/skill"
)

type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

type Issue struct {
	SkillName string
	SkillPath string
	Rule      string
	Severity  Severity
	Message   string
}

const (
	bodyWordsSoft = 2000
	bodyWordsHard = 5000
)

// secondPersonRe is intentionally not anchored to the start of the
// description — second-person phrasing anywhere in the text (not just as an
// opener) is worth flagging.
var secondPersonRe = regexp.MustCompile(`(?i)\b(use this skill when you|you should|you can|you need to|you'll|load (this )?skill when)\b`)

// triggerPhraseRe matches a quoted or backticked example phrase, up to 300
// characters — generous for the short examples these are meant to be, while
// still guarding against pathological input (e.g. an entire quoted
// paragraph).
var triggerPhraseRe = regexp.MustCompile(`"[^"]{4,300}"|` + "`[^`]{4,300}`")

func issue(s *skill.Skill, rule string, sev Severity, format string, args ...any) Issue {
	return Issue{
		SkillName: s.Name,
		SkillPath: s.Path,
		Rule:      rule,
		Severity:  sev,
		Message:   fmt.Sprintf(format, args...),
	}
}

// CheckMissingFields flags an empty name or description as an error — a
// skill can't be meaningfully audited, let alone routed to, without both.
func CheckMissingFields(s *skill.Skill) []Issue {
	var issues []Issue
	if s.Name == "" {
		issues = append(issues, issue(s, "missing-fields", SeverityError, "frontmatter is missing a name"))
	}
	if s.Description == "" {
		issues = append(issues, issue(s, "missing-fields", SeverityError, "frontmatter is missing a description"))
	}
	return issues
}

// CheckDescriptionVoice flags descriptions that read second-person.
// Anthropic's guidance recommends third-person ("This skill should be used
// when the user..."), since the description is model-facing routing text,
// not user-facing prose. This is a heuristic signal, always a Warning, worded
// so a false positive is cheap to dismiss.
func CheckDescriptionVoice(s *skill.Skill) []Issue {
	if s.Description == "" {
		return nil
	}
	if secondPersonRe.MatchString(s.Description) {
		return []Issue{issue(s, "description-voice", SeverityWarning,
			"description reads second-person; Anthropic's guidance recommends third-person (e.g. \"This skill should be used when the user...\")")}
	}
	return nil
}

// CheckDescriptionTriggerPhrases flags descriptions with no quoted or
// backticked example trigger phrases, which tend to be vague single-sentence
// summaries that give the model little to match a user request against.
func CheckDescriptionTriggerPhrases(s *skill.Skill) []Issue {
	if s.Description == "" {
		return nil
	}
	if !triggerPhraseRe.MatchString(s.Description) {
		return []Issue{issue(s, "description-trigger-phrases", SeverityWarning,
			"no quoted example trigger phrases found in description; vague summaries hurt model routing")}
	}
	return nil
}

// CheckBodyLength flags a body that has grown past Anthropic's documented
// progressive-disclosure guidance (ideal 1,500-2,000 words, hard max ~5,000
// with detail moved to references/). Crossing the hard max is an Error, not
// a Warning, so it actually gates under the default --fail-on=error policy.
func CheckBodyLength(s *skill.Skill) []Issue {
	n := s.WordCount()
	switch {
	case n > bodyWordsHard:
		return []Issue{issue(s, "body-length", SeverityError,
			"body is %d words, over the ~%d word hard max; move detailed content to references/", n, bodyWordsHard)}
	case n > bodyWordsSoft:
		return []Issue{issue(s, "body-length", SeverityWarning,
			"body is %d words, over the ~%d word ideal; consider moving detail to references/", n, bodyWordsSoft)}
	default:
		return nil
	}
}

// Run applies all rules to every skill and concatenates the results.
func Run(skills []*skill.Skill) []Issue {
	var issues []Issue
	for _, s := range skills {
		issues = append(issues, CheckMissingFields(s)...)
		issues = append(issues, CheckDescriptionVoice(s)...)
		issues = append(issues, CheckDescriptionTriggerPhrases(s)...)
		issues = append(issues, CheckBodyLength(s)...)
	}
	return issues
}
