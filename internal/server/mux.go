package server

import (
	"encoding/json"
	"fmt"
	"net/http"

	"fibonacci-service/internal/metrics"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// newServeMux a new http.ServeMux and registers the route handlers.
func newServeMux(cache cache) *http.ServeMux {
	mux := http.NewServeMux()

	mux.Handle("/metrics", promhttp.Handler())

	mux.HandleFunc("/{n}",
		promhttp.InstrumentHandlerCounter(
			metrics.TotalRequestsCounter,
			promhttp.InstrumentHandlerDuration(
				metrics.RequestDurations,
				newFibonacciHandler(cache),
			),
		),
	)

	return mux
}

func newFibonacciHandler(cache cache) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// In a real workload this would be replaced with a
		// proper request logging middleware.
		fmt.Println("n: ", r.PathValue("n"))

		// Parse path argument into amount of requested numbers.
		n, err := parsePositiveInt(r.PathValue("n"))
		// Respond with error if parsing failed.
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			bytes, marshalErr := json.Marshal(map[string]any{
				"error": err.Error(),
			})
			// This should not ever happen. Surfacing it anyway.
			if marshalErr != nil {
				panic(marshalErr)
			}
			_, _ = w.Write(bytes)
			return
		}

		// Get fibonacci numbers.
		result, cached, err := cache.GetFirst(n)
		// Respond with error if fetching numbers failed.
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			bytes, marshalErr := json.Marshal(map[string]any{
				"error": err.Error(),
			})
			// This should not ever happen. Surfacing it anyway.
			if marshalErr != nil {
				panic(marshalErr)
			}
			_, _ = w.Write(bytes)
			return
		}

		// Set cache header and response status code based on cache result.
		if cached {
			w.Header().Add("X-Cache", "HIT")
			w.WriteHeader(http.StatusOK)
		} else {
			w.Header().Add("X-Cache", "MISS")
			w.WriteHeader(http.StatusCreated)
		}

		// Marshal json response.
		bytes, marshallErr := json.Marshal(map[string]any{
			"result": result,
		})
		// This should not ever happen. Surfacing it anyway.
		if marshallErr != nil {
			panic(marshallErr)
		}

		// Send response and ignore send errors here.
		_, _ = w.Write(bytes)
	}
}
