package search

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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

    // Normalize pattern once if case-insensitive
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

// SearchDir recursively walks a directory and searches all files for a pattern
func SearchDir(dirPath, pattern string, opts Options) ([]Match, error) {
    var allMatches []Match

    err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
        if err != nil {
            return err
        }

        if info.IsDir() {
            return nil
        }

        if shouldSkip(path) {
            return nil
        }

        matches, err := SearchFile(path, pattern, opts)
        if err != nil {
            fmt.Fprintf(os.Stderr, "warning: skipping %s: %v\n", path, err)
            return nil
        }

        allMatches = append(allMatches, matches...)
        return nil
    })

    return allMatches, err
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
        ".tar": true, ".gz":  true, ".mp4": true, ".mp3":  true,
    }

    return skipExts[strings.ToLower(filepath.Ext(path))]
}