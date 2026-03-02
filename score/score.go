package score

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const dirName = ".awk-ward"
const fileName = "scores.json"

// Stats tracks progress for a single challenge.
type Stats struct {
	Solved   bool `json:"solved"`
	Attempts int  `json:"attempts"`
	HintUsed bool `json:"hint_used"`
}

// ScoreBoard holds all challenge progress.
type ScoreBoard struct {
	Challenges map[string]*Stats `json:"challenges"`
	path       string
}

// Load reads the scoreboard from disk, or returns a new empty one.
func Load() (*ScoreBoard, error) {
	p, err := scorePath()
	if err != nil {
		return nil, err
	}

	sb := &ScoreBoard{
		Challenges: make(map[string]*Stats),
		path:       p,
	}

	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return sb, nil
		}
		return nil, err
	}

	if err := json.Unmarshal(data, &sb.Challenges); err != nil {
		return sb, nil // start fresh if corrupted
	}
	return sb, nil
}

// Save persists the scoreboard to disk.
func (sb *ScoreBoard) Save() error {
	if err := os.MkdirAll(filepath.Dir(sb.path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(sb.Challenges, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(sb.path, data, 0644)
}

// Record records an attempt on a challenge.
func (sb *ScoreBoard) Record(id string, solved bool) {
	s := sb.get(id)
	s.Attempts++
	if solved {
		s.Solved = true
	}
}

// RecordHint marks that a hint was used for a challenge.
func (sb *ScoreBoard) RecordHint(id string) {
	sb.get(id).HintUsed = true
}

// IsSolved returns whether a challenge has been solved.
func (sb *ScoreBoard) IsSolved(id string) bool {
	s, ok := sb.Challenges[id]
	return ok && s.Solved
}

// Summary returns total, solved, and hint-used counts.
func (sb *ScoreBoard) Summary() (total, solved, hints int) {
	for _, s := range sb.Challenges {
		total++
		if s.Solved {
			solved++
		}
		if s.HintUsed {
			hints++
		}
	}
	return
}

// SummaryFor returns total, solved, and hint-used counts for a specific set of
// challenge IDs.
func (sb *ScoreBoard) SummaryFor(ids []string) (total, solved, hints int) {
	for _, id := range ids {
		total++
		s, ok := sb.Challenges[id]
		if !ok {
			continue
		}
		if s.Solved {
			solved++
		}
		if s.HintUsed {
			hints++
		}
	}
	return
}

// Reset clears all progress.
func Reset() error {
	p, err := scorePath()
	if err != nil {
		return err
	}
	return os.Remove(p)
}

func (sb *ScoreBoard) get(id string) *Stats {
	if sb.Challenges[id] == nil {
		sb.Challenges[id] = &Stats{}
	}
	return sb.Challenges[id]
}

func scorePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, dirName, fileName), nil
}
