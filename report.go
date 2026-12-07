package main

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"
)

// Report is the full metric bundle for one collection.
type Report struct {
	Source             string       `json:"source"`
	Length             LengthStats  `json:"length"`
	DistinctTokenRatio float64      `json:"distinct_token_ratio"`
	RepeatedBigramRate float64      `json:"repeated_bigram_rate"`
	TopTokens          []TokenCount `json:"top_tokens"`
}

// BuildReport computes every metric for the given prompts.
func BuildReport(source string, prompts []Prompt, top int) Report {
	tokens := TokenizeAll(prompts)
	return Report{
		Source:             source,
		Length:             LengthSummary(prompts),
		DistinctTokenRatio: DistinctRatio(tokens),
		RepeatedBigramRate: RepeatedBigramRate(tokens),
		TopTokens:          TopTokens(tokens, top),
	}
}

// WriteText prints a human readable summary.
func WriteText(w io.Writer, r Report) error {
	fmt.Fprintf(w, "source: %s\n", r.Source)
	fmt.Fprintf(w, "prompts: %d  words: %d  mean: %.1f  median: %.1f  min: %d  max: %d\n",
		r.Length.Prompts, r.Length.TotalWords, r.Length.Mean, r.Length.Median, r.Length.Min, r.Length.Max)
	fmt.Fprintf(w, "distinct token ratio: %.3f\n", r.DistinctTokenRatio)
	fmt.Fprintf(w, "repeated bigram rate: %.3f\n", r.RepeatedBigramRate)
	if len(r.TopTokens) == 0 {
		return nil
	}
	fmt.Fprintln(w, "\ntop tokens:")
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for i, tc := range r.TopTokens {
		fmt.Fprintf(tw, "  %d.\t%s\t%d\n", i+1, tc.Token, tc.Count)
	}
	return tw.Flush()
}

// WriteJSON prints the report as indented JSON.
func WriteJSON(w io.Writer, r Report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}
