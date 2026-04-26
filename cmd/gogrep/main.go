package main

import (
	"fmt"
	"os"

	"github.com/fiificode/gogrep/internal/search"
)

func main() {
    if len(os.Args) < 3 {
        fmt.Println("Usage: gogrep <pattern> <file>")
        os.Exit(1)
    }

    pattern := os.Args[1]
    filePath := os.Args[2]

    matches, err := search.SearchFile(filePath, pattern)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }

    if len(matches) == 0 {
        fmt.Println("No matches found.")
        return
    }

    for _, m := range matches {
        fmt.Printf("%s:%d: %s\n", m.File, m.LineNum, m.Line)
    }
}