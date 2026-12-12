package main

// go fmt ./... && go vet ./... && go test ./... && go build 123.go && time ./123

import (
	"fmt"

	"github.com/erikbryant/util-golang/primey"
)

// Let p_n be the nth prime: 2, 3, 5, 7, 11, ..., and let r be the remainder
// when (p_n - 1)^n + (p_n + 1)^n is divided by p_n^2.
// For example, when n = 3, p_3 = 5, and 4^3 + 6^3 = 280 ≣ 5 mod 25.
// The least value of n for which the remainder first exceeds 10^9 is 7037.
// Find the least value of n for which the remainder first exceeds 10^10.
//

func remainder(n, p int) int64 {
	// The equation:
	//   (pn-1)^n + (pn+1)^n % p^2
	// Reduces to:
	//   [1 + (-1)^n] + np[1 + (-1)^(n-1)] % p^2
	// Which simplifies to:
	//   even n:  2   % p^2
	//    odd n:  2np % p^2

	// Even n
	if n&0x01 == 0 {
		return 2
	}

	// Odd n
	return int64(2) * int64(n) * int64(p)
}

func main() {
	fmt.Printf("Welcome to 123\n\n")

	for n := 7037; ; n++ {
		p := primey.Nth(n - 1)
		r := remainder(n, p)
		if r > 10*1000*1000*1000 {
			fmt.Println("The least value of n for which the remainder first exceeds 10^10 is ...")
			fmt.Printf("n = %d, p = %d, r = %d\n", n, p, r)
			break
		}
	}
}
