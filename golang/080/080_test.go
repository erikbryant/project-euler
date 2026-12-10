package main

import (
	"log"
	"math/big"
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

func TestDigitalSum(t *testing.T) {
	testCases := []struct {
		c        *big.Float
		expected int32
	}{
		{big.NewFloat(1), 1},
		{big.NewFloat(1.1), 2},
		{big.NewFloat(1.01), 2},
		{big.NewFloat(2.54321), 17},
	}

	for _, testCase := range testCases {
		answer := digitalSum(testCase.c, 10)
		if answer != testCase.expected {
			t.Errorf("ERROR: For %d expected %d, got %d", testCase.c, testCase.expected, answer)
		}
	}
}
