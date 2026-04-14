package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct{
		input    string
		expected []string
	}{
		{
			input: 		"  hello world  ",
			expected:	[]string{"hello", "world"},
		},
		{
			input: 		"",
			expected:	[]string{},
		},
		{
			input: 		"Charmander Bulbasaur PIKACHU",
			expected:	[]string{"charmander", "bulbasaur", "pikachu"},
		},
		{
			input: 		"ONLY UPPER CASES HERE",
			expected:	[]string{"only", "upper", "cases", "here"},
		},
		{
			input: 		"test from code404",
			expected:	[]string{"test", "from", "code404"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("error expected length doesnt match actual length")
		}

		for i := range actual {
			actualWord := actual[i]
			expectedWord := c.expected[i]

			if actualWord != expectedWord {
				t.Errorf("expected word: %s - got actual word: %s", actualWord, expectedWord)
			}
		}
	}
}