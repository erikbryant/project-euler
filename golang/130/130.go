package main

// go fmt ./... && go vet ./... && go test ./... && go build 130.go && time ./130

import (
	"fmt"

	"github.com/erikbryant/util-golang/primey"
)

// A number consisting entirely of ones is called a repunit. We shall define R(k)
// to be a repunit of length k; for example, R(6) = 111111.
//
// Given that n is a positive integer and gcd(n, 10) = 1, it can be shown that
// there always exists a value, k, for which R(k) is divisible by n, and let A(n)
// be the least such value of k; for example, A(7) = 6 and A(41) = 5.
//
// You are given that for all primes, p > 5, that p - 1 is divisible by A(p). For
// example, when p = 41, A(41) = 5, and 40 is divisible by 5.
//
// However, there are rare composite values for which this is also true; the first
// five examples being 91, 259, 451, 481, and 703.
//
// Find the sum of the first twenty-five composite values of n for which
// gcd(n, 10) = 1 and n - 1 is divisible by A(n).

func gcd(n int) bool {
	return n%2 != 0 && n%5 != 0
}

func composite(n int) bool {
	return !primey.Prime(n)
}

// repunitLen returns the number of digits in the smallest repunit
// divisible by n, or 0 if none exists (n divisible by 2 or 5).
func repunitLen(n int) int {
	if n < 1 || n%2 == 0 || n%5 == 0 {
		return 0
	}
	r := 1 % n // handles n == 1
	k := 1
	for r != 0 {
		r = (r*10 + 1) % n
		k++
	}
	return k
}

func match(n int) bool {
	if !composite(n) {
		return false
	}

	if !gcd(n) {
		return false
	}

	k := repunitLen(n)
	if k == 0 {
		return false
	}

	if (n-1)%k != 0 {
		return false
	}

	fmt.Println(n, k)
	return true
}

func finder(count int) int {
	sum := 0

	for n := 5; count > 0; n++ {
		if match(n) {
			count--
			sum += n
		}
	}

	return sum
}

func main() {
	fmt.Printf("Welcome to 130\n\n")

	count := 25
	sum := finder(count)
	fmt.Printf("count: %d, sum: %d\n", count, sum)
}
