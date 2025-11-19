package main

<<<<<<< HEAD
import "testing"

func TestCleanInput(t *testing.T) {
	// ...
=======
import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},

		{
			input:    "foo   bar baz",
			expected: []string{"foo", "bar", "baz"},
		},

		{
			input:    "   singleword   ",
			expected: []string{"singleword"},
		},

		{
			input:    "    ",
			expected: []string{},
		},
	}
	for _, c := range cases {
		actual := cleanInput(c.input)
		// Check the length of the actual slice against the expected slice
		// if they don't match, use t.Errorf to print an error message
		// and fail the test

		if len(actual) != len(c.expected) {
			t.Errorf("For input '%s', expected length %d but got %d", c.input, len(c.expected), len(actual))
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			// Check each word in the slice
			// if they don't match, use t.Errorf to print an error message
			// and fail the test
			if word != expectedWord {
				t.Errorf("For input '%s', expected word '%s' at index %d but got '%s'", c.input, expectedWord, i, word)
			}
		}
	}
>>>>>>> 9009bacf57404c024dd0b1f7d5a33e1db526ebc2
}
