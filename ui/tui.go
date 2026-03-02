package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/tobi1010/awk-ward/challenges"
	"github.com/tobi1010/awk-ward/manual"
	"github.com/tobi1010/awk-ward/runner"
	"github.com/tobi1010/awk-ward/score"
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
	screenDifficulty
	screenChallenge
	screenSummary
	screenManual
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
	width         int
	height        int
	ready         bool
	// Difficulty selection
	difficulty      string
	diffCursor      int
	awaitingConfirm bool
	// Manual screen state
	manMode    string
	manFilter  string
	manTopics  []manual.Section
	manCursor  int
	manInput   textinput.Model
	manVp      viewport.Model
	prevScreen screen
}

var modeOptions = []struct {
	key  string
	desc string
}{
	{"awk", "Text processing"},
	{"jq", "JSON processor"},
	{"sed", "Stream editor"},
	{"regex", "Regular expressions"},
}

var difficultyOptions = []struct {
	key  string
	desc string
}{
	{"easy", "Beginner challenges"},
	{"medium", "Intermediate challenges"},
	{"hard", "Advanced challenges"},
	{"all", "All difficulties mixed"},
	{"incremental", "Easy → medium → hard progression"},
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
			m.manVp = viewport.New(contentWidth(msg.Width), m.manViewportHeight())
			m.ready = true
		} else {
			m.vp.Width = msg.Width
			m.vp.Height = m.viewportHeight()
			m.manVp.Width = contentWidth(msg.Width)
			m.manVp.Height = m.manViewportHeight()
		}
		if m.screen == screenChallenge {
			m.vp.SetContent(m.challengeContent())
		}
		return m, nil

	case runResultMsg:
		return m.handleResult(msg)

	case tea.KeyMsg:
		// ctrl+o opens/closes manual from any screen
		if msg.String() == "ctrl+o" {
			if m.screen == screenManual {
				m.screen = m.prevScreen
				return m, nil
			}
			return m.openManual(), nil
		}
		switch m.screen {
		case screenMode:
			return m.updateModeSelect(msg)
		case screenDifficulty:
			return m.updateDifficultySelect(msg)
		case screenChallenge:
			return m.updateChallenge(msg)
		case screenSummary:
			if msg.String() == "q" || msg.String() == "ctrl+c" {
				return m, tea.Quit
			}
		case screenManual:
			return m.updateManual(msg)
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

func contentWidth(total int) int {
	lw := listWidth(total)
	w := total - lw - 1
	if w < 10 {
		w = 10
	}
	return w
}

func (m tuiModel) manViewportHeight() int {
	h := m.height - 5 // header + filter row + status line + 2 padding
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
		m.diffCursor = 0
		m.screen = screenDifficulty
	}
	return m, nil
}

