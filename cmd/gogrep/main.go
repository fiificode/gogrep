package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/fiificode/gogrep/internal/output"
	"github.com/fiificode/gogrep/internal/search"
)

func main() {
	caseInsensitive := flag.Bool("i", false, "Case-insensitive search")
	showLineNumbers := flag.Bool("n", true, "Show line numbers")
	recursive := flag.Bool("r", false, "Recursively search directories")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: gogrep [flags] <pattern> <file|directory>\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  gogrep hello sample.txt\n")
		fmt.Fprintf(os.Stderr, "  gogrep -i hello sample.txt\n")
		fmt.Fprintf(os.Stderr, "  gogrep -r -i hello ./mydir\n")
	}

	flag.Parse()

	args := flag.Args()
	if len(args) < 2 {
		flag.Usage()
		os.Exit(1)
	}

	pattern := args[0]
	target := args[1]

	opts := search.Options{
		CaseInsensitive: *caseInsensitive,
		ShowLineNumbers: *showLineNumbers,
		Recursive:       *recursive,
	}

	info, err := os.Stat(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	var matches []search.Match

	if info.IsDir() {
		if !opts.Recursive {
			fmt.Fprintf(os.Stderr, "Error: %s is a directory. Use -r to search recursively.\n", target)
			os.Exit(1)
		}
		matches, err = search.SearchDir(target, pattern, opts)
	} else {
		matches, err = search.SearchFile(target, pattern, opts)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if len(matches) == 0 {
		output.PrintNoMatches()
		return
	}

	// Track unique files for summary
	filesSeen := make(map[string]bool)
	for _, m := range matches {
		output.PrintMatch(m.File, m.LineNum, m.Line, pattern, opts.ShowLineNumbers, opts.CaseInsensitive)
		filesSeen[m.File] = true
	}

	output.PrintSummary(len(matches), len(filesSeen))
}