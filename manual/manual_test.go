package manual

import "testing"

func TestAllForMode_ReturnsOnlyMatchingMode(t *testing.T) {
	jq := AllForMode("jq")
	for _, s := range jq {
		if s.Mode != "jq" && s.Mode != "" {
			t.Errorf("expected mode jq or empty, got %q (title: %s)", s.Mode, s.Title)
		}
	}
	if len(jq) == 0 {
		t.Fatal("expected at least one jq section")
	}
}

func TestAllForMode_DifferentModes(t *testing.T) {
	jq := AllForMode("jq")
	awk := AllForMode("awk")
	if len(jq) == 0 || len(awk) == 0 {
		t.Fatal("expected sections for both jq and awk")
	}
	// counts must differ (jq has many more entries)
	if len(jq) == len(awk) {
		t.Errorf("expected jq and awk to have different section counts, both got %d", len(jq))
	}
}
