package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "pmetrics:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("pmetrics", flag.ContinueOnError)
	fs.SetOutput(stderr)
	top := fs.Int("top", 10, "how many top tokens to print")
	asJSON := fs.Bool("json", false, "print the report as JSON")
	timeout := fs.Duration("timeout", 10*time.Second, "HTTP timeout for URL sources")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: pmetrics [flags] <prompts-dir|url>")
	}
	if *top < 1 {
		return fmt.Errorf("--top must be at least 1")
	}
	source := fs.Arg(0)
	prompts, err := LoadPrompts(source, *timeout)
	if err != nil {
		return err
	}
	if len(prompts) == 0 {
		return fmt.Errorf("no .txt or .md prompts found in %s", source)
	}
	report := BuildReport(source, prompts, *top)
	if *asJSON {
		return WriteJSON(stdout, report)
	}
	return WriteText(stdout, report)
}
