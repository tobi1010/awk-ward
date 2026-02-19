# Bubble Tea UI Design

**Date:** 2026-02-19
**Status:** Approved

## Overview

Add a full-app Bubble Tea TUI as an opt-in alternative to the existing readline-based UI. Activated via a `-tui` flag. The existing UI remains the default and is untouched.

## Architecture

Single Bubble Tea model (`ui/tui.go`) with a `screen` enum and inline state. No sub-models or nested composition.

### Model Fields

```go
type screen int
const (
    screenMode screen = iota
    screenChallenge
    screenSummary
)

type model struct {
    screen        screen
    cursor        int                  // mode selector position
    mode          string
    challengeList []challenges.Challenge
    sb            *score.ScoreBoard
    currentIdx    int
    input         textinput.Model      // bubbles/textinput
    feedback      string               // last attempt result
    showHint      bool
    showSolution  bool
    manResult     string               // output from man <kw>
    quitting      bool
}
```

## Screens

### 1. Mode Select
- Arrow keys (up/down) navigate 4 modes: jq, awk, sed, regex
- Enter confirms selection, loads challenges, transitions to challenge screen
- q / Ctrl+C quits

### 2. Challenge Screen
- Header: challenge number, total, difficulty, title
- Description paragraph
- Input data block (labelled "Input:" or "Input JSON:")
- Inline feedback area (correct/incorrect, expected vs actual output)
- Hint / solution shown inline when requested
- Text input box at the bottom with mode-appropriate prompt (`jq>`, `awk>`, etc.)
- Commands typed into the input box: `hint`, `skip`, `solution`, `man <kw>`, `quit`/`q`
- Auto-advances on correct answer; stays on incorrect

### 3. Summary Screen
- Shows solved/total and hints used
- Congratulations message if all challenges completed
- Press q to quit

## Dependencies

Add to `go.mod`:
- `github.com/charmbracelet/bubbletea` — core TUI framework
- `github.com/charmbracelet/bubbles` — textinput component
- `github.com/charmbracelet/lipgloss` — minimal styling (borders, padding)

## Entry Point Change

`main.go` gets a `-tui` bool flag. When set:
- Skip `ui.SelectMode()` (mode is chosen inside the TUI)
- Call `ui.RunTUI(challengesByMode, sb)` instead of `ui.RunInteractive(...)`

## Files Changed

| File | Change |
|------|--------|
| `ui/tui.go` | New — full Bubble Tea model/view/update |
| `main.go` | Add `-tui` flag, conditional TUI entry point |
| `go.mod` / `go.sum` | Add bubbletea, bubbles, lipgloss |
