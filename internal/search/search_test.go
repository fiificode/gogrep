package search

import (
	"os"
	"testing"
)

func TestSearchFile_BasicMatch(t *testing.T) {
	// Create a temp file with known content
	tmp, err := os.CreateTemp("", "gogrep-test-*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())

	content := "hello world\nfoo bar\nhello again\n"
	tmp.WriteString(content)
	tmp.Close()

	opts := Options{CaseInsensitive: false, ShowLineNumbers: true}
	matches, err := SearchFile(tmp.Name(), "hello", opts)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(matches) != 2 {
		t.Errorf("expected 2 matches, got %d", len(matches))
	}
	if matches[0].LineNum != 1 {
		t.Errorf("expected first match on line 1, got %d", matches[0].LineNum)
	}
	if matches[1].LineNum != 3 {
		t.Errorf("expected second match on line 3, got %d", matches[1].LineNum)
	}
}

func TestSearchFile_CaseInsensitive(t *testing.T) {
	tmp, err := os.CreateTemp("", "gogrep-test-*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())

	tmp.WriteString("Hello World\nfoo bar\nHELLO AGAIN\n")
	tmp.Close()

	opts := Options{CaseInsensitive: true}
	matches, err := SearchFile(tmp.Name(), "hello", opts)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(matches) != 2 {
		t.Errorf("expected 2 matches, got %d", len(matches))
	}
}

func TestSearchFile_NoMatch(t *testing.T) {
	tmp, err := os.CreateTemp("", "gogrep-test-*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())

	tmp.WriteString("nothing to find here\n")
	tmp.Close()

	opts := Options{}
	matches, err := SearchFile(tmp.Name(), "hello", opts)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(matches) != 0 {
		t.Errorf("expected 0 matches, got %d", len(matches))
	}
}

func TestSearchFile_FileNotFound(t *testing.T) {
	opts := Options{}
	_, err := SearchFile("nonexistent-file.txt", "hello", opts)
	if err == nil {
		t.Error("expected an error for missing file, got nil")
	}
}