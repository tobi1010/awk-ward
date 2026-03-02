package challenges

func init() {
	All = append(All, []Challenge{
		// ===== EASY =====
		{
			ID:          "awk-e1",
			Title:       "Print all lines",
			Description: "Print every line of the input exactly as-is (identity).",
			Difficulty:  Easy,
			Mode:        "awk",
			Input: `server started
connection accepted
request handled
server stopped`,
			Expected:    `{print $0}`,
			Hint:        "The default action in awk prints the current line. Use {print} or {print $0}.",
			Explanation: "{print $0} prints the entire current line. $0 represents the whole input record.",
		},
		{
			ID:          "awk-e2",
			Title:       "Print first field",
			Description: "Print only the first whitespace-separated field of each line.",
			Difficulty:  Easy,
			Mode:        "awk",
			Input: `Alice 30 Engineer
Bob 25 Designer
Carol 35 Manager`,
			Expected:    `{print $1}`,
			Hint:        "Fields are accessed with $1, $2, etc. $1 is the first field.",
			Explanation: "{print $1} prints the first field of each line. By default, awk splits on whitespace.",
		},
		{
			ID:          "awk-e3",
			Title:       "Print line numbers",
			Description: "Print each line prefixed with its line number.",
			Difficulty:  Easy,
			Mode:        "awk",
			Input: `apple
banana
cherry
date`,
			Expected:    `{print NR, $0}`,
			Hint:        "NR is a built-in variable that holds the current line number.",
			Explanation: "NR (Number of Records) increments with each line. Printing NR and $0 gives numbered lines.",
		},
		{
			ID:          "awk-e4",
			Title:       "Count fields per line",
			Description: "Print the number of fields on each line.",
			Difficulty:  Easy,
			Mode:        "awk",
			Input: `one two three
four five
six seven eight nine
ten`,
			Expected:    `{print NF}`,
			Hint:        "NF is a built-in variable that holds the number of fields in the current line.",
			Explanation: "NF (Number of Fields) contains how many fields are on the current line.",
		},
		{
			ID:          "awk-e5",
			Title:       "Print last field",
			Description: "Print only the last field of each line.",
			Difficulty:  Easy,
			Mode:        "awk",
			Input: `path /usr/local/bin
path /home/user
path /etc/config/app`,
			Expected:    `{print $NF}`,
			Hint:        "$NF gives the value of the last field since NF is the field count.",
			Explanation: "$NF accesses the field whose index equals NF (the total number of fields), which is the last one.",
		},
		{
			ID:          "awk-e6",
			Title:       "Print lines containing a word",
			Description: "Print only lines that contain the word \"error\".",
			Difficulty:  Easy,
			Mode:        "awk",
			Input: `2024-01-01 info server started
2024-01-01 error disk full
2024-01-02 info request ok
2024-01-02 error timeout
2024-01-03 info shutdown`,
			Expected:    `/error/{print}`,
			Hint:        "Use /pattern/ before an action to filter lines matching a regex.",
			Explanation: "/error/ matches lines containing \"error\". {print} outputs those matching lines.",
		},

		// ===== MEDIUM =====
		{
			ID:          "awk-m1",
			Title:       "Reorder fields",
			Description: "Print the third field followed by the first field for each line.",
			Difficulty:  Medium,
			Mode:        "awk",
			Input: `Alice Engineering 95000
Bob Marketing 72000
Carol Research 88000
Dave Sales 67000`,
			Expected:    `{print $3, $1}`,
			Hint:        "You can print fields in any order by listing them after print.",
			Explanation: "{print $3, $1} outputs the third field then the first, separated by a space (OFS).",
		},
		{
			ID:          "awk-m2",
			Title:       "Sum a column",
			Description: "Compute the sum of all values in the second column and print it.",
			Difficulty:  Medium,
			Mode:        "awk",
			Input: `apples 5
bananas 12
cherries 8
dates 3`,
			Expected:    `{sum += $2} END {print sum}`,
			Hint:        "Accumulate values in a variable and print the total in an END block.",
			Explanation: "{sum += $2} adds each second field to sum. END {print sum} prints the total after all input is processed.",
		},
		{
			ID:          "awk-m3",
			Title:       "Filter by field value",
			Description: "Print the name and score of people whose score (third field) is greater than 50.",
			Difficulty:  Medium,
			Mode:        "awk",
			Input: `Alice Math 82
Bob Math 45
Carol Math 91
Dave Math 37
Eve Math 68`,
			Expected:    `$3 > 50 {print $1, $3}`,
			Hint:        "Use a condition before the action block to filter lines.",
			Explanation: "$3 > 50 is a pattern that matches when the third field exceeds 50. Only matching lines are printed.",
		},
		{
			ID:          "awk-m4",
			Title:       "Count lines",
			Description: "Count the total number of lines in the input.",
			Difficulty:  Medium,
			Mode:        "awk",
			Input: `first
second
third
fourth
fifth`,
			Expected:    `END {print NR}`,
			Hint:        "NR in an END block holds the total number of lines processed.",
			Explanation: "The END block runs after all input is consumed. At that point, NR equals the total line count.",
		},
		{
			ID:          "awk-m5",
			Title:       "Custom field separator",
			Description: "The input is colon-separated. Print only the first field (username) from each line.",
			Difficulty:  Medium,
			Mode:        "awk",
			Input: `root:0:admin
alice:1000:user
bob:1001:user
daemon:1:system`,
			Expected:    `BEGIN {FS=":"} {print $1}`,
			Hint:        "Set the field separator FS in a BEGIN block to split on a custom delimiter.",
			Explanation: "BEGIN {FS=\":\"} sets the field separator to colon before any input is read, so $1 gives the first colon-delimited field.",
		},
		{
			ID:          "awk-m6",
			Title:       "Print unique first fields",
			Description: "Print each unique first field exactly once, in the order first seen.",
			Difficulty:  Medium,
			Mode:        "awk",
			Input: `alice login
bob login
alice logout
carol login
bob logout
alice login`,
			Expected:    `!seen[$1]++ {print $1}`,
			Hint:        "Use an associative array to track which values you have already printed.",
			Explanation: "seen[$1]++ returns 0 the first time a value is encountered (then increments). The ! negation makes the pattern true only for new values.",
		},

		// ===== HARD =====
		{
			ID:          "awk-h1",
			Title:       "Compute average",
			Description: "Compute the average of all values in the second column.",
			Difficulty:  Hard,
			Mode:        "awk",
			Input: `test1 80
test2 90
test3 70
test4 85
test5 75`,
			Expected:    `{sum += $2; n++} END {print sum/n}`,
			Hint:        "Accumulate both the sum and the count, then divide in the END block.",
			Explanation: "{sum += $2; n++} accumulates the total and count. END {print sum/n} computes and prints the average.",
		},
		{
			ID:          "awk-h2",
			Title:       "Find maximum value",
			Description: "Find the row with the highest second field and print its first field and that value.",
			Difficulty:  Hard,
			Mode:        "awk",
			Input: `Alice 87
Bob 94
Carol 76
Dave 91
Eve 88`,
			Expected:    `NR == 1 || $2 > max {max = $2; name = $1} END {print name, max}`,
			Hint:        "Initialize from the first row, then update when a later value is larger.",
			Explanation: "NR == 1 seeds max and name from the first row so the logic still works when all values are negative. Later rows replace them only when $2 is larger.",
		},
		{
			ID:          "awk-h3",
			Title:       "Transpose columns to rows",
			Description: "Transpose the two-column input so that each column becomes a row.",
			Difficulty:  Hard,
			Mode:        "awk",
			Input: `a 1
b 2
c 3`,
			Expected:    `{col1 = col1 ? col1 " " $1 : $1; col2 = col2 ? col2 " " $2 : $2} END {print col1; print col2}`,
			Hint:        "Accumulate each column's values into separate strings, then print them in the END block.",
			Explanation: "For each line, append $1 to col1 and $2 to col2 with spaces. The ternary avoids a leading space. END prints both rows.",
		},
		{
			ID:          "awk-h4",
			Title:       "Word frequency count",
			Description: "Count how many times each word appears and print each word-count pair (output order may vary).",
			Difficulty:  Hard,
			Mode:        "awk",
			Input: `the cat sat on the mat
the dog sat on the log`,
			Expected:    `{for(i=1;i<=NF;i++) freq[$i]++} END {for(w in freq) print w, freq[w]}`,
			Hint:        "Iterate over all fields to count words in an associative array, then print in an END block. awk map iteration order is unspecified.",
			Explanation: "The main block counts every word using freq[]. The END block iterates over the array to print each word and its count. Because associative array order is unspecified, the output order may vary.",
		},
		{
			ID:          "awk-h5",
			Title:       "Multi-rule report",
			Description: "Print a header, then only lines where the second field is \"FAIL\", then a summary count of failures.",
			Difficulty:  Hard,
			Mode:        "awk",
			Input: `test1 PASS
test2 FAIL
test3 PASS
test4 FAIL
test5 FAIL`,
			Expected:    `BEGIN {print "=== Failures ==="} $2 == "FAIL" {print $1; count++} END {print "Total:", count}`,
			Hint:        "Use BEGIN for the header, a pattern-action for filtering, and END for the summary.",
			Explanation: "BEGIN prints the header before input. The pattern $2==\"FAIL\" selects failing tests. END prints the total count.",
		},
		{
			ID:          "awk-h6",
			Title:       "Formatted table output",
			Description: "Print the input as a neatly aligned table using printf with a 10-character-wide left-aligned name and a right-aligned 8-character-wide number.",
			Difficulty:  Hard,
			Mode:        "awk",
			Input: `Alice 2400
Bob 850
Carol 13500
Dave 960`,
			Expected:    `{printf "%-10s %8s\n", $1, $2}`,
			Hint:        "Use printf with format specifiers: %-Ns for left-aligned and %Ns for right-aligned.",
			Explanation: "printf \"%-10s %8s\\n\" left-aligns the name in 10 chars and right-aligns the number in 8 chars.",
		},
		// ===== EASY (continued) =====
		{
			ID:          "awk-e7",
			Title:       "Print a specific line",
			Description: "Print only the third line of the input.",
			Difficulty:  Easy,
			Mode:        "awk",
			Input: `first
second
third
fourth
fifth`,
			Expected:    `NR==3`,
			Hint:        "Use NR to match a specific line number.",
			Explanation: "NR==3 is a pattern with no explicit action, so awk prints the line when NR equals 3.",
		},
		{
			ID:          "awk-e8",
			Title:       "Print lines longer than N characters",
			Description: "Print only lines that are longer than 10 characters.",
			Difficulty:  Easy,
			Mode:        "awk",
			Input: `hi
hello world
short
this is a longer line
ok
another big line here`,
			Expected:    `length > 10`,
			Hint:        "Use the length function to get the length of the current line.",
			Explanation: "length without arguments returns the length of $0 (the current line). The condition filters lines longer than 10 characters.",
		},
		{
			ID:          "awk-e9",
			Title:       "Print second field",
			Description: "Print only the second field of each line.",
			Difficulty:  Easy,
			Mode:        "awk",
			Input: `Jan 100 sales
Feb 250 sales
Mar 175 sales
Apr 300 sales`,
			Expected:    `{print $2}`,
			Hint:        "$2 refers to the second whitespace-separated field.",
			Explanation: "{print $2} prints the second field of each line. By default, awk splits on whitespace.",
		},
		{
			ID:          "awk-e10",
			Title:       "Print number of lines",
			Description: "Print the total number of lines in the input.",
			Difficulty:  Easy,
			Mode:        "awk",
			Input: `apple
banana
cherry
date
elderberry
fig`,
			Expected:    `END {print NR}`,
			Hint:        "NR in an END block gives the total line count.",
			Explanation: "The END block runs after all input is processed. At that point NR holds the total number of lines.",
		},

		// ===== MEDIUM (continued) =====
		{
			ID:          "awk-m7",
			Title:       "Conditional field replacement",
			Description: "If the second field is \"FAIL\", replace it with \"FIXED\", then print the whole line.",
			Difficulty:  Medium,
			Mode:        "awk",
			Input: `test1 PASS 10
test2 FAIL 20
test3 PASS 30
test4 FAIL 40`,
			Expected:    `{if ($2=="FAIL") $2="FIXED"; print}`,
			Hint:        "Use an if statement to conditionally modify a field, then print the whole line.",
			Explanation: "if ($2==\"FAIL\") $2=\"FIXED\" changes the second field when it matches. print outputs the (possibly modified) line.",
		},
		{
			ID:          "awk-m8",
			Title:       "Running total",
			Description: "Print each line's first field followed by the running total of the second field.",
			Difficulty:  Medium,
			Mode:        "awk",
			Input: `Jan 100
Feb 200
Mar 150
Apr 250`,
			Expected:    `{sum += $2; print $1, sum}`,
			Hint:        "Accumulate $2 in a variable and print the current total alongside each line.",
			Explanation: "{sum += $2; print $1, sum} adds each second field to sum and prints the name with the running total.",
		},
		{
			ID:          "awk-m9",
			Title:       "Custom output separator",
			Description: "Print the first and third fields of each line separated by a comma.",
			Difficulty:  Medium,
			Mode:        "awk",
			Input: `Alice 30 Engineer
Bob 25 Designer
Carol 35 Manager
Dave 28 Analyst`,
			Expected:    `BEGIN {OFS=","} {print $1, $3}`,
			Hint:        "Set OFS (Output Field Separator) in a BEGIN block to change the separator between printed fields.",
			Explanation: "BEGIN {OFS=\",\"} sets the output separator to comma. {print $1, $3} then prints those fields comma-separated.",
		},
		{
			ID:          "awk-m10",
			Title:       "Concatenate fields",
			Description: "Combine the first and second fields into a single string with no separator and print it.",
			Difficulty:  Medium,
			Mode:        "awk",
			Input: `first last
John Smith
Jane Doe
Bob Brown`,
			Expected:    `{print $1 $2}`,
			Hint:        "Placing fields next to each other without a comma concatenates them directly.",
			Explanation: "{print $1 $2} concatenates the two fields without any separator. A comma between them would insert OFS.",
		},

		// ===== HARD (continued) =====
		{
			ID:          "awk-h7",
			Title:       "Group sum with associative array",
			Description: "Sum the second field grouped by the first field, then print each group and its total.",
			Difficulty:  Hard,
			Mode:        "awk",
			Input: `fruit 10
veggie 20
fruit 30
veggie 15
fruit 5`,
			Expected:    `{sum[$1] += $2} END {for (k in sum) print k, sum[k]}`,
			Hint:        "Use an associative array indexed by $1 to accumulate $2, then iterate in END.",
			Explanation: "sum[$1] += $2 groups by the first field. The END block iterates over all keys to print totals.",
		},
		{
			ID:          "awk-h8",
			Title:       "Inline substitution with gsub",
			Description: "Replace all occurrences of \"old\" with \"new\" in each line and print the result.",
			Difficulty:  Hard,
			Mode:        "awk",
			Input: `this old house is old
nothing here
old times and old friends
brand new stuff`,
			Expected:    `{gsub(/old/, "new"); print}`,
			Hint:        "Use gsub(regex, replacement) to substitute globally within $0.",
			Explanation: "gsub(/old/, \"new\") replaces all matches of /old/ with \"new\" in $0. print outputs the modified line.",
		},
		{
			ID:          "awk-h9",
			Title:       "Multi-pattern with BEGIN and END",
			Description: "Print a header \"=== Report ===\", then only lines where the second field exceeds 100, then a footer with the count of matching lines.",
			Difficulty:  Hard,
			Mode:        "awk",
			Input: `item1 50
item2 150
item3 75
item4 200
item5 90
item6 120`,
			Expected:    `BEGIN {print "=== Report ==="} $2 > 100 {print; count++} END {print "Count:", count}`,
			Hint:        "Use BEGIN for the header, a condition for filtering, and END for the footer with a counter.",
			Explanation: "BEGIN prints the header. $2 > 100 filters lines where the second field exceeds 100, incrementing a counter. END prints the total count.",
		},
		{
			ID:          "awk-h10",
			Title:       "Formatted report with printf",
			Description: "Print a header line \"Name       Score  Grade\", then for each line print the name left-aligned in 10 chars, score right-aligned in 5 chars, and \"PASS\" if score >= 60 else \"FAIL\" right-aligned in 6 chars.",
			Difficulty:  Hard,
			Mode:        "awk",
			Input: `Alice 85
Bob 42
Carol 91
Dave 58`,
			Expected:    `BEGIN {printf "%-10s %5s %6s\n", "Name", "Score", "Grade"} {printf "%-10s %5d %6s\n", $1, $2, ($2>=60 ? "PASS" : "FAIL")}`,
			Hint:        "Use printf with format specifiers and a ternary operator for conditional output.",
			Explanation: "BEGIN prints the header with printf. The main block formats each line with %-10s for left-aligned name, %5d for score, and a ternary for grade.",
		},
	}...)
}
