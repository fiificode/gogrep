package search

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Options holds the search configuration from CLI flags
type Options struct {
	CaseInsensitive bool
	ShowLineNumbers bool
	Recursive       bool
}

// Match represents a single line that matched the search pattern
type Match struct {
	File    string
	LineNum int
	Line    string
}

// SearchFile searches for a pattern in a single file and returns all matches
func SearchFile(filePath, pattern string, opts Options) ([]Match, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("could not open file: %w", err)
	}
	defer file.Close()

	var matches []Match
	lineNum := 0

	searchPattern := pattern
	if opts.CaseInsensitive {
		searchPattern = strings.ToLower(pattern)
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		searchLine := line
		if opts.CaseInsensitive {
			searchLine = strings.ToLower(line)
		}

		if strings.Contains(searchLine, searchPattern) {
			matches = append(matches, Match{
				File:    filePath,
				LineNum: lineNum,
				Line:    line,
			})
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return matches, nil
}

// SearchDir recursively walks a directory and searches all files concurrently
func SearchDir(dirPath, pattern string, opts Options) ([]Match, error) {
	// Step 1: Collect all file paths first
	var filePaths []string
	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && !shouldSkip(path) {
			filePaths = append(filePaths, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Step 2: Set up concurrency primitives
	const maxWorkers = 10                        // limit goroutines to avoid overwhelming the OS
	fileCh := make(chan string, len(filePaths))   // channel to feed file paths to workers
	resultCh := make(chan []Match, len(filePaths)) // channel to collect results
	var wg sync.WaitGroup

	// Step 3: Launch worker goroutines
	for i := 0; i < maxWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range fileCh { // each worker pulls files from the channel
				matches, err := SearchFile(path, pattern, opts)
				if err != nil {
					fmt.Fprintf(os.Stderr, "warning: skipping %s: %v\n", path, err)
					continue
				}
				resultCh <- matches
			}
		}()
	}

	// Step 4: Feed all file paths into the channel, then close it
	for _, path := range filePaths {
		fileCh <- path
	}
	close(fileCh) // signals workers that there's no more work

	// Step 5: Wait for all workers to finish, then close results channel
	// Done in a separate goroutine so we can read results concurrently below
	go func() {
		wg.Wait()
		close(resultCh)
	}()

	// Step 6: Collect all results
	var allMatches []Match
	for matches := range resultCh {
		allMatches = append(allMatches, matches...)
	}

	return allMatches, nil
}

// shouldSkip returns true for files we don't want to search
func shouldSkip(path string) bool {
	name := filepath.Base(path)
	if strings.HasPrefix(name, ".") {
		return true
	}

	skipExts := map[string]bool{
		".exe": true, ".bin": true, ".jpg": true, ".jpeg": true,
		".png": true, ".gif": true, ".pdf": true, ".zip": true,
		".tar": true, ".gz": true, ".mp4": true, ".mp3": true,
	}

	return skipExts[strings.ToLower(filepath.Ext(path))]
}