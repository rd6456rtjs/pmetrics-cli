package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// maxPromptBytes caps how much text one source may contribute.
const maxPromptBytes = 4 << 20

// LoadPrompts reads prompts from a directory of text files or from a URL.
func LoadPrompts(source string, timeout time.Duration) ([]Prompt, error) {
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		return LoadPromptsURL(source, timeout)
	}
	return LoadPromptsDir(source)
}

// LoadPromptsDir reads every .txt and .md file in dir as one prompt.
func LoadPromptsDir(dir string) ([]Prompt, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read prompts dir: %w", err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext == ".txt" || ext == ".md" {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	prompts := make([]Prompt, 0, len(names))
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		prompts = append(prompts, Prompt{Name: name, Text: string(data)})
	}
	return prompts, nil
}

// LoadPromptsURL fetches a newline separated prompt list over HTTP.
func LoadPromptsURL(url string, timeout time.Duration) ([]Prompt, error) {
	client := &http.Client{Timeout: timeout}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetch prompts: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch prompts: unexpected status %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxPromptBytes))
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	prompts := make([]Prompt, 0, 16)
	scanner := bufio.NewScanner(strings.NewReader(string(body)))
	scanner.Buffer(make([]byte, 0, 64*1024), maxPromptBytes)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		prompts = append(prompts, Prompt{Name: fmt.Sprintf("line-%d", len(prompts)+1), Text: line})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan body: %w", err)
	}
	return prompts, nil
}
