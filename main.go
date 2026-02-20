package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/tobi1010/text-tool-quiz/challenges"
	"github.com/tobi1010/text-tool-quiz/runner"
	"github.com/tobi1010/text-tool-quiz/score"
	"github.com/tobi1010/text-tool-quiz/ui"
)

func main() {
	mode := flag.String("mode", "jq", "Training mode: jq, awk, regex, sed")
	level := flag.String("level", "", "Filter by difficulty: easy, medium, hard")
	list := flag.Bool("list", false, "List all challenges and completion status")
	reset := flag.Bool("reset", false, "Reset all progress")
	tui := flag.Bool("tui", false, "Use Bubble Tea TUI (full-screen)")
	flag.Parse()

	if *reset {
		if err := score.Reset(); err != nil && !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "Error resetting progress: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Progress reset.")
		return
	}

	sb, err := score.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading scores: %v\n", err)
		os.Exit(1)
	}

	if *tui {
		if err := ui.RunTUI(sb); err != nil {
			fmt.Fprintf(os.Stderr, "TUI error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// ── Existing readline path ───────────────────────────────────────────────

	modeExplicit := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "mode" {
			modeExplicit = true
		}
	})

	if !modeExplicit {
		selected := ui.SelectMode()
		if selected == "" {
			return
		}
		*mode = selected
	}

	validModes := map[string]bool{"jq": true, "awk": true, "regex": true, "sed": true}
	if !validModes[*mode] {
		fmt.Fprintf(os.Stderr, "Invalid mode %q — use jq, awk, regex, or sed\n", *mode)
		os.Exit(1)
	}

	if err := runner.CheckTool(*mode); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	challengeList := challenges.ByMode(*mode)
	if *level != "" {
		d := challenges.Difficulty(*level)
		if d != challenges.Easy && d != challenges.Medium && d != challenges.Hard {
			fmt.Fprintf(os.Stderr, "Invalid level %q — use easy, medium, or hard\n", *level)
			os.Exit(1)
		}
		challengeList = challenges.Filter(*mode, d)
	}

	if *list {
		ui.PrintList(challengeList, sb)
		return
	}

	fmt.Printf("🔧 text-tool-quiz [%s mode] — Practice your %s skills!\n", *mode, *mode)
	fmt.Printf("   %d challenges loaded. Type your answer at the prompt.\n", len(challengeList))

	ui.RunInteractive(*mode, challengeList, sb)
}
