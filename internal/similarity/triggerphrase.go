package similarity

import (
	"regexp"
	"strings"
)

// phraseRe matches quoted/backticked spans up to 300 characters — generous
// for the short example phrases these are meant to be, while still guarding
// against pathological input (e.g. an entire quoted paragraph).
var phraseRe = regexp.MustCompile(`"([^"]{4,300})"|` + "`([^`]{4,300})`")

// ExtractTriggerPhrases pulls quoted or backticked example phrases out of a
// skill description (e.g. "rotate a pdf", `go test`), deduplicated and
// trimmed. These exist purely as a human-facing explanation of *why* two
// descriptions were flagged similar — they don't feed the similarity score
// as a separate signal, since they're already substrings of the description
// text the cosine/Jaccard scoring already sees.
func ExtractTriggerPhrases(description string) []string {
	matches := phraseRe.FindAllStringSubmatch(description, -1)
	seen := map[string]bool{}
	var out []string
	for _, m := range matches {
		phrase := m[1]
		if phrase == "" {
			phrase = m[2]
		}
		phrase = strings.TrimSpace(phrase)
		key := strings.ToLower(phrase)
		if phrase == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, phrase)
	}
	return out
}
