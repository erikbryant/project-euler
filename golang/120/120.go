package main

// go fmt ./... && go vet ./... && go test ./... && go build 120.go && time ./120

import (
	"fmt"
)

// Let r be the remainder when (a - 1)^n + (a + 1)^n is divided by a^2.
// For example, if a = 7 and n = 3, then r = 42: 6^3 + 8^3 = 728 ≣ 42 mod 49.
// And as n varies, so too will r, but for a = 7 it turns out that r_max = 42.
// For 3 <= a <= 1000, find Σ r_max.

func rMax(a int) int {
	// n == 0
	m := 2 % a * a

	aPlus := a + 1
	aMinus := a - 1

	for n := 1; n <= 1600; n++ {
		tmp := (aMinus + aPlus) % (a * a)
		m = max(m, tmp)
		aPlus *= a + 1
		aMinus *= a - 1
		aPlus %= a * a
		aMinus %= a * a
	}

	return m
}

func main() {
	fmt.Printf("Welcome to 120\n\n")

	sum := 0
	for a := 3; a <= 1000; a++ {
		sum += rMax(a)
	}

	fmt.Println(sum)
}
