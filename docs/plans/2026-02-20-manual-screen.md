# Manual Screen Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add a dedicated `screenManual` to the Bubble Tea TUI — a split-pane browser (topic list + content viewport) reachable with `m` from any screen and closable with `esc`/`m`.

**Architecture:** Add a new `screenManual` to the existing screen enum. The screen has a left topic-list pane (rendered via `strings.Builder`, filtered in real time) and a right `viewport` for the selected topic's content. A `textinput` handles the filter. Pressing `m` from any screen saves `prevScreen` and opens the manual; `esc`/`m` restores it.

**Tech Stack:** existing `charmbracelet/bubbles` (textinput, viewport), `charmbracelet/lipgloss` — no new deps.

---

### Task 1: Add `AllForMode` helper to manual package

**Files:**
- Modify: `manual/manual.go`
- Create: `manual/manual_test.go`

**Step 1: Create the test file**

```go
package manual

import "testing"

func TestAllForMode_ReturnsOnlyMatchingMode(t *testing.T) {
	jq := AllForMode("jq")
	for _, s := range jq {
		if s.Mode != "jq" && s.Mode != "" {
			t.Errorf("expected mode jq or empty, got %q (title: %s)", s.Mode, s.Title)
		}
	}
	if len(jq) == 0 {
		t.Fatal("expected at least one jq section")
	}
}

func TestAllForMode_DifferentModes(t *testing.T) {
	jq := AllForMode("jq")
	awk := AllForMode("awk")
	if len(jq) == 0 || len(awk) == 0 {
		t.Fatal("expected sections for both jq and awk")
	}
	// counts must differ (jq has many more entries)
	if len(jq) == len(awk) {
		t.Errorf("expected jq and awk to have different section counts, both got %d", len(jq))
	}
}
```

**Step 2: Run tests to confirm they fail**

```bash
go test ./manual/ -v -run "TestAllForMode"
```

Expected: compile error — `AllForMode` undefined.

**Step 3: Add the function to `manual/manual.go`**

Add after `ListTopics`:

```go
// AllForMode returns all sections for the given mode (unfiltered).
func AllForMode(mode string) []Section {
	var result []Section
	for _, s := range sections {
		if s.Mode == mode || s.Mode == "" {
			result = append(result, s)
		}
	}
	return result
}
```

**Step 4: Run tests to confirm they pass**

```bash
go test ./manual/ -v -run "TestAllForMode"
```

Expected: PASS.

**Step 5: Commit**

```bash
git add manual/manual.go manual/manual_test.go
git commit -m "feat: add manual.AllForMode helper"
```

---

### Task 2: Add failing tests for the manual screen

**Files:**
- Modify: `ui/tui_test.go`

**Step 1: Append these tests to `ui/tui_test.go`**

```go
func TestManual_OpenFromModeSelect(t *testing.T) {
	m := newModel(newTestScoreboard())
	// press 'm' from mode-select screen
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("m")})
	m3 := m2.(tuiModel)
	if m3.screen != screenManual {
		t.Fatalf("expected screenManual after pressing m, got %v", m3.screen)
	}
	if m3.prevScreen != screenMode {
		t.Fatalf("expected prevScreen to be screenMode, got %v", m3.prevScreen)
	}
}

func TestManual_CloseReturnsToOriginal(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenManual
	m.prevScreen = screenMode

	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m3 := m2.(tuiModel)
	if m3.screen != screenMode {
		t.Fatalf("expected screenMode after esc, got %v", m3.screen)
	}
}

func TestManual_CloseWithM(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenManual
	m.prevScreen = screenMode

	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("m")})
	m3 := m2.(tuiModel)
	if m3.screen != screenMode {
		t.Fatalf("expected screenMode after m, got %v", m3.screen)
	}
}

func TestManual_CursorDown(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenManual
	m.manMode = "jq"
	m.manTopics = manual.AllForMode("jq")
	m.manCursor = 0

	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	m3 := m2.(tuiModel)
	if m3.manCursor != 1 {
		t.Fatalf("expected manCursor 1 after j, got %d", m3.manCursor)
	}
}

func TestManual_CursorBoundedAbove(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenManual
	m.manMode = "jq"
	m.manTopics = manual.AllForMode("jq")
	m.manCursor = 0

	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m3 := m2.(tuiModel)
	if m3.manCursor != 0 {
		t.Fatalf("expected manCursor to stay at 0, got %d", m3.manCursor)
	}
}

func TestManual_CursorBoundedBelow(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenManual
	m.manMode = "jq"
	m.manTopics = manual.AllForMode("jq")
	last := len(m.manTopics) - 1
	m.manCursor = last

	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	m3 := m2.(tuiModel)
	if m3.manCursor != last {
		t.Fatalf("expected manCursor to stay at %d, got %d", last, m3.manCursor)
	}
}

func TestManual_TabSwitchesMode(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenManual
	m.manMode = "jq"
	m.manTopics = manual.AllForMode("jq")

	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m3 := m2.(tuiModel)
	if m3.manMode == "jq" {
		t.Fatal("expected manMode to change after tab")
	}
	if m3.manCursor != 0 {
		t.Fatalf("expected manCursor to reset to 0 after mode switch, got %d", m3.manCursor)
	}
}

func TestManual_FilterUpdatesTopics(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenManual
	m.manMode = "jq"
	m.manTopics = manual.AllForMode("jq")
	totalTopics := len(m.manTopics)

	// Type 'p' to filter — should reduce the list
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("p")})
	m3 := m2.(tuiModel)
	if len(m3.manTopics) == 0 {
		t.Fatal("expected at least one topic matching 'p'")
	}
	if len(m3.manTopics) >= totalTopics {
		t.Fatalf("expected filter to reduce topics from %d, got %d", totalTopics, len(m3.manTopics))
	}
}
```

