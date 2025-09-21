package main

import (
	"testing"
)

func TestRegExMaschine(t *testing.T) {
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
		{
			name:     "using dot as placeholder for any char",
			regexp:   "c.t",
			input:    "cat",
			expected: 0,
		},
		{
			name:     "using dot as placeholder for any char nr2",
			regexp:   "c.",
			input:    "cart",
			expected: 0,
		},
		{
			name:     "mix test of plus and dot as placeholder",
			regexp:   "g.+gol",
			input:    "goøö0Ogol",
			expected: 0,
		},
		{
			name:     "teste .+ mit automat",
			regexp:   ".+mat",
			input:    "tempo automat",
			expected: 0,
		},
		{
			name:     "teste .+ Sonderfall gol in g.+gol",
			regexp:   "g.+gol",
			input:    "gol",
			expected: 1,
		},
		{
			name:     "ca?a?t should equals cat",
			regexp:   "ca?a?t",
			input:    "cat",
			expected: 0,
		},
		{
			name:     "optional |=> cat",
			regexp:   "(cat|dog)",
			input:    "cat",
			expected: 0,
		},
		{
			name:     "optional |=> dog",
			regexp:   "(cat|dog)",
			input:    "dog",
			expected: 0,
		},
		{
			name:     "optional |=> cow",
			regexp:   "(cat|dog|cow|bird)",
			input:    "cow",
			expected: 0,
		},
		{
			name:     "optional |=> bird",
			regexp:   "(cat|dog|cow|bird)",
			input:    "bird",
			expected: 0,
		},
		{
			name:     "Compose of (cat|dog)s?$",
			regexp:   "^I see \\d+ (cat|dog)s?$",
			input:    "I see 1 cat",
			expected: 0,
		},
		{
			name:     "Compose of I see 2 dog3 (cat|dog)s?$",
			regexp:   "^I see \\d+ (cat|dog)s?$",
			input:    "I see 2 dog3",
			expected: 1,
		},
		{
			name:     "Compose of I see 42 dogs (cat|dog)s?$",
			regexp:   "^I see \\d+ (cat|dog)s?$",
			input:    "I see 42 dogs",
			expected: 0,
		},
		{
			name:     "Backreferenz Test 1",
			regexp:   "(foo) \\1",
			input:    "foo foo",
			expected: 0,
		},
		{
			name:     "Backreferenz Test 2",
			regexp:   "(dog) \\1",
			input:    "dog cat",
			expected: 1,
		},
		{
			name:     "Backreferenz Test 3",
			regexp:   "(\\w) \\1",
			input:    "w w",
			expected: 0,
		},
		{
			name:     "Backreferenz Test 4",
			regexp:   "(\\w\\w\\w\\w \\d\\d\\d) is doing \\1 times",
			input:    "grep 101 is doing grep 101 times",
			expected: 0,
		},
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

func TestFindCaptureGroup(t *testing.T) {
	type testCase struct {
		name          string
		regExp        string
		wantGroupIdx  int
		expectedStart int
		expectedEnd   int
		expectedErr   bool
	}

	tests := []testCase{
		{
			name:          "Find a capture group",
			regExp:        "(dog)",
			wantGroupIdx:  1,
			expectedStart: 0,
			expectedEnd:   4,
			expectedErr:   false,
		},
		{
			name:          "Find a capture group",
			regExp:        "a (dog)",
			wantGroupIdx:  1,
			expectedStart: 2,
			expectedEnd:   6,
			expectedErr:   false,
		},
		{
			name:          "Missing closing tag",
			regExp:        "a (dog",
			wantGroupIdx:  1,
			expectedStart: -1,
			expectedEnd:   -1,
			expectedErr:   true,
		},
		{
			name:          "Two Open brackets should fail",
			regExp:        "a ((dog)",
			wantGroupIdx:  1,
			expectedStart: -1,
			expectedEnd:   -1,
			expectedErr:   true,
		},
		{
			name:          "Two Open brackets, One Escaped, should not fail",
			regExp:        "a (\\(dog)",
			wantGroupIdx:  1,
			expectedStart: 2,
			expectedEnd:   8,
			expectedErr:   false,
		},
		{
			name:          "Find the first capturegroup",
			regExp:        "a (dog)(cat)(mouse)",
			wantGroupIdx:  1,
			expectedStart: 2,
			expectedEnd:   6,
			expectedErr:   false,
		},
		{
			name:          "Find the second capturegroup",
			regExp:        "a (dog)(cat)(mouse)",
			wantGroupIdx:  2,
			expectedStart: 7,
			expectedEnd:   11,
			expectedErr:   false,
		},
		{
			name:          "Find the second capturegroup",
			regExp:        "a (dog\\()(cat)(mouse)",
			wantGroupIdx:  2,
			expectedStart: 9,
			expectedEnd:   13,
			expectedErr:   false,
		},
		{
			name:          "Capture Group in Text with Option",
			regExp:        "The (car|dog) is fast",
			wantGroupIdx:  1,
			expectedStart: 4,
			expectedEnd:   12,
			expectedErr:   false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err, start, end := findGroup(tc.wantGroupIdx, tc.regExp)
			if (err == nil) == (tc.expectedErr == true) {
				t.Errorf("got error %v, want error %v", err != nil, tc.expectedErr)
				return
			}
			if start != tc.expectedStart {
				t.Errorf("got start %v, want start %v", start, tc.expectedStart)
			}
			if end != tc.expectedEnd {
				t.Errorf("got end %v, want end %v", end, tc.expectedEnd)
			}
		})
	}
}
