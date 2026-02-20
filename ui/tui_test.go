package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/tobi1010/text-tool-quiz/challenges"
	"github.com/tobi1010/text-tool-quiz/manual"
	"github.com/tobi1010/text-tool-quiz/runner"
	"github.com/tobi1010/text-tool-quiz/score"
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