Note: add `"github.com/tobi1010/text-tool-quiz/manual"` to the import block in `tui_test.go`.

**Step 2: Run to confirm compile error**

```bash
go test ./ui/ -v -run "TestManual" 2>&1 | head -20
```

Expected: compile error — `screenManual`, `prevScreen`, `manMode`, `manTopics`, `manCursor` undefined.

---

### Task 3: Implement the manual screen in `ui/tui.go`

**Files:**
- Modify: `ui/tui.go`

**Step 1: Add `screenManual` to the screen enum**

Find:
```go
const (
	screenMode screen = iota
	screenChallenge
	screenSummary
)
```

Replace with:
```go
const (
	screenMode screen = iota
	screenChallenge
	screenSummary
	screenManual
)
```

**Step 2: Add manual state fields to `tuiModel`**

Find the closing `}` of the `tuiModel` struct (after `ready bool`). Add before it:

```go
	// Manual screen state
	manMode    string
	manFilter  string
	manTopics  []manual.Section
	manCursor  int
	manInput   textinput.Model
	manVp      viewport.Model
	prevScreen screen
```

**Step 3: Add `openManual` helper method**

Add after `newModel`:

```go
var manModes = []string{"jq", "awk", "sed", "regex"}

func (m tuiModel) openManual() tuiModel {
	m.prevScreen = m.screen
	m.screen = screenManual
	// default to current training mode, fallback to jq
	if m.manMode == "" {
		if m.mode != "" {
			m.manMode = m.mode
		} else {
			m.manMode = "jq"
		}
	}
	m.manFilter = ""
	m.manInput = textinput.New()
	m.manInput.Placeholder = "filter topics…"
	m.manInput.Focus()
	m.manTopics = manual.AllForMode(m.manMode)
	m.manCursor = 0
	if m.ready {
		m.manVp.SetContent(m.manContent())
		m.manVp.GotoTop()
	}
	return m
}
```

**Step 4: Wire `m` key in `Update` — add a handler before the `switch m.screen` block**

In `Update`, find:
```go
	case tea.KeyMsg:
		switch m.screen {
		case screenMode:
```

Replace with:
```go
	case tea.KeyMsg:
		// 'm' opens/closes manual from any screen
		if msg.Type == tea.KeyRunes && string(msg.Runes) == "m" {
			if m.screen == screenManual {
				m.screen = m.prevScreen
				return m, nil
			}
			return m.openManual(), nil
		}
		switch m.screen {
		case screenMode:
```

**Step 5: Handle `screenManual` in the `switch m.screen` block**

Add a new case inside the `switch m.screen`:
```go
		case screenManual:
			return m.updateManual(msg)
```

**Step 6: Handle `screenManual` in `WindowSizeMsg`**

