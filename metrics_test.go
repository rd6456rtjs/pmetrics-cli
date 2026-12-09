package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestTokenizeKeepsContractions(t *testing.T) {
	got := Tokenize("Don't stop, don't STOP!")
	want := []string{"don't", "stop", "don't", "stop"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestLengthSummaryOddCount(t *testing.T) {
	prompts := []Prompt{
		{Name: "a", Text: "one two three"},
		{Name: "b", Text: "four five"},
		{Name: "c", Text: "six"},
	}
	stats := LengthSummary(prompts)
	if stats.TotalWords != 6 || stats.Min != 1 || stats.Max != 3 {
		t.Fatalf("unexpected totals: %+v", stats)
	}
	if stats.Mean != 2 || stats.Median != 2 {
		t.Fatalf("unexpected averages: %+v", stats)
	}
}

func TestLengthSummaryEvenCount(t *testing.T) {
	prompts := []Prompt{
		{Name: "a", Text: "one two"},
		{Name: "b", Text: "three four five six"},
	}
	if got := LengthSummary(prompts).Median; got != 3 {
		t.Fatalf("median = %v want 3", got)
	}
}

func TestTopTokensBreaksTiesAlphabetically(t *testing.T) {
	got := TopTokens([]string{"b", "a", "b", "a", "c"}, 2)
	want := []TokenCount{{Token: "a", Count: 2}, {Token: "b", Count: 2}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestDistinctRatio(t *testing.T) {
	if got := DistinctRatio([]string{"a", "a", "b"}); got < 0.666 || got > 0.667 {
		t.Fatalf("ratio = %v", got)
	}
	if got := DistinctRatio(nil); got != 0 {
		t.Fatalf("empty ratio = %v", got)
	}
}

func TestRepeatedBigramRate(t *testing.T) {
	got := RepeatedBigramRate([]string{"a", "b", "a", "b"})
	if got < 0.666 || got > 0.667 {
		t.Fatalf("rate = %v", got)
	}
	if got := RepeatedBigramRate([]string{"solo"}); got != 0 {
		t.Fatalf("short rate = %v", got)
	}
}

func TestLoadPromptsDirSkipsOtherFiles(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"a.txt":  "first prompt",
		"b.md":   "second prompt",
		"c.json": "ignored",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	prompts, err := LoadPrompts(dir, time.Second)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(prompts) != 2 {
		t.Fatalf("got %d prompts want 2", len(prompts))
	}
	if prompts[0].Name != "a.txt" || prompts[1].Name != "b.md" {
		t.Fatalf("unexpected order: %v", prompts)
	}
}
