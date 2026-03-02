package runner_test

import (
	"strings"
	"testing"

	"github.com/tobi1010/awk-ward/challenges"
	"github.com/tobi1010/awk-ward/runner"
)

func normalizeOutput(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return s
}

// TestAllChallengeExpectedFilters verifies that every platform-compatible
// challenge's expected filter runs successfully against its input.
func TestAllChallengeExpectedFilters(t *testing.T) {
	for _, mode := range []string{"jq", "awk", "sed", "regex"} {
		for _, c := range challenges.AvailableByMode(mode) {
			t.Run(c.ID+"_"+c.Title, func(t *testing.T) {
				var result runner.Result
				switch c.Mode {
				case "jq":
					result = runner.Run(c.Expected, c.Input)
				case "awk":
					result = runner.RunAwk(c.Expected, c.Input)
				case "sed":
					result = runner.RunSed(c.Expected, c.Input)
				case "regex":
					result = runner.RunRegex(c.Expected, c.Input)
				default:
					t.Fatalf("unknown mode %q", c.Mode)
				}

				if result.Err != nil {
					t.Errorf("challenge %s (%s): expected filter %q failed on input %q\n  stderr: %s\n  error: %v",
						c.ID, c.Title, c.Expected, c.Input, result.Stderr, result.Err)
				}
				if normalizeOutput(result.Output) == "" {
					t.Errorf("challenge %s (%s): expected filter produced empty output", c.ID, c.Title)
				}
			})
		}
	}
}
