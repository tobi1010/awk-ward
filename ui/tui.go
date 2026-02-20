package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/tobi1010/text-tool-quiz/challenges"
	"github.com/tobi1010/text-tool-quiz/manual"
	"github.com/tobi1010/text-tool-quiz/runner"
	"github.com/tobi1010/text-tool-quiz/score"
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
	manResult     string
	width         int
	height        int
	ready         bool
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
			return m.updateModeSelect(msg)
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
	b.WriteString(tuiTitleStyle.Render("  text-tool-quiz") + "\n\n")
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

	statusLine := tuiDimStyle.Render("  ↑/↓ topic   tab mode   type to filter   ctrl+u/d pgup/dn scroll   esc back")
	return tuiHeaderStyle.Render(header.String()) + "\n" + body.String() + statusLine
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
