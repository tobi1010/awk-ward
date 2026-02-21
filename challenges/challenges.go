package challenges

import "sort"

type Difficulty string

const (
	Easy   Difficulty = "easy"
	Medium Difficulty = "medium"
	Hard   Difficulty = "hard"
)

type Challenge struct {
	ID          string
	Title       string
	Description string
	Difficulty  Difficulty
	Mode        string // "jq", "awk", or "regex"
	Input       string // JSON input (jq) or plain text (awk/regex)
	Expected    string // Expected filter/program/pattern
	Hint        string
	Explanation string
}

var All = []Challenge{
	// ===== EASY =====
	{
		ID:          "e1",
		Title:       "Extract a field",
		Description: "Extract the \"name\" field from the object.",
		Difficulty:  Easy,
		Mode:        "jq",
		Input:       `{"name":"Alice","age":30}`,
		Expected:    `.name`,
		Hint:        "Use dot notation to access object fields.",
		Explanation: ".name accesses the \"name\" key of the top-level object.",
	},
	{
		ID:          "e2",
		Title:       "Get array length",
		Description: "Return the length of the array.",
		Difficulty:  Easy,
		Mode:        "jq",
		Input:       `[1,2,3,4,5]`,
		Expected:    `length`,
		Hint:        "jq has a built-in function for counting elements.",
		Explanation: "length returns the number of elements in an array.",
	},
	{
		ID:          "e3",
		Title:       "Access nested field",
		Description: "Extract the city from the address.",
		Difficulty:  Easy,
		Mode:        "jq",
		Input:       `{"name":"Alice","address":{"city":"Paris","zip":"75001"}}`,
		Expected:    `.address.city`,
		Hint:        "Chain dot notation to access nested fields.",
		Explanation: ".address.city drills into the address object to get the city.",
	},
	{
		ID:          "e4",
		Title:       "Get first element",
		Description: "Return the first element of the array.",
		Difficulty:  Easy,
		Mode:        "jq",
		Input:       `["apple","banana","cherry"]`,
		Expected:    `.[0]`,
		Hint:        "Use bracket notation with an index.",
		Explanation: ".[0] accesses the element at index 0 (first element).",
	},
	{
		ID:          "e5",
		Title:       "Get object keys",
		Description: "Return all the keys of the object.",
		Difficulty:  Easy,
		Mode:        "jq",
		Input:       `{"name":"Alice","age":30,"city":"Paris"}`,
		Expected:    `keys`,
		Hint:        "jq has a built-in function that lists object keys.",
		Explanation: "keys returns a sorted array of all keys in the object.",
	},
	{
		ID:          "e6",
		Title:       "Get object values",
		Description: "Return all the values of the object.",
		Difficulty:  Easy,
		Mode:        "jq",
		Input:       `{"a":1,"b":2,"c":3}`,
		Expected:    `[.[] ]`,
		Hint:        "Iterate the object values and wrap them in an array.",
		Explanation: ".[] iterates over an object's values; wrapping in [] collects them.",
	},

	// ===== MEDIUM =====
	{
		ID:          "m1",
		Title:       "Filter by age",
		Description: "Get the names of users older than 25.",
		Difficulty:  Medium,
		Mode:        "jq",
		Input:       `[{"name":"Alice","age":30},{"name":"Bob","age":20},{"name":"Carol","age":27}]`,
		Expected:    `[.[] | select(.age > 25) | .name]`,
		Hint:        "Use select() to filter and .name to extract.",
		Explanation: "select(.age > 25) keeps elements matching the condition; pipe to .name to extract names.",
	},
	{
		ID:          "m2",
		Title:       "Map transformation",
		Description: "Create an array of strings in the format \"name (age)\" for each user.",
		Difficulty:  Medium,
		Mode:        "jq",
		Input:       `[{"name":"Alice","age":30},{"name":"Bob","age":20}]`,
		Expected:    `[.[] | "\(.name) (\(.age))"]`,
		Hint:        "Use string interpolation with \\(expr).",
		Explanation: "String interpolation \\() embeds expression results inside strings.",
	},
	{
		ID:          "m3",
		Title:       "Sum values",
		Description: "Calculate the total price of all items.",
		Difficulty:  Medium,
		Mode:        "jq",
		Input:       `[{"item":"apple","price":1.5},{"item":"banana","price":0.75},{"item":"cherry","price":2.0}]`,
		Expected:    `[.[].price] | add`,
		Hint:        "Extract prices into an array and use add.",
		Explanation: ".[].price extracts all prices; add sums the array elements.",
	},
	{
		ID:          "m4",
		Title:       "Construct new object",
		Description: "Create an object with only the \"name\" and \"email\" fields.",
		Difficulty:  Medium,
		Mode:        "jq",
		Input:       `{"name":"Alice","age":30,"email":"alice@example.com","city":"Paris"}`,
		Expected:    `{name, email}`,
		Hint:        "Use shorthand object construction with field names.",
		Explanation: "{name, email} is shorthand for {name: .name, email: .email}.",
	},
	{
		ID:          "m5",
		Title:       "Sort by field",
		Description: "Sort the users by age (ascending) and return their names.",
		Difficulty:  Medium,
		Mode:        "jq",
		Input:       `[{"name":"Carol","age":27},{"name":"Alice","age":30},{"name":"Bob","age":20}]`,
		Expected:    `sort_by(.age) | [.[].name]`,
		Hint:        "Use sort_by() followed by extracting names.",
		Explanation: "sort_by(.age) sorts the array; then extract .name from each element.",
	},
	{
		ID:          "m6",
		Title:       "Count occurrences",
		Description: "Count how many items have a status of \"active\".",
		Difficulty:  Medium,
		Mode:        "jq",
		Input:       `[{"id":1,"status":"active"},{"id":2,"status":"inactive"},{"id":3,"status":"active"},{"id":4,"status":"active"}]`,
		Expected:    `[.[] | select(.status == "active")] | length`,
		Hint:        "Filter with select, wrap in array, then count.",
		Explanation: "select filters matching items; wrapping in [] and calling length counts them.",
	},

	// ===== HARD =====
	{
		ID:          "h1",
		Title:       "Group and count",
		Description: "Group employees by department and return an array of objects with dept and count.",
		Difficulty:  Hard,
		Mode:        "jq",
		Input:       `[{"name":"Alice","dept":"eng"},{"name":"Bob","dept":"sales"},{"name":"Carol","dept":"eng"},{"name":"Dave","dept":"sales"},{"name":"Eve","dept":"eng"}]`,
		Expected:    `group_by(.dept) | map({dept: .[0].dept, count: length})`,
		Hint:        "Use group_by to cluster, then map to reshape each group.",
		Explanation: "group_by(.dept) creates sub-arrays per department; map extracts dept name and count.",
	},
	{
		ID:          "h2",
		Title:       "Flatten and deduplicate",
		Description: "Collect all tags into a single sorted array with no duplicates.",
		Difficulty:  Hard,
		Mode:        "jq",
		Input:       `[{"title":"Post 1","tags":["go","cli"]},{"title":"Post 2","tags":["go","json"]},{"title":"Post 3","tags":["cli","json"]}]`,
		Expected:    `[.[].tags[]] | unique | sort`,
		Hint:        "Flatten nested arrays, then use unique.",
		Explanation: ".[].tags[] flattens all tags; unique removes duplicates; sort orders them.",
	},
	{
		ID:          "h3",
		Title:       "Recursive descent",
		Description: "Find all string values anywhere in the nested structure.",
		Difficulty:  Hard,
		Mode:        "jq",
		Input:       `{"a":"hello","b":{"c":"world","d":1},"e":[true,"foo"]}`,
		Expected:    `[.. | strings]`,
		Hint:        "Use recursive descent (..) with a type filter.",
		Explanation: ".. recursively descends into all values; strings selects only string values.",
	},
	{
		ID:          "h4",
		Title:       "Index by field",
		Description: "Convert the array of users into an object keyed by their id field.",
		Difficulty:  Hard,
		Mode:        "jq",
		Input:       `[{"id":"u1","name":"Alice"},{"id":"u2","name":"Bob"},{"id":"u3","name":"Carol"}]`,
		Expected:    `INDEX(.[]; .id)`,
		Hint:        "jq has a built-in INDEX function.",
		Explanation: "INDEX(.[]; .id) creates an object mapping each .id to its full object.",
	},
	{
		ID:          "h5",
		Title:       "Pivot data",
		Description: "Compute the min, max, and average of the scores.",
		Difficulty:  Hard,
		Mode:        "jq",
		Input:       `[{"name":"Alice","score":85},{"name":"Bob","score":92},{"name":"Carol","score":78}]`,
		Expected:    `[.[].score] | {min: min, max: max, avg: (add / length)}`,
		Hint:        "Extract scores into an array, then compute stats.",
		Explanation: "Extract scores, then build an object using min, max, and add/length for average.",
	},
	{
		ID:          "h6",
		Title:       "Transpose key-value",
		Description: "Swap keys and values in the object (values become keys, keys become values).",
		Difficulty:  Hard,
		Mode:        "jq",
		Input:       `{"a":"x","b":"y","c":"z"}`,
		Expected:    `to_entries | map({key: .value, value: .key}) | from_entries`,
		Hint:        "Convert to entries, swap key/value, then convert back.",
		Explanation: "to_entries creates [{key,value},...]; swap key and value; from_entries converts back to an object.",
	},

	// ===== EASY (continued) =====
	{
		ID:          "e7",
		Title:       "String length",
		Description: "Return the length of the string.",
		Difficulty:  Easy,
		Mode:        "jq",
		Input:       `"hello world"`,
		Expected:    `length`,
		Hint:        "The length function works on strings as well as arrays.",
		Explanation: "length returns the number of characters in a string.",
	},
	{
		ID:          "e8",
		Title:       "Object keys check",
		Description: "Return all keys of the object.",
		Difficulty:  Easy,
		Mode:        "jq",
		Input:       `{"name":"Alice","role":"admin","active":true}`,
		Expected:    `keys`,
		Hint:        "Use the built-in keys function.",
		Explanation: "keys returns a sorted array of all keys in the object.",
	},
	{
		ID:          "e9",
		Title:       "Field existence check",
		Description: "Check if the object has a field named \"email\".",
		Difficulty:  Easy,
		Mode:        "jq",
		Input:       `{"name":"Alice","age":30}`,
		Expected:    `has("email")`,
		Hint:        "jq has a built-in function to test for key presence.",
		Explanation: "has(\"email\") returns true if the object contains an \"email\" key, false otherwise.",
	},
	{
		ID:          "e10",
		Title:       "Type of value",
		Description: "Return the type of the top-level value.",
		Difficulty:  Easy,
		Mode:        "jq",
		Input:       `[1,2,3]`,
		Expected:    `type`,
		Hint:        "jq has a built-in type function.",
		Explanation: "type returns a string like \"array\", \"object\", \"string\", \"number\", \"boolean\", or \"null\".",
	},

	// ===== MEDIUM (continued) =====
	{
		ID:          "m7",
		Title:       "Group by field",
		Description: "Group the items by their \"category\" field and return an array of groups.",
		Difficulty:  Medium,
		Mode:        "jq",
		Input:       `[{"name":"apple","category":"fruit"},{"name":"carrot","category":"veg"},{"name":"banana","category":"fruit"},{"name":"pea","category":"veg"}]`,
		Expected:    `group_by(.category)`,
		Hint:        "Use group_by() to cluster items by a field value.",
		Explanation: "group_by(.category) clusters the array into sub-arrays where each sub-array contains items with the same category value.",
	},
	{
		ID:          "m8",
		Title:       "Unique by field",
		Description: "Return one representative item per unique \"type\" value.",
		Difficulty:  Medium,
		Mode:        "jq",
		Input:       `[{"type":"A","val":1},{"type":"B","val":2},{"type":"A","val":3},{"type":"C","val":4}]`,
		Expected:    `unique_by(.type)`,
		Hint:        "Use unique_by() to deduplicate by a field.",
		Explanation: "unique_by(.type) returns a sorted array with duplicates (by .type) removed, keeping the first occurrence.",
	},
	{
		ID:          "m9",
		Title:       "Entries to key-value pairs",
		Description: "Convert the object to an array of \"KEY=VALUE\" strings.",
		Difficulty:  Medium,
		Mode:        "jq",
		Input:       `{"host":"localhost","port":"8080","debug":"true"}`,
		Expected:    `to_entries | map(.key + "=" + .value)`,
		Hint:        "Use to_entries to get [{key,value},...] then map to strings.",
		Explanation: "to_entries converts the object to key-value pairs; map(.key + \"=\" + .value) formats each pair as a string.",
	},
	{
		ID:          "m10",
		Title:       "Any matching element",
		Description: "Check if any user has an age greater than 40.",
		Difficulty:  Medium,
		Mode:        "jq",
		Input:       `[{"name":"Alice","age":30},{"name":"Bob","age":45},{"name":"Carol","age":25}]`,
		Expected:    `any(.[]; .age > 40)`,
		Hint:        "Use the any() function with an expression.",
		Explanation: "any(.[]; .age > 40) returns true if at least one element satisfies the condition.",
	},

	// ===== HARD (continued) =====
	{
		ID:          "h7",
		Title:       "Reduce to sum",
		Description: "Use reduce to compute the sum of all numbers in the array.",
		Difficulty:  Hard,
		Mode:        "jq",
		Input:       `[3,7,2,8,5]`,
		Expected:    `reduce .[] as $x (0; . + $x)`,
		Hint:        "reduce iterates over values with an accumulator. Start with 0.",
		Explanation: "reduce .[] as $x (0; . + $x) initializes the accumulator at 0, then adds each element $x to it.",
	},
	{
		ID:          "h8",
		Title:       "Recursive string search",
		Description: "Find all string values anywhere in the nested structure.",
		Difficulty:  Hard,
		Mode:        "jq",
		Input:       `{"a":"hello","b":{"c":"world","d":42},"e":[true,"foo",{"f":"bar"}]}`,
		Expected:    `[.. | strings]`,
		Hint:        "Use recursive descent (..) with a type filter.",
		Explanation: ".. recursively descends into all values; strings selects only string values; wrapping in [] collects them.",
	},
	{
		ID:          "h9",
		Title:       "Base64 encode",
		Description: "Base64-encode the string value.",
		Difficulty:  Hard,
		Mode:        "jq",
		Input:       `"hello world"`,
		Expected:    `@base64`,
		Hint:        "jq has format strings starting with @.",
		Explanation: "@base64 is a format string that encodes the input as base64.",
	},
	{
		ID:          "h10",
		Title:       "CSV output",
		Description: "Output the array as a CSV row.",
		Difficulty:  Hard,
		Mode:        "jq",
		Input:       `["Alice",30,"engineer"]`,
		Expected:    `@csv`,
		Hint:        "jq has a built-in @csv format string.",
		Explanation: "@csv formats an array as a CSV line, quoting strings that need it.",
	},
}

