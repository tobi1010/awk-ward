package ui

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/chzyer/readline"
	"github.com/fatih/color"

	"github.com/tobi1010/awk-ward/challenges"
	"github.com/tobi1010/awk-ward/manual"
	"github.com/tobi1010/awk-ward/runner"
	"github.com/tobi1010/awk-ward/score"
)

var (
	bold   = color.New(color.Bold)
	green  = color.New(color.FgGreen, color.Bold)
	red    = color.New(color.FgRed, color.Bold)
	yellow = color.New(color.FgYellow)
	cyan   = color.New(color.FgCyan)
	dimmed = color.New(color.Faint)
)

func challengeIDs(challengeList []challenges.Challenge) []string {
	ids := make([]string, 0, len(challengeList))
	for _, c := range challengeList {
		ids = append(ids, c.ID)
	}
	return ids
}

func runnerErrText(res runner.Result) string {
	msg := strings.TrimSpace(res.Stderr)
	if msg != "" {
		return msg
	}
	if res.Err != nil {
		return res.Err.Error()
	}
	return "unknown error"
}

// promptForMode returns the interactive prompt string for the given mode.
func promptForMode(mode string) string {
	switch mode {
	case "awk":
		return "awk> "
	case "regex":
		return "regex> "
	case "sed":
		return "sed> "
	default:
		return "jq> "
	}
}

// inputLabel returns the label for the input section based on mode.
func inputLabel(mode string) string {
	switch mode {
	case "jq":
		return "Input JSON:"
	default:
		return "Input:"
	}
}

// RunInteractive starts the interactive challenge loop.
func RunInteractive(mode string, challengeList []challenges.Challenge, sb *score.ScoreBoard) {
	// Find first unsolved challenge to resume progress
	startIdx := 0
	for i, c := range challengeList {
		if !sb.IsSolved(c.ID) {
			startIdx = i
			break
		}
	}

	home, _ := os.UserHomeDir()
	rl, err := readline.NewEx(&readline.Config{
		Prompt:      promptForMode(mode),
		HistoryFile: home + "/.awk-ward/history",
	})
	if err != nil {
		fmt.Printf("Error initializing readline: %v\n", err)
		return
	}
	defer rl.Close()

	for i := startIdx; i < len(challengeList); {
		c := challengeList[i]

		if sb.IsSolved(c.ID) {
			i++
			continue
		}

		printChallenge(mode, c, i+1, len(challengeList))

		advance := runChallenge(mode, rl, c, sb)
		if advance == -1 { // quit
			break
		}
		i += advance
	}

	printSummary(mode, challengeList, sb)
}

// printChallenge displays the challenge prompt.
func printChallenge(mode string, c challenges.Challenge, num, total int) {
	fmt.Println()
	bold.Printf("━━━ Challenge %d/%d [%s] ━━━\n", num, total, c.Difficulty)
	bold.Println(c.Title)
	fmt.Println(c.Description)
	fmt.Println()
	cyan.Println(inputLabel(mode))
	fmt.Println(c.Input)
	fmt.Println()
	dimmed.Println("Commands: hint, skip, quit, man <keyword>")
}

// runChallenge handles the input loop for a single challenge.
// Returns: 1 to advance, 0 to stay, -1 to quit.
func runChallenge(mode string, rl *readline.Instance, c challenges.Challenge, sb *score.ScoreBoard) int {
	for {
		line, err := rl.Readline()
		if err != nil {
			if err == readline.ErrInterrupt || err == io.EOF {
				return -1
			}
			continue
		}

		input := strings.TrimSpace(line)
		if input == "" {
			continue
		}

		switch input {
		case "quit", "q":
			return -1
		case "skip", "next":
			yellow.Println("⏭  Skipped.")
			return 1
		case "hint":
			sb.RecordHint(c.ID)
			yellow.Printf("💡 Hint: %s\n", c.Hint)
			continue
		case "solution", "solve":
			sb.RecordHint(c.ID)
			yellow.Printf("📖 Solution: %s\n", c.Expected)
			yellow.Println("   Explanation: " + c.Explanation)
			continue
		case "man":
			printManTopics(mode)
			continue
		}

		if strings.HasPrefix(input, "man ") {
			keyword := strings.TrimSpace(input[4:])
			if keyword != "" {
				printManSearch(mode, keyword)
			}
			continue
		}

		match, userRes, expectedRes := runner.Compare(mode, input, c.Expected, c.Input)
		if expectedRes.Err != nil {
			red.Println("⚠ Challenge error.")
			red.Printf("   Built-in solution failed: %s\n", runnerErrText(expectedRes))
			continue
		}
		sb.Record(c.ID, match)

		if match {
			green.Println("✅ Correct!")
			dimmed.Printf("   Your answer: %s\n", input)
			if err := sb.Save(); err != nil {
				dimmed.Printf("   (warning: could not save progress: %v)\n", err)
			}
			return 1
		}

		red.Println("❌ Incorrect.")
		if userRes.Err != nil {
			red.Printf("   Error: %s\n", strings.TrimSpace(userRes.Stderr))
		} else {
			fmt.Println("   Expected output:")
			cyan.Printf("   %s\n", strings.TrimSpace(expectedRes.Output))
			fmt.Println("   Your output:")
			red.Printf("   %s\n", strings.TrimSpace(userRes.Output))
		}
	}
}

