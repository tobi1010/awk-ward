package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/tobi1010/awk-ward/challenges"
	"github.com/tobi1010/awk-ward/manual"
	"github.com/tobi1010/awk-ward/runner"
	"github.com/tobi1010/awk-ward/score"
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

func TestModeSelect_EnterTransitionsToDifficulty(t *testing.T) {
	m := newModel(newTestScoreboard())
	// cursor 0 = "awk"; awk must be on PATH for this test
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m3 := m2.(tuiModel)
	if m3.modeErr != "" {
		t.Skipf("awk not available: %s", m3.modeErr)
	}
	if m3.screen != screenDifficulty {
		t.Fatalf("expected screenDifficulty, got %v", m3.screen)
	}
	if m3.mode != "awk" {
		t.Fatalf("expected mode awk, got %s", m3.mode)
	}
}

func TestChallenge_HintShortcut(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenChallenge
	m.mode = "jq"
	m.challengeList = challenges.ByMode("jq")
	m.currentIdx = 0

	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlR})
	m3 := m2.(tuiModel)
	if !m3.showHint {
		t.Fatal("expected showHint to be true after ctrl+r")
	}
	if m3.input.Value() != "" {
		t.Fatal("expected input to be cleared after ctrl+r")
	}
}

func TestChallenge_SkipShortcut(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenChallenge
	m.mode = "jq"
	m.challengeList = challenges.ByMode("jq")
	m.currentIdx = 0

	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlN})
	m3 := m2.(tuiModel)
	if m3.currentIdx != 1 {
		t.Fatalf("expected currentIdx 1 after ctrl+n, got %d", m3.currentIdx)
	}
}

func TestHandleResult_CorrectSetsAwaitingConfirm(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenChallenge
	m.mode = "jq"
	m.challengeList = challenges.ByMode("jq")
	m.currentIdx = 0

	m2, _ := m.Update(runResultMsg{match: true})
	m3 := m2.(tuiModel)
	if !m3.awaitingConfirm {
		t.Fatal("expected awaitingConfirm to be true after correct answer")
	}
	if m3.currentIdx != 0 {
		t.Fatalf("expected currentIdx to stay at 0 while awaiting confirm, got %d", m3.currentIdx)
	}
	if m3.feedback != "correct" {
		t.Fatalf("expected feedback 'correct', got %q", m3.feedback)
	}
}

func TestConfirmToAdvance_EnterAdvances(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenChallenge
	m.mode = "jq"
	m.challengeList = challenges.ByMode("jq")
	m.currentIdx = 0
	m.awaitingConfirm = true

	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m3 := m2.(tuiModel)
	if m3.awaitingConfirm {
		t.Fatal("expected awaitingConfirm to be cleared after enter")
	}
	if m3.currentIdx != 1 {
		t.Fatalf("expected currentIdx 1 after confirming, got %d", m3.currentIdx)
	}
}

func TestConfirmToAdvance_CtrlNAdvances(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenChallenge
	m.mode = "jq"
	m.challengeList = challenges.ByMode("jq")
	m.currentIdx = 0
	m.awaitingConfirm = true

	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlN})
	m3 := m2.(tuiModel)
	if m3.awaitingConfirm {
		t.Fatal("expected awaitingConfirm to be cleared after ctrl+n")
	}
	if m3.currentIdx != 1 {
		t.Fatalf("expected currentIdx 1 after ctrl+n confirm, got %d", m3.currentIdx)
	}
}

