package main

import (
	"log"
	"os"
	"testing"
)

// quiet redirects output to null. Usage: defer quiet()()
func quiet() func() {
	null, _ := os.Open(os.DevNull)
	sout := os.Stdout
	serr := os.Stderr
	os.Stdout = null
	os.Stderr = null
	log.SetOutput(null) // Also redirect log package output
	return func() {
		defer null.Close()
		os.Stdout = sout
		os.Stderr = serr
		log.SetOutput(os.Stderr) // Restore log output to stderr
	}
}

func TestRmax(t *testing.T) {
	testCases := []struct {
		c        int
		expected int
	}{
		{7, 42},
	}

	for _, testCase := range testCases {
		answer := rMax(testCase.c)
		if answer != testCase.expected {
			t.Errorf("ERROR: For %d expected %d, got %d", testCase.c, testCase.expected, answer)
		}
	}
}
