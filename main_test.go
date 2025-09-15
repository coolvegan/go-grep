package main

import (
	"testing"
)

func TestSomething(t *testing.T) {
	type testCase struct {
		name     string
		regexp   string
		input    string
		expected int
	}

	tests := []testCase{
		{
			name:     "Valid Digits",
			regexp:   "\\d\\d\\d",
			input:    "098",
			expected: 0,
		},
		{
			name:     "Valid Digits",
			regexp:   "\\d9\\d",
			input:    "098",
			expected: 0,
		},
		{
			name:     "Valid Digits and valid underscore in \\w",
			regexp:   "\\d9\\d\\w",
			input:    "098_",
			expected: 0,
		},
		{
			name:     "Valid Digits between chars",
			regexp:   "\\d\\d\\d",
			input:    "randomText098hello",
			expected: 0,
		},
		{
			name:     "Looking for three Digits between chars with only two digits",
			regexp:   "\\d\\d\\d",
			input:    "randomText09hello",
			expected: 1,
		},
		{
			name:     "Mixing Wordgroup",
			regexp:   "Tex[t09hell]\\w\\d",
			input:    "randomText09hello1",
			expected: 0,
		},
		{
			name:     "Mixing Wordgroup, Input is missing one number at last position",
			regexp:   "Tex[t09hell]\\w\\d\\d",
			input:    "randomText09hello1",
			expected: 1,
		},
		{
			name:     "No Input and provided Regex means no match",
			regexp:   "abc",
			input:    "",
			expected: 1,
		},
		{
			name:     "Two wordgroups",
			regexp:   "[aaa]\\d[bbb]",
			input:    "aaa3bbb",
			expected: 0,
		},
		{
			name:     "Two wordgroups with number in between",
			regexp:   "[aaa]\\d[bbb]",
			input:    "aaa3bbb",
			expected: 0,
		},
		{
			name:     "Two wordgroups",
			regexp:   "[aaa][bbb]",
			input:    "xaaabbb",
			expected: 0,
		},
		{
			name:     "Two wordgroups with pattern in between should be no",
			regexp:   "[aaa][bbb]",
			input:    "hallo xxxaaa12345bbb",
			expected: 1,
		},
		{
			name:     "In Between",
			regexp:   "[a][b]",
			input:    "ha1b",
			expected: 1,
		},
		{
			name:     "Negation",
			regexp:   "[^a]",
			input:    "b",
			expected: 0,
		},
		{
			name:     "Negation 2",
			regexp:   "[^ab]",
			input:    "b",
			expected: 1,
		},
		{
			name:     "Negation 3",
			regexp:   "[^abc]",
			input:    "xyz 123",
			expected: 0,
		},
		{
			name:     "Negation 4",
			regexp:   "[^anb]",
			input:    "banana",
			expected: 1,
		},
		{
			name:     "Negation 5",
			regexp:   "[^abc]",
			input:    "apple",
			expected: 0,
		},
		{
			name:     "Positive Character Groups",
			regexp:   "[raspberry]",
			input:    "y",
			expected: 0,
		},
		{
			name:     "Start at beginning should run okay",
			regexp:   "^hallo",
			input:    "hallo",
			expected: 0,
		},
		{
			name:     "New Word in Linemiddle should be okay",
			regexp:   "^friend",
			input:    "welcome friend",
			expected: 0,
		},
		{
			name:     "Word in Substring is not allowed with ^ char at front.",
			regexp:   "^hallo",
			input:    "tohallo",
			expected: 1,
		},
		{
			name:     "The word must match tomato, not tomatoes",
			regexp:   "tomato$",
			input:    "tomatoes",
			expected: 1,
		},
		{
			name:     "The word must match tomato",
			regexp:   "tomato$",
			input:    "tomato",
			expected: 0,
		},
		{
			name:     "The + sign must match tomato",
			regexp:   "t+mato",
			input:    "tomato",
			expected: 0,
		},
		{
			name:     "The + sign must match caats",
			regexp:   "ca+ts",
			input:    "caats",
			expected: 0,
		},
		{
			name:     "a+ must be true in apple",
			regexp:   "a+",
			input:    "apple",
			expected: 0,
		},
		{
			name:     "a+ must be true in SaaS",
			regexp:   "a+",
			input:    "SaaS",
			expected: 0,
		},
		{
			name:     "ca+t must be true in cat",
			regexp:   "ca+t",
			input:    "cat",
			expected: 0,
		},
		{
			name:     "? must return 0 for dog and dogs",
			regexp:   "dogs?",
			input:    "dog",
			expected: 0,
		},
		{
			name:     "cag und ca?t",
			regexp:   "ca?t",
			input:    "cag",
			expected: 1,
		},
		// Weitere Testfälle hier hinzufügen
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a := Algo{Text: []byte(tc.input), Regexp: tc.regexp, TextIdx: 0, RegIdx: 0}
			result := a.Match()
			if result != tc.expected {
				t.Errorf("got %v, want %v", result, tc.expected)
			}
		})
	}
}
