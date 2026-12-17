package main

// GenerateNumbers generates all n-digit numbers containing
// exactly c occurrences of digit d.
//
// The callback is invoked for each generated number.
// Returning false stops generation.
//
// Numbers are generated in ascending order.
func GenerateNumbers(n, c, d int, callback func(int) bool) {
	if n < 1 || n > 19 || c < 0 || c > n || d < 0 || d > 9 {
		return
	}

	var generate func(pos, count int, value int) bool

	generate = func(pos, count int, value int) bool {
		// Prune impossible branches.
		if count > c || count+(n-pos) < c {
			return true
		}

		// All digits generated.
		if pos == n {
			if count == c {
				return callback(value)
			}
			return true
		}

		start := 0
		if pos == 0 {
			start = 1 // No leading zero.
		}

		for digit := start; digit <= 9; digit++ {
			nextCount := count
			if digit == d {
				nextCount++
			}

			if !generate(
				pos+1,
				nextCount,
				value*10+digit,
			) {
				return false
			}
		}

		return true
	}

	generate(0, 0, 0)
}