// updateDifficultySelect handles key events on the difficulty selection screen.
func (m tuiModel) updateDifficultySelect(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "q", "esc":
		m.screen = screenMode
		return m, nil
	case "up", "k":
		if m.diffCursor > 0 {
			m.diffCursor--
		}
	case "down", "j":
		if m.diffCursor < len(difficultyOptions)-1 {
			m.diffCursor++
		}
	case "enter", " ":
		m.difficulty = difficultyOptions[m.diffCursor].key
		switch m.difficulty {
		case "all":
			m.challengeList = challenges.AvailableByMode(m.mode)
		case "incremental":
			m.challengeList = challenges.AvailableIncremental(m.mode)
		default:
			m.challengeList = challenges.AvailableFilter(m.mode, challenges.Difficulty(m.difficulty))
		}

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

		m.input.Prompt = promptForMode(m.mode)
		m.input.SetValue("")
		m.feedback = ""
		m.showHint = false
		m.showSolution = false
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
	if m.awaitingConfirm {
		switch msg.String() {
		case "ctrl+c", "ctrl+q":
			return m, tea.Quit
		case "enter", "ctrl+n":
			m.awaitingConfirm = false
			m.input.SetValue("")
			return m.advanceChallenge()
		}
		// ignore all other keys while awaiting confirm
		return m, nil
	}

	switch msg.String() {
	case "ctrl+c", "ctrl+q":
		return m, tea.Quit

	case "ctrl+n":
		m.input.SetValue("")
		return m.advanceChallenge()

	case "ctrl+r":
		c := m.challengeList[m.currentIdx]
		m.sb.RecordHint(c.ID)
		m.showHint = true
		m.input.SetValue("")
		m.vp.SetContent(m.challengeContent())
		m.vp.GotoTop()
		return m, nil

	case "ctrl+x":
		c := m.challengeList[m.currentIdx]
		m.sb.RecordHint(c.ID)
		m.showSolution = true
		m.input.SetValue("")
		m.vp.SetContent(m.challengeContent())
		m.vp.GotoTop()
		return m, nil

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
	if msg.expectedRes.Err != nil {
		m.feedback = "challenge-error:" + runnerErrText(msg.expectedRes)
		m.vp.SetContent(m.challengeContent())
		return m, nil
	}

	m.sb.Record(c.ID, msg.match)
	_ = m.sb.Save()

	if msg.match {
		m.feedback = "correct"
		m.awaitingConfirm = true
		m.vp.SetContent(m.challengeContent())
		return m, nil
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

func (m tuiModel) updateManual(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Lazy-initialize manInput if openManual() was not called (e.g. in tests).
	if !m.manInput.Focused() {
		m.manInput = textinput.New()
		m.manInput.Placeholder = "filter topics…"
		m.manInput.Focus()
	}
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.screen = m.prevScreen
		return m, nil
	case "k", "up":
		if m.manCursor > 0 {
			m.manCursor--
			m.manVp.SetContent(m.manContent())
			m.manVp.GotoTop()
		}
		return m, nil
	case "j", "down":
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
	for i, mode := range manModes {
		if mode == current {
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

// ── View ──────────────────────────────────────────────────────────────────────

func (m tuiModel) View() string {
	if !m.ready {
		return "Loading…\n"
	}
	switch m.screen {
	case screenMode:
		return m.viewModeSelect()
	case screenDifficulty:
		return m.viewDifficultySelect()
	case screenChallenge:
		return m.viewChallenge()
	case screenSummary:
		return m.viewSummary()
	case screenManual:
		return m.viewManual()
	}
	return ""
}

func (m tuiModel) viewModeSelect() string {
	var b strings.Builder
	b.WriteString("\n")
	b.WriteString(tuiTitleStyle.Render("  awk-ward") + "\n\n")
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
	b.WriteString("\n" + tuiDimStyle.Render("  ↑/↓  navigate   enter  select   ctrl+o  manual   q  quit"))
	return b.String()
}

func (m tuiModel) viewDifficultySelect() string {
	var b strings.Builder
	b.WriteString("\n")
	b.WriteString(tuiTitleStyle.Render("  awk-ward") + "\n\n")
	b.WriteString(fmt.Sprintf("  Select difficulty for %s:\n\n", m.mode))
	for i, opt := range difficultyOptions {
		if i == m.diffCursor {
			b.WriteString(tuiSelectedStyle.Render("  ▶ "+opt.key) + "   " + opt.desc + "\n")
		} else {
			b.WriteString("    " + opt.key + "   " + opt.desc + "\n")
		}
	}
	b.WriteString("\n" + tuiDimStyle.Render("  j/k  navigate   enter  select   q  back"))
	return b.String()
}

func (m tuiModel) viewChallenge() string {
	header := tuiHeaderStyle.Render(m.challengeHeader())
	var statusLine string
	if m.awaitingConfirm {
		statusLine = tuiDimStyle.Render("  enter  next challenge   ctrl+o  manual")
	} else {
		statusLine = tuiDimStyle.Render("  ctrl+r hint  ctrl+n skip  ctrl+x solution  ctrl+o manual  ctrl+q quit  pgup/dn scroll")
	}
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
	// Level-up banner for incremental mode when difficulty tier changes
	if m.difficulty == "incremental" && m.currentIdx > 0 {
		prevDiff := m.challengeList[m.currentIdx-1].Difficulty
		if prevDiff != c.Difficulty {
			tier := strings.ToUpper(string(c.Difficulty[:1])) + string(c.Difficulty[1:])
			b.WriteString(tuiHeaderStyle.Render(" ━━━ Level Up: "+tier+" ━━━") + "\n\n")
		}
	}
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
		b.WriteString(tuiHintStyle.Render(" 📖 Solution: "+c.Expected) + "\n")
		b.WriteString(tuiHintStyle.Render("    "+c.Explanation) + "\n\n")
	case strings.HasPrefix(m.feedback, "challenge-error:"):
		b.WriteString(tuiWrongStyle.Render(" ⚠ Challenge error: "+m.feedback[16:]) + "\n\n")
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
	return b.String()
}

func (m tuiModel) viewSummary() string {
	total, solved, hints := m.sb.SummaryFor(challengeIDs(m.challengeList))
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

func (m tuiModel) viewManual() string {
	lw := listWidth(m.width)

	// Header: mode tabs + filter input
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

	// Topic list pane (scrolls with cursor)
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

	// Merge list and content side by side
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
		left = lipgloss.NewStyle().Width(lw).Render(left)
		body.WriteString(left + divider + right + "\n")
	}

	statusLine := tuiDimStyle.Render("  ↑/↓ j/k topic   pgup/dn scroll   tab mode   type to filter   esc back")
	return tuiHeaderStyle.Render(header.String()) + "\n" + body.String() + statusLine
}

// ── Entry point ───────────────────────────────────────────────────────────────

// RunTUI starts the Bubble Tea full-screen TUI.
func RunTUI(sb *score.ScoreBoard) error {
	p := tea.NewProgram(newModel(sb), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