// ByMode returns challenges filtered by mode.
func ByMode(mode string) []Challenge {
	var result []Challenge
	for _, c := range All {
		if c.Mode == mode {
			result = append(result, c)
		}
	}
	return result
}

// ByDifficulty returns challenges filtered by difficulty level.
func ByDifficulty(level Difficulty) []Challenge {
	var result []Challenge
	for _, c := range All {
		if c.Difficulty == level {
			result = append(result, c)
		}
	}
	return result
}

// Filter returns challenges matching both mode and difficulty.
func Filter(mode string, level Difficulty) []Challenge {
	var result []Challenge
	for _, c := range All {
		if c.Mode == mode && c.Difficulty == level {
			result = append(result, c)
		}
	}
	return result
}

// FindByID returns a challenge by its ID.
func FindByID(id string) *Challenge {
	for i := range All {
		if All[i].ID == id {
			return &All[i]
		}
	}
	return nil
}

func difficultyOrder(d Difficulty) int {
	switch d {
	case Easy:
		return 0
	case Medium:
		return 1
	case Hard:
		return 2
	}
	return 3
}

// Incremental returns challenges for a mode sorted easy → medium → hard.
func Incremental(mode string) []Challenge {
	all := ByMode(mode)
	sort.SliceStable(all, func(i, j int) bool {
		return difficultyOrder(all[i].Difficulty) < difficultyOrder(all[j].Difficulty)
	})
	return all
}
