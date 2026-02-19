package manual

var awkSections = []Section{
	{
		Title:    "Basic Syntax",
		Keywords: []string{"syntax", "pattern", "action", "basic", "structure"},
		Mode:     "awk",
		Content: `awk programs consist of pattern-action pairs: pattern { action }.
If the pattern matches, the action is executed for that line.

  echo -e "hello\nworld" | awk '{ print }'
  => hello
  => world`,
	},
	{
		Title:    "Print ($0)",
		Keywords: []string{"print", "$0", "whole line", "line"},
		Mode:     "awk",
		Content: `$0 represents the entire current line. print without arguments prints $0.

  echo -e "hello world" | awk '{ print $0 }'
  => hello world

  echo -e "one\ntwo" | awk '{ print }'
  => one
  => two`,
	},
	{
		Title:    "Fields ($1, $2, ...)",
		Keywords: []string{"fields", "$1", "$2", "columns", "field access"},
		Mode:     "awk",
		Content: `awk splits each line into fields by whitespace. $1 is the first field, $2 the second, etc.

  echo "Alice 30 Engineer" | awk '{ print $1 }'
  => Alice

  echo "Alice 30 Engineer" | awk '{ print $1, $3 }'
  => Alice Engineer`,
	},
	{
		Title:    "Field Separator (FS)",
		Keywords: []string{"FS", "field separator", "-F", "delimiter", "csv", "comma"},
		Mode:     "awk",
		Content: `Use -F or BEGIN { FS="..." } to set the field separator.

  echo "Alice,30,Engineer" | awk -F',' '{ print $2 }'
  => 30

  echo "Alice:30:Engineer" | awk 'BEGIN { FS=":" } { print $1 }'
  => Alice`,
	},
	{
		Title:    "NR (Line Number)",
		Keywords: []string{"NR", "line number", "record number", "row number"},
		Mode:     "awk",
		Content: `NR is the current record (line) number, starting at 1.

  echo -e "a\nb\nc" | awk '{ print NR, $0 }'
  => 1 a
  => 2 b
  => 3 c`,
	},
	{
		Title:    "NF (Number of Fields)",
		Keywords: []string{"NF", "number of fields", "field count", "columns count"},
		Mode:     "awk",
		Content: `NF holds the number of fields in the current record.

  echo "one two three" | awk '{ print NF }'
  => 3

  echo -e "a b\nc d e" | awk '{ print NR, "has", NF, "fields" }'
  => 1 has 2 fields
  => 2 has 3 fields`,
	},
	{
		Title:    "$NF (Last Field)",
		Keywords: []string{"$NF", "last field", "last column"},
		Mode:     "awk",
		Content: `$NF refers to the last field on the current line.

  echo "one two three" | awk '{ print $NF }'
  => three

  echo "path/to/file.txt" | awk -F'/' '{ print $NF }'
  => file.txt`,
	},
	{
		Title:    "BEGIN Block",
		Keywords: []string{"BEGIN", "initialization", "header", "setup"},
		Mode:     "awk",
		Content: `The BEGIN block runs once before any input is processed. Useful for setup.

  echo -e "1\n2\n3" | awk 'BEGIN { print "Start" } { print $0 }'
  => Start
  => 1
  => 2
  => 3`,
	},
	{
		Title:    "END Block",
		Keywords: []string{"END", "cleanup", "summary", "total", "finish"},
		Mode:     "awk",
		Content: `The END block runs once after all input has been processed.

  echo -e "10\n20\n30" | awk '{ sum += $1 } END { print "Total:", sum }'
  => Total: 60`,
	},
	{
		Title:    "Pattern Matching",
		Keywords: []string{"pattern", "regex", "match", "grep", "/regex/"},
		Mode:     "awk",
		Content: `A regex pattern between // selects lines that match.

  echo -e "apple\nbanana\napricot" | awk '/^a/ { print }'
  => apple
  => apricot

  echo -e "error: fail\ninfo: ok" | awk '/error/ { print }'
  => error: fail`,
	},
	{
		Title:    "Comparison Patterns",
		Keywords: []string{"comparison", "condition", "greater", "equal", "less", "relational"},
		Mode:     "awk",
		Content: `You can use comparison expressions as patterns.

  echo -e "Alice 90\nBob 45\nCara 80" | awk '$2 > 50 { print $1 }'
  => Alice
  => Cara

  echo -e "foo 10\nbar 10\nbaz 20" | awk '$2 == 10 { print $1 }'
  => foo
  => bar`,
	},
	{
		Title:    "Range Patterns",
		Keywords: []string{"range", "start", "end", "between", "from to"},
		Mode:     "awk",
		Content: `A range pattern /start/,/end/ prints lines from the first match to the second.

  printf "a\nSTART\nb\nc\nEND\nd\n" | awk '/START/,/END/ { print }'
  => START
  => b
  => c
  => END`,
	},
	{
		Title:    "printf",
		Keywords: []string{"printf", "format", "formatted output", "format string"},
		Mode:     "awk",
		Content: `printf provides C-style formatted output (no automatic newline).

  echo "Alice 85" | awk '{ printf "%-10s %05d\n", $1, $2 }'
  => Alice      00085

  echo -e "3.14159" | awk '{ printf "%.2f\n", $1 }'
  => 3.14`,
	},
	{
		Title:    "Variables",
		Keywords: []string{"variable", "user variable", "assignment", "custom variable"},
		Mode:     "awk",
		Content: `User-defined variables need no declaration. They default to 0 or "".

  echo -e "5\n3\n8" | awk '{ if ($1 > max) max = $1 } END { print max }'
  => 8

  echo -e "a\nb\nc" | awk '{ count++ } END { print count, "lines" }'
  => 3 lines`,
	},
	{
		Title:    "Arithmetic",
		Keywords: []string{"arithmetic", "math", "add", "subtract", "multiply", "divide", "modulo", "+", "-", "*", "/", "%", "^"},
		Mode:     "awk",
		Content: `awk supports standard arithmetic: +, -, *, /, % (modulo), ^ (power).

  echo "10 3" | awk '{ print $1 + $2 }'
  => 13

  echo "10 3" | awk '{ print $1 % $2 }'
  => 1

  echo "2 10" | awk '{ print $1 ^ $2 }'
  => 1024`,
	},
	{
		Title:    "String Concatenation",
		Keywords: []string{"concatenation", "string", "join strings", "combine"},
		Mode:     "awk",
		Content: `Strings are concatenated by placing them next to each other (no operator needed).

  echo "hello world" | awk '{ print $1 " " $2 "!" }'
  => hello world!

  echo "John" | awk '{ greeting = "Hello, " $1; print greeting }'
  => Hello, John`,
	},
	{
		Title:    "length() Function",
		Keywords: []string{"length", "string length", "array length", "size"},
		Mode:     "awk",
		Content: `length(s) returns the length of string s. length without args uses $0.

  echo "hello" | awk '{ print length($1) }'
  => 5

  echo -e "hi\nhello\nhey" | awk 'length($0) > 3 { print }'
  => hello`,
	},
	{
		Title:    "substr() Function",
		Keywords: []string{"substr", "substring", "slice", "extract"},
		Mode:     "awk",
		Content: `substr(s, start, len) extracts a substring. Indices start at 1.

  echo "hello world" | awk '{ print substr($0, 1, 5) }'
  => hello

  echo "abcdef" | awk '{ print substr($0, 3) }'
  => cdef`,
	},
	{
		Title:    "split() Function",
		Keywords: []string{"split", "tokenize", "break apart", "parse"},
		Mode:     "awk",
		Content: `split(s, arr, sep) splits string s into array arr by separator sep.

  echo "a:b:c" | awk '{ n = split($0, parts, ":"); for (i=1; i<=n; i++) print parts[i] }'
  => a
  => b
  => c`,
	},
	{
		Title:    "sub() and gsub()",
		Keywords: []string{"sub", "gsub", "substitute", "replace", "regex replace"},
		Mode:     "awk",
		Content: `sub(regex, replacement) replaces the first match. gsub() replaces all.

  echo "hello world" | awk '{ sub(/world/, "awk"); print }'
  => hello awk

  echo "aabaa" | awk '{ gsub(/a/, "x"); print }'
  => xxbxx`,
	},
	{
		Title:    "match() Function",
		Keywords: []string{"match", "regex match", "RSTART", "RLENGTH", "find"},
		Mode:     "awk",
		Content: `match(s, regex) finds regex in s and sets RSTART and RLENGTH.

  echo "hello 42 world" | awk '{ if (match($0, /[0-9]+/)) print substr($0, RSTART, RLENGTH) }'
  => 42`,
	},
	{
		Title:    "Associative Arrays",
		Keywords: []string{"associative array", "array", "hash", "map", "dictionary", "arr[key]"},
		Mode:     "awk",
		Content: `awk arrays are associative (indexed by strings). No declaration needed.

  echo -e "a 1\nb 2\na 3" | awk '{ sum[$1] += $2 } END { for (k in sum) print k, sum[k] }'
  => a 4
  => b 2`,
	},
	{
		Title:    "for-in Loops",
		Keywords: []string{"for in", "iterate array", "loop keys", "traverse"},
		Mode:     "awk",
		Content: `for (key in array) iterates over all keys of an associative array.

  echo -e "cat\ndog\ncat\nbird" | awk '{ count[$1]++ } END { for (w in count) print w, count[w] }'
  => cat 2
  => dog 1
  => bird 1`,
	},
	{
		Title:    "if-else",
		Keywords: []string{"if", "else", "conditional", "branch", "if-else"},
		Mode:     "awk",
		Content: `awk supports if-else for conditional logic inside actions.

  echo -e "10\n25\n5" | awk '{ if ($1 > 10) print $1, "big"; else print $1, "small" }'
  => 10 small
  => 25 big
  => 5 small`,
	},
	{
		Title:    "while/for Loops",
		Keywords: []string{"while", "for", "loop", "iteration", "repeat"},
		Mode:     "awk",
		Content: `awk supports C-style for and while loops.

  echo "5" | awk '{ for (i=1; i<=$1; i++) printf "%d ", i; print "" }'
  => 1 2 3 4 5

  echo "3" | awk '{ i=1; while (i<=$1) { printf "%d ", i; i++ }; print "" }'
  => 1 2 3`,
	},
	{
		Title:    "OFS (Output Field Separator)",
		Keywords: []string{"OFS", "output field separator", "output separator", "separator"},
		Mode:     "awk",
		Content: `OFS is the output field separator, used when you modify fields or use print with commas.

  echo "a b c" | awk 'BEGIN { OFS="," } { $1=$1; print }'
  => a,b,c

  echo "one two three" | awk 'BEGIN { OFS=" - " } { print $1, $2, $3 }'
  => one - two - three`,
	},
	{
		Title:    "ORS (Output Record Separator)",
		Keywords: []string{"ORS", "output record separator", "record separator", "newline"},
		Mode:     "awk",
		Content: `ORS is the output record separator, appended after each print statement (default: newline).

  echo -e "a\nb\nc" | awk 'BEGIN { ORS=" | " } { print $0 }'
  => a | b | c |

  echo -e "1\n2\n3" | awk 'BEGIN { ORS="," } { print $0 }'
  => 1,2,3,`,
	},
	{
		Title:    "getline",
		Keywords: []string{"getline", "read line", "next line", "input"},
		Mode:     "awk",
		Content: `getline reads the next line of input. It can read from stdin, a file, or a command.

  echo -e "a\nb\nc" | awk '{ getline next_line; print $0, next_line }'
  => a b

  echo "" | awk '{ while (("seq 3" | getline line) > 0) print line }'
  => 1
  => 2
  => 3`,
	},
	{
		Title:    "Multiple Rules",
		Keywords: []string{"multiple rules", "multiple patterns", "combine", "rules"},
		Mode:     "awk",
		Content: `An awk program can have multiple pattern-action rules. Each line is tested against all rules.

  echo -e "1\n2\n3\n4" | awk '$1 > 2 { print $0, "big" } $1 <= 2 { print $0, "small" }'
  => 1 small
  => 2 small
  => 3 big
  => 4 big`,
	},
	{
		Title:    "Built-in Math Functions",
		Keywords: []string{"int", "sqrt", "sin", "cos", "log", "exp", "rand", "srand", "atan2", "math functions"},
		Mode:     "awk",
		Content: `awk provides built-in math functions: int(), sqrt(), sin(), cos(), log(), exp(), rand(), srand(), atan2().

  echo "7.8" | awk '{ print int($1) }'
  => 7

  echo "16" | awk '{ print sqrt($1) }'
  => 4

  echo "" | awk 'BEGIN { srand(); print int(rand() * 100) }'
  => (random number between 0 and 99)`,
	},
}

func init() {
	sections = append(sections, awkSections...)
}
