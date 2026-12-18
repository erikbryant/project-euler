package main

import (
	"testing"
)

func TestMatch(t *testing.T) {
	testCases := []struct {
		n        int
		expected bool
	}{
		{7, false},
		{9, false},
		{11, false},
		{91, true},
		{259, true},
		{451, true},
		{481, true},
		{703, true},
		{1729, true},
		{2981, true},
		{3367, true},
		{4187, true},
		{7777, true},
	}

	for _, testCase := range testCases {
		answer := match(testCase.n)
		if answer != testCase.expected {
			t.Errorf("ERROR: For %d expected %t, got %t", testCase.n, testCase.expected, answer)
		}
	}
}
