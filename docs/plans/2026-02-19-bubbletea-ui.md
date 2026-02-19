# Bubble Tea UI Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add a full-app Bubble Tea TUI activated via `-tui`, keeping the existing readline UI as default.

**Architecture:** Single `tuiModel` struct with a `screen` enum (mode-select, challenge, summary). A `viewport` component scrolls the challenge content area; a `textinput` component handles answers. Commands (`hint`, `skip`, `solution`, `man <kw>`, `quit`) are parsed from the same input box. Runner calls are dispatched as async Bubble Tea commands to avoid blocking the event loop.

**Tech Stack:** `charmbracelet/bubbletea`, `charmbracelet/bubbles` (textinput + viewport), `charmbracelet/lipgloss`

---

### Task 1: Add Bubble Tea dependencies

**Files:**
- Modify: `go.mod`, `go.sum` (via `go get`)

**Step 1: Install the three Charm packages**

```bash
go get github.com/charmbracelet/bubbletea@latest
go get github.com/charmbracelet/bubbles@latest
go get github.com/charmbracelet/lipgloss@latest
```

**Step 2: Verify go.mod lists all three**

```bash
grep charmbracelet go.mod
```

Expected output (versions may differ):
```
github.com/charmbracelet/bubbles v0.21.0
github.com/charmbracelet/bubbletea v1.3.4
github.com/charmbracelet/lipgloss v1.1.0
```

**Step 3: Commit**

```bash
git add go.mod go.sum
git commit -m "chore: add charmbracelet/bubbletea, bubbles, lipgloss"
```

---

### Task 2: Create ui/tui_test.go with model state tests

**Files:**
- Create: `ui/tui_test.go`

**Step 1: Write the failing tests**

```go
package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/tobi1010/jq-trainer/challenges"
	"github.com/tobi1010/jq-trainer/score"
)

func newTestScoreboard() *score.ScoreBoard {
	return &score.ScoreBoard{Challenges: make(map[string]*score.Stats)}
}

func TestNewModel_InitialState(t *testing.T) {
	m := newModel(newTestScoreboard())
	if m.screen != screenMode {
		t.Fatalf("expected screenMode, got %v", m.screen)
	}
	if m.cursor != 0 {
		t.Fatalf("expected cursor 0, got %d", m.cursor)
	}
}

func TestModeSelect_CursorDown(t *testing.T) {
	m := newModel(newTestScoreboard())
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	m3 := m2.(tuiModel)
	if m3.cursor != 1 {
		t.Fatalf("expected cursor 1 after down, got %d", m3.cursor)
	}
}

func TestModeSelect_CursorBounded(t *testing.T) {
	m := newModel(newTestScoreboard())
	// press up at top — cursor should stay at 0
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m3 := m2.(tuiModel)
	if m3.cursor != 0 {
		t.Fatalf("expected cursor to stay at 0, got %d", m3.cursor)
	}
}

func TestModeSelect_EnterTransitionsToChallenge(t *testing.T) {
	m := newModel(newTestScoreboard())
	// cursor 0 = "jq"; jq must be on PATH for this test
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m3 := m2.(tuiModel)
	if m3.modeErr != "" {
		t.Skipf("jq not available: %s", m3.modeErr)
	}
	if m3.screen != screenChallenge {
		t.Fatalf("expected screenChallenge, got %v", m3.screen)
	}
	if m3.mode != "jq" {
		t.Fatalf("expected mode jq, got %s", m3.mode)
	}
}

func TestChallenge_HintCommand(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenChallenge
	m.mode = "jq"
	m.challengeList = challenges.ByMode("jq")
	m.currentIdx = 0
	m.input.SetValue("hint")

	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m3 := m2.(tuiModel)
	if !m3.showHint {
		t.Fatal("expected showHint to be true after 'hint' command")
	}
	if m3.input.Value() != "" {
		t.Fatal("expected input to be cleared after command")
	}
}

func TestChallenge_SkipAdvancesIndex(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenChallenge
	m.mode = "jq"
	m.challengeList = challenges.ByMode("jq")
	m.currentIdx = 0
	m.input.SetValue("skip")

	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m3 := m2.(tuiModel)
	if m3.currentIdx != 1 {
		t.Fatalf("expected currentIdx 1 after skip, got %d", m3.currentIdx)
	}
}

func TestHandleResult_CorrectAdvances(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenChallenge
	m.mode = "jq"
	m.challengeList = challenges.ByMode("jq")
	m.currentIdx = 0

	m2, _ := m.Update(runResultMsg{match: true})
	m3 := m2.(tuiModel)
	if m3.currentIdx != 1 {
		t.Fatalf("expected currentIdx 1 after correct answer, got %d", m3.currentIdx)
	}
}

func TestHandleResult_WrongSetsFeedback(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenChallenge
	m.mode = "jq"
	m.challengeList = challenges.ByMode("jq")
	m.currentIdx = 0

	m2, _ := m.Update(runResultMsg{
		match:       false,
		userRes:     runner.Result{Output: "wrong\n"},
		expectedRes: runner.Result{Output: "right\n"},
	})
	m3 := m2.(tuiModel)
	if m3.feedback == "" {
		t.Fatal("expected feedback to be set after wrong answer")
	}
	if m3.screen != screenChallenge {
		t.Fatal("expected to stay on challenge screen after wrong answer")
	}
}
```

