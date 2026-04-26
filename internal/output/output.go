package output

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
)

// Define reusable color styles
var (
	fileColor    = color.New(color.FgMagenta, color.Bold)
	lineNumColor = color.New(color.FgYellow)
	matchColor   = color.New(color.FgRed, color.Bold)
	noMatchColor = color.New(color.FgWhite)
)

// PrintMatch prints a single match with colored output
func PrintMatch(file string, lineNum int, line, pattern string, showLineNumbers, caseInsensitive bool) {
	// Print filename
	fileColor.Printf("%s", file)
	fmt.Print(":")

	// Print line number if enabled
	if showLineNumbers {
		lineNumColor.Printf("%d", lineNum)
		fmt.Print(":")
	}

	// Print line with match highlighted
	fmt.Printf(" %s\n", highlightMatch(line, pattern, caseInsensitive))
}

// PrintSummary prints a summary line at the end
func PrintSummary(matchCount, fileCount int) {
	fmt.Println()
	color.New(color.FgGreen, color.Bold).Printf("✔ %d match(es) found across %d file(s)\n", matchCount, fileCount)
}

// PrintNoMatches prints a styled no-results message
func PrintNoMatches() {
	color.New(color.FgYellow).Println("✘ No matches found.")
}

// highlightMatch wraps matched portions of the line in red+bold
func highlightMatch(line, pattern string, caseInsensitive bool) string {
	searchLine := line
	searchPattern := pattern
	if caseInsensitive {
		searchLine = strings.ToLower(line)
		searchPattern = strings.ToLower(pattern)
	}

	var result strings.Builder
	remaining := line
	remainingLower := searchLine

	for {
		idx := strings.Index(remainingLower, searchPattern)
		if idx == -1 {
			// No more matches — append the rest as normal text
			noMatchColor.Fprint(&result, remaining)
			break
		}

		// Append text before the match normally
		noMatchColor.Fprint(&result, remaining[:idx])

		// Append the matched portion in red+bold
		matchColor.Fprint(&result, remaining[idx:idx+len(pattern)])

		// Advance past the match
		remaining = remaining[idx+len(pattern):]
		remainingLower = remainingLower[idx+len(pattern):]
	}

	return result.String()
}