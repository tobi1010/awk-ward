package manual

import "strings"

// Section represents a single topic in the manual.
type Section struct {
	Title    string
	Keywords []string
	Mode     string // "jq", "awk", or "regex"
	Content  string
}

var sections = []Section{
	{
		Title:    "Identity (.)",
		Keywords: []string{"identity", "dot", ".", "basic"},
		Mode:     "jq",
		Content: `The simplest filter is "." — the identity operator.
It returns the input unchanged.

  echo '{"name":"Jo"}' | jq '.'
  => {"name":"Jo"}`,
	},
	{
		Title:    "Pipe (|)",
		Keywords: []string{"pipe", "|", "chain", "compose"},
		Mode:     "jq",
		Content: `The | operator feeds the output of one filter into the next.

  echo '{"a":{"b":1}}' | jq '.a | .b'
  => 1`,
	},
	{
		Title:    "Object Index (.field)",
		Keywords: []string{"field", "object index", "property", ".foo", "object"},
		Mode:     "jq",
		Content: `Use .field or .["field"] to access an object key.

  echo '{"name":"Jo"}' | jq '.name'
  => "Jo"

  echo '{"with space":1}' | jq '.["with space"]'
  => 1`,
	},
	{
		Title:    "Array Index (.[n])",
		Keywords: []string{"array index", ".[", "element", "nth element"},
		Mode:     "jq",
		Content: `Use .[n] to access the nth element (0-based). Negative indices count from the end.

  echo '[10,20,30]' | jq '.[1]'
  => 20

  echo '[10,20,30]' | jq '.[-1]'
  => 30`,
	},
	{
		Title:    "Array Slice (.[m:n])",
		Keywords: []string{"slice", "array slice", "subarray", "range"},
		Mode:     "jq",
		Content: `Use .[m:n] to extract a subarray from index m (inclusive) to n (exclusive).

  echo '[0,1,2,3,4]' | jq '.[2:4]'
  => [2,3]

  echo '"abcdefg"' | jq '.[2:4]'
  => "cd"`,
	},
	{
		Title:    "Array Iterator (.[])",
		Keywords: []string{"iterator", ".[]", "iterate", "array iterator", "values"},
		Mode:     "jq",
		Content: `Use .[] to iterate over an array or object's values.

  echo '[1,2,3]' | jq '.[]'
  => 1
  => 2
  => 3`,
	},
	{
		Title:    "Comma (,)",
		Keywords: []string{"comma", "multiple outputs", "multiple"},
		Mode:     "jq",
		Content: `Use comma to produce multiple outputs from separate filters.

  echo '{"a":1,"b":2}' | jq '.a, .b'
  => 1
  => 2`,
	},
	{
		Title:    "Parentheses",
		Keywords: []string{"parentheses", "grouping", "()", "precedence"},
		Mode:     "jq",
		Content: `Use parentheses to group expressions and control evaluation order.

  echo '2' | jq '(. + 3) * 2'
  => 10`,
	},
	{
		Title:    "Constructing Arrays ([])",
		Keywords: []string{"array construction", "collect", "array", "[]"},
		Mode:     "jq",
		Content: `Wrap an expression in [] to collect its outputs into an array.

  echo '{"a":1,"b":2}' | jq '[.a, .b]'
  => [1,2]

  echo '[1,2,3]' | jq '[.[] | . * 2]'
  => [2,4,6]`,
	},
	{
		Title:    "Constructing Objects ({})",
		Keywords: []string{"object construction", "{}", "build object"},
		Mode:     "jq",
		Content: `Use {} to construct objects. Keys can be identifiers or expressions.

  echo '{"first":"Jo","age":30}' | jq '{name: .first, age}'
  => {"name":"Jo","age":30}

  echo 'null' | jq '{(\"key\"): \"value\"}'
  => {"key":"value"}`,
	},
	{
		Title:    "select",
		Keywords: []string{"select", "filter", "where", "predicate"},
		Mode:     "jq",
		Content: `select(expr) keeps the input if expr is true, otherwise produces no output.

  echo '[1,2,3,4,5]' | jq '[.[] | select(. > 3)]'
  => [4,5]

  echo '[{"a":1},{"a":2}]' | jq '.[] | select(.a > 1)'
  => {"a":2}`,
	},
	{
		Title:    "map",
		Keywords: []string{"map", "transform", "map_values"},
		Mode:     "jq",
		Content: `map(expr) applies expr to each element and collects results.
map_values(expr) applies expr to each value of an object (or array).

  echo '[1,2,3]' | jq 'map(. * 10)'
  => [10,20,30]

  echo '{"a":1,"b":2}' | jq 'map_values(. + 1)'
  => {"a":2,"b":3}`,
	},
	{
		Title:    "length",
		Keywords: []string{"length", "size", "count"},
		Mode:     "jq",
		Content: `length returns the length of arrays, strings, objects, or null (0).

  echo '[1,2,3]' | jq 'length'
  => 3

  echo '"hello"' | jq 'length'
  => 5

  echo '{"a":1,"b":2}' | jq 'length'
  => 2`,
	},
	{
		Title:    "keys / keys_unsorted",
		Keywords: []string{"keys", "keys_unsorted", "object keys"},
		Mode:     "jq",
		Content: `keys returns an object's keys (sorted). keys_unsorted preserves order.
For arrays, keys returns the valid index range.

  echo '{"b":2,"a":1}' | jq 'keys'
  => ["a","b"]`,
	},
	{
		Title:    "values",
		Keywords: []string{"values", "object values"},
		Mode:     "jq",
		Content: `values returns an array of the object's (or array's) values.

  echo '{"a":1,"b":2}' | jq '[values]'
  => [1,2]`,
	},
	{
		Title:    "has / in",
		Keywords: []string{"has", "in", "contains key", "key exists"},
		Mode:     "jq",
		Content: `has(key) checks if an object has the given key (or array has the index).
in(obj) checks if a key is in the object.

  echo '{"a":1}' | jq 'has("a")'
  => true

  echo '"a"' | jq '. as $k | {"a":1} | has($k)'
  => true`,
	},
	{
		Title:    "add",
		Keywords: []string{"add", "sum", "concatenate", "merge"},
		Mode:     "jq",
		Content: `add sums an array of numbers, concatenates strings/arrays, or merges objects.

  echo '[1,2,3]' | jq 'add'
  => 6

  echo '[["a"],["b"]]' | jq 'add'
  => ["a","b"]

  echo '[{"a":1},{"b":2}]' | jq 'add'
  => {"a":1,"b":2}`,
	},
	{
		Title:    "any / all",
		Keywords: []string{"any", "all", "some", "every"},
		Mode:     "jq",
		Content: `any returns true if any element satisfies the filter.
all returns true if all elements satisfy it.

  echo '[1,2,3]' | jq 'any(. > 2)'
  => true

  echo '[1,2,3]' | jq 'all(. > 0)'
  => true`,
	},
	{
		Title:    "flatten",
		Keywords: []string{"flatten", "unnest"},
		Mode:     "jq",
		Content: `flatten removes one level of nesting. flatten(n) removes n levels.

  echo '[[1,[2]],3]' | jq 'flatten'
  => [1,2,3]

  echo '[[1,[2]],3]' | jq 'flatten(1)'
  => [1,[2],3]`,
	},
	{
		Title:    "range",
		Keywords: []string{"range", "sequence", "generate"},
		Mode:     "jq",
		Content: `range(n) generates integers 0 to n-1. range(m;n) generates m to n-1.

  echo 'null' | jq '[range(4)]'
  => [0,1,2,3]

  echo 'null' | jq '[range(2;5)]'
  => [2,3,4]`,
	},
	{
		Title:    "sort / sort_by",
		Keywords: []string{"sort", "sort_by", "order"},
		Mode:     "jq",
		Content: `sort sorts an array. sort_by(expr) sorts by the given expression.

  echo '[3,1,2]' | jq 'sort'
  => [1,2,3]

  echo '[{"a":3},{"a":1}]' | jq 'sort_by(.a)'
  => [{"a":1},{"a":3}]`,
	},
	{
		Title:    "group_by",
		Keywords: []string{"group_by", "group", "partition"},
		Mode:     "jq",
		Content: `group_by(expr) groups array elements by the value of expr.

  echo '[{"a":1},{"a":2},{"a":1}]' | jq 'group_by(.a)'
  => [[{"a":1},{"a":1}],[{"a":2}]]`,
	},
	{
		Title:    "unique / unique_by",
		Keywords: []string{"unique", "unique_by", "distinct", "deduplicate"},
		Mode:     "jq",
		Content: `unique removes duplicate elements. unique_by(expr) deduplicates by expr.

  echo '[1,2,1,3]' | jq 'unique'
  => [1,2,3]

  echo '[{"a":1,"b":"x"},{"a":1,"b":"y"}]' | jq 'unique_by(.a)'
  => [{"a":1,"b":"x"}]`,
	},
	{
		Title:    "min / max / min_by / max_by",
		Keywords: []string{"min", "max", "min_by", "max_by", "minimum", "maximum"},
		Mode:     "jq",
		Content: `min/max return the minimum/maximum of an array.
min_by(f)/max_by(f) compare by the result of f.

  echo '[3,1,2]' | jq 'min'
  => 1

  echo '[{"a":3},{"a":1}]' | jq 'min_by(.a)'
  => {"a":1}`,
	},
	{
		Title:    "limit / first / last / nth",
		Keywords: []string{"limit", "first", "last", "nth"},
		Mode:     "jq",
		Content: `limit(n; expr) produces at most n outputs of expr.
first(expr) returns just the first output. last(expr) the last.

  echo 'null' | jq 'first(range(10))'
  => 0

  echo 'null' | jq '[limit(3; range(10))]'
  => [0,1,2]`,
	},
	{
		Title:    "reduce",
		Keywords: []string{"reduce", "fold", "accumulate"},
		Mode:     "jq",
		Content: `reduce iterates over values, accumulating a result.

  Syntax: reduce EXPR as $var (INIT; UPDATE)

  echo '[1,2,3,4,5]' | jq 'reduce .[] as $x (0; . + $x)'
  => 15`,
	},
	{
		Title:    "foreach",
		Keywords: []string{"foreach", "scan accumulate"},
		Mode:     "jq",
		Content: `foreach is like reduce but outputs intermediate results.

  Syntax: foreach EXPR as $var (INIT; UPDATE; EXTRACT)

  echo 'null' | jq '[foreach range(3) as $x (0; . + $x)]'
  => [0,1,3]`,
	},
	{
		Title:    "recurse",
		Keywords: []string{"recurse", "..", "recursive descent", "walk"},
		Mode:     "jq",
		Content: `recurse applies a filter recursively. ".." is shorthand for recurse.

  echo '{"a":{"b":1}}' | jq '.. | numbers'
  => 1

  echo '{"a":{"b":2}}' | jq '[recurse | .b? // empty]'
  => [{"b":2},2]`,
	},
	{
		Title:    "type",
		Keywords: []string{"type", "typeof", "type_check"},
		Mode:     "jq",
		Content: `type returns the type of a value as a string.

  echo '[1,"a",null,true,[],{}]' | jq '[.[] | type]'
  => ["number","string","null","boolean","array","object"]`,
	},
	{
		Title:    "tostring / tonumber",
		Keywords: []string{"tostring", "tonumber", "convert", "cast"},
		Mode:     "jq",
		Content: `tostring converts a value to its string representation.
tonumber converts a string to a number.

  echo '42' | jq 'tostring'
  => "42"

  echo '"42"' | jq 'tonumber'
  => 42`,
	},
	{
		Title:    "ascii_downcase / ascii_upcase",
		Keywords: []string{"ascii_downcase", "ascii_upcase", "lowercase", "uppercase", "case"},
		Mode:     "jq",
		Content: `Convert strings to lowercase or uppercase.

  echo '"Hello"' | jq 'ascii_downcase'
  => "hello"

  echo '"Hello"' | jq 'ascii_upcase'
  => "HELLO"`,
	},
	{
		Title:    "split / join",
		Keywords: []string{"split", "join", "string split", "string join"},
		Mode:     "jq",
		Content: `split(str) splits a string. join(str) joins an array into a string.

  echo '"a,b,c"' | jq 'split(",")'
  => ["a","b","c"]

  echo '["a","b","c"]' | jq 'join("-")'
  => "a-b-c"`,
	},
	{
		Title:    "test / match / capture / scan",
		Keywords: []string{"test", "match", "capture", "scan", "regex", "regexp", "pattern"},
		Mode:     "jq",
		Content: `test(re) returns true if the string matches the regex.
match(re) returns match details. capture(re) returns named captures.
scan(re) outputs all non-overlapping matches.

  echo '"foo bar"' | jq 'test("bar")'
  => true

  echo '"2025-01-15"' | jq 'capture("(?<y>\\d+)-(?<m>\\d+)-(?<d>\\d+)")'
  => {"y":"2025","m":"01","d":"15"}

  echo '"ab cd ef"' | jq '[scan("[a-z]+")]'
  => ["ab","cd","ef"]`,
	},
	{
		Title:    "sub / gsub",
		Keywords: []string{"sub", "gsub", "replace", "substitute", "regex replace"},
		Mode:     "jq",
		Content: `sub(re; str) replaces the first match. gsub(re; str) replaces all.

  echo '"hello world"' | jq 'gsub("o"; "0")'
  => "hell0 w0rld"

  echo '"foo bar"' | jq 'sub("foo"; "baz")'
  => "baz bar"`,
	},
	{
		Title:    "ltrimstr / rtrimstr",
		Keywords: []string{"ltrimstr", "rtrimstr", "trim", "strip prefix", "strip suffix"},
		Mode:     "jq",
		Content: `ltrimstr(str) removes the prefix. rtrimstr(str) removes the suffix.

  echo '"hello world"' | jq 'ltrimstr("hello ")'
  => "world"

  echo '"file.txt"' | jq 'rtrimstr(".txt")'
  => "file"`,
	},
	{
		Title:    "startswith / endswith",
		Keywords: []string{"startswith", "endswith", "prefix", "suffix"},
		Mode:     "jq",
		Content: `startswith(str) / endswith(str) test for a prefix or suffix.

  echo '"foobar"' | jq 'startswith("foo")'
  => true

  echo '"foobar"' | jq 'endswith("bar")'
  => true`,
	},
	{
		Title:    "contains / inside",
		Keywords: []string{"contains", "inside", "subset"},
		Mode:     "jq",
		Content: `contains(x) checks if the input contains x (works for strings, arrays, objects).
inside(x) is the inverse: checks if input is contained in x.

  echo '["foo","bar"]' | jq 'contains(["foo"])'
  => true

  echo '"foobar"' | jq 'contains("ob")'
  => true`,
	},
	{
		Title:    "to_entries / from_entries / with_entries",
		Keywords: []string{"to_entries", "from_entries", "with_entries", "entries", "key value"},
		Mode:     "jq",
		Content: `to_entries converts an object to [{key,value},...].
from_entries converts back. with_entries(f) transforms entries in place.

  echo '{"a":1,"b":2}' | jq 'to_entries'
  => [{"key":"a","value":1},{"key":"b","value":2}]

  echo '{"a":1,"b":2}' | jq 'with_entries(.value += 10)'
  => {"a":11,"b":12}`,
	},
	{
		Title:    "paths / getpath / setpath / delpaths",
		Keywords: []string{"paths", "getpath", "setpath", "delpaths", "leaf_paths", "path"},
		Mode:     "jq",
		Content: `paths lists all paths. getpath(p) retrieves a value. setpath(p;v) sets it.

  echo '{"a":{"b":1},"c":2}' | jq '[paths]'
  => [["a"],["a","b"],["c"]]

  echo '{"a":{"b":1}}' | jq 'getpath(["a","b"])'
  => 1

  echo '{}' | jq 'setpath(["a","b"]; 42)'
  => {"a":{"b":42}}`,
	},
	{
		Title:    "INDEX / IN / GROUP_BY",
		Keywords: []string{"INDEX", "IN", "GROUP_BY", "index by"},
		Mode:     "jq",
		Content: `INDEX(expr) creates a lookup object keyed by expr.
IN(expr) checks membership. These are uppercase builtins.

  echo '[{"name":"a","v":1},{"name":"b","v":2}]' | jq 'INDEX(.[]; .name)'
  => {"a":{"name":"a","v":1},"b":{"name":"b","v":2}}`,
	},
	{
		Title:    "if-then-else",
		Keywords: []string{"if", "then", "else", "elif", "conditional", "ternary"},
		Mode:     "jq",
		Content: `Conditional expressions use if-then-else (else is required).

  echo '5' | jq 'if . > 3 then "big" else "small" end'
  => "big"

  echo '2' | jq 'if . > 3 then "big" elif . > 1 then "medium" else "small" end'
  => "medium"`,
	},
	{
		Title:    "Alternative Operator (//)",
		Keywords: []string{"//", "alternative", "default", "fallback", "null coalescing"},
		Mode:     "jq",
		Content: `The // operator returns the right-hand side if the left produces null or false.

  echo 'null' | jq '.name // "unknown"'
  => "unknown"

  echo '{"a":1}' | jq '.b // 42'
  => 42`,
	},
	{
		Title:    "try-catch",
		Keywords: []string{"try", "catch", "error", "try-catch", "error handling"},
		Mode:     "jq",
		Content: `try suppresses errors. try-catch catches them.
The ? operator is shorthand for try.

  echo '"not a number"' | jq 'try tonumber catch "invalid"'
  => "invalid"

  echo '{}' | jq '.a.b?'
  => null`,
	},
	{
		Title:    "String Interpolation",
		Keywords: []string{"string interpolation", "interpolation", "\\()", "template"},
		Mode:     "jq",
		Content: `Use \(expr) inside a string to interpolate values.

  echo '{"name":"Jo","age":30}' | jq '"Name: \(.name), Age: \(.age)"'
  => "Name: Jo, Age: 30"`,
	},
	{
		Title:    "Format Strings (@base64, @csv, @json, @html, @uri, @tsv, @text)",
		Keywords: []string{"@base64", "@csv", "@tsv", "@html", "@json", "@uri", "@text", "format", "encode", "decode", "@base64d"},
		Mode:     "jq",
		Content: `Format strings convert values to specific representations.

  echo '"hello"' | jq '@base64'
  => "aGVsbG8="

  echo '"aGVsbG8="' | jq '@base64d'
  => "hello"

  echo '["a","b","c"]' | jq '@csv'
  => "\"a\",\"b\",\"c\""

  echo '{"a":1}' | jq '@json'
  => "{\"a\":1}"

  echo '"hello world"' | jq '@uri'
  => "hello%20world"`,
	},
	{
		Title:    "def (Custom Functions)",
		Keywords: []string{"def", "function", "define", "custom function"},
		Mode:     "jq",
		Content: `def name(args): body; defines a reusable function.

  echo '5' | jq 'def double: . * 2; double'
  => 10

  echo '3' | jq 'def addN(n): . + n; addN(10)'
  => 13`,
	},
	{
		Title:    "Variable Binding (as)",
		Keywords: []string{"as", "variable", "binding", "$", "let"},
		Mode:     "jq",
		Content: `Use "as $var" to bind values to variables.

  echo '{"a":1,"b":2}' | jq '.a as $x | .b as $y | $x + $y'
  => 3`,
	},
	{
		Title:    "empty",
		Keywords: []string{"empty", "no output"},
		Mode:     "jq",
		Content: `empty produces no output at all. Useful for filtering.

  echo '[1,2,3]' | jq '.[] | if . == 2 then empty else . end'
  => 1
  => 3`,
	},
	{
		Title:    "not",
		Keywords: []string{"not", "negate", "negation", "boolean"},
		Mode:     "jq",
		Content: `not negates a boolean value.

  echo 'true' | jq 'not'
  => false

  echo '[1,2,3]' | jq 'map(. > 2 | not)'
  => [true,true,false]`,
	},
	{
		Title:    "env / $ENV",
		Keywords: []string{"env", "$ENV", "environment"},
		Mode:     "jq",
		Content: `env and $ENV give access to environment variables.

  jq -n 'env.HOME'         # value of $HOME
  jq -n '$ENV.PATH'        # value of $PATH`,
	},
	{
		Title:    "input / inputs",
		Keywords: []string{"input", "inputs", "stdin", "multiple inputs"},
		Mode:     "jq",
		Content: `input reads the next JSON value from stdin.
inputs reads all remaining values.

  echo -e '1\n2\n3' | jq -n '[inputs]'
  => [1,2,3]`,
	},
	{
		Title:    "debug",
		Keywords: []string{"debug", "stderr", "trace"},
		Mode:     "jq",
		Content: `debug outputs the input to stderr and passes it through.

  echo '42' | jq 'debug | . + 1'
  stderr: ["DEBUG:",42]
  => 43`,
	},
	{
		Title:    "until / while / repeat",
		Keywords: []string{"until", "while", "repeat", "loop"},
		Mode:     "jq",
		Content: `until(cond; update) loops until cond is true.
while(cond; update) loops while cond is true.
repeat(f) applies f repeatedly.

  echo '1' | jq 'until(. > 100; . * 2)'
  => 128

  echo '1' | jq '[.,1] | until(.[0] >= 5; [.[0]+1, .[1]*.[0]])|.[1]'
  => 24`,
	},
	{
		Title:    "label-break",
		Keywords: []string{"label", "break", "label-break"},
		Mode:     "jq",
		Content: `label $name | expr provides a way to break out of control flow.

  echo 'null' | jq 'label $out | foreach range(5) as $x (0; .+$x; if . > 3 then ., break $out else . end)'
  => 0
  => 1
  => 3
  => 6`,
	},
	{
		Title:    "Comparison Operators",
		Keywords: []string{"comparison", "==", "!=", "<", ">", "<=", ">=", "equal", "compare"},
		Mode:     "jq",
		Content: `Standard comparison operators work on numbers, strings, and more.

  echo '3' | jq '. == 3'
  => true

  echo '3' | jq '. != 4'
  => true

  echo '3' | jq '. < 5'
  => true`,
	},
	{
		Title:    "Arithmetic Operators",
		Keywords: []string{"arithmetic", "+", "-", "*", "/", "%", "math", "modulo"},
		Mode:     "jq",
		Content: `Arithmetic operators: +, -, *, /, %.
+ also concatenates strings and merges objects.

  echo '10' | jq '. + 5'
  => 15

  echo '10' | jq '. % 3'
  => 1

  echo '{"a":1}' | jq '. + {"b":2}'
  => {"a":1,"b":2}`,
	},
	{
		Title:    "and / or",
		Keywords: []string{"and", "or", "logical", "boolean operator"},
		Mode:     "jq",
		Content: `and / or are logical operators.

  echo 'null' | jq 'true and false'
  => false

  echo 'null' | jq 'true or false'
  => true`,
	},
	{
		Title:    "indices / index / rindex",
		Keywords: []string{"indices", "index", "rindex", "find position"},
		Mode:     "jq",
		Content: `index(x) finds the first occurrence. rindex(x) finds the last.
indices(x) finds all occurrences.

  echo '"abcabc"' | jq 'index("bc")'
  => 1

  echo '[1,2,3,1,2]' | jq 'index(1)'
  => 0

  echo '[1,2,3,1,2]' | jq 'rindex(1)'
  => 3`,
	},
	{
		Title:    "null / null handling",
		Keywords: []string{"null", "empty", "null handling", "optional"},
		Mode:     "jq",
		Content: `null represents the absence of a value. Many operations propagate null.
Use // (alternative operator) to provide defaults. Use ? for optional access.

  echo 'null' | jq '.a'
  => null

  echo 'null' | jq '.a // "default"'
  => "default"`,
	},
	{
		Title:    "transpose",
		Keywords: []string{"transpose", "zip"},
		Mode:     "jq",
		Content: `transpose zips arrays of arrays (like a matrix transpose).

  echo '[[1,2],[3,4],[5,6]]' | jq 'transpose'
  => [[1,3,5],[2,4,6]]`,
	},
	{
		Title:    "ascii",
		Keywords: []string{"ascii", "explode", "implode", "codepoint"},
		Mode:     "jq",
		Content: `explode converts a string to an array of codepoints.
implode converts back.

  echo '"AB"' | jq 'explode'
  => [65,66]

  echo '[65,66]' | jq 'implode'
  => "AB"`,
	},
	{
		Title:    "numbers / strings / booleans / nulls / arrays / objects / iterables / scalars",
		Keywords: []string{"type selector", "numbers", "strings", "booleans", "nulls", "arrays", "objects", "iterables", "scalars"},
		Mode:     "jq",
		Content: `Type-selection builtins filter values by type.

  echo '[1,"a",null,true,[],{}]' | jq '[.[] | numbers]'
  => [1]

  echo '[1,"a",null,true,[],{}]' | jq '[.[] | strings]'
  => ["a"]

  echo '[1,"a",null,true,[],{}]' | jq '[.[] | scalars]'
  => [1,"a",null,true]`,
	},
	{
		Title:    "Update Operator (|=)",
		Keywords: []string{"|=", "update", "modify in place", "update operator"},
		Mode:     "jq",
		Content: `The |= operator updates a value in place by applying a filter.

  echo '{"a":1}' | jq '.a |= . + 1'
  => {"a":2}

  echo '[1,2,3]' | jq '.[] |= . * 10'
  => [10,20,30]

  echo '{"a":1,"b":2}' | jq '.a += 5'
  => {"a":6,"b":2}`,
	},
	{
		Title:    "del",
		Keywords: []string{"del", "delete", "remove"},
		Mode:     "jq",
		Content: `del(path) removes a key from an object or element from an array.

  echo '{"a":1,"b":2}' | jq 'del(.a)'
  => {"b":2}

  echo '[1,2,3]' | jq 'del(.[1])'
  => [1,3]`,
	},
	{
		Title:    "$__loc__",
		Keywords: []string{"$__loc__", "location", "debug location"},
		Mode:     "jq",
		Content: `$__loc__ returns the current source location (for debugging jq programs).

  echo 'null' | jq '$__loc__'
  => {"file":"<stdin>","line":1}`,
	},
}

// Search finds sections matching the given keyword (case-insensitive) for the given mode.
// It matches against section titles and keywords.
func Search(mode, keyword string) []Section {
	kw := strings.ToLower(keyword)
	var results []Section
	for _, s := range sections {
		if s.Mode == mode && matchesSection(s, kw) {
			results = append(results, s)
		}
	}
	return results
}

func matchesSection(s Section, kw string) bool {
	if strings.Contains(strings.ToLower(s.Title), kw) {
		return true
	}
	for _, k := range s.Keywords {
		if strings.Contains(strings.ToLower(k), kw) {
			return true
		}
	}
	return false
}

// ListTopics returns all available topic titles for the given mode.
func ListTopics(mode string) []string {
	var topics []string
	for _, s := range sections {
		if s.Mode == mode {
			topics = append(topics, s.Title)
		}
	}
	return topics
}

// AllForMode returns all sections for the given mode (unfiltered).
func AllForMode(mode string) []Section {
	var result []Section
	for _, s := range sections {
		if s.Mode == mode || s.Mode == "" {
			result = append(result, s)
		}
	}
	return result
}
