package runner

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const timeout = 2 * time.Second

type SedFlavor string

const (
	SedFlavorGNU     SedFlavor = "gnu"
	SedFlavorBSD     SedFlavor = "bsd"
	SedFlavorUnknown SedFlavor = "unknown"
)

// Result holds the output of a command execution.
type Result struct {
	Output string
	Stderr string
	Err    error
}

// Run executes a jq filter against the given JSON input.
func Run(filter, jsonInput string) Result {
	return runCmd([]string{"jq", filter}, jsonInput)
}

// RunAwk executes an awk program against the given text input.
func RunAwk(program, input string) Result {
	return runCmd([]string{"awk", program}, input)
}

// RunRegex executes grep -E with the given pattern against the input.
// Exit code 1 (no match) is treated as a valid result, not an error.
func RunRegex(pattern, input string) Result {
	r := runCmd([]string{"grep", "-E", pattern}, input)
	if r.Err != nil && r.Stderr == "" {
		// grep returns exit code 1 for no matches — treat as empty output, not error
		r.Err = nil
	}
	return r
}

// RunSed executes a sed expression against the given text input.
func RunSed(expression, input string) Result {
	return runCmd([]string{"sed", expression}, input)
}

// runCmd executes a command with the given input on stdin.
func runCmd(args []string, input string) Result {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Stdin = strings.NewReader(input)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return Result{Err: fmt.Errorf("timeout: command took longer than %s", timeout)}
	}

	return Result{
		Output: stdout.String(),
		Stderr: stderr.String(),
		Err:    err,
	}
}

// CheckJq verifies that jq is available on PATH.
func CheckJq() error {
	_, err := exec.LookPath("jq")
	if err != nil {
		return fmt.Errorf("jq not found on PATH — please install jq first (https://jqlang.github.io/jq/)")
	}
	return nil
}

// CheckAwk verifies that awk is available on PATH.
func CheckAwk() error {
	_, err := exec.LookPath("awk")
	if err != nil {
		return fmt.Errorf("awk not found on PATH — please install awk first")
	}
	return nil
}

// CheckGrep verifies that grep is available on PATH.
func CheckGrep() error {
	_, err := exec.LookPath("grep")
	if err != nil {
		return fmt.Errorf("grep not found on PATH — please install grep first")
	}
	return nil
}

// CheckSed verifies that sed is available on PATH.
func CheckSed() error {
	_, err := exec.LookPath("sed")
	if err != nil {
		return fmt.Errorf("sed not found on PATH — please install sed first")
	}
	return nil
}

// CheckTool verifies that the required tool for the given mode is available.
func CheckTool(mode string) error {
	switch mode {
	case "jq":
		return CheckJq()
	case "awk":
		return CheckAwk()
	case "regex":
		return CheckGrep()
	case "sed":
		return CheckSed()
	default:
		return fmt.Errorf("unknown mode: %s", mode)
	}
}

// Compare runs both the user's answer and the expected answer against the input,
// and returns whether the outputs match. It dispatches to the right runner based on mode.
func Compare(mode, userAnswer, expectedAnswer, input string) (match bool, userResult, expectedResult Result) {
	runFn := runForMode(mode)
	userResult = runFn(userAnswer, input)
	expectedResult = runFn(expectedAnswer, input)

	if userResult.Err != nil || expectedResult.Err != nil {
		return false, userResult, expectedResult
	}

	return normalize(userResult.Output) == normalize(expectedResult.Output), userResult, expectedResult
}

// runForMode returns the appropriate run function for the given mode.
func runForMode(mode string) func(string, string) Result {
	switch mode {
	case "awk":
		return RunAwk
	case "regex":
		return RunRegex
	case "sed":
		return RunSed
	default:
		return Run
	}
}

// normalize trims whitespace and normalizes line endings for comparison.
func normalize(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return s
}

func isGNUSedVersion(output string) bool {
	return strings.Contains(strings.ToLower(output), "gnu sed")
}

// DetectSedFlavor returns the installed sed flavor. Non-GNU sed variants are
// treated as BSD-style for challenge compatibility decisions.
func DetectSedFlavor() SedFlavor {
	if _, err := exec.LookPath("sed"); err != nil {
		return SedFlavorUnknown
	}
	out, err := exec.Command("sed", "--version").CombinedOutput()
	if err == nil && isGNUSedVersion(string(out)) {
		return SedFlavorGNU
	}
	if err != nil {
		return SedFlavorBSD
	}
	return SedFlavorUnknown
}
