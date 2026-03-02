package challenges

import (
	"testing"

	"github.com/tobi1010/awk-ward/runner"
)

func TestAdaptForSedFlavor_GNUModeKeepsChallenge(t *testing.T) {
	c := FindByID("sed-m4")
	if c == nil {
		t.Fatal("sed-m4 not found")
	}
	adapted, ok := adaptForSedFlavor(*c, runner.SedFlavorGNU)
	if !ok {
		t.Fatal("expected challenge to remain available")
	}
	if adapted.Expected != c.Expected {
		t.Fatalf("expected GNU sed challenge to remain unchanged, got %q", adapted.Expected)
	}
}

func TestAdaptForSedFlavor_BSDTranslatesCaseInsensitiveChallenge(t *testing.T) {
	c := FindByID("sed-m4")
	if c == nil {
		t.Fatal("sed-m4 not found")
	}
	adapted, ok := adaptForSedFlavor(*c, runner.SedFlavorBSD)
	if !ok {
		t.Fatal("expected challenge to remain available")
	}
	if adapted.Expected != `s/[Hh][Ee][Ll][Ll][Oo]/hi/g` {
		t.Fatalf("unexpected BSD translation: %q", adapted.Expected)
	}
}

func TestAdaptForSedFlavor_BSDReplacesUnsupportedHardChallenge(t *testing.T) {
	c := FindByID("sed-h4")
	if c == nil {
		t.Fatal("sed-h4 not found")
	}
	adapted, ok := adaptForSedFlavor(*c, runner.SedFlavorBSD)
	if !ok {
		t.Fatal("expected challenge to remain available")
	}
	if adapted.Title != "Collapse repeated spaces" {
		t.Fatalf("unexpected fallback title: %q", adapted.Title)
	}
	if adapted.Expected != `s/  */ /g` {
		t.Fatalf("unexpected fallback expression: %q", adapted.Expected)
	}
}
