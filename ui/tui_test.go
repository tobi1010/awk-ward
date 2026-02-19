package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/tobi1010/text-tool-quiz/challenges"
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
