package main

// go fmt ./... && go vet ./... && go test ./... && go build 121.go && time ./121

import (
	"fmt"
	"math/bits"
)

// A bag contains one red disc and one blue disc. In a game of chance a player takes
// a disc at random and its colour is noted. After each turn the disc is returned to
// the bag, an extra red disc is added, and another disc is taken at random.
//
// The player pays £1 to play and wins if they have taken more blue discs than red discs
// at the end of the game.
//
// If the game is played for four turns, the probability of a player winning is exactly 11/120,
// and so the maximum prize fund the banker should allocate for winning in this game would be
// £10 before they would expect to incur a loss. Note that any payout will be a whole number of
// pounds and also includes the original £1 paid to play the game, so in the example given the
// player actually wins £9.
//
// Find the maximum prize fund that should be allocated to a single game in which fifteen
// turns are played.

// 0111 1/2 * 1/3 * 1/4 * 1/5 = 1/120
// 1011 1/2 * 2/3 * 1/4 * 1/5 = 2/120
// 1101 1/2 * 1/3 * 3/4 * 1/5 = 3/120
// 1110 1/2 * 1/3 * 1/4 * 4/5 = 4/120
// 1111 1/2 * 1/3 * 1/4 * 1/5 = 1/120
//                            = 11/120

// countBlueDraws returns the odds that blue discs were drawn in this game
func countBlueDraws(rounds, game int) int {
	// Each 'game' is one row from this table:
	// 0111 1/2 * 1/3 * 1/4 * 1/5 = 1/120
	// 1011 1/2 * 2/3 * 1/4 * 1/5 = 2/120
	// 1101 1/2 * 1/3 * 3/4 * 1/5 = 3/120
	// 1110 1/2 * 1/3 * 1/4 * 4/5 = 4/120
	// 1111 1/2 * 1/3 * 1/4 * 1/5 = 1/120
	//                            = 11/120

	// The odds for the disc-drawing sequence represented by the
	// binary digit 'game' equal:
	//     r
	//     ∏ n     (where game[n] == 0)
	//    n=1

	blueDraws := 1

	for rounds > 0 {
		if game&0x1 == 0 {
			blueDraws *= rounds
		}
		game >>= 1
		rounds--
	}

	return blueDraws
}

func allWins(rounds int) int {
	// Iterate through all r-digit binary numbers where 1s indicate
	// a blue disc was selected and 0s indicate a red disc.
	// For numbers where there are more 1s than 0s, compute the odds
	// of that sequence of selections.

	minWins := (rounds / 2) + 1

	// Lowest 'r'/2 bits are 1s
	lower := (1 << minWins) - 1

	// All bits are 1s
	upper := (1 << rounds) - 1

	wins := 0
	for i := lower; i <= upper; i++ {
		if bits.OnesCount(uint(i)) >= minWins {
			wins += countBlueDraws(rounds, i)
		}
	}

	return wins
}

func factorial(n int) int {
	f := 1
	for i := n; i > 0; i-- {
		f *= i
	}
	return f
}

func main() {
	fmt.Printf("Welcome to 121\n\n")

	rounds := 15
	win := allWins(rounds)
	outcomes := factorial(rounds + 1)
	pf := outcomes / win

	fmt.Printf("For %d rounds, odds of winning: %d/%d, max prize fund: £%d\n", rounds, win, outcomes, pf)
}
