package runner

import (
	"testing"

	"github.com/tobi1010/text-tool-quiz/challenges"
)

func TestCheckJq(t *testing.T) {
	if err := CheckJq(); err != nil {
		t.Fatalf("jq not found on PATH: %v", err)
	}
}

func TestRunSimpleFilter(t *testing.T) {
	result := Run(".name", `{"name":"Alice","age":30}`)
	if result.Err != nil {
		t.Fatalf("unexpected error: %v (stderr: %s)", result.Err, result.Stderr)
	}
	expected := "\"Alice\"\n"
	if result.Output != expected {
		t.Errorf("expected %q, got %q", expected, result.Output)
	}
}

func TestRunLength(t *testing.T) {
	result := Run("length", `[1,2,3,4,5]`)
	if result.Err != nil {
		t.Fatalf("unexpected error: %v", result.Err)
	}
	expected := "5\n"
	if result.Output != expected {
		t.Errorf("expected %q, got %q", expected, result.Output)
	}
}

func TestRunInvalidFilter(t *testing.T) {
	result := Run("invalid[[[filter", `{"a":1}`)
	if result.Err == nil {
		t.Error("expected error for invalid filter, got nil")
	}
	if result.Stderr == "" {
		t.Error("expected stderr output for invalid filter")
	}
}

func TestRunInvalidJSON(t *testing.T) {
	result := Run(".", `not json`)
	if result.Err == nil {
		t.Error("expected error for invalid JSON, got nil")
	}
}

func TestCompareMatch(t *testing.T) {
	match, userRes, expectedRes := Compare("jq", ".name", ".name", `{"name":"Alice"}`)
	if !match {
		t.Errorf("expected match, user=%q expected=%q", userRes.Output, expectedRes.Output)
	}
}

func TestCompareDifferentFilterssSameOutput(t *testing.T) {
	// Both filters produce the same output
	match, _, _ := Compare("jq", `.name`, `.["name"]`, `{"name":"Alice"}`)
	if !match {
		t.Error("expected match for equivalent filters .name and .[\"name\"]")
	}
}

func TestCompareMismatch(t *testing.T) {
	match, _, _ := Compare("jq", ".name", ".age", `{"name":"Alice","age":30}`)
	if match {
		t.Error("expected mismatch for .name vs .age")
	}
}

func TestCompareUserError(t *testing.T) {
	match, userRes, _ := Compare("jq", "invalid[[[", ".name", `{"name":"Alice"}`)
	if match {
		t.Error("expected no match when user filter has error")
	}
	if userRes.Err == nil {
		t.Error("expected user result to have error")
	}
}

func TestNormalize(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello\n", "hello"},
		{"  hello  \n", "hello"},
		{"hello\r\n", "hello"},
		{"line1\r\nline2\r\n", "line1\nline2"},
		{"", ""},
	}
	for _, tt := range tests {
		got := normalize(tt.input)
		if got != tt.expected {
			t.Errorf("normalize(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

// TestAllChallengeExpectedFilters verifies that every challenge's expected
// filter runs successfully against its input using the correct runner for its mode.
func TestAllChallengeExpectedFilters(t *testing.T) {
	for _, c := range challenges.All {
		t.Run(c.ID+"_"+c.Title, func(t *testing.T) {
			runFn := runForMode(c.Mode)
			result := runFn(c.Expected, c.Input)
			if result.Err != nil {
				t.Errorf("challenge %s (%s): expected filter %q failed on input %q\n  stderr: %s\n  error: %v",
					c.ID, c.Title, c.Expected, c.Input, result.Stderr, result.Err)
			}
			if normalize(result.Output) == "" {
				t.Errorf("challenge %s (%s): expected filter produced empty output", c.ID, c.Title)
			}
		})
	}
}