// printSummary displays the final score summary.
func printSummary(mode string, challengeList []challenges.Challenge, sb *score.ScoreBoard) {
	total, solved, hints := sb.SummaryFor(challengeIDs(challengeList))
	fmt.Println()
	bold.Println("━━━ Session Summary ━━━")
	fmt.Printf("  Solved: %d/%d\n", solved, total)
	fmt.Printf("  Hints used: %d\n", hints)
	if solved >= len(challengeList) && len(challengeList) > 0 {
		green.Printf("  🎉 All %s challenges completed!\n", mode)
	}
	fmt.Println()
}

// printManTopics displays all available manual topics in columns.
func printManTopics(mode string) {
	topics := manual.ListTopics(mode)
	bold.Printf("\nAvailable %s manual topics:\n", mode)
	fmt.Println("  Usage: man <keyword>")
	fmt.Println()
	for _, t := range topics {
		fmt.Printf("  - %s\n", t)
	}
	fmt.Println()
}

// printManSearch searches the manual and displays matching sections.
func printManSearch(mode, keyword string) {
	results := manual.Search(mode, keyword)
	if len(results) == 0 {
		yellow.Printf("No manual entry found for %q. Type 'man' to list all topics.\n", keyword)
		return
	}
	for _, s := range results {
		fmt.Println()
		bold.Printf("━━━ %s ━━━\n", s.Title)
		cyan.Println(s.Content)
	}
	fmt.Println()
}

// SelectMode displays an interactive mode selection menu and returns the chosen mode.
// Returns "" if the user cancels (EOF/Ctrl+C).
func SelectMode() string {
	modes := []struct {
		key  string
		desc string
	}{
		{"jq", "JSON processor"},
		{"awk", "Text processing"},
		{"sed", "Stream editor"},
		{"regex", "Regular expressions"},
	}

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println()
		bold.Println("Select a training mode:")
		fmt.Println()
		for i, m := range modes {
			cyan.Printf("  %d) %-8s", i+1, m.key)
			fmt.Printf("— %s\n", m.desc)
		}
		fmt.Println()
		fmt.Print("Enter choice [1-4]: ")

		line, err := reader.ReadString('\n')
		if err != nil {
			return ""
		}
		choice := strings.TrimSpace(line)
		switch choice {
		case "1":
			return "jq"
		case "2":
			return "awk"
		case "3":
			return "sed"
		case "4":
			return "regex"
		default:
			red.Printf("Invalid choice %q. Please enter 1, 2, 3, or 4.\n", choice)
		}
	}
}

// PrintList displays all challenges with their completion status.
func PrintList(challengeList []challenges.Challenge, sb *score.ScoreBoard) {
	currentDifficulty := challenges.Difficulty("")
	for _, c := range challengeList {
		if c.Difficulty != currentDifficulty {
			currentDifficulty = c.Difficulty
			fmt.Println()
			bold.Printf("[%s]\n", strings.ToUpper(string(c.Difficulty)))
		}

		status := "  "
		if sb.IsSolved(c.ID) {
			status = green.Sprint("✓ ")
		}
		fmt.Printf("  %s%-4s %s\n", status, c.ID, c.Title)
	}
	fmt.Println()
	total, solved, _ := sb.SummaryFor(challengeIDs(challengeList))
	fmt.Printf("Progress: %d/%d solved\n", solved, total)
}
