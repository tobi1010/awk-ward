package challenges

func init() {
	All = append(All, []Challenge{
		// ===== EASY =====
		{
			ID:          "re-e1",
			Title:       "Literal match",
			Description: "Match all lines that contain the word \"error\".",
			Difficulty:  Easy,
			Mode:        "regex",
			Input: `INFO: server started on port 8080
ERROR: failed to connect to database
DEBUG: loading config from /etc/app.conf
error: disk space running low
INFO: request handled in 42ms
WARN: error rate exceeds threshold`,
			Expected:    `error`,
			Hint:        "A simple literal string matches lines containing that exact text.",
			Explanation: "The pattern 'error' matches any line containing the literal substring 'error' (case-sensitive). Lines 4 and 6 match because they contain lowercase 'error'.",
		},
		{
			ID:          "re-e2",
			Title:       "Anchor start",
			Description: "Match all lines that start with \"INFO\".",
			Difficulty:  Easy,
			Mode:        "regex",
			Input: `INFO: server started
ERROR: connection lost
INFO: user logged in
DEBUG: cache hit
INFO: request complete
WARN: high memory usage`,
			Expected:    `^INFO`,
			Hint:        "Use the ^ anchor to match at the beginning of a line.",
			Explanation: "^INFO matches lines where 'INFO' appears at the very start. The ^ anchor asserts position at the beginning of the line.",
		},
		{
			ID:          "re-e3",
			Title:       "Anchor end",
			Description: "Match all lines that end with \"failed\".",
			Difficulty:  Easy,
			Mode:        "regex",
			Input: `task: build succeeded
task: deploy failed
task: test passed
task: lint failed
task: scan succeeded
task: migration failed`,
			Expected:    `failed$`,
			Hint:        "Use the $ anchor to match at the end of a line.",
			Explanation: "failed$ matches lines where 'failed' appears at the very end. The $ anchor asserts position at the end of the line.",
		},
		{
			ID:          "re-e4",
			Title:       "Character class",
			Description: "Match all lines that contain at least one digit.",
			Difficulty:  Easy,
			Mode:        "regex",
			Input: `name: Alice
age: 30
city: Paris
zip: 75001
country: France
phone: 555-1234`,
			Expected:    `[0-9]`,
			Hint:        "Use a character class like [0-9] to match any single digit.",
			Explanation: "[0-9] matches any single digit character. Any line containing at least one digit will be matched.",
		},
		{
			ID:          "re-e5",
			Title:       "Dot wildcard",
			Description: "Match all lines containing a three-letter word starting with 'c' and ending with 't' (like cat, cot, cut).",
			Difficulty:  Easy,
			Mode:        "regex",
			Input: `the cat sat on the mat
a cot in the corner
she cut the ribbon
the car drove away
a cup of tea
he cot a cold`,
			Expected:    `c.t`,
			Hint:        "The dot (.) matches any single character.",
			Explanation: "c.t matches a 'c', followed by any single character, followed by a 't'. This matches 'cat', 'cot', 'cut', etc.",
		},
		{
			ID:          "re-e6",
			Title:       "Alternation",
			Description: "Match all lines that contain either \"cat\" or \"dog\".",
			Difficulty:  Easy,
			Mode:        "regex",
			Input: `I have a cat
the bird flew away
my dog is friendly
the fish swam fast
a cat and a dog
the hamster escaped`,
			Expected:    `cat|dog`,
			Hint:        "Use the pipe (|) operator for alternation between two patterns.",
			Explanation: "cat|dog matches lines containing either 'cat' or 'dog' (or both). The | operator means 'or' in regex.",
		},

		// ===== MEDIUM =====
		{
			ID:          "re-m1",
			Title:       "Email-like pattern",
			Description: "Match all lines that contain an email-like pattern (word@word).",
			Difficulty:  Medium,
			Mode:        "regex",
			Input: `contact: alice@example.com
phone: 555-0100
email: bob@mail.org
address: 123 Main St
support@helpdesk.io
no email here`,
			Expected:    `[a-zA-Z]+@[a-zA-Z]+`,
			Hint:        "Use [a-zA-Z]+ to match one or more letters, with a literal @ in between.",
			Explanation: "[a-zA-Z]+@[a-zA-Z]+ matches one or more letters, then an '@', then one or more letters. This catches email-like patterns.",
		},
		{
			ID:          "re-m2",
			Title:       "Three or more digits",
			Description: "Match all lines that contain three or more consecutive digits.",
			Difficulty:  Medium,
			Mode:        "regex",
			Input: `order: 42
invoice: 10053
ref: AB
code: 999
id: 7
batch: 1234567`,
			Expected:    `[0-9]{3}`,
			Hint:        "Use {3} after a character class to require at least three consecutive matches.",
			Explanation: "[0-9]{3} matches three consecutive digits. Since grep matches substrings, lines with 3 or more digits in a row will match.",
		},
		{
			ID:          "re-m3",
			Title:       "Grouped alternation",
			Description: "Match all lines containing either \"error\" or \"warning\" followed by a colon and then \"timeout\".",
			Difficulty:  Medium,
			Mode:        "regex",
			Input: `error: timeout on connection
warning: timeout on DNS lookup
info: timeout on cache
error: permission denied
warning: timeout limit reached
debug: all systems normal`,
			Expected:    `(error|warning):.*timeout`,
			Hint:        "Use (a|b) for grouped alternation, followed by : and .* to match anything before 'timeout'.",
			Explanation: "(error|warning):.*timeout matches 'error' or 'warning', then a colon, then any characters (.*), then 'timeout'.",
		},
		{
			ID:          "re-m4",
			Title:       "Whole word match",
			Description: "Match lines containing the standalone word \"the\" (not as part of another word like \"there\" or \"other\").",
			Difficulty:  Medium,
			Mode:        "regex",
			Input: `the cat sat down
there is nothing here
pass the ball
other plans exist
the end
feather light`,
			Expected:    `(^| )the( |$)`,
			Hint:        "Simulate word boundaries using spaces and anchors: (^| ) for start and ( |$) for end.",
			Explanation: "(^| )the( |$) matches 'the' preceded by a space or start of line, and followed by a space or end of line, ensuring it is a standalone word.",
		},
		{
			ID:          "re-m5",
			Title:       "Optional character",
			Description: "Match all lines containing either \"color\" or \"colour\".",
			Difficulty:  Medium,
			Mode:        "regex",
			Input: `the color is red
my favourite colour is blue
what a colorful display
colouring books are fun
the color wheel
the colour palette`,
			Expected:    `colou?r`,
			Hint:        "Use ? to make a character optional (zero or one occurrence).",
			Explanation: "colou?r matches 'color' or 'colour'. The ? makes the preceding 'u' optional.",
		},
		{
			ID:          "re-m6",
			Title:       "IP address pattern",
			Description: "Match all lines containing an IP-address-like pattern (four groups of digits separated by dots).",
			Difficulty:  Medium,
			Mode:        "regex",
			Input: `server: 192.168.1.1
hostname: web-server
gateway: 10.0.0.1
mask: 255.255.255.0
label: primary
version: 2.0`,
			Expected:    `[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+`,
			Hint:        "Match digit groups separated by literal dots. Remember to escape the dot with a backslash.",
			Explanation: `[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+ matches four groups of one or more digits separated by literal dots. The backslash escapes the dot so it matches a literal '.' rather than any character.`,
		},

		// ===== HARD =====
		{
			ID:          "re-h1",
			Title:       "Date formats",
			Description: "Match all lines containing a date in YYYY-MM-DD format.",
			Difficulty:  Hard,
			Mode:        "regex",
			Input: `event: 2024-01-15 launch party
note: call Bob tomorrow
log: 2023-12-31 year end
ref: ticket #4452
entry: 2025-06-03 meeting
date: March 5th`,
			Expected:    `[0-9]{4}-[0-9]{2}-[0-9]{2}`,
			Hint:        "Match four digits, a hyphen, two digits, a hyphen, and two digits using quantifiers.",
			Explanation: "[0-9]{4}-[0-9]{2}-[0-9]{2} matches the YYYY-MM-DD date format by specifying exact digit counts with {n} quantifiers separated by literal hyphens.",
		},
		{
			ID:          "re-h2",
			Title:       "Valid identifiers",
			Description: "Match lines that are valid variable names: start with a letter or underscore, followed by letters, digits, or underscores only.",
			Difficulty:  Hard,
			Mode:        "regex",
			Input: `_count
my_var
3invalid
hello world
totalSum99
foo-bar
__init__
$money`,
			Expected:    `^[a-zA-Z_][a-zA-Z0-9_]*$`,
			Hint:        "Anchor the pattern with ^ and $ and define the allowed characters for the first and subsequent positions.",
			Explanation: "^[a-zA-Z_] ensures the line starts with a letter or underscore. [a-zA-Z0-9_]*$ allows any number of letters, digits, or underscores until end of line. Together with anchors, only entire-line matches succeed.",
		},
		{
			ID:          "re-h3",
			Title:       "Non-whitespace start",
			Description: "Match all lines that do NOT start with whitespace (spaces or tabs).",
			Difficulty:  Hard,
			Mode:        "regex",
			Input: `function main() {
    let x = 10;
    return x;
}
  // comment
start here`,
			Expected:    `^[^ 	]`,
			Hint:        "Use a negated character class [^ ...] at the start with the ^ anchor.",
			Explanation: "^[^ \\t] matches lines that begin with a character that is NOT a space or tab. The ^ inside [] negates the character class.",
		},
		{
			ID:          "re-h4",
			Title:       "Hex color codes",
			Description: "Match all lines containing a CSS hex color code (# followed by exactly 6 hex digits).",
			Difficulty:  Hard,
			Mode:        "regex",
			Input: `background: #FF5733;
font-size: 16px;
color: #00aaff;
border: 1px solid;
accent: #123ABC;
opacity: 0.5;`,
			Expected:    `#[0-9a-fA-F]{6}`,
			Hint:        "Match a # followed by exactly six characters from the hex digit range.",
			Explanation: "#[0-9a-fA-F]{6} matches a literal '#' followed by exactly six hexadecimal characters (digits 0-9 and letters a-f in either case).",
		},
		{
			ID:          "re-h5",
			Title:       "Function calls",
			Description: "Match all lines containing a function call pattern: a word followed by parentheses with arguments.",
			Difficulty:  Hard,
			Mode:        "regex",
			Input: `result = calculate(42, 10)
x = 5 + 3
print("hello world")
# this is a comment
data = fetch(url, timeout=30)
name = "Alice"`,
			Expected:    `[a-zA-Z_]+\(.*\)`,
			Hint:        "Match a word (letters/underscores) followed by escaped parentheses with .* inside.",
			Explanation: `[a-zA-Z_]+\(.*\) matches one or more word characters followed by a literal '(' then any characters then a literal ')'. Parentheses must be escaped with backslashes to match literally.`,
		},
		{
			ID:          "re-h6",
			Title:       "Log entry with timestamp",
			Description: "Match all lines that follow the log format: timestamp in brackets, then a level (INFO/WARN/ERROR), then a message.",
			Difficulty:  Hard,
			Mode:        "regex",
			Input: `[14:23:01] INFO started service
plain text log message
[09:15:42] ERROR connection refused
not a log entry
[22:00:00] WARN disk usage high
random line with no pattern`,
			Expected:    `^\[[0-9]{2}:[0-9]{2}:[0-9]{2}\] (INFO|WARN|ERROR) `,
			Hint:        "Match a bracketed HH:MM:SS timestamp at the start, then a log level using grouped alternation.",
			Explanation: `^\[ matches a literal '[' at line start. [0-9]{2}:[0-9]{2}:[0-9]{2} matches the HH:MM:SS timestamp. \] matches the closing bracket. (INFO|WARN|ERROR) matches one of the three log levels followed by a space.`,
		},
		// ===== EASY (continued) =====
		{
			ID:          "re-e7",
			Title:       "Negated character class",
			Description: "Match all lines that contain a character that is NOT a lowercase letter (a-z) or space.",
			Difficulty:  Easy,
			Mode:        "regex",
			Input: `hello world
test 123 data
all lowercase here
price is $50
just words
has a comma, here`,
			Expected:    `[^a-z ]`,
			Hint:        "Use [^...] to match any character NOT in the specified set.",
			Explanation: "[^a-z ] matches any single character that is not a lowercase letter or a space. Lines with digits, punctuation, or uppercase letters will match.",
		},
		{
			ID:          "re-e8",
			Title:       "Lines starting with a digit",
			Description: "Match all lines that start with a digit.",
			Difficulty:  Easy,
			Mode:        "regex",
			Input: `3 blind mice
the quick fox
42 is the answer
no digits here
7 days a week
hello world`,
			Expected:    `^[0-9]`,
			Hint:        "Combine the ^ anchor with a digit character class.",
			Explanation: "^[0-9] matches lines that begin with any digit character. The ^ anchors the match to the start of the line.",
		},
		{
			ID:          "re-e9",
			Title:       "Escaped special character",
			Description: "Match all lines that contain a literal dot (period) character.",
			Difficulty:  Easy,
			Mode:        "regex",
			Input: `version 2.0
no dots here
file.txt is ready
just words
3.14 is pi
end of line`,
			Expected:    `\.`,
			Hint:        "Escape the dot with a backslash to match a literal period instead of any character.",
			Explanation: `\. matches a literal dot character. Without the backslash, . would match any character.`,
		},
		{
			ID:          "re-e10",
			Title:       "One or more with plus",
			Description: "Match all lines containing one or more uppercase letters in a row.",
			Difficulty:  Easy,
			Mode:        "regex",
			Input: `hello world
WARNING issued
all lowercase
HTTP request
no caps at all
OK done`,
			Expected:    `[A-Z]+`,
			Hint:        "Use [A-Z]+ to match one or more consecutive uppercase letters.",
			Explanation: "[A-Z]+ matches a sequence of one or more uppercase letters. The + quantifier requires at least one match.",
		},

		// ===== MEDIUM (continued) =====
		{
			ID:          "re-m7",
			Title:       "Specific repetition",
			Description: "Match all lines containing exactly three consecutive digits (not part of a longer number).",
			Difficulty:  Medium,
			Mode:        "regex",
			Input: `code 42 here
error 404 found
id 12345 long
ref 100 ok
ab 99 small
pin 007 secret`,
			Expected:    `(^|[^0-9])[0-9]{3}($|[^0-9])`,
			Hint:        "Use {3} for exactly three digits, and boundary conditions to ensure it's not part of a longer number.",
			Explanation: "(^|[^0-9])[0-9]{3}($|[^0-9]) matches exactly three digits preceded and followed by a non-digit or line boundary.",
		},
		{
			ID:          "re-m8",
			Title:       "Alternation with grouping",
			Description: "Match all lines that end with either \".jpg\" or \".png\".",
			Difficulty:  Medium,
			Mode:        "regex",
			Input: `photo.jpg
document.pdf
image.png
style.css
icon.png
readme.txt`,
			Expected:    `\.(jpg|png)$`,
			Hint:        "Use grouping (a|b) with an end anchor to match specific file extensions.",
			Explanation: `\.(jpg|png)$ matches a literal dot followed by either "jpg" or "png" at the end of the line.`,
		},
		{
			ID:          "re-m9",
			Title:       "Lines with exactly three words",
			Description: "Match lines that contain exactly three whitespace-separated words.",
			Difficulty:  Medium,
			Mode:        "regex",
			Input: `one two three
hello world
a b c d
the quick fox
hi
just two words`,
			Expected:    `^[^ ]+ [^ ]+ [^ ]+$`,
			Hint:        "Match three groups of non-space characters separated by single spaces, anchored at both ends.",
			Explanation: "^[^ ]+ [^ ]+ [^ ]+$ anchors the pattern and matches exactly three non-space tokens separated by spaces.",
		},
		{
			ID:          "re-m10",
			Title:       "Repeated character pattern",
			Description: "Match all lines containing a double letter (any letter appearing twice in a row).",
			Difficulty:  Medium,
			Mode:        "regex",
			Input: `hello there
world cup
shopping mall
big cat
running fast
no doubles`,
			Expected:    `([a-zA-Z])\1`,
			Hint:        "Use a capture group and a back-reference \\1 to match the same character repeated.",
			Explanation: `([a-zA-Z])\1 captures any letter and then matches the same letter immediately after using the back-reference \1.`,
		},

		// ===== HARD (continued) =====
		{
			ID:          "re-h7",
			Title:       "Valid 24-hour time",
			Description: "Match lines containing a valid 24-hour time in HH:MM format (00:00 through 23:59).",
			Difficulty:  Hard,
			Mode:        "regex",
			Input: `meeting at 09:30 today
lunch at 12:00
invalid 25:00 time
alarm set for 23:59
wake up 07:15
bad time 99:99`,
			Expected:    `(^|[^0-9])([01][0-9]|2[0-3]):[0-5][0-9]($|[^0-9])`,
			Hint:        "Match a valid time, then add non-digit boundaries so it is not embedded inside a longer number.",
			Explanation: "(^|[^0-9]) and ($|[^0-9]) keep the time from matching inside larger digit runs. The middle part still enforces hours 00-23 and minutes 00-59.",
		},
		{
			ID:          "re-h8",
			Title:       "Nested alternation",
			Description: "Match lines containing a protocol prefix: \"http://\", \"https://\", or \"ftp://\".",
			Difficulty:  Hard,
			Mode:        "regex",
			Input: `visit http://example.com
secure https://bank.com
download ftp://files.org
email user@mail.com
link ssh://server.net
page https://docs.io`,
			Expected:    `(https?|ftp)://`,
			Hint:        "Use https? to match both http and https, then combine with ftp using alternation.",
			Explanation: "(https?|ftp):// uses ? to make the 's' optional in http/https, and alternation | to also match ftp.",
		},
		{
			ID:          "re-h9",
			Title:       "Multi-constraint line matching",
			Description: "Match lines that start with a letter and end with a digit.",
			Difficulty:  Hard,
			Mode:        "regex",
			Input: `item 42
test123
  space prefix 5
hello world
version 3
9 starts with digit`,
			Expected:    `^[a-zA-Z].*[0-9]$`,
			Hint:        "Use ^ with a letter class at the start and $ with a digit class at the end, connected by .*.",
			Explanation: "^[a-zA-Z] ensures the line starts with a letter. .*[0-9]$ ensures it ends with a digit. The .* matches anything in between.",
		},
		{
			ID:          "re-h10",
			Title:       "MAC address pattern",
			Description: "Match lines containing a MAC address pattern (six groups of two hex digits separated by colons).",
			Difficulty:  Hard,
			Mode:        "regex",
			Input: `device 00:1A:2B:3C:4D:5E connected
no mac here
adapter FF:FF:FF:FF:FF:FF broadcast
just text
NIC 08:00:27:a3:b5:c7 active
invalid 12:34:GG:HH:II:JJ`,
			Expected:    `(^|[^0-9A-Za-z])[0-9a-fA-F]{2}(:[0-9a-fA-F]{2}){5}($|[^0-9A-Za-z])`,
			Hint:        "Match the six colon-separated hex pairs, then require non-alphanumeric boundaries so it is not embedded inside a larger word.",
			Explanation: "The MAC core is [0-9a-fA-F]{2}(:[0-9a-fA-F]{2}){5}. The leading and trailing boundary checks require a non-alphanumeric character (or line edge), so the match is not embedded inside a larger token.",
		},
	}...)
}
