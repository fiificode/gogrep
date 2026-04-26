package main

import (
	"fmt"
	"os"

	"github.com/fiificode/gogrep/internal/search"
)

func main() {
    if len(os.Args) < 3 {
        fmt.Println("Usage: gogrep <pattern> <file|directory>")
        os.Exit(1)
    }

    pattern := os.Args[1]
    target := os.Args[2]

    // Check if target is a file or directory
    info, err := os.Stat(target)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }

    var matches []search.Match

    if info.IsDir() {
        matches, err = search.SearchDir(target, pattern)
    } else {
        matches, err = search.SearchFile(target, pattern)
    }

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