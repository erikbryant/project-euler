package main

// go fmt ./... && go vet ./... && go test ./... && go build 080.go && time ./080

import (
	"fmt"
	"math/big"

	"github.com/erikbryant/util-golang/algebra"
)

const (
	decimalDigits = 100
	precision     = uint(400)
)

// It is well known that if the square root of a natural number is not an integer, then it is irrational.
// The decimal expansion of such square roots is infinite without any repeating pattern at all.
// The square root of two is 1.41421356237309504880..., and the digital sum of the first one hundred
// decimal digits is 475.
// For the first one hundred natural numbers, find the total of the digital sums of the first one hundred
// decimal digits for all the irrational square roots.

func sqrt(n *big.Float) *big.Float {
	x := big.NewFloat(0.0)
	x.SetPrec(n.Prec())

	two := big.NewFloat(2.0)
	for range decimalDigits {
		tmp := new(big.Float)
		tmp.SetPrec(n.Prec())
		tmp.Quo(n, x)
		tmp.Add(x, tmp)
		tmp.Quo(tmp, two)
		x = tmp
	}

	return x
}

func digitalSum(n *big.Float, digits int) int32 {
	s := n.Text('f', int(n.Prec()))
	sum := int32(0)

	for _, val := range s {
		if val == '.' {
			continue
		}
		sum += val - '0'
		digits--
		if digits == 0 {
			break
		}
	}

	return sum
}

func ds(N int) int32 {
	n := big.NewFloat(float64(N))
	n.SetPrec(precision)
	x := big.NewFloat(1)
	x.SetPrec(precision)

	x = sqrt(n)
	x.Sqrt(n)
	fmt.Println(N, x.Text('f', decimalDigits))

	return digitalSum(x, decimalDigits)
}

func main() {
	fmt.Printf("Welcome to 080\n\n")

	sum := int32(0)
	for i := 1; i <= 100; i++ {
		if algebra.IsSquare(i) {
			continue
		}
		sum += ds(i)
	}
	fmt.Println(sum)
}
