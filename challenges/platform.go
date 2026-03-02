package challenges

import (
	"sort"

	"github.com/tobi1010/awk-ward/runner"
)

// AvailableByMode returns challenges for the current platform/toolchain.
func AvailableByMode(mode string) []Challenge {
	var result []Challenge
	for _, c := range All {
		if c.Mode != mode {
			continue
		}
		adapted, ok := adaptForPlatform(c)
		if ok {
			result = append(result, adapted)
		}
	}
	return result
}

// AvailableFilter returns platform-compatible challenges matching mode and difficulty.
func AvailableFilter(mode string, level Difficulty) []Challenge {
	var result []Challenge
	for _, c := range AvailableByMode(mode) {
		if c.Difficulty == level {
			result = append(result, c)
		}
	}
	return result
}

// AvailableIncremental returns platform-compatible challenges sorted easy → medium → hard.
func AvailableIncremental(mode string) []Challenge {
	all := AvailableByMode(mode)
	sort.SliceStable(all, func(i, j int) bool {
		return difficultyOrder(all[i].Difficulty) < difficultyOrder(all[j].Difficulty)
	})
	return all
}

func adaptForPlatform(c Challenge) (Challenge, bool) {
	if c.Mode != "sed" {
		return c, true
	}
	return adaptForSedFlavor(c, runner.DetectSedFlavor())
}

func adaptForSedFlavor(c Challenge, flavor runner.SedFlavor) (Challenge, bool) {
	if flavor == runner.SedFlavorGNU || flavor == runner.SedFlavorUnknown {
		return c, true
	}

	switch c.ID {
	case "sed-m4":
		c.Hint = "Portable sed fallback: match the case variants explicitly, then replace globally."
		c.Expected = `s/[Hh][Ee][Ll][Ll][Oo]/hi/g`
		c.Explanation = "BSD/POSIX sed does not support the GNU-only I flag, so this variant matches the uppercase/lowercase forms explicitly and replaces them globally."
		return c, true
	case "sed-h4":
		c.Title = "Collapse repeated spaces"
		c.Description = "Replace each run of two or more spaces with a single space."
		c.Input = `apple   pie
banana     split
cherry  tart`
		c.Expected = `s/  */ /g`
		c.Hint = "A pattern of two spaces followed by zero or more spaces matches any run of repeated spaces."
		c.Explanation = "Portable sed cannot uppercase characters generally, so this fallback uses the portable pattern '  *' to match runs of at least two spaces and collapses them to one."
		return c, true
	default:
		return c, true
	}
}
