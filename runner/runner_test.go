package runner

import "testing"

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

func TestIsGNUSedVersion(t *testing.T) {
	if !isGNUSedVersion("sed (GNU sed) 4.9") {
		t.Fatal("expected GNU sed banner to be detected")
	}
	if isGNUSedVersion("sed: illegal option -- -") {
		t.Fatal("did not expect BSD/non-GNU output to be detected as GNU sed")
	}
}

func TestAwkMaxHandlesNegativeValues(t *testing.T) {
	result := RunAwk(`NR == 1 || $2 > max {max = $2; name = $1} END {print name, max}`, `alice -7
bob -2
carol -5`)
	if result.Err != nil {
		t.Fatalf("unexpected error: %v (stderr: %s)", result.Err, result.Stderr)
	}
	if got := normalize(result.Output); got != "bob -2" {
		t.Fatalf("expected bob -2, got %q", got)
	}
}

func TestRegexTimePatternRejectsEmbeddedDigits(t *testing.T) {
	pattern := `(^|[^0-9])([01][0-9]|2[0-3]):[0-5][0-9]($|[^0-9])`
	result := RunRegex(pattern, "value 123:45 embedded\nok 23:45\ntrailing 07:15!")
	if result.Err != nil {
		t.Fatalf("unexpected error: %v (stderr: %s)", result.Err, result.Stderr)
	}
	if got := normalize(result.Output); got != "ok 23:45\ntrailing 07:15!" {
		t.Fatalf("unexpected matches: %q", got)
	}
}

func TestRegexMACPatternRejectsEmbeddedHex(t *testing.T) {
	pattern := `(^|[^0-9A-Za-z])[0-9a-fA-F]{2}(:[0-9a-fA-F]{2}){5}($|[^0-9A-Za-z])`
	result := RunRegex(pattern, "prefixAA:BB:CC:DD:EE:FFsuffix\nmac 00:1A:2B:3C:4D:5E ok\nbad 12:34:GG:HH:II:JJ")
	if result.Err != nil {
		t.Fatalf("unexpected error: %v (stderr: %s)", result.Err, result.Stderr)
	}
	if got := normalize(result.Output); got != "mac 00:1A:2B:3C:4D:5E ok" {
		t.Fatalf("unexpected matches: %q", got)
	}
}
