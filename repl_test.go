package main

import (
	"testing";
	"fmt"
)


func TestCleanInput(t *testing.T) {
    cases := []struct {
		input string
		expected []string
	} {
		{
		input: " hello world ",
		expected: []string{"hello", "world"},
		},
		{
			input: "I hate TESTS",
			expected: []string{"i", "hate", "tests"},
		},
		{
			input: "I'm super, TNX for asking!",
			expected: []string{"i'm", "super,", "tnx", "for", "asking!"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		fmt.Println("__________________________________________________________________________")
		fmt.Println("Input:", c.input)
		fmt.Println("Expected:", c.expected)
		fmt.Println("Actual:", actual)
		if len(actual) != len(c.expected){
			t.Errorf("lenght discrepancy: expected %v, found %v", len(c.expected), len(actual))
		}
		//compare content
		for i := range actual {
			word := actual[i]
			expWord := c.expected[i]

			if word != expWord{
				t.Errorf("word discrepancy at %v: expected %v, found %v", i, expWord, word)
			}
		}
	}

}
