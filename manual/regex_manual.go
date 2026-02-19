package manual

var regexSections = []Section{
	{
		Title:    "Literals",
		Keywords: []string{"literal", "exact", "fixed string", "plain text"},
		Mode:     "regex",
		Content: `A literal regex matches the exact characters you type.
There are no special operators — just plain text matching.

  echo "hello world" | grep -E "hello"
  => hello world

  echo "foobar" | grep -E "oba"
  => foobar

  printf "cat\ndog\ncat food" | grep -E "cat"
  => cat
  => cat food

Literal matching is case-sensitive by default. Use grep -i for
case-insensitive matching.`,
	},
	{
		Title:    "Dot (.) - Match Any Character",
		Keywords: []string{"dot", ".", "any character", "wildcard"},
		Mode:     "regex",
		Content: `The dot (.) matches any single character except newline.

  echo "cat" | grep -E "c.t"
  => cat

  echo "cot" | grep -E "c.t"
  => cot

  printf "cat\ncrt\nct" | grep -E "c.t"
  => cat
  => crt

"ct" does NOT match "c.t" because . requires exactly one character.
To match a literal dot, escape it: \.

  echo "file.txt" | grep -E "file\.txt"
  => file.txt`,
	},
	{
		Title:    "Character Classes ([abc])",
		Keywords: []string{"character class", "bracket", "[abc]", "set", "one of"},
		Mode:     "regex",
		Content: `Character classes match one character from a set.
Use [abc] to match 'a', 'b', or 'c'.

  printf "cat\ncut\ncot\ncit" | grep -E "c[aou]t"
  => cat
  => cut
  => cot

Ranges work with a hyphen:

  echo "a1b" | grep -E "[0-9]"
  => a1b

  echo "Hello" | grep -E "[A-Z]"
  => Hello

  printf "abc\nABC\n123" | grep -E "^[a-z]+$"
  => abc`,
	},
	{
		Title:    "Negated Character Classes ([^abc])",
		Keywords: []string{"negated class", "[^", "not", "exclude characters"},
		Mode:     "regex",
		Content: `A caret ^ inside brackets negates the class.
[^abc] matches any character that is NOT a, b, or c.

  printf "cat\ndog\nbat" | grep -E "[^cd]at"
  => bat

  echo "hello123" | grep -E "[^0-9]"
  => hello123

  printf "aaa\nb1b\nccc" | grep -E "[^a-z]"
  => b1b

The negation applies to the entire set inside the brackets.`,
	},
	{
		Title:    "Anchors: ^ (Start of Line)",
		Keywords: []string{"anchor", "^", "start", "beginning", "caret"},
		Mode:     "regex",
		Content: `The ^ anchor matches the start of a line.
It does not consume characters — it asserts a position.

  printf "apple\nbanana\napricot" | grep -E "^a"
  => apple
  => apricot

  printf "hello\n  hello" | grep -E "^hello"
  => hello

The second line starts with spaces, so ^hello does not match it.

  printf "foo bar\nbar foo" | grep -E "^foo"
  => foo bar`,
	},
	{
		Title:    "Anchors: $ (End of Line)",
		Keywords: []string{"anchor", "$", "end", "end of line"},
		Mode:     "regex",
		Content: `The $ anchor matches the end of a line.

  printf "hello\nhello world\nworld hello" | grep -E "hello$"
  => hello
  => world hello

  printf "file.txt\nfile.log\ndata.txt" | grep -E "\.txt$"
  => file.txt
  => data.txt

Combine ^ and $ to match entire lines:

  printf "yes\nyes please\noh yes" | grep -E "^yes$"
  => yes`,
	},
	{
		Title:    "Quantifier: * (Zero or More)",
		Keywords: []string{"star", "*", "zero or more", "quantifier", "kleene"},
		Mode:     "regex",
		Content: `The * quantifier matches the preceding element zero or more times.

  printf "ac\nabc\nabbc\nabbbc" | grep -E "ab*c"
  => ac
  => abc
  => abbc
  => abbbc

All lines match because b* allows zero or more b's.

  echo "goood" | grep -E "go*d"
  => goood

  echo "gd" | grep -E "go*d"
  => gd

Combine with dot for "any characters":

  echo "abcdef" | grep -E "a.*f"
  => abcdef`,
	},
	{
		Title:    "Quantifier: + (One or More)",
		Keywords: []string{"plus", "+", "one or more", "quantifier"},
		Mode:     "regex",
		Content: `The + quantifier matches the preceding element one or more times.
Unlike *, it requires at least one occurrence.

  printf "ac\nabc\nabbc" | grep -E "ab+c"
  => abc
  => abbc

"ac" does NOT match because + requires at least one 'b'.

  printf "go\ngod\ngood\ngoood" | grep -E "go+d"
  => god
  => good
  => goood

"go" does not match — there must be at least one 'o' before 'd'.`,
	},
	{
		Title:    "Quantifier: ? (Zero or One)",
		Keywords: []string{"question mark", "?", "zero or one", "optional", "quantifier"},
		Mode:     "regex",
		Content: `The ? quantifier matches the preceding element zero or one time.
It makes the element optional.

  printf "color\ncolour" | grep -E "colou?r"
  => color
  => colour

  printf "http://x\nhttps://x" | grep -E "https?://"
  => http://x
  => https://x

The 's' is optional, so both http and https match.

  printf "ab\naab\naaab" | grep -E "^a?ab$"
  => ab
  => aab`,
	},
	{
		Title:    "Quantifier: {n}, {n,}, {n,m} (Specific Counts)",
		Keywords: []string{"braces", "curly", "{n}", "{n,m}", "repetition", "count", "quantifier"},
		Mode:     "regex",
		Content: `Curly braces specify exact repetition counts.

  {n}   - exactly n times
  {n,}  - n or more times
  {n,m} - between n and m times (inclusive)

  printf "ab\naab\naaab\naaaab" | grep -E "^a{2}b$"
  => aab

  printf "ab\naab\naaab" | grep -E "^a{2,}b$"
  => aab
  => aaab

  printf "ab\naab\naaab\naaaab" | grep -E "^a{2,3}b$"
  => aab
  => aaab

Useful for matching fixed-width fields like zip codes:

  echo "90210" | grep -E "^[0-9]{5}$"
  => 90210`,
	},
	{
		Title:    "Alternation (|) - Match Either Pattern",
		Keywords: []string{"alternation", "|", "or", "either", "alternative"},
		Mode:     "regex",
		Content: `The pipe | matches either the left or right pattern.

  printf "cat\ndog\nbird" | grep -E "cat|dog"
  => cat
  => dog

  printf "foo\nbar\nbaz" | grep -E "bar|baz"
  => bar
  => baz

Alternation has low precedence. Use parentheses to scope it:

  printf "cat\ncats\ncatfish" | grep -E "cat(s|fish)"
  => cats
  => catfish

Without parentheses, "cats|catfish" means "cats" OR "catfish",
which gives the same result here but differs for other patterns.`,
	},
	{
		Title:    "Grouping with () - Sub-expressions",
		Keywords: []string{"grouping", "parentheses", "()", "group", "sub-expression", "capture"},
		Mode:     "regex",
		Content: `Parentheses group parts of a pattern together.
This affects quantifiers and alternation.

Apply a quantifier to a group:

  printf "abab\nab\nababab" | grep -E "^(ab)+$"
  => abab
  => ab
  => ababab

Scope alternation:

  printf "gray\ngrey" | grep -E "gr(a|e)y"
  => gray
  => grey

Nested groups work too:

  echo "aabba" | grep -E "((a+)(b+))+"
  => aabba

Groups also create backreferences (see Backreferences section).`,
	},
	{
		Title:    "Escaping Special Characters (\\)",
		Keywords: []string{"escape", "backslash", "\\", "special characters", "metacharacter"},
		Mode:     "regex",
		Content: `Special regex characters must be escaped with \ to match literally.

Special characters: . * + ? [ ] ( ) { } ^ $ | \

  echo "price: $5.00" | grep -E "\$5\.00"
  => price: $5.00

  echo "file[0]" | grep -E "file\[0\]"
  => file[0]

  echo "1+1=2" | grep -E "1\+1"
  => 1+1=2

Inside character classes, most specials lose their meaning:

  echo "a.b" | grep -E "[.]"
  => a.b

The only characters special inside [] are: ] ^ - \`,
	},
	{
		Title:    "POSIX Character Classes",
		Keywords: []string{"posix", "[:alpha:]", "[:digit:]", "[:alnum:]", "[:space:]", "[:upper:]", "[:lower:]", "character class"},
		Mode:     "regex",
		Content: `POSIX classes provide portable named character sets.
They must be used inside brackets: [[:alpha:]].

  [:alpha:]  - letters (a-z, A-Z)
  [:digit:]  - digits (0-9)
  [:alnum:]  - letters and digits
  [:space:]  - whitespace
  [:upper:]  - uppercase letters
  [:lower:]  - lowercase letters
  [:punct:]  - punctuation

  printf "abc\n123\na1b" | grep -E "^[[:alpha:]]+$"
  => abc

  printf "abc\n123\na1b" | grep -E "^[[:digit:]]+$"
  => 123

  echo "Hello World" | grep -E "[[:upper:]]"
  => Hello World

POSIX classes are locale-aware and portable across systems.`,
	},
	{
		Title:    "Word Characters (\\w, \\b)",
		Keywords: []string{"\\w", "\\b", "word", "word boundary", "word character", "perl"},
		Mode:     "regex",
		Content: `\w matches word characters (letters, digits, underscore).
\W matches non-word characters.
\b matches a word boundary.

NOTE: These require grep -P (Perl-compatible regex).

  echo "hello_world 123" | grep -P "\w+"
  => hello_world 123

  echo "cat catalog caterpillar" | grep -oP "\bcat\b"
  => cat

Without \b, "cat" would also match inside "catalog":

  echo "cat catalog" | grep -oP "cat"
  => cat
  => cat

With \b, only the standalone word matches:

  echo "cat catalog" | grep -oP "\bcat\b"
  => cat

\b is invaluable for matching whole words.`,
	},
	{
		Title:    "Shorthand Classes (\\d, \\s)",
		Keywords: []string{"\\d", "\\s", "shorthand", "digit", "whitespace", "perl"},
		Mode:     "regex",
		Content: `Shorthand character classes are concise alternatives.

  \d - digit [0-9]         \D - non-digit [^0-9]
  \s - whitespace           \S - non-whitespace
  \w - word char [a-zA-Z0-9_]  \W - non-word char

NOTE: These require grep -P (Perl-compatible regex).

  echo "Order #42" | grep -oP "\d+"
  => 42

  echo "hello   world" | grep -oP "\S+"
  => hello
  => world

  printf "abc 123\ndef 456" | grep -P "^\d"
  (no output - lines start with letters, not digits)

  printf "abc 123\n456 def" | grep -P "^\d"
  => 456 def

With -E (extended regex), use [0-9] instead of \d and
[[:space:]] instead of \s.`,
	},
	{
		Title:    "Backreferences (\\1)",
		Keywords: []string{"backreference", "\\1", "\\2", "back reference", "repeat group"},
		Mode:     "regex",
		Content: `Backreferences match the same text captured by a previous group.
\1 refers to the first group, \2 to the second, etc.

NOTE: Backreferences work with grep -P or grep (basic regex).

Find repeated words:

  echo "the the cat" | grep -P "\b(\w+)\s+\1\b"
  => the the cat

Find repeated characters:

  printf "aabcc\nabcde" | grep -P "(.)\1"
  => aabcc

Match repeated patterns:

  printf "abab\nabcd\nxyxy" | grep -P "^(..)\\1$"
  => abab
  => xyxy

Backreferences are powerful for detecting duplication.`,
	},
	{
		Title:    "Common Pattern: Email Addresses",
		Keywords: []string{"email", "email address", "pattern", "common"},
		Mode:     "regex",
		Content: `A practical regex for matching email addresses.

Simple pattern:

  echo "user@example.com" | grep -E "[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}"
  => user@example.com

Testing against various inputs:

  printf "user@example.com\nnot-an-email\nfoo@bar.org\n@missing\ntest@.com" | \
    grep -E "^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$"
  => user@example.com
  => foo@bar.org

Breakdown:
  [a-zA-Z0-9._%+-]+  - local part (before @)
  @                   - literal @
  [a-zA-Z0-9.-]+     - domain name
  \.                  - literal dot
  [a-zA-Z]{2,}       - TLD (at least 2 letters)

This is a simplified pattern. Full RFC 5322 compliance is much
more involved.`,
	},
	{
		Title:    "Common Pattern: IP Addresses",
		Keywords: []string{"ip", "ip address", "ipv4", "pattern", "common"},
		Mode:     "regex",
		Content: `Matching IPv4 addresses with regex.

Simple pattern (matches format but allows invalid octets > 255):

  echo "192.168.1.1" | grep -E "^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$"
  => 192.168.1.1

More precise pattern limiting octets to 0-255:

  printf "192.168.1.1\n10.0.0.1\n999.999.999.999\n1.2.3" | \
    grep -E "^((25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$"
  => 192.168.1.1
  => 10.0.0.1

Breakdown of an octet: 25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?
  25[0-5]          - 250 to 255
  2[0-4][0-9]      - 200 to 249
  [01]?[0-9][0-9]? - 0 to 199`,
	},
	{
		Title:    "Common Pattern: Dates",
		Keywords: []string{"date", "date pattern", "yyyy-mm-dd", "pattern", "common"},
		Mode:     "regex",
		Content: `Matching common date formats with regex.

YYYY-MM-DD format:

  printf "2025-01-15\n2025-13-01\nnot-a-date\n2025-1-1" | \
    grep -E "^[0-9]{4}-(0[1-9]|1[0-2])-(0[1-9]|[12][0-9]|3[01])$"
  => 2025-01-15

MM/DD/YYYY format:

  printf "01/15/2025\n12/31/2025\n13/01/2025" | \
    grep -E "^(0[1-9]|1[0-2])/(0[1-9]|[12][0-9]|3[01])/[0-9]{4}$"
  => 01/15/2025
  => 12/31/2025

Flexible separator (-, /, or .):

  printf "2025-01-15\n2025/01/15\n2025.01.15" | \
    grep -E "^[0-9]{4}[-/.][0-9]{2}[-/.][0-9]{2}$"
  => 2025-01-15
  => 2025/01/15
  => 2025.01.15

Note: Regex can validate format but not calendar logic
(e.g., Feb 30 would still match).`,
	},
	{
		Title:    "Common Pattern: URLs",
		Keywords: []string{"url", "http", "https", "link", "pattern", "common"},
		Mode:     "regex",
		Content: `Matching URLs with regex.

Basic HTTP/HTTPS URL pattern:

  printf "https://example.com\nhttp://foo.org/path\nnot-a-url\nftp://x" | \
    grep -E "^https?://[a-zA-Z0-9.-]+(/[a-zA-Z0-9./_-]*)?"
  => https://example.com
  => http://foo.org/path

With query strings and fragments:

  echo "https://example.com/path?q=hello&lang=en#section" | \
    grep -E "^https?://[a-zA-Z0-9.-]+(/[^ ]*)?"
  => https://example.com/path?q=hello&lang=en#section

Extract URLs from mixed text:

  echo "Visit https://example.com for info" | \
    grep -oE "https?://[a-zA-Z0-9./?&=_#-]+"
  => https://example.com

Breakdown:
  https?://         - http or https
  [a-zA-Z0-9.-]+   - domain
  (/[^ ]*)?        - optional path and query`,
	},
	{
		Title:    "grep -E vs grep -P",
		Keywords: []string{"grep -E", "grep -P", "ERE", "PCRE", "extended", "perl", "difference"},
		Mode:     "regex",
		Content: `grep supports different regex engines.

grep -E (Extended Regular Expressions - ERE):
  - Supported everywhere (POSIX standard)
  - Quantifiers +, ?, {}, | work without escaping
  - No \d, \w, \b, or lookahead/lookbehind
  - Use [0-9] instead of \d, [[:alpha:]] for \w

grep -P (Perl-Compatible Regular Expressions - PCRE):
  - Requires GNU grep (not available on all systems)
  - Supports \d, \w, \s, \b
  - Supports lookahead (?=...) and lookbehind (?<=...)
  - Supports non-greedy quantifiers *?, +?
  - Supports backreferences \1, \2

Examples showing the difference:

  # ERE - use [0-9]:
  echo "abc123" | grep -oE "[0-9]+"
  => 123

  # PCRE - use \d:
  echo "abc123" | grep -oP "\d+"
  => 123

  # PCRE-only: word boundaries
  echo "cat catalog" | grep -oP "\bcat\b"
  => cat

  # PCRE-only: lookahead
  echo "foobar" | grep -oP "foo(?=bar)"
  => foo

Prefer -E for portability, -P for advanced features.`,
	},
	{
		Title:    "Greedy vs Non-Greedy Quantifiers",
		Keywords: []string{"greedy", "non-greedy", "lazy", "minimal", "quantifier behavior"},
		Mode:     "regex",
		Content: `By default, quantifiers are greedy — they match as much as possible.
Non-greedy (lazy) quantifiers match as little as possible.

NOTE: Non-greedy requires grep -P (PCRE).

Greedy (default):

  echo "<b>bold</b> and <i>italic</i>" | grep -oP "<.+>"
  => <b>bold</b> and <i>italic</i>

The .+ greedily consumes everything between the first < and last >.

Non-greedy (add ? after the quantifier):

  echo "<b>bold</b> and <i>italic</i>" | grep -oP "<.+?>"
  => <b>
  => </b>
  => <i>
  => </i>

Non-greedy versions:
  *?  - zero or more (lazy)
  +?  - one or more (lazy)
  ??  - zero or one (lazy)
  {n,m}? - between n and m (lazy)

With ERE, simulate non-greedy using negated classes:

  echo "<b>bold</b>" | grep -oE "<[^>]+>"
  => <b>
  => </b>`,
	},
	{
		Title:    "Combining Patterns - Building Complex Expressions",
		Keywords: []string{"combine", "complex", "compound", "advanced", "building"},
		Mode:     "regex",
		Content: `Complex patterns are built by combining simple elements.

Match a log line with timestamp, level, and message:

  echo "2025-01-15 ERROR disk full" | \
    grep -E "^[0-9]{4}-[0-9]{2}-[0-9]{2} (ERROR|WARN|INFO) .+"
  => 2025-01-15 ERROR disk full

Match key=value pairs:

  echo "name=alice age=30 city=paris" | \
    grep -oE "[a-z]+=[a-zA-Z0-9]+"
  => name=alice
  => age=30
  => city=paris

Match CSV fields (simplified):

  echo "alice,30,paris" | \
    grep -E "^[^,]+,[0-9]+,[^,]+$"
  => alice,30,paris

Strategy for building patterns:
  1. Start with a literal example
  2. Replace variable parts with character classes
  3. Add quantifiers for repetition
  4. Use anchors for precision
  5. Test with both matching and non-matching input`,
	},
	{
		Title:    "Debugging Tips - Testing and Refining Patterns",
		Keywords: []string{"debug", "test", "troubleshoot", "refine", "tips"},
		Mode:     "regex",
		Content: `Tips for developing and debugging regular expressions.

1. Use grep -o to see exactly what matches:

  echo "abc123def456" | grep -oE "[0-9]+"
  => 123
  => 456

2. Use grep -c to count matches:

  printf "cat\ndog\ncat" | grep -c "cat"
  => 2

3. Use grep -n to show line numbers:

  printf "foo\nbar\nfoo" | grep -n "foo"
  => 1:foo
  => 3:foo

4. Use grep -v to show non-matching lines (invert match):

  printf "good\nbad\ngood" | grep -v "bad"
  => good
  => good

5. Build incrementally - start simple and add complexity:

  # Step 1: match any digits
  echo "port:8080" | grep -oE "[0-9]+"
  => 8080

  # Step 2: require the "port:" prefix
  echo "port:8080" | grep -oE "port:[0-9]+"
  => port:8080

6. Use --color=always to highlight matches in context:

  echo "hello world" | grep -E --color=always "world"

7. Test edge cases: empty strings, special characters,
   very long input, and unexpected formats.`,
	},
}

func init() {
	sections = append(sections, regexSections...)
}
