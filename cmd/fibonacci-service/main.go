package main

import (
	"context"
	"math/big"

	"fibonacci-service/internal/cache"
	"fibonacci-service/internal/fibonacci"
	"fibonacci-service/internal/server"

	"golang.org/x/time/rate"
)

func main() {
	// Set up stateful fibonacci generator.
	gen := fibonacci.Generate()

	// Set up rate limiter.
	limiter := rate.NewLimiter(
		1000,  // per second
		10000, // burst
	)

	// Set up cache, with fetcher function that requests
	// next missing fibonacci numbers from the generator.
	cache := cache.New(func(n int) ([]*big.Int, error) {
		collection := make([]*big.Int, 0, n)

		for x := range gen {
			if err := limiter.Wait(context.Background()); err != nil {
				return nil, err
			}

			collection = append(collection, x)
			n--
			if n == 0 {
				break
			}
		}

		return collection, nil
	})

	if err := server.ListenAndServe(cache); err != nil {
		panic(err)
	}
}
