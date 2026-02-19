# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

text-tool-quiz is an interactive CLI tool for learning text processing commands: jq, awk, regex (grep -E), and sed. It presents challenges of increasing difficulty, executes user answers against real tools, and tracks progress.

## Build & Test Commands

```bash
# Build
go build -o text-tool-quiz main.go

# Run tests
go test ./...

# Run a single package's tests
go test ./runner/
go test ./score/
go test ./challenges/

# Run the app
./text-tool-quiz                          # default: jq mode
./text-tool-quiz -mode awk -level hard    # specific mode/difficulty
./text-tool-quiz -list                    # list challenges
./text-tool-quiz -reset                   # reset progress
```

Requires Go 1.24+ and system tools: `jq`, `awk`, `grep`, `sed`.

## Architecture

```
main.go          → Entry point, flag parsing, tool validation, challenge filtering
challenges/      → Challenge definitions (one file per mode: awk.go, regex.go, sed.go, challenges.go for jq)
runner/          → Executes user answers via subprocess (jq/awk/grep/sed), compares normalized output
score/           → Persists progress to ~/.text-tool-quiz/scores.json
manual/          → Built-in reference docs searchable by keyword and mode
ui/              → Interactive readline loop with colored output, hint/skip/solution/manual commands
```

**Data flow:** main.go validates tools (runner) → loads progress (score) → filters challenges → starts interactive loop (ui) → on each attempt, runs answer (runner) and updates progress (score).

## Key Patterns

- **Challenge registration:** Each mode file (e.g., `challenges/awk.go`) uses `init()` to append to the global `challenges.All` slice.
- **Challenge IDs:** Format is `mode-difficulty-number` (e.g., `jq-e1`, `awk-m3`, `sed-h6`). 72 total: 18 per mode (6 easy, 6 medium, 6 hard).
- **Output comparison:** `runner.Compare()` normalizes whitespace and line endings before comparing. For regex mode, grep exit code 1 (no match) is not treated as an error.
- **Command timeout:** 2 seconds hard-coded per subprocess execution.
- **Dependencies:** Only two external: `chzyer/readline` (input) and `fatih/color` (terminal colors).
