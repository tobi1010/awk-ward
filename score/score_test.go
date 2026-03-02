package score

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// newTestBoard creates a ScoreBoard backed by a temp file.
func newTestBoard(t *testing.T) *ScoreBoard {
	t.Helper()
	dir := t.TempDir()
	return &ScoreBoard{
		Challenges: make(map[string]*Stats),
		path:       filepath.Join(dir, "scores.json"),
	}
}

func TestRecordAndIsSolved(t *testing.T) {
	sb := newTestBoard(t)

	if sb.IsSolved("e1") {
		t.Error("e1 should not be solved initially")
	}

	sb.Record("e1", false)
	if sb.IsSolved("e1") {
		t.Error("e1 should not be solved after failed attempt")
	}
	if sb.Challenges["e1"].Attempts != 1 {
		t.Errorf("expected 1 attempt, got %d", sb.Challenges["e1"].Attempts)
	}

	sb.Record("e1", true)
	if !sb.IsSolved("e1") {
		t.Error("e1 should be solved after successful attempt")
	}
	if sb.Challenges["e1"].Attempts != 2 {
		t.Errorf("expected 2 attempts, got %d", sb.Challenges["e1"].Attempts)
	}
}

func TestRecordHint(t *testing.T) {
	sb := newTestBoard(t)

	sb.RecordHint("e1")
	if !sb.Challenges["e1"].HintUsed {
		t.Error("expected HintUsed to be true")
	}
}

func TestSummary(t *testing.T) {
	sb := newTestBoard(t)

	sb.Record("e1", true)
	sb.Record("e2", false)
	sb.Record("e3", true)
	sb.RecordHint("e2")

	total, solved, hints := sb.Summary()
	if total != 3 {
		t.Errorf("expected total=3, got %d", total)
	}
	if solved != 2 {
		t.Errorf("expected solved=2, got %d", solved)
	}
	if hints != 1 {
		t.Errorf("expected hints=1, got %d", hints)
	}
}

func TestSummaryEmpty(t *testing.T) {
	sb := newTestBoard(t)
	total, solved, hints := sb.Summary()
	if total != 0 || solved != 0 || hints != 0 {
		t.Errorf("expected all zeros, got total=%d solved=%d hints=%d", total, solved, hints)
	}
}

func TestSaveAndReload(t *testing.T) {
	sb := newTestBoard(t)

	sb.Record("e1", true)
	sb.RecordHint("e1")
	sb.Record("m1", false)

	if err := sb.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Read back from disk
	data, err := os.ReadFile(sb.path)
	if err != nil {
		t.Fatalf("reading saved file: %v", err)
	}

	loaded := make(map[string]*Stats)
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatalf("unmarshaling saved data: %v", err)
	}

	if !loaded["e1"].Solved {
		t.Error("expected e1 to be solved after reload")
	}
	if !loaded["e1"].HintUsed {
		t.Error("expected e1 hint_used after reload")
	}
	if loaded["e1"].Attempts != 1 {
		t.Errorf("expected e1 attempts=1, got %d", loaded["e1"].Attempts)
	}
	if loaded["m1"].Solved {
		t.Error("expected m1 to not be solved after reload")
	}
	if loaded["m1"].Attempts != 1 {
		t.Errorf("expected m1 attempts=1, got %d", loaded["m1"].Attempts)
	}
}

func TestSaveCreatesDirectory(t *testing.T) {
	dir := t.TempDir()
	nested := filepath.Join(dir, "nested", "deep")
	sb := &ScoreBoard{
		Challenges: make(map[string]*Stats),
		path:       filepath.Join(nested, "scores.json"),
	}
	sb.Record("e1", true)

	if err := sb.Save(); err != nil {
		t.Fatalf("Save failed with nested path: %v", err)
	}

	if _, err := os.Stat(filepath.Join(nested, "scores.json")); err != nil {
		t.Errorf("expected file to exist: %v", err)
	}
}

func TestIsSolvedRemainsTrueAfterFailedAttempt(t *testing.T) {
	sb := newTestBoard(t)

	sb.Record("e1", true)
	sb.Record("e1", false) // subsequent failure shouldn't un-solve

	if !sb.IsSolved("e1") {
		t.Error("e1 should remain solved after a subsequent failed attempt")
	}
}

func TestIsSolvedUnknownID(t *testing.T) {
	sb := newTestBoard(t)
	if sb.IsSolved("nonexistent") {
		t.Error("unknown ID should not be solved")
	}
}

func TestMultipleHintCalls(t *testing.T) {
	sb := newTestBoard(t)
	sb.RecordHint("e1")
	sb.RecordHint("e1") // idempotent

	_, _, hints := sb.Summary()
	if hints != 1 {
		t.Errorf("expected hints=1, got %d", hints)
	}
}

func TestSummaryFor(t *testing.T) {
	sb := newTestBoard(t)
	sb.Record("jq-e1", true)
	sb.RecordHint("jq-e1")
	sb.Record("awk-e1", true)
	sb.Record("sed-e1", false)
	sb.RecordHint("sed-e1")

	total, solved, hints := sb.SummaryFor([]string{"jq-e1", "sed-e1", "missing"})
	if total != 3 {
		t.Fatalf("expected total=3, got %d", total)
	}
	if solved != 1 {
		t.Fatalf("expected solved=1, got %d", solved)
	}
	if hints != 2 {
		t.Fatalf("expected hints=2, got %d", hints)
	}
}
