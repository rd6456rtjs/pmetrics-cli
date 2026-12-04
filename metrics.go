package main

import (
	"regexp"
	"sort"
	"strings"
)

// tokenPattern keeps lowercase words, digits and inner apostrophes so
// contractions count as one token.
var tokenPattern = regexp.MustCompile(`[a-z0-9]+(?:'[a-z]+)?`)

// Prompt is one named piece of text from the collection.
type Prompt struct {
	Name string
	Text string
}

// TokenCount pairs a token with how often it appeared.
type TokenCount struct {
	Token string `json:"token"`
	Count int    `json:"count"`
}

// LengthStats summarises words per prompt across the collection.
type LengthStats struct {
	Prompts    int     `json:"prompts"`
	TotalWords int     `json:"total_words"`
	Mean       float64 `json:"mean_words"`
	Median     float64 `json:"median_words"`
	Min        int     `json:"min_words"`
	Max        int     `json:"max_words"`
}

// Tokenize lowercases the text and splits it into word tokens.
func Tokenize(text string) []string {
	return tokenPattern.FindAllString(strings.ToLower(text), -1)
}

// TokenizeAll flattens every prompt into a single token stream.
func TokenizeAll(prompts []Prompt) []string {
	tokens := make([]string, 0, 256)
	for _, p := range prompts {
		tokens = append(tokens, Tokenize(p.Text)...)
	}
	return tokens
}

// LengthSummary reports word counts per prompt.
func LengthSummary(prompts []Prompt) LengthStats {
	stats := LengthStats{Prompts: len(prompts)}
	if len(prompts) == 0 {
		return stats
	}
	counts := make([]int, len(prompts))
	for i, p := range prompts {
		counts[i] = len(Tokenize(p.Text))
		stats.TotalWords += counts[i]
	}
	sort.Ints(counts)
	stats.Min = counts[0]
	stats.Max = counts[len(counts)-1]
	stats.Mean = float64(stats.TotalWords) / float64(len(counts))
	mid := len(counts) / 2
	if len(counts)%2 == 1 {
		stats.Median = float64(counts[mid])
	} else {
		stats.Median = float64(counts[mid-1]+counts[mid]) / 2
	}
	return stats
}

// Frequencies counts how often each token occurs.
func Frequencies(tokens []string) map[string]int {
	freq := make(map[string]int, len(tokens))
	for _, tok := range tokens {
		freq[tok]++
	}
	return freq
}

// TopTokens returns the most frequent tokens, breaking ties alphabetically.
func TopTokens(tokens []string, limit int) []TokenCount {
	freq := Frequencies(tokens)
	ranked := make([]TokenCount, 0, len(freq))
	for tok, n := range freq {
		ranked = append(ranked, TokenCount{Token: tok, Count: n})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].Count != ranked[j].Count {
			return ranked[i].Count > ranked[j].Count
		}
		return ranked[i].Token < ranked[j].Token
	})
	if limit > 0 && len(ranked) > limit {
		ranked = ranked[:limit]
	}
	return ranked
}

// DistinctRatio is the share of tokens that are unique.
func DistinctRatio(tokens []string) float64 {
	if len(tokens) == 0 {
		return 0
	}
	return float64(len(Frequencies(tokens))) / float64(len(tokens))
}

// RepeatedBigramRate is the share of adjacent token pairs seen more than once.
func RepeatedBigramRate(tokens []string) float64 {
	if len(tokens) < 2 {
		return 0
	}
	seen := make(map[string]int, len(tokens)-1)
	for i := 0; i+1 < len(tokens); i++ {
		seen[tokens[i]+" "+tokens[i+1]]++
	}
	total := 0
	repeated := 0
	for _, n := range seen {
		total += n
		if n > 1 {
			repeated += n
		}
	}
	return float64(repeated) / float64(total)
}
