package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input string
		expected []string
	}{
		{
			input:   "  hello world  ",
			expected: []string{"hello","world"},
		},
		{
			input: "My bad dude",
			expected: []string{"my","bad","dude"},
		},
		{
			input: "What IN THE actual FuCk",
			expected: []string{"what","in","the","actual","fuck"},
		},
	}
	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("Length of actual doesn't match expected length")
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Expected %s, got %s", expectedWord, word)
			}
		}
	}
}