Note: the last test references `runner` — add `"github.com/tobi1010/jq-trainer/runner"` to the import block.

**Step 2: Run tests to confirm they fail (tui.go doesn't exist yet)**

```bash
go test ./ui/ -run TestNewModel -v
```

Expected: compile error — `newModel`, `tuiModel`, `screenMode` undefined.

---

### Task 3: Create ui/tui.go — model, types, and mode-select screen

**Files:**
- Create: `ui/tui.go`

**Step 1: Write the file**

```go
package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/tobi1010/jq-trainer/challenges"
	"github.com/tobi1010/jq-trainer/manual"
	"github.com/tobi1010/jq-trainer/runner"
	"github.com/tobi1010/jq-trainer/score"
)

// ── Styles ────────────────────────────────────────────────────────────────────

var (
	tuiTitleStyle    = lipgloss.NewStyle().Bold(true)
	tuiHeaderStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))
	tuiCorrectStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Bold(true)
	tuiWrongStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Bold(true)
	tuiHintStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	tuiDimStyle      = lipgloss.NewStyle().Faint(true)
	tuiCodeStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	tuiSelectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("5")).Bold(true)
	tuiErrorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
)

// ── Screen enum ───────────────────────────────────────────────────────────────

type screen int

const (
	screenMode screen = iota
	screenChallenge
	screenSummary
)

// ── Message types ─────────────────────────────────────────────────────────────

type runResultMsg struct {
	match       bool
	userRes     runner.Result
	expectedRes runner.Result
}

// ── Model ─────────────────────────────────────────────────────────────────────

type tuiModel struct {
	screen        screen
	cursor        int
	mode          string
	modeErr       string
	challengeList []challenges.Challenge
	sb            *score.ScoreBoard
	currentIdx    int
	input         textinput.Model
	vp            viewport.Model
	feedback      string
	showHint      bool
	showSolution  bool
	manResult     string
	width         int
	height        int
	ready         bool
}

var modeOptions = []struct {
	key  string
	desc string
}{
	{"jq", "JSON processor"},
	{"awk", "Text processing"},
	{"sed", "Stream editor"},
	{"regex", "Regular expressions"},
}

func newModel(sb *score.ScoreBoard) tuiModel {
	ti := textinput.New()
	ti.Placeholder = "type your answer…"
	ti.Focus()
	return tuiModel{
		screen: screenMode,
		sb:     sb,
		input:  ti,
	}
}

// ── Init ──────────────────────────────────────────────────────────────────────

func (m tuiModel) Init() tea.Cmd {
	return textinput.Blink
}

// ── Update ────────────────────────────────────────────────────────────────────

func (m tuiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		if !m.ready {
			m.vp = viewport.New(msg.Width, m.viewportHeight())
			m.ready = true
		} else {
			m.vp.Width = msg.Width
			m.vp.Height = m.viewportHeight()
		}
		if m.screen == screenChallenge {
			m.vp.SetContent(m.challengeContent())
		}
		return m, nil

	case runResultMsg:
		return m.handleResult(msg)

	case tea.KeyMsg:
		switch m.screen {
		case screenMode:
			return m.updateModeSelect(msg)
		case screenChallenge:
			return m.updateChallenge(msg)
		case screenSummary:
			if msg.String() == "q" || msg.String() == "ctrl+c" {
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

func (m tuiModel) viewportHeight() int {
	h := m.height - 6 // header + blank + input + statusline + 2 padding
	if h < 5 {
		h = 5
	}
	return h
}

// updateModeSelect handles key events on the mode selection screen.
func (m tuiModel) updateModeSelect(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
			m.modeErr = ""
		}
	case "down", "j":
		if m.cursor < len(modeOptions)-1 {
			m.cursor++
			m.modeErr = ""
		}
	case "enter", " ":
		selectedMode := modeOptions[m.cursor].key
		if err := runner.CheckTool(selectedMode); err != nil {
			m.modeErr = err.Error()
			return m, nil
		}
		m.mode = selectedMode
		m.modeErr = ""
		m.challengeList = challenges.ByMode(m.mode)

		// resume from first unsolved challenge
		m.currentIdx = len(m.challengeList) // default: all solved
		for i, c := range m.challengeList {
			if !m.sb.IsSolved(c.ID) {
				m.currentIdx = i
				break
			}
		}
		if m.currentIdx >= len(m.challengeList) {
			m.screen = screenSummary
			return m, nil
		}

		m.input.Prompt = promptForMode(m.mode) + " "
		m.input.SetValue("")
		m.feedback = ""
		m.showHint = false
		m.showSolution = false
		m.manResult = ""
		m.screen = screenChallenge

		if m.ready {
			m.vp.SetContent(m.challengeContent())
			m.vp.GotoTop()
		}
	}
	return m, nil
}

// updateChallenge handles key events on the challenge screen.
func (m tuiModel) updateChallenge(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit

	case "pgup", "pgdown":
		var cmd tea.Cmd
		m.vp, cmd = m.vp.Update(msg)
		return m, cmd

	case "enter":
		input := strings.TrimSpace(m.input.Value())
		if input == "" {
			return m, nil
		}
		m.feedback = ""
		m.showHint = false
		m.showSolution = false
		m.manResult = ""

		switch input {
		case "quit", "q":
			return m, tea.Quit
		case "skip", "next":
			m.input.SetValue("")
			return m.advanceChallenge()
		case "hint":
			c := m.challengeList[m.currentIdx]
			m.sb.RecordHint(c.ID)
			m.showHint = true
			m.input.SetValue("")
			m.vp.SetContent(m.challengeContent())
			m.vp.GotoTop()
			return m, nil
		case "solution", "solve":
			c := m.challengeList[m.currentIdx]
			m.sb.RecordHint(c.ID)
			m.showSolution = true
			m.input.SetValue("")
			m.vp.SetContent(m.challengeContent())
			m.vp.GotoTop()
			return m, nil
		case "man":
			m.manResult = manTopicsStr(m.mode)
			m.input.SetValue("")
			m.vp.SetContent(m.challengeContent())
			m.vp.GotoTop()
			return m, nil
		}

		if strings.HasPrefix(input, "man ") {
			keyword := strings.TrimSpace(input[4:])
			m.manResult = manSearchStr(m.mode, keyword)
			m.input.SetValue("")
			m.vp.SetContent(m.challengeContent())
			m.vp.GotoTop()
			return m, nil
		}

		// Run the comparison as an async command so it doesn't block the event loop.
		c := m.challengeList[m.currentIdx]
		m.input.SetValue("")
		return m, func() tea.Msg {
			match, userRes, expectedRes := runner.Compare(m.mode, input, c.Expected, c.Input)
			return runResultMsg{match: match, userRes: userRes, expectedRes: expectedRes}
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m tuiModel) handleResult(msg runResultMsg) (tea.Model, tea.Cmd) {
	c := m.challengeList[m.currentIdx]
	m.sb.Record(c.ID, msg.match)
	_ = m.sb.Save()

	if msg.match {
		m.feedback = "correct"
		m.vp.SetContent(m.challengeContent())
		return m.advanceChallenge()
	}

	if msg.userRes.Err != nil {
		m.feedback = "error:" + strings.TrimSpace(msg.userRes.Stderr)
	} else {
		m.feedback = "wrong:" + strings.TrimSpace(msg.expectedRes.Output) + "||" + strings.TrimSpace(msg.userRes.Output)
	}
	m.vp.SetContent(m.challengeContent())
	return m, nil
}

func (m tuiModel) advanceChallenge() (tea.Model, tea.Cmd) {
	m.currentIdx++
	for m.currentIdx < len(m.challengeList) && m.sb.IsSolved(m.challengeList[m.currentIdx].ID) {
		m.currentIdx++
	}
	m.feedback = ""
	m.showHint = false
	m.showSolution = false
	m.manResult = ""
	m.input.SetValue("")

	if m.currentIdx >= len(m.challengeList) {
		m.screen = screenSummary
		return m, nil
	}
	if m.ready {
		m.vp.SetContent(m.challengeContent())
		m.vp.GotoTop()
	}
	return m, nil
}

// ── View ──────────────────────────────────────────────────────────────────────

func (m tuiModel) View() string {
	if !m.ready {
		return "Loading…\n"
	}
	switch m.screen {
	case screenMode:
		return m.viewModeSelect()
	case screenChallenge:
		return m.viewChallenge()
	case screenSummary:
		return m.viewSummary()
	}
	return ""
}

func (m tuiModel) viewModeSelect() string {
	var b strings.Builder
	b.WriteString("\n")
	b.WriteString(tuiTitleStyle.Render("  jq-trainer") + "\n\n")
	b.WriteString("  Select a training mode:\n\n")
	for i, opt := range modeOptions {
		if i == m.cursor {
			b.WriteString(tuiSelectedStyle.Render("  ▶ "+opt.key) + "   " + opt.desc + "\n")
		} else {
			b.WriteString("    " + opt.key + "   " + opt.desc + "\n")
		}
	}
	if m.modeErr != "" {
		b.WriteString("\n" + tuiErrorStyle.Render("  "+m.modeErr) + "\n")
	}
	b.WriteString("\n" + tuiDimStyle.Render("  ↑/↓  navigate   enter  select   q  quit"))
	return b.String()
}

func (m tuiModel) viewChallenge() string {
	header := tuiHeaderStyle.Render(m.challengeHeader())
	statusLine := tuiDimStyle.Render("  hint · skip · solution · man <kw> · quit   pgup/pgdn scroll")
	return header + "\n" + m.vp.View() + "\n" + m.input.View() + "\n" + statusLine
}

func (m tuiModel) challengeHeader() string {
	if m.currentIdx >= len(m.challengeList) {
		return ""
	}
	c := m.challengeList[m.currentIdx]
	total := len(m.challengeList)
	return fmt.Sprintf(" Challenge %d/%d  [%s]  %s", m.currentIdx+1, total, c.Difficulty, m.mode)
}

func (m tuiModel) challengeContent() string {
	if m.currentIdx >= len(m.challengeList) {
		return ""
	}
	c := m.challengeList[m.currentIdx]
	var b strings.Builder

	b.WriteString("\n")
	b.WriteString(tuiTitleStyle.Render(" "+c.Title) + "\n")
	b.WriteString(" " + c.Description + "\n\n")
	b.WriteString(tuiCodeStyle.Render(" "+inputLabel(m.mode)) + "\n")
	for _, line := range strings.Split(c.Input, "\n") {
		b.WriteString("   " + line + "\n")
	}
	b.WriteString("\n")

	switch {
	case m.feedback == "correct":
		b.WriteString(tuiCorrectStyle.Render(" ✅ Correct!") + "\n\n")
	case strings.HasPrefix(m.feedback, "error:"):
		b.WriteString(tuiWrongStyle.Render(" ❌ Error: "+m.feedback[6:]) + "\n\n")
	case strings.HasPrefix(m.feedback, "wrong:"):
		parts := strings.SplitN(m.feedback[6:], "||", 2)
		b.WriteString(tuiWrongStyle.Render(" ❌ Incorrect.") + "\n")
		b.WriteString("   Expected: " + tuiCodeStyle.Render(parts[0]) + "\n")
		if len(parts) > 1 {
			b.WriteString("   Got:      " + tuiWrongStyle.Render(parts[1]) + "\n")
		}
		b.WriteString("\n")
	}

	if m.showHint {
		b.WriteString(tuiHintStyle.Render(" 💡 Hint: "+c.Hint) + "\n\n")
	}
	if m.showSolution {
		b.WriteString(tuiHintStyle.Render(" 📖 Solution: "+c.Expected) + "\n")
		b.WriteString(tuiHintStyle.Render("    "+c.Explanation) + "\n\n")
	}
	if m.manResult != "" {
		b.WriteString("\n" + m.manResult + "\n")
	}

	return b.String()
}

func (m tuiModel) viewSummary() string {
	_, solved, hints := m.sb.Summary()
	total := len(m.challengeList)
	var b strings.Builder
	b.WriteString("\n\n")
	b.WriteString(tuiTitleStyle.Render("  Session Summary") + "\n\n")
	b.WriteString(fmt.Sprintf("  Solved:     %d/%d\n", solved, total))
	b.WriteString(fmt.Sprintf("  Hints used: %d\n", hints))
	if solved >= total && total > 0 {
		b.WriteString("\n" + tuiCorrectStyle.Render(fmt.Sprintf("  🎉 All %s challenges completed!", m.mode)) + "\n")
	}
	b.WriteString("\n" + tuiDimStyle.Render("  Press q to quit"))
	return b.String()
}

// ── Manual helpers ────────────────────────────────────────────────────────────

func manTopicsStr(mode string) string {
	topics := manual.ListTopics(mode)
	var b strings.Builder
	b.WriteString(tuiTitleStyle.Render(" Manual topics for "+mode) + "\n")
	for _, t := range topics {
		b.WriteString("   • " + t + "\n")
	}
	return b.String()
}

func manSearchStr(mode, keyword string) string {
	results := manual.Search(mode, keyword)
	if len(results) == 0 {
		return tuiHintStyle.Render(fmt.Sprintf(" No manual entry found for %q. Type 'man' to list all topics.", keyword))
	}
	var b strings.Builder
	for _, s := range results {
		b.WriteString(tuiTitleStyle.Render(" ━━━ "+s.Title+" ━━━") + "\n")
		b.WriteString(tuiCodeStyle.Render(s.Content) + "\n\n")
	}
	return b.String()
}

// ── Entry point ───────────────────────────────────────────────────────────────

// RunTUI starts the Bubble Tea full-screen TUI.
func RunTUI(sb *score.ScoreBoard) error {
	p := tea.NewProgram(newModel(sb), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
```

**Step 2: Ensure it compiles**

```bash
go build ./ui/
```

Expected: no errors.

**Step 3: Run the tests**

```bash
go test ./ui/ -v -run "TestNewModel|TestModeSelect|TestChallenge|TestHandleResult"
```

Expected: all tests pass (or TestModeSelect_EnterTransitionsToChallenge is skipped if jq isn't found).

**Step 4: Commit**

```bash
git add ui/tui.go ui/tui_test.go
git commit -m "feat: add Bubble Tea TUI (ui/tui.go)"
```

---

### Task 4: Wire up -tui flag in main.go

**Files:**
- Modify: `main.go`

**Step 1: Read the current main.go, then apply this diff**

Replace the entire `main()` function with:

```go
func main() {
	mode := flag.String("mode", "jq", "Training mode: jq, awk, regex, sed")
	level := flag.String("level", "", "Filter by difficulty: easy, medium, hard")
	list := flag.Bool("list", false, "List all challenges and completion status")
	reset := flag.Bool("reset", false, "Reset all progress")
	tui := flag.Bool("tui", false, "Use Bubble Tea TUI (full-screen)")
	flag.Parse()

	if *reset {
		if err := score.Reset(); err != nil && !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "Error resetting progress: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Progress reset.")
		return
	}

	sb, err := score.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading scores: %v\n", err)
		os.Exit(1)
	}

	if *tui {
		if err := ui.RunTUI(sb); err != nil {
			fmt.Fprintf(os.Stderr, "TUI error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// ── Existing readline path ───────────────────────────────────────────────

	modeExplicit := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "mode" {
			modeExplicit = true
		}
	})

	if !modeExplicit {
		selected := ui.SelectMode()
		if selected == "" {
			return
		}
		*mode = selected
	}

	validModes := map[string]bool{"jq": true, "awk": true, "regex": true, "sed": true}
	if !validModes[*mode] {
		fmt.Fprintf(os.Stderr, "Invalid mode %q — use jq, awk, regex, or sed\n", *mode)
		os.Exit(1)
	}

	if err := runner.CheckTool(*mode); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	challengeList := challenges.ByMode(*mode)
	if *level != "" {
		d := challenges.Difficulty(*level)
		if d != challenges.Easy && d != challenges.Medium && d != challenges.Hard {
			fmt.Fprintf(os.Stderr, "Invalid level %q — use easy, medium, or hard\n", *level)
			os.Exit(1)
		}
		challengeList = challenges.Filter(*mode, d)
	}

	if *list {
		ui.PrintList(challengeList, sb)
		return
	}

	fmt.Printf("🔧 jq-trainer [%s mode] — Practice your %s skills!\n", *mode, *mode)
	fmt.Printf("   %d challenges loaded. Type your answer at the prompt.\n", len(challengeList))

	ui.RunInteractive(*mode, challengeList, sb)
}
```

**Step 2: Build the full binary**

```bash
go build -o jq-trainer main.go
```

Expected: no errors, binary created.

**Step 3: Smoke-test the TUI launches without crashing**

```bash
./jq-trainer -tui &
sleep 1
kill %1
```

Expected: process starts cleanly (no panic/immediate crash in the background output).

**Step 4: Confirm existing readline mode still works**

```bash
echo "quit" | ./jq-trainer -mode jq
```

Expected: prints challenge count header, then exits cleanly.

**Step 5: Run full test suite**

```bash
go test ./...
```

Expected: all tests pass.

**Step 6: Commit**

```bash
git add main.go
git commit -m "feat: add -tui flag to launch Bubble Tea UI"
```

---

### Task 5: Manual smoke test of the full TUI

This task has no automated tests — it's a manual walkthrough to catch visual issues.

**Step 1: Launch TUI**

```bash
./jq-trainer -tui
```

**Step 2: Walk through each screen**

- Mode select: arrow keys move the `▶` cursor; Enter on `jq` enters challenge screen
- Challenge screen: challenge title/description/input visible in viewport
- Type `hint` → hint appears; type `solution` → solution appears
- Type `man` → topic list appears; type `man pipe` → pipe section appears
- Type `skip` → advances to next challenge
- Type an incorrect answer → red ❌ with expected/got diff
- Type a correct answer → green ✅, auto-advances
- After all challenges → summary screen shows solved count
- Press `q` → clean exit

**Step 3: Commit if any minor fixes were needed**

```bash
git add -p
git commit -m "fix: TUI visual tweaks from smoke test"
```

---

## Summary

| Task | Files | Key change |
|------|-------|------------|
| 1 | go.mod, go.sum | Add charm deps |
| 2 | ui/tui_test.go | Model state tests |
| 3 | ui/tui.go | Full TUI implementation |
| 4 | main.go | -tui flag wires up RunTUI |
| 5 | — | Manual smoke test |