In the `tea.WindowSizeMsg` case, after the existing `if !m.ready` block, add:

```go
		m.manVp.Width = contentWidth(msg.Width)
		m.manVp.Height = m.manViewportHeight()
```

Add the helper methods:

```go
func contentWidth(total int) int {
	lw := listWidth(total)
	w := total - lw - 1
	if w < 10 {
		w = 10
	}
	return w
}

func listWidth(total int) int {
	lw := total * 30 / 100
	if lw < 20 {
		lw = 20
	}
	if lw > 40 {
		lw = 40
	}
	return lw
}

func (m tuiModel) manViewportHeight() int {
	h := m.height - 5 // header + filter row + status line + 2 padding
	if h < 5 {
		h = 5
	}
	return h
}
```

Also update the `if !m.ready` block to initialise `manVp` alongside `vp`:
```go
		if !m.ready {
			m.vp = viewport.New(msg.Width, m.viewportHeight())
			m.manVp = viewport.New(contentWidth(msg.Width), m.manViewportHeight())
			m.ready = true
		} else {
			m.vp.Width = msg.Width
			m.vp.Height = m.viewportHeight()
			m.manVp.Width = contentWidth(msg.Width)
			m.manVp.Height = m.manViewportHeight()
		}
```

**Step 7: Add `updateManual` method**

```go
func (m tuiModel) updateManual(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.screen = m.prevScreen
		return m, nil
	case "up", "k":
		if m.manCursor > 0 {
			m.manCursor--
			m.manVp.SetContent(m.manContent())
			m.manVp.GotoTop()
		}
		return m, nil
	case "down", "j":
		if m.manCursor < len(m.manTopics)-1 {
			m.manCursor++
			m.manVp.SetContent(m.manContent())
			m.manVp.GotoTop()
		}
		return m, nil
	case "tab":
		m.manMode = nextManMode(m.manMode, 1)
		m.manFilter = ""
		m.manInput.SetValue("")
		m.manTopics = manual.AllForMode(m.manMode)
		m.manCursor = 0
		m.manVp.SetContent(m.manContent())
		m.manVp.GotoTop()
		return m, nil
	case "shift+tab":
		m.manMode = nextManMode(m.manMode, -1)
		m.manFilter = ""
		m.manInput.SetValue("")
		m.manTopics = manual.AllForMode(m.manMode)
		m.manCursor = 0
		m.manVp.SetContent(m.manContent())
		m.manVp.GotoTop()
		return m, nil
	case "pgup", "ctrl+u":
		m.manVp.LineUp(m.manVp.Height / 2)
		return m, nil
	case "pgdown", "ctrl+d":
		m.manVp.LineDown(m.manVp.Height / 2)
		return m, nil
	}

	// route everything else to the filter input
	var cmd tea.Cmd
	m.manInput, cmd = m.manInput.Update(msg)
	newFilter := m.manInput.Value()
	if newFilter != m.manFilter {
		m.manFilter = newFilter
		if m.manFilter == "" {
			m.manTopics = manual.AllForMode(m.manMode)
		} else {
			m.manTopics = manual.Search(m.manMode, m.manFilter)
		}
		m.manCursor = 0
		m.manVp.SetContent(m.manContent())
		m.manVp.GotoTop()
	}
	return m, cmd
}

func nextManMode(current string, delta int) string {
	for i, m := range manModes {
		if m == current {
			next := (i + delta + len(manModes)) % len(manModes)
			return manModes[next]
		}
	}
	return manModes[0]
}

func (m tuiModel) manContent() string {
	if len(m.manTopics) == 0 {
		return tuiHintStyle.Render(" No topics found.")
	}
	s := m.manTopics[m.manCursor]
	var b strings.Builder
	b.WriteString("\n")
	b.WriteString(tuiTitleStyle.Render(" ━━━ "+s.Title+" ━━━") + "\n\n")
	b.WriteString(tuiCodeStyle.Render(s.Content) + "\n")
	return b.String()
}
```

**Step 8: Add `viewManual` method**

