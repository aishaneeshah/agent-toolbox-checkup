// Package similarity computes lexical overlap between skill descriptions —
// a cheap, offline prefilter for candidate pairs worth a closer semantic
// review. It works over Description text only, since that's what the model
// actually routes against; body similarity is a separate, deeper judgment
// left to an LLM-judge pass outside this package.
package similarity

import (
	"regexp"
	"strings"
)

var tokenRe = regexp.MustCompile(`[a-z0-9]+`)

// Tokenize lowercases text, splits on non-alphanumeric runs, and drops
// single-character tokens and stopwords.
func Tokenize(text string) []string {
	raw := tokenRe.FindAllString(strings.ToLower(text), -1)
	tokens := make([]string, 0, len(raw))
	for _, tok := range raw {
		if len(tok) < 2 {
			continue
		}
		if stopwords[tok] {
			continue
		}
		tokens = append(tokens, tok)
	}
	return tokens
}
