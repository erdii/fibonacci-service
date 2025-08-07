package server

import (
	"net/http"
	"time"
)

// ListenAndServe creates a new http server and muxer and starts it.
// This function will block indefinitely until server.ListenAndServe returns an error.
func ListenAndServe(cache cache) error {
	server := &http.Server{
		Addr:              ":8080",
		ReadHeaderTimeout: 3 * time.Second,
		Handler:           newServeMux(cache),
	}

	return server.ListenAndServe()
}
