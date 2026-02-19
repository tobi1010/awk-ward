package challenges

func init() {
	All = append(All, []Challenge{
		// ===== EASY =====
		{
			ID:          "sed-e1",
			Title:       "Simple substitution",
			Description: "Replace the first occurrence of \"hello\" with \"goodbye\" on each line.",
			Difficulty:  Easy,
			Mode:        "sed",
			Input: `hello world
say hello to everyone
hello hello hello`,
			Expected:    `s/hello/goodbye/`,
			Hint:        "Use the s/old/new/ command to substitute text. Without flags, it replaces only the first match per line.",
			Explanation: "s/hello/goodbye/ substitutes the first occurrence of 'hello' with 'goodbye' on each line.",
		},
		{
			ID:          "sed-e2",
			Title:       "Global substitution",
			Description: "Replace all occurrences of \"a\" with \"o\" throughout the input.",
			Difficulty:  Easy,
			Mode:        "sed",
			Input: `the cat sat on a mat
banana and avocado
a strange aardvark appeared`,
			Expected:    `s/a/o/g`,
			Hint:        "Add the 'g' flag after the final delimiter to replace all occurrences, not just the first.",
			Explanation: "s/a/o/g replaces every occurrence of 'a' with 'o' on each line. The 'g' flag means global (all matches).",
		},
		{
			ID:          "sed-e3",
			Title:       "Delete matching lines",
			Description: "Delete all lines that contain the word \"error\".",
			Difficulty:  Easy,
			Mode:        "sed",
			Input: `info: server started
error: disk full
info: request handled
error: timeout
info: server stopped`,
			Expected:    `/error/d`,
			Hint:        "Use /pattern/d to delete lines matching a pattern.",
			Explanation: "/error/d matches lines containing 'error' and deletes them from the output.",
		},
		{
			ID:          "sed-e4",
			Title:       "Append text to each line",
			Description: "Add \" END\" to the end of every line.",
			Difficulty:  Easy,
			Mode:        "sed",
			Input: `first line
second line
third line`,
			Expected:    `s/$/ END/`,
			Hint:        "The $ anchor matches the end of a line. Use substitution to add text there.",
			Explanation: "s/$/ END/ matches the end of each line and appends ' END' to it.",
		},
		{
			ID:          "sed-e5",
			Title:       "Prepend text to each line",
			Description: "Add \"> \" to the beginning of every line.",
			Difficulty:  Easy,
			Mode:        "sed",
			Input: `alpha
beta
gamma`,
			Expected:    `s/^/> /`,
			Hint:        "The ^ anchor matches the beginning of a line. Use substitution to insert text there.",
			Explanation: "s/^/> / matches the start of each line and inserts '> ' before the existing content.",
		},
		{
			ID:          "sed-e6",
			Title:       "Delete empty lines",
			Description: "Remove all blank (empty) lines from the input.",
			Difficulty:  Easy,
			Mode:        "sed",
			Input: `line one

line two

line three`,
			Expected:    `/^$/d`,
			Hint:        "An empty line matches the pattern ^$ (start immediately followed by end). Use the d command to delete.",
			Explanation: "/^$/d matches lines that are completely empty (nothing between start and end) and deletes them.",
		},

		// ===== MEDIUM =====
		{
			ID:          "sed-m1",
			Title:       "Substitute on specific line",
			Description: "Replace \"old\" with \"new\" only on line 2.",
			Difficulty:  Medium,
			Mode:        "sed",
			Input: `this is old text
this is old text
this is old text`,
			Expected:    `2s/old/new/`,
			Hint:        "Prefix the s command with a line number to restrict it to that line.",
			Explanation: "2s/old/new/ applies the substitution only on line 2. The line number prefix addresses a specific line.",
		},
		{
			ID:          "sed-m2",
			Title:       "Delete a range of lines",
			Description: "Delete lines 2 through 4.",
			Difficulty:  Medium,
			Mode:        "sed",
			Input: `keep this
delete me
delete me too
also delete me
keep this too`,
			Expected:    `2,4d`,
			Hint:        "Use a line range (start,end) followed by the d command.",
			Explanation: "2,4d addresses lines 2 through 4 and deletes them. Only lines 1 and 5 remain.",
		},
		{
			ID:          "sed-m3",
			Title:       "Insert after matching line",
			Description: "Insert the text \"--- BREAK ---\" after every line containing \"START\".",
			Difficulty:  Medium,
			Mode:        "sed",
			Input: `BEGIN
START first section
content here
START second section
more content`,
			Expected:    `/START/a\--- BREAK ---`,
			Hint:        "The 'a' command appends text after the current line. Combine it with a pattern address.",
			Explanation: "/START/a\\--- BREAK --- finds lines matching 'START' and appends '--- BREAK ---' on a new line after each.",
		},
		{
			ID:          "sed-m4",
			Title:       "Case-insensitive substitution",
			Description: "Replace all occurrences of \"hello\" (case-insensitive) with \"hi\".",
			Difficulty:  Medium,
			Mode:        "sed",
			Input: `Hello there
HELLO WORLD
say hello now`,
			Expected:    `s/hello/hi/Ig`,
			Hint:        "GNU sed supports the 'I' flag for case-insensitive matching. Combine it with 'g' for global.",
			Explanation: "s/hello/hi/Ig uses the 'I' flag for case-insensitive matching and 'g' for replacing all occurrences.",
		},
		{
			ID:          "sed-m5",
			Title:       "Replace nth occurrence",
			Description: "Replace only the second occurrence of \"the\" with \"THE\" on each line.",
			Difficulty:  Medium,
			Mode:        "sed",
			Input: `the cat and the dog and the bird
the quick the brown the fox`,
			Expected:    `s/the/THE/2`,
			Hint:        "A number after the final delimiter replaces only that specific occurrence.",
			Explanation: "s/the/THE/2 replaces only the second occurrence of 'the' on each line. The number specifies which match to replace.",
		},
		{
			ID:          "sed-m6",
			Title:       "Multiple substitutions",
			Description: "Replace \"foo\" with \"bar\" and \"baz\" with \"qux\" in one sed expression.",
			Difficulty:  Medium,
			Mode:        "sed",
			Input: `foo and baz
baz or foo
foo foo baz baz`,
			Expected:    `s/foo/bar/g; s/baz/qux/g`,
			Hint:        "Chain multiple sed commands using semicolons.",
			Explanation: "s/foo/bar/g; s/baz/qux/g runs two substitutions in sequence: first replacing all 'foo' with 'bar', then all 'baz' with 'qux'.",
		},

		// ===== HARD =====
		{
			ID:          "sed-h1",
			Title:       "Swap two words with capture groups",
			Description: "Swap the first and second word on each line (words are separated by a single space).",
			Difficulty:  Hard,
			Mode:        "sed",
			Input: `hello world
foo bar
ping pong`,
			Expected:    `s/\([^ ]*\) \([^ ]*\)/\2 \1/`,
			Hint:        "Use \\( \\) to create capture groups and \\1, \\2 to reference them in the replacement.",
			Explanation: `s/\([^ ]*\) \([^ ]*\)/\2 \1/ captures two space-separated words into groups \1 and \2, then outputs them in reversed order.`,
		},
		{
			ID:          "sed-h2",
			Title:       "Remove HTML tags",
			Description: "Strip all HTML tags from the input, leaving only the text content.",
			Difficulty:  Hard,
			Mode:        "sed",
			Input: `<h1>Title</h1>
<p>This is <b>bold</b> text.</p>
<a href="url">Click here</a>`,
			Expected:    `s/<[^>]*>//g`,
			Hint:        "Match anything between < and > using a character class that excludes >.",
			Explanation: "s/<[^>]*>//g matches any HTML tag (< followed by non-> characters, followed by >) and removes it globally.",
		},
		{
			ID:          "sed-h3",
			Title:       "Extract text between brackets",
			Description: "Extract only the text inside square brackets on each line.",
			Difficulty:  Hard,
			Mode:        "sed",
			Input: `status: [OK]
message: [hello world]
code: [42]`,
			Expected:    `s/.*\[\(.*\)\].*/\1/`,
			Hint:        "Use .* to consume text before and after the brackets. Capture the content inside with \\( \\).",
			Explanation: `s/.*\[\(.*\)\].*/\1/ greedily matches everything up to [ then captures content until ] and replaces the whole line with just the captured group.`,
		},
		{
			ID:          "sed-h4",
			Title:       "Uppercase first letter",
			Description: "Capitalize the first letter of each line (using GNU sed).",
			Difficulty:  Hard,
			Mode:        "sed",
			Input: `apple pie
banana split
cherry tart`,
			Expected:    `s/./\u&/`,
			Hint:        "GNU sed supports \\u in the replacement to uppercase the next character. Use . to match the first character.",
			Explanation: `s/./\u&/ matches the first character (.) on each line and replaces it with its uppercase version. \u uppercases the next character, and & is the matched text.`,
		},
		{
			ID:          "sed-h5",
			Title:       "Remove trailing whitespace",
			Description: "Remove all trailing whitespace (spaces and tabs) from each line.",
			Difficulty:  Hard,
			Mode:        "sed",
			Input: `hello   ` + "\n" + `world	` + "\t" + `
foo  ` + "  ",
			Expected:    `s/[[:space:]]*$//`,
			Hint:        "Use the POSIX character class [[:space:]] to match spaces and tabs, anchored to end of line with $.",
			Explanation: "s/[[:space:]]*$// matches zero or more whitespace characters at the end of each line and removes them.",
		},
		{
			ID:          "sed-h6",
			Title:       "Duplicate line content",
			Description: "Duplicate the content of each line so it appears twice, separated by a space (on the same line).",
			Difficulty:  Hard,
			Mode:        "sed",
			Input: `hello
world
foo`,
			Expected:    `s/.*/& &/`,
			Hint:        "Use .* to match the entire line and & in the replacement to reference the matched text.",
			Explanation: "s/.*/& &/ matches the entire line content with .* and replaces it with two copies separated by a space. The & refers to the whole match.",
		},
		// ===== EASY (continued) =====
		{
			ID:          "sed-e7",
			Title:       "Replace digits with hash",
			Description: "Replace all digits with the '#' character.",
			Difficulty:  Easy,
			Mode:        "sed",
			Input: `order 42
item 7
total 100`,
			Expected:    `s/[0-9]/#/g`,
			Hint:        "Use a character class [0-9] to match digits and the g flag for global replacement.",
			Explanation: "s/[0-9]/#/g matches every digit and replaces it with '#'. The g flag ensures all occurrences are replaced.",
		},
		{
			ID:          "sed-e8",
			Title:       "Replace on specific line",
			Description: "Replace \"old\" with \"new\" only on line 3.",
			Difficulty:  Easy,
			Mode:        "sed",
			Input: `this is old
this is old
this is old
this is old`,
			Expected:    `3s/old/new/`,
			Hint:        "Prefix the s command with a line number to target that specific line.",
			Explanation: "3s/old/new/ applies the substitution only to line 3. Other lines pass through unchanged.",
		},
		{
			ID:          "sed-e9",
			Title:       "Delete lines matching pattern",
			Description: "Delete all lines that contain the word \"DEBUG\".",
			Difficulty:  Easy,
			Mode:        "sed",
			Input: `INFO: startup complete
DEBUG: loading modules
WARN: low memory
DEBUG: cache initialized
ERROR: disk full`,
			Expected:    `/DEBUG/d`,
			Hint:        "Use /pattern/d to delete lines matching a pattern.",
			Explanation: "/DEBUG/d matches lines containing 'DEBUG' and deletes them from the output.",
		},
		{
			ID:          "sed-e10",
			Title:       "Replace first word",
			Description: "Replace the first word of each line with \"START\".",
			Difficulty:  Easy,
			Mode:        "sed",
			Input: `hello world
foo bar baz
one two three`,
			Expected:    `s/^[^ ]*/START/`,
			Hint:        "Use ^ to anchor at the start and [^ ]* to match non-space characters (the first word).",
			Explanation: "s/^[^ ]*/START/ matches from the beginning of the line through the first sequence of non-space characters and replaces it with 'START'.",
		},

		// ===== MEDIUM (continued) =====
		{
			ID:          "sed-m7",
			Title:       "Back-reference in replacement",
			Description: "Wrap each word on each line with parentheses. A word is a sequence of non-space characters.",
			Difficulty:  Medium,
			Mode:        "sed",
			Input: `hello world
foo bar baz`,
			Expected:    `s/[^ ][^ ]*/(&)/g`,
			Hint:        "Use & in the replacement to refer to the entire matched text.",
			Explanation: "s/[^ ][^ ]*/(&)/g matches each word (one or more non-space chars) and wraps it with parentheses using & for the match.",
		},
		{
			ID:          "sed-m8",
			Title:       "Substitute in address range",
			Description: "Replace \"X\" with \"Y\" only on lines 2 through 4.",
			Difficulty:  Medium,
			Mode:        "sed",
			Input: `X marks the spot
X marks the spot
X marks the spot
X marks the spot
X marks the spot`,
			Expected:    `2,4s/X/Y/`,
			Hint:        "Use an address range (start,end) before the s command to limit which lines are affected.",
			Explanation: "2,4s/X/Y/ applies the substitution only to lines 2, 3, and 4. Lines 1 and 5 are untouched.",
		},
		{
			ID:          "sed-m9",
			Title:       "Negated address",
			Description: "Replace \"foo\" with \"bar\" on all lines that do NOT contain \"skip\".",
			Difficulty:  Medium,
			Mode:        "sed",
			Input: `foo is here
skip this foo
foo again
skip foo please
foo at last`,
			Expected:    `/skip/!s/foo/bar/`,
			Hint:        "Use ! after an address to negate it — the command runs on non-matching lines.",
			Explanation: "/skip/!s/foo/bar/ applies the substitution to all lines that do NOT match /skip/. The ! negates the address.",
		},
		{
			ID:          "sed-m10",
			Title:       "Insert text before match",
			Description: "Insert the text \">>> \" before every line containing \"IMPORTANT\".",
			Difficulty:  Medium,
			Mode:        "sed",
			Input: `normal line
IMPORTANT notice here
another line
IMPORTANT update required
final line`,
			Expected:    `/IMPORTANT/s/^/>>> /`,
			Hint:        "Combine an address pattern with s/^/prefix/ to add text at the start of matching lines.",
			Explanation: "/IMPORTANT/s/^/>>> / selects lines matching 'IMPORTANT' and inserts '>>> ' at the start using the ^ anchor.",
		},

		// ===== HARD (continued) =====
		{
			ID:          "sed-h7",
			Title:       "Capture group rearrangement",
			Description: "Rearrange \"first-last\" to \"last, first\" on each line.",
			Difficulty:  Hard,
			Mode:        "sed",
			Input: `John-Smith
Jane-Doe
Bob-Brown`,
			Expected:    `s/\(.*\)-\(.*\)/\2, \1/`,
			Hint:        "Use \\( \\) capture groups to grab text before and after the hyphen, then rearrange with \\1 and \\2.",
			Explanation: `s/\(.*\)-\(.*\)/\2, \1/ captures everything before the hyphen as \1 and after as \2, then outputs them as "last, first".`,
		},
		{
			ID:          "sed-h8",
			Title:       "Transliterate characters",
			Description: "Transliterate all lowercase vowels (aeiou) to uppercase (AEIOU).",
			Difficulty:  Hard,
			Mode:        "sed",
			Input: `hello world
the quick brown fox
jumps over the lazy dog`,
			Expected:    `y/aeiou/AEIOU/`,
			Hint:        "The y command transliterates characters one-to-one, similar to the tr utility.",
			Explanation: "y/aeiou/AEIOU/ transliterates each character in the first set to the corresponding character in the second set.",
		},
		{
			ID:          "sed-h9",
			Title:       "Multi-command chain",
			Description: "Delete blank lines, replace \"error\" with \"ERROR\", and append \" [processed]\" to the end of each remaining line.",
			Difficulty:  Hard,
			Mode:        "sed",
			Input: `info: all good

error: disk full
info: recovered

error: timeout`,
			Expected:    `/^$/d; s/error/ERROR/g; s/$/ [processed]/`,
			Hint:        "Chain multiple commands with semicolons. Each command is applied to the result of the previous one.",
			Explanation: "/^$/d removes blank lines. s/error/ERROR/g uppercases 'error'. s/$/ [processed]/ appends text to each line end.",
		},
		{
			ID:          "sed-h10",
			Title:       "Extract and reformat",
			Description: "Reformat lines from \"key=value\" to \"value (key)\".",
			Difficulty:  Hard,
			Mode:        "sed",
			Input: `name=Alice
age=30
city=Paris`,
			Expected:    `s/\(.*\)=\(.*\)/\2 (\1)/`,
			Hint:        "Use capture groups to grab the key and value parts, then rearrange them in the replacement.",
			Explanation: `s/\(.*\)=\(.*\)/\2 (\1)/ captures the key as \1 and value as \2, then outputs "value (key)".`,
		},
	}...)
}
