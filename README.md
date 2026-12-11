# pmetrics-cli

Prompt collections grow quietly: a few templates get reused, a few turn into
walls of text, and nobody notices until quality drops. This small Go CLI reads
a folder of prompts and prints length and repetition numbers so both problems
show up early.

## What it reports

- prompt count, total words, mean, median, min and max words per prompt
- distinct token ratio: unique tokens divided by all tokens
- repeated bigram rate: share of adjacent word pairs seen more than once
- top N tokens by frequency, ties sorted alphabetically

Tokens are lowercased words, digits and inner apostrophes, so "Don't" and
"don't" count as the same token.

## Usage

    go run . --top 10 prompts/

| flag | default | meaning |
| --- | --- | --- |
| --top | 10 | how many frequent tokens to list |
| --json | false | print the whole report as JSON |
| --timeout | 10s | HTTP timeout when the source is a URL |

Sample output for a folder of twelve prompts:

    prompts: 12  words: 1540  mean: 128.3  median: 121.0  min: 40  max: 300
    distinct token ratio: 0.412
    repeated bigram rate: 0.087

## Caveats

- only .txt and .md files are read from a directory
- URL sources are fetched once with a 4 MiB cap and no retries
- metrics are lexical only, nothing is sent to a model

## Tests

    go test ./...

Install with `go install github.com/rd6456rtjs/pmetrics-cli@latest`.
