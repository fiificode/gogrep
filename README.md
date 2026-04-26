# gogrep

A fast, concurrent file search tool written in Go — inspired by `grep`.

## Features

- 🔍 Search for patterns across files and directories
- ⚡ Concurrent file searching using goroutines and a worker pool
- 🔠 Case-insensitive search with `-i`
- 🎨 Colored output with match highlighting
- 📁 Recursive directory search with `-r`
- 🔢 Line number display with `-n`

## Installation

```bash
git clone https://github.com/yourusername/gogrep.git
cd gogrep
make install
```

## Usage

```bash
# Search in a single file
gogrep hello sample.txt

# Case-insensitive search
gogrep -i HELLO sample.txt

# Recursive search across a directory
gogrep -r hello ./mydir

# Combined flags
gogrep -r -i -n hello ./mydir
```

## Flags

| Flag | Default | Description                    |
| ---- | ------- | ------------------------------ |
| `-i` | false   | Case-insensitive search        |
| `-n` | true    | Show line numbers              |
| `-r` | false   | Recursively search directories |

## Architecture

gogrep/
├── cmd/gogrep/ # Entry point — flag parsing and orchestration
├── internal/
│ ├── search/ # Core search logic with concurrent worker pool
│ └── output/ # Colored terminal output formatting
├── Makefile # Build, test, lint, install targets
└── README.md

## Running Tests

```bash
make test
```

## How It Works

gogrep uses a **worker pool pattern** to search files concurrently:

1. `filepath.Walk` collects all file paths in the target directory
2. File paths are fed into a buffered `fileCh` channel
3. 10 goroutines pull from `fileCh` and search files in parallel
4. Results are sent to `resultCh` and collected in the main goroutine
5. A `sync.WaitGroup` ensures all workers finish before results are assembled

This approach makes gogrep significantly faster than sequential search on directories with many files.
