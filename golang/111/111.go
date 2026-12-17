package main

// go fmt ./... && go vet ./... && go test ./... && go build 111.go && time ./111

import (
	"fmt"

	"github.com/erikbryant/util-golang/primey"
)

// Considering 4-digit primes containing repeated digits it is clear that they cannot
// all be the same: 1111 is divisible by 11, 2222 is divisible by 22, and so on.
//
// But there are nine 4-digit primes containing three ones:
//    1117, 1151, 1171, 1181, 1511, 1811, 2111, 4111, 8111.
//
// We shall say that M(n, d) represents the maximum number of repeated digits for an
// n-digit prime where d is the repeated digit.
//
// N(n, d) represents the number of such primes.
//
// S(n, d) represents the sum of these primes.
//
// So M(4, 1) = 3 is the maximum number of repeated digits for a 4-digit prime where
// one is the repeated digit, there are N(4, 1) = 9 such primes, and the sum of these
// primes is S(4, 1) = 22275. It turns out that for d = 0, it is only possible to have
// M(4, 0) = 2 repeated digits, but there are N(4, 0) = 13 such cases.
//
// In the same way we obtain the following results for 4-digit primes.
//
// ...table...
//
// For d = 0 to 9, the sum of all S(4, d) is 273700.
// Find the sum of all S(10, d).

func main() {
	fmt.Printf("Welcome to 111\n\n")

	n := 10

	fmt.Println("When n =", n)

	sumOfSums := 0

	for d := 0; d <= 9; d++ {
		for c := n - 1; c > 0; c-- {
			found := 0
			sum := 0

			// Generate all n-digit numbers with exactly c occurrences of digit d.
			GenerateNumbers(n, c, d, func(number int) bool {
				if primey.Prime(number) {
					found++
					sum += number
				}

				// Return false to stop generation early.
				return true
			})

			if found > 0 {
				fmt.Printf("d=%d  c=%d  found=%5d  sum=%13d\n", d, c, found, sum)
				sumOfSums += sum
				break
			}
		}
	}

	fmt.Printf("              Sum of sums = %9d\n", sumOfSums)
}
