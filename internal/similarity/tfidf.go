package similarity

import (
	"math"
)

// Corpus holds per-skill token frequencies and document frequencies for a
// set of skills, used to compute TF-IDF vectors.
type Corpus struct {
	docs map[string][]string // skill name -> tokens
	df   map[string]int      // token -> number of docs containing it
	n    int
}

// newCorpus builds a Corpus from already-tokenized per-skill documents, so
// callers that need the tokens for other purposes (e.g. Jaccard scoring)
// don't have to tokenize each description a second time to build the
// corpus.
func newCorpus(docs map[string][]string) *Corpus {
	c := &Corpus{
		docs: docs,
		df:   make(map[string]int),
		n:    len(docs),
	}
	for _, tokens := range docs {
		for _, tok := range uniqueStrings(tokens) {
			c.df[tok]++
		}
	}
	return c
}

// Vector returns the TF-IDF weight of every token in tokens, given this
// corpus's document frequencies. idf = ln(N / (1+df)) + 1, so an unseen
// token still gets a positive (not undefined) weight.
func (c *Corpus) Vector(tokens []string) map[string]float64 {
	tf := make(map[string]int, len(tokens))
	for _, tok := range tokens {
		tf[tok]++
	}
	vec := make(map[string]float64, len(tf))
	for tok, count := range tf {
		idf := math.Log(float64(c.n)/(1+float64(c.df[tok]))) + 1
		vec[tok] = float64(count) * idf
	}
	return vec
}

// CosineSimilarity returns the cosine similarity between two sparse
// TF-IDF vectors, in [0, 1] for non-negative weights.
func CosineSimilarity(a, b map[string]float64) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	var dot, normA, normB float64
	for tok, va := range a {
		normA += va * va
		if vb, ok := b[tok]; ok {
			dot += va * vb
		}
	}
	for _, vb := range b {
		normB += vb * vb
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

// JaccardSimilarity returns |A∩B| / |A∪B| over deduplicated token sets.
func JaccardSimilarity(a, b []string) float64 {
	setA := toSet(a)
	setB := toSet(b)
	if len(setA) == 0 && len(setB) == 0 {
		return 0
	}
	intersection := 0
	for tok := range setA {
		if setB[tok] {
			intersection++
		}
	}
	union := len(setA) + len(setB) - intersection
	if union == 0 {
		return 0
	}
	return float64(intersection) / float64(union)
}

func toSet(tokens []string) map[string]bool {
	set := make(map[string]bool, len(tokens))
	for _, t := range tokens {
		set[t] = true
	}
	return set
}

func uniqueStrings(tokens []string) []string {
	set := toSet(tokens)
	out := make([]string, 0, len(set))
	for t := range set {
		out = append(out, t)
	}
	return out
}