func TestConfirmToAdvance_OtherKeyIgnored(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenChallenge
	m.mode = "jq"
	m.challengeList = challenges.ByMode("jq")
	m.currentIdx = 0
	m.awaitingConfirm = true

	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	m3 := m2.(tuiModel)
	if !m3.awaitingConfirm {
		t.Fatal("expected awaitingConfirm to remain true after unrelated key")
	}
	if m3.currentIdx != 0 {
		t.Fatalf("expected currentIdx to stay at 0, got %d", m3.currentIdx)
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

func TestHandleResult_ChallengeErrorDoesNotRecordAttempt(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenChallenge
	m.mode = "jq"
	m.challengeList = challenges.ByMode("jq")
	m.currentIdx = 0

	m2, _ := m.Update(runResultMsg{
		match:       false,
		userRes:     runner.Result{Output: "anything\n"},
		expectedRes: runner.Result{Err: runner.CheckTool("missing-mode")},
	})
	m3 := m2.(tuiModel)
	if !strings.HasPrefix(m3.feedback, "challenge-error:") {
		t.Fatalf("expected challenge-error feedback, got %q", m3.feedback)
	}
	if _, ok := m3.sb.Challenges[m3.challengeList[0].ID]; ok {
		t.Fatal("expected no attempt to be recorded for a built-in challenge failure")
	}
}

func TestViewSummary_UsesSelectedChallengeScope(t *testing.T) {
	sb := newTestScoreboard()
	sb.Record("e1", true)
	sb.RecordHint("e1")
	sb.Record("awk-e1", true)
	sb.RecordHint("awk-e1")

	m := newModel(sb)
	m.mode = "jq"
	m.challengeList = []challenges.Challenge{{ID: "e1", Mode: "jq"}}

	view := m.viewSummary()
	if !strings.Contains(view, "Solved:     1/1") {
		t.Fatalf("expected scoped solved count, got %q", view)
	}
	if !strings.Contains(view, "Hints used: 1") {
		t.Fatalf("expected scoped hint count, got %q", view)
	}
}

func TestManual_OpenFromModeSelect(t *testing.T) {
	m := newModel(newTestScoreboard())
	// press ctrl+o from mode-select screen
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlO})
	m3 := m2.(tuiModel)
	if m3.screen != screenManual {
		t.Fatalf("expected screenManual after ctrl+o, got %v", m3.screen)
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

func TestManual_CloseWithEsc(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenManual
	m.prevScreen = screenMode

	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m3 := m2.(tuiModel)
	if m3.screen != screenMode {
		t.Fatalf("expected screenMode after esc, got %v", m3.screen)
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

	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})
	m3 := m2.(tuiModel)
	if m3.manCursor != 0 {
		t.Fatalf("expected manCursor to stay at 0 after k at top, got %d", m3.manCursor)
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
		t.Fatalf("expected manCursor to stay at %d after j at end, got %d", last, m3.manCursor)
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

func TestDifficultySelect_CursorDown(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenDifficulty
	m.mode = "jq"
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	m3 := m2.(tuiModel)
	if m3.diffCursor != 1 {
		t.Fatalf("expected diffCursor 1 after j, got %d", m3.diffCursor)
	}
}

func TestDifficultySelect_CursorBounded(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenDifficulty
	m.mode = "jq"
	m.diffCursor = 0
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})
	m3 := m2.(tuiModel)
	if m3.diffCursor != 0 {
		t.Fatalf("expected diffCursor to stay at 0, got %d", m3.diffCursor)
	}
}

func TestDifficultySelect_QGoesBackToMode(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenDifficulty
	m.mode = "jq"
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	m3 := m2.(tuiModel)
	if m3.screen != screenMode {
		t.Fatalf("expected screenMode after q, got %v", m3.screen)
	}
}

func TestDifficultySelect_EscGoesBackToMode(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenDifficulty
	m.mode = "jq"
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m3 := m2.(tuiModel)
	if m3.screen != screenMode {
		t.Fatalf("expected screenMode after esc, got %v", m3.screen)
	}
}

func TestDifficultySelect_EnterTransitionsToChallenge(t *testing.T) {
	m := newModel(newTestScoreboard())
	m.screen = screenDifficulty
	m.mode = "jq"
	m.diffCursor = 0 // "easy"
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m3 := m2.(tuiModel)
	if m3.screen != screenChallenge {
		t.Fatalf("expected screenChallenge after enter on difficulty, got %v", m3.screen)
	}
	if m3.difficulty != "easy" {
		t.Fatalf("expected difficulty 'easy', got %q", m3.difficulty)
	}
	if len(m3.challengeList) == 0 {
		t.Fatal("expected non-empty challenge list after difficulty selection")
	}
}

func TestIncremental_SortOrder(t *testing.T) {
	list := challenges.Incremental("jq")
	if len(list) == 0 {
		t.Fatal("expected non-empty incremental list")
	}
	// Verify easy comes before medium comes before hard
	seenMedium := false
	seenHard := false
	for _, c := range list {
		switch c.Difficulty {
		case challenges.Easy:
			if seenMedium || seenHard {
				t.Fatal("easy challenge appeared after medium or hard in incremental order")
			}
		case challenges.Medium:
			seenMedium = true
			if seenHard {
				t.Fatal("medium challenge appeared after hard in incremental order")
			}
		case challenges.Hard:
			seenHard = true
		}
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
