package fibonacci

import (
	"iter"
	"math/big"

	"fibonacci-service/internal/metrics"
)

// Generate returns an iter.Seq that generates
// bigints in the fibonacci sequence.
func Generate() iter.Seq[*big.Int] {
	n := big.NewInt(1)
	m := big.NewInt(1)

	return func(yield func(*big.Int) bool) {
		// Yield starting sequence 1, 1
		value := &big.Int{}
		value.Set(n)
		metrics.GeneratedFibonacciNumberCounter.Add(float64(1))
		if !yield(value) {
			return
		}

		value = &big.Int{}
		value.Set(m)
		metrics.GeneratedFibonacciNumberCounter.Add(float64(1))
		if !yield(value) {
			return
		}

		// Compute next number in fibonacci sequence by adding n and m.
		for {
			value := &big.Int{}
			value.Add(n, m)
			metrics.GeneratedFibonacciNumberCounter.Add(float64(1))
			if !yield(value) {
				return
			}

			n.Set(m)
			m.Set(value)
		}
	}
}
