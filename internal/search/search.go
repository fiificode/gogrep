package search

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Match represents a single line that matched the search pattern
type Match struct {
    File    string
    LineNum int
    Line    string
}

// SearchFile searches for a pattern in a single file and returns all matches
func SearchFile(filePath, pattern string) ([]Match, error) {
    file, err := os.Open(filePath)
    if err != nil {
        return nil, fmt.Errorf("could not open file: %w", err)
    }
    defer file.Close()

    var matches []Match
    lineNum := 0

    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        lineNum++
        line := scanner.Text()
        if strings.Contains(line, pattern) {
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