```go
func (m tuiModel) viewManual() string {
	lw := listWidth(m.width)

	// Header: mode tabs
	var header strings.Builder
	header.WriteString(" ")
	for _, mode := range manModes {
		if mode == m.manMode {
			header.WriteString(tuiSelectedStyle.Render("["+mode+"]") + " ")
		} else {
			header.WriteString(tuiDimStyle.Render(" "+mode+" ") + " ")
		}
	}
	header.WriteString("  " + m.manInput.View())

	// Topic list pane
	visibleStart := 0
	if m.manCursor >= m.manViewportHeight() {
		visibleStart = m.manCursor - m.manViewportHeight() + 1
	}
	var listPane strings.Builder
	for i := visibleStart; i < len(m.manTopics) && i < visibleStart+m.manViewportHeight(); i++ {
		title := m.manTopics[i].Title
		if len(title) > lw-4 {
			title = title[:lw-4] + "…"
		}
		if i == m.manCursor {
			listPane.WriteString(tuiSelectedStyle.Render(" ▶ "+title) + "\n")
		} else {
			listPane.WriteString("   " + title + "\n")
		}
	}

	// Combine side by side
	listLines := strings.Split(strings.TrimRight(listPane.String(), "\n"), "\n")
	contentLines := strings.Split(m.manVp.View(), "\n")
	maxLines := len(listLines)
	if len(contentLines) > maxLines {
		maxLines = len(contentLines)
	}

	divider := tuiDimStyle.Render("│")
	var body strings.Builder
	for i := 0; i < maxLines; i++ {
		left := ""
		if i < len(listLines) {
			left = listLines[i]
		}
		right := ""
		if i < len(contentLines) {
			right = contentLines[i]
		}
		// pad left column to fixed width
		left = lipgloss.NewStyle().Width(lw).Render(left)
		body.WriteString(left + divider + right + "\n")
	}

	statusLine := tuiDimStyle.Render("  ↑/↓ topic   tab mode   type to filter   ctrl+u/d pgup/dn scroll   esc back")
	return tuiHeaderStyle.Render(header.String()) + "\n" + body.String() + statusLine
}
```

**Step 9: Add `screenManual` to `View()`**

Find:
```go
	switch m.screen {
	case screenMode:
		return m.viewModeSelect()
	case screenChallenge:
		return m.viewChallenge()
	case screenSummary:
		return m.viewSummary()
	}
```

Replace with:
```go
	switch m.screen {
	case screenMode:
		return m.viewModeSelect()
	case screenChallenge:
		return m.viewChallenge()
	case screenSummary:
		return m.viewSummary()
	case screenManual:
		return m.viewManual()
	}
```

**Step 10: Build to verify**

```bash
go build ./ui/
```

Expected: no errors.

**Step 11: Run the manual tests**

```bash
go test ./ui/ -v -run "TestManual"
```

Expected: all 8 TestManual_* tests pass.

**Step 12: Run full test suite**

```bash
go test ./...
```

Expected: all tests pass.

**Step 13: Commit**

```bash
git add ui/tui.go ui/tui_test.go
git commit -m "feat: add manual browser screen (screenManual)"
```

---

### Task 4: Wire up `-tui` flag in `main.go`

> This is the pre-existing Task 4 from the original bubbletea plan, included here for completeness. Complete this after Task 3 above.

**Files:**
- Modify: `main.go`

**Step 1: Read the current `main.go`, then replace the entire `main()` function**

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

	fmt.Printf("🔧 text-tool-quiz [%s mode] — Practice your %s skills!\n", *mode, *mode)
	fmt.Printf("   %d challenges loaded. Type your answer at the prompt.\n", len(challengeList))

	ui.RunInteractive(*mode, challengeList, sb)
}
```

**Step 2: Build the full binary**

```bash
go build -o text-tool-quiz main.go
```

Expected: no errors.

**Step 3: Confirm existing readline mode still works**

```bash
echo "quit" | ./text-tool-quiz -mode jq
```

Expected: prints challenge count header, then exits cleanly.

**Step 4: Run full test suite**

```bash
go test ./...
```

Expected: all tests pass.

**Step 5: Commit**

```bash
git add main.go
git commit -m "feat: add -tui flag to launch Bubble Tea UI"
```

---

## Summary

| Task | Files | Key change |
|------|-------|------------|
| 1 | manual/manual.go, manual/manual_test.go | Add AllForMode helper |
| 2 | ui/tui_test.go | 8 failing manual screen tests |
| 3 | ui/tui.go | Full screenManual implementation |
| 4 | main.go | -tui flag wires up RunTUI |
