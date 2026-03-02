package challenges

import (
	"testing"
)

func TestAllChallengesHaveRequiredFields(t *testing.T) {
	for _, c := range All {
		if c.ID == "" {
			t.Error("challenge has empty ID")
		}
		if c.Title == "" {
			t.Errorf("challenge %s has empty Title", c.ID)
		}
		if c.Description == "" {
			t.Errorf("challenge %s has empty Description", c.ID)
		}
		if c.Input == "" {
			t.Errorf("challenge %s has empty Input", c.ID)
		}
		if c.Expected == "" {
			t.Errorf("challenge %s has empty Expected", c.ID)
		}
		if c.Hint == "" {
			t.Errorf("challenge %s has empty Hint", c.ID)
		}
		if c.Explanation == "" {
			t.Errorf("challenge %s has empty Explanation", c.ID)
		}
		if c.Difficulty != Easy && c.Difficulty != Medium && c.Difficulty != Hard {
			t.Errorf("challenge %s has invalid Difficulty %q", c.ID, c.Difficulty)
		}
		switch c.Mode {
		case "jq", "awk", "sed", "regex":
		default:
			t.Errorf("challenge %s has invalid Mode %q", c.ID, c.Mode)
		}
	}
}

func TestAllChallengesHaveUniqueIDs(t *testing.T) {
	seen := make(map[string]bool)
	for _, c := range All {
		if seen[c.ID] {
			t.Errorf("duplicate challenge ID: %s", c.ID)
		}
		seen[c.ID] = true
	}
}

func TestByDifficulty(t *testing.T) {
	easy := ByDifficulty(Easy)
	medium := ByDifficulty(Medium)
	hard := ByDifficulty(Hard)

	if len(easy) == 0 {
		t.Error("expected at least one easy challenge")
	}
	if len(medium) == 0 {
		t.Error("expected at least one medium challenge")
	}
	if len(hard) == 0 {
		t.Error("expected at least one hard challenge")
	}

	for _, c := range easy {
		if c.Difficulty != Easy {
			t.Errorf("ByDifficulty(Easy) returned challenge %s with difficulty %s", c.ID, c.Difficulty)
		}
	}
	for _, c := range medium {
		if c.Difficulty != Medium {
			t.Errorf("ByDifficulty(Medium) returned challenge %s with difficulty %s", c.ID, c.Difficulty)
		}
	}
	for _, c := range hard {
		if c.Difficulty != Hard {
			t.Errorf("ByDifficulty(Hard) returned challenge %s with difficulty %s", c.ID, c.Difficulty)
		}
	}

	if len(easy)+len(medium)+len(hard) != len(All) {
		t.Errorf("sum of filtered challenges (%d+%d+%d=%d) != total (%d)",
			len(easy), len(medium), len(hard),
			len(easy)+len(medium)+len(hard), len(All))
	}
}

func TestByDifficultyEmpty(t *testing.T) {
	result := ByDifficulty("nonexistent")
	if len(result) != 0 {
		t.Errorf("expected 0 challenges for unknown difficulty, got %d", len(result))
	}
}

func TestFindByID(t *testing.T) {
	c := FindByID("e1")
	if c == nil {
		t.Fatal("FindByID(e1) returned nil")
	}
	if c.ID != "e1" {
		t.Errorf("expected ID e1, got %s", c.ID)
	}
	if c.Title != "Extract a field" {
		t.Errorf("unexpected title: %s", c.Title)
	}
}

func TestFindByIDNotFound(t *testing.T) {
	c := FindByID("nonexistent")
	if c != nil {
		t.Errorf("expected nil for nonexistent ID, got %+v", c)
	}
}

func TestChallengeCountsByMode(t *testing.T) {
	expected := map[string]int{
		"jq":    30,
		"awk":   30,
		"sed":   30,
		"regex": 30,
	}
	for mode, want := range expected {
		got := len(ByMode(mode))
		if got != want {
			t.Errorf("mode %s: expected %d challenges, got %d", mode, want, got)
		}
	}
	totalExpected := 30 + 30 + 30 + 30
	if len(All) != totalExpected {
		t.Errorf("expected %d total challenges, got %d", totalExpected, len(All))
	}
}
