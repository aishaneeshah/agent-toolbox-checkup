package similarity

import (
	"sort"
	"strings"

	"github.com/aishaneeshah/skill-auditor/internal/skill"
)

// DefaultThreshold is the default CombinedScore a pair must clear to be
// reported as a candidate. Deliberately recall-biased: after stopword
// removal, unrelated short descriptions typically land under ~0.15;
// genuinely overlapping domains commonly land 0.3-0.6. A false positive here
// only costs one extra human/LLM review pass; a false negative hides a real
// routing collision silently. Treat this as a starting point to tune against
// real skill corpora, not a validated constant.
const DefaultThreshold = 0.35

const (
	cosineWeight  = 0.6
	jaccardWeight = 0.4
)

// Pair is a candidate pair of skills whose descriptions scored above the
// similarity threshold — an unconfirmed signal, not a verdict.
type Pair struct {
	A, B                 *skill.Skill
	CosineScore          float64
	JaccardScore         float64
	CombinedScore        float64
	SharedTriggerPhrases []string
}

type Options struct {
	Threshold float64
}

// ModelInvocablePool returns the subset of skills that can actually be
// auto-triggered by the model: DisableModelInvocation == false, and a
// non-empty Description (an empty description gives the model nothing to
// route against, so it can never really be invoked regardless of the flag).
// Both ScorePairs and the volume package use this so the two subsystems
// can't drift on what "in the pool" means.
func ModelInvocablePool(skills []*skill.Skill) []*skill.Skill {
	pool := make([]*skill.Skill, 0, len(skills))
	for _, s := range skills {
		if s.ModelInvocable() && s.Description != "" {
			pool = append(pool, s)
		}
	}
	return pool
}

// ScorePairs computes lexical similarity across every pair of
// model-invocable skills and returns those at or above opts.Threshold,
// sorted by CombinedScore descending (ties broken by input order).
// Non-model-invocable skills never appear in any pair, since they don't
// compete for routing.
func ScorePairs(skills []*skill.Skill, opts Options) []Pair {
	pool := ModelInvocablePool(skills)

	type entry struct {
		s              *skill.Skill
		tokens         []string
		triggerPhrases []string
		vec            map[string]float64
	}
	entries := make([]entry, len(pool))
	docs := make(map[string][]string, len(pool))
	for i, s := range pool {
		tokens := Tokenize(s.Description)
		entries[i] = entry{s: s, tokens: tokens, triggerPhrases: ExtractTriggerPhrases(s.Description)}
		docs[s.Name] = tokens
	}

	corpus := newCorpus(docs)
	for i := range entries {
		entries[i].vec = corpus.Vector(entries[i].tokens)
	}

	var pairs []Pair
	for i := 0; i < len(entries); i++ {
		for j := i + 1; j < len(entries); j++ {
			cosine := CosineSimilarity(entries[i].vec, entries[j].vec)
			jaccard := JaccardSimilarity(entries[i].tokens, entries[j].tokens)
			combined := cosineWeight*cosine + jaccardWeight*jaccard
			if combined < opts.Threshold {
				continue
			}
			pairs = append(pairs, Pair{
				A:                    entries[i].s,
				B:                    entries[j].s,
				CosineScore:          cosine,
				JaccardScore:         jaccard,
				CombinedScore:        combined,
				SharedTriggerPhrases: sharedTriggerPhrases(entries[i].triggerPhrases, entries[j].triggerPhrases),
			})
		}
	}
	sort.SliceStable(pairs, func(i, j int) bool { return pairs[i].CombinedScore > pairs[j].CombinedScore })
	return pairs
}

func sharedTriggerPhrases(a, b []string) []string {
	bLower := make(map[string]bool, len(b))
	for _, phrase := range b {
		bLower[strings.ToLower(phrase)] = true
	}
	var shared []string
	for _, phrase := range a {
		if bLower[strings.ToLower(phrase)] {
			shared = append(shared, phrase)
		}
	}
	return shared
}
