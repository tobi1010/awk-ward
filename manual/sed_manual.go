package manual

var sedSections = []Section{
	{
		Title:    "Basic Syntax",
		Keywords: []string{"syntax", "basic", "structure", "command", "introduction"},
		Mode:     "sed",
		Content: `sed processes text line-by-line, applying commands to each line.
The basic form is: sed 'command' input

  echo "hello world" | sed 's/hello/hi/'
  => hi world

You can also read from a file: sed 's/old/new/' file.txt`,
	},
	{
		Title:    "Substitution (s/old/new/)",
		Keywords: []string{"substitute", "substitution", "s/", "replace", "search and replace"},
		Mode:     "sed",
		Content: `The s command replaces the first occurrence of a pattern on each line.
Syntax: s/pattern/replacement/

  echo "hello world" | sed 's/world/earth/'
  => hello earth

  echo "foo bar foo" | sed 's/foo/baz/'
  => baz bar foo

Only the first match per line is replaced by default.`,
	},
	{
		Title:    "Global Substitution (s/old/new/g)",
		Keywords: []string{"global", "g flag", "replace all", "all occurrences"},
		Mode:     "sed",
		Content: `Add the g flag to replace all occurrences on a line, not just the first.

  echo "foo bar foo baz foo" | sed 's/foo/X/g'
  => X bar X baz X

You can also use a number to replace the Nth match:

  echo "foo foo foo" | sed 's/foo/X/2'
  => foo X foo`,
	},
	{
		Title:    "Delete Lines (d)",
		Keywords: []string{"delete", "d", "remove lines", "drop"},
		Mode:     "sed",
		Content: `The d command deletes lines that match a pattern or address.

  echo -e "one\ntwo\nthree" | sed '2d'
  => one
  => three

  echo -e "apple\nbanana\napricot" | sed '/^a/d'
  => banana

  echo -e "one\ntwo\nthree\nfour" | sed '2,3d'
  => one
  => four`,
	},
	{
		Title:    "Print Lines (p)",
		Keywords: []string{"print", "p", "-n", "display", "show"},
		Mode:     "sed",
		Content: `The p command prints matching lines. Use -n to suppress default output.

  echo -e "one\ntwo\nthree" | sed -n '2p'
  => two

  echo -e "apple\nbanana\ncherry" | sed -n '/an/p'
  => banana

Without -n, matched lines are printed twice (once by p, once by default).`,
	},
	{
		Title:    "Line Addressing",
		Keywords: []string{"line number", "address", "range", "line range", "line addressing"},
		Mode:     "sed",
		Content: `Commands can be restricted to specific lines by number or range.

  echo -e "a\nb\nc\nd" | sed '3s/.*/REPLACED/'
  => a
  => b
  => REPLACED
  => d

Ranges use comma: start,end

  echo -e "1\n2\n3\n4\n5" | sed '2,4s/.*/X/'
  => 1
  => X
  => X
  => X
  => 5

Use $ for the last line:

  echo -e "a\nb\nc" | sed '$s/.*/LAST/'
  => a
  => b
  => LAST`,
	},
	{
		Title:    "Pattern Addressing",
		Keywords: []string{"pattern", "regex address", "/pattern/", "match address"},
		Mode:     "sed",
		Content: `Use /pattern/ to apply a command only to lines matching the regex.

  echo -e "cat\ndog\ncamel" | sed '/^c/s/$/ (starts with c)/'
  => cat (starts with c)
  => dog
  => camel (starts with c)

Two patterns define a range (from first match to second match):

  echo -e "start\nhello\nworld\nend" | sed '/start/,/end/s/.*/>> &/'
  => >> start
  => >> hello
  => >> world
  => >> end`,
	},
	{
		Title:    "Negation (!)",
		Keywords: []string{"negation", "!", "invert", "not matching", "exclude"},
		Mode:     "sed",
		Content: `The ! operator inverts the address match, applying to non-matching lines.

  echo -e "apple\nbanana\ncherry" | sed '/banana/!d'
  => banana

  echo -e "one\ntwo\nthree" | sed '2!s/$/ (not line 2)/'
  => one (not line 2)
  => two
  => three (not line 2)`,
	},
	{
		Title:    "Append (a)",
		Keywords: []string{"append", "a", "add after", "insert after"},
		Mode:     "sed",
		Content: `The a command appends text after the matched line.

  echo -e "one\ntwo\nthree" | sed '2a\inserted'
  => one
  => two
  => inserted
  => three

  echo -e "header\ndata" | sed '/header/a\---'
  => header
  => ---
  => data`,
	},
	{
		Title:    "Insert (i)",
		Keywords: []string{"insert", "i", "add before", "insert before"},
		Mode:     "sed",
		Content: `The i command inserts text before the matched line.

  echo -e "one\ntwo\nthree" | sed '2i\inserted'
  => one
  => inserted
  => two
  => three

  echo -e "data\nfooter" | sed '/footer/i\---'
  => data
  => ---
  => footer`,
	},
	{
		Title:    "Change (c)",
		Keywords: []string{"change", "c", "replace line", "overwrite line"},
		Mode:     "sed",
		Content: `The c command replaces the entire matched line with new text.

  echo -e "one\ntwo\nthree" | sed '2c\REPLACED'
  => one
  => REPLACED
  => three

  echo -e "old\nkeep\nold" | sed '/old/c\new'
  => new
  => keep
  => new`,
	},
	{
		Title:    "Quit (q)",
		Keywords: []string{"quit", "q", "stop", "exit", "early termination"},
		Mode:     "sed",
		Content: `The q command stops processing after the current line.

  echo -e "one\ntwo\nthree\nfour" | sed '2q'
  => one
  => two

  echo -e "aaa\nbbb\nccc" | sed '/bbb/q'
  => aaa
  => bbb

Useful for extracting just the first N lines or stopping at a marker.`,
	},
	{
		Title:    "Multiple Commands",
		Keywords: []string{"multiple", "semicolon", "-e", "several commands", "chain"},
		Mode:     "sed",
		Content: `Run multiple commands using semicolons or multiple -e flags.

  echo "hello world" | sed 's/hello/hi/; s/world/earth/'
  => hi earth

  echo "hello world" | sed -e 's/hello/hi/' -e 's/world/earth/'
  => hi earth

Use curly braces to group commands for an address:

  echo -e "aa\nbb\ncc" | sed '/bb/{ s/bb/BB/; s/$/!/ }'
  => aa
  => BB!
  => cc`,
	},
	{
		Title:    "Capture Groups",
		Keywords: []string{"capture", "group", "backreference", "\\1", "\\2", "parentheses"},
		Mode:     "sed",
		Content: `Use \(...\) to capture groups and \1, \2, etc. to reference them.

  echo "2025-01-15" | sed 's/\([0-9]*\)-\([0-9]*\)-\([0-9]*\)/\3\/\2\/\1/'
  => 15/01/2025

  echo "John Smith" | sed 's/\(.*\) \(.*\)/\2, \1/'
  => Smith, John

With extended regex (-E), use plain parentheses:

  echo "John Smith" | sed -E 's/(.*) (.*)/\2, \1/'
  => Smith, John`,
	},
	{
		Title:    "Character Classes",
		Keywords: []string{"character class", "[abc]", "[0-9]", "[:alpha:]", "bracket expression"},
		Mode:     "sed",
		Content: `Character classes match one character from a set.

  echo "abc123" | sed 's/[0-9]/#/g'
  => abc###

  echo "abc123" | sed 's/[a-z]/X/g'
  => XXX123

POSIX classes are also available:

  echo "abc 123" | sed 's/[[:alpha:]]/#/g'
  => ### 123

  echo "abc 123" | sed 's/[[:digit:]]/#/g'
  => abc ###`,
	},
	{
		Title:    "Anchors",
		Keywords: []string{"anchor", "^", "$", "beginning", "end", "start of line", "end of line"},
		Mode:     "sed",
		Content: `^ matches the start of a line and $ matches the end.

  echo "hello" | sed 's/^/>> /'
  => >> hello

  echo "hello" | sed 's/$/ <</'
  => hello <<

  echo -e "foo bar\nbaz foo" | sed 's/^foo/FOO/'
  => FOO bar
  => baz foo`,
	},
	{
		Title:    "The Hold Space",
		Keywords: []string{"hold space", "h", "H", "g", "G", "x", "swap", "buffer"},
		Mode:     "sed",
		Content: `sed has two buffers: pattern space (current line) and hold space (auxiliary).
h/H copy/append pattern space to hold space.
g/G copy/append hold space to pattern space.
x swaps them.

Reverse lines of input:

  echo -e "one\ntwo\nthree" | sed -n '1!G;h;$p'
  => three
  => two
  => one

Append next line to current:

  echo -e "key\nvalue" | sed 'N;s/\n/: /'
  => key: value`,
	},
	{
		Title:    "Branch and Labels",
		Keywords: []string{"branch", "label", "b", "t", ":label", "jump", "loop"},
		Mode:     "sed",
		Content: `Labels (:name) and branches (b, t) allow flow control.
b jumps to a label (or end if none given). t jumps only if the last s/// succeeded.

Remove all duplicate consecutive spaces:

  echo "too   many    spaces" | sed -E ':loop; s/  / /; t loop'
  => too many spaces

Skip processing for certain lines:

  echo -e "keep\nskip\nkeep" | sed '/skip/b; s/$/ processed/'
  => keep processed
  => skip
  => keep processed`,
	},
	{
		Title:    "Transliterate (y)",
		Keywords: []string{"transliterate", "y", "y/", "character map", "tr"},
		Mode:     "sed",
		Content: `The y command transliterates characters one-to-one, similar to tr.
Syntax: y/source/dest/

  echo "hello" | sed 'y/helo/HELO/'
  => HELLO

  echo "abc" | sed 'y/abc/xyz/'
  => xyz

Unlike s///, y does not use regex. Each character in source maps to
the corresponding character in dest. Both strings must be the same length.`,
	},
	{
		Title:    "Read/Write Files",
		Keywords: []string{"read file", "write file", "r", "w", "file io"},
		Mode:     "sed",
		Content: `The r command reads a file and appends its contents after the current line.
The w command writes the pattern space to a file.

  echo -e "before\nafter" | sed '1r /dev/stdin'
  (reads from stdin and inserts after line 1)

Write matching lines to a file:

  echo -e "good\nbad\ngood" | sed -n '/good/w /tmp/good.txt'
  (writes lines containing "good" to /tmp/good.txt)

  echo -e "one\ntwo" | sed '/one/w /dev/stdout'
  => one
  => two
  (line "one" is written to stdout by w, all lines printed normally)`,
	},
	{
		Title:    "Case Conversion (GNU)",
		Keywords: []string{"case", "uppercase", "lowercase", "\\U", "\\L", "\\u", "\\l", "case conversion"},
		Mode:     "sed",
		Content: `GNU sed supports case conversion in the replacement string.
\U converts to uppercase, \L to lowercase until \E or end.
\u / \l convert just the next character.

  echo "hello world" | sed 's/.*/\U&/'
  => HELLO WORLD

  echo "HELLO WORLD" | sed 's/.*/\L&/'
  => hello world

  echo "john doe" | sed -E 's/\b(\w)/\u\1/g'
  => John Doe

Note: These are GNU sed extensions, not available in all sed versions.`,
	},
	{
		Title:    "In-place Editing",
		Keywords: []string{"in-place", "-i", "edit file", "modify file", "inplace"},
		Mode:     "sed",
		Content: `The -i flag edits files in place (modifying the original file).

  sed -i 's/old/new/g' file.txt
  (replaces all "old" with "new" directly in file.txt)

Create a backup before editing:

  sed -i.bak 's/old/new/g' file.txt
  (saves original as file.txt.bak, edits file.txt)

On macOS (BSD sed), -i requires an argument:

  sed -i '' 's/old/new/g' file.txt

For portability, always use -i.bak or -i '' explicitly.`,
	},
	{
		Title:    "Extended Regex (-E)",
		Keywords: []string{"extended", "-E", "ERE", "-r", "extended regex", "regular expression"},
		Mode:     "sed",
		Content: `Use -E (or -r on older GNU sed) for extended regular expressions.
With ERE, +, ?, (), {}, and | do not need backslash escaping.

Basic regex (BRE):
  echo "aab" | sed 's/a\+/X/'
  => Xb

Extended regex (ERE):
  echo "aab" | sed -E 's/a+/X/'
  => Xb

  echo "cat bat hat" | sed -E 's/(cat|bat)/X/g'
  => X X hat

  echo "abccc" | sed -E 's/c{2}/X/'
  => abXc`,
	},
	{
		Title:    "Common Patterns",
		Keywords: []string{"common", "recipes", "whitespace", "blank lines", "trim", "examples"},
		Mode:     "sed",
		Content: `Commonly used sed one-liners:

Remove leading whitespace:
  echo "   hello" | sed 's/^[[:space:]]*//'
  => hello

Remove trailing whitespace:
  echo "hello   " | sed 's/[[:space:]]*$//'
  => hello

Remove blank lines:
  echo -e "one\n\ntwo\n\nthree" | sed '/^$/d'
  => one
  => two
  => three

Remove HTML tags:
  echo "<b>bold</b>" | sed 's/<[^>]*>//g'
  => bold

Add line numbers:
  echo -e "a\nb\nc" | sed '=' | sed 'N;s/\n/\t/'
  => 1	a
  => 2	b
  => 3	c`,
	},
	{
		Title:    "Debugging Tips",
		Keywords: []string{"debug", "debugging", "test", "troubleshoot", "tips"},
		Mode:     "sed",
		Content: `Tips for testing and debugging sed commands:

Test without modifying files (omit -i):
  sed 's/old/new/g' file.txt   # prints result, does not modify

Use -n with p to see what matches:
  echo -e "one\ntwo\nthree" | sed -n '/two/p'
  => two

Print line numbers with = to understand addressing:
  echo -e "aa\nbb\ncc" | sed -n '=;p'
  => 1
  => aa
  => 2
  => bb
  => 3
  => cc

Use a different delimiter when patterns contain /:
  echo "/usr/local/bin" | sed 's|/usr/local|/opt|'
  => /opt/bin

Build up complex commands incrementally. Test each step:
  echo "test" | sed 's/t/T/'         # first step
  echo "test" | sed 's/t/T/; s/e/E/' # add second step`,
	},
}

func init() {
	sections = append(sections, sedSections...)
}
