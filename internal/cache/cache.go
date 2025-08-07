package cache

import (
	"sync"
)

// Cache stores an ordered slice of T,
// and exposes a method to request the
// first n items in the slice.
// It will call `fetcher`, with the number
// of next items if a client requests more than
// the cached amount.
// It is thread safe to use.
type Cache[T any] struct {
	mux        *sync.RWMutex
	fetcherMux *sync.Mutex
	data       []T
	fetcher    func(n int) ([]T, error)
}

// New returns a new Cache. The caller must pass
// a stateful fetcher function.
func New[T any](fetcher func(n int) ([]T, error)) *Cache[T] {
	return &Cache[T]{
		mux:        &sync.RWMutex{},
		fetcherMux: &sync.Mutex{},
		fetcher:    fetcher,
		data:       []T{},
	}
}

// GetFirst returns the first n items and a bool that tells
// the caller if the result was cached or not.
// The fetching could be improved here to fetch batches so that a big
// request will not starve smaller requests that haven't been fetched
// at the start of the big request.
func (c *Cache[T]) GetFirst(n int) ([]T, bool, error) {
	c.mux.RLock()
	if n <= len(c.data) {
		data := c.data[0:n]
		c.mux.RUnlock()
		return data, true, nil
	}

	c.mux.RUnlock()
	c.fetcherMux.Lock()
	defer c.fetcherMux.Unlock()

	// Check again - in case another writer has
	// replaced the slice with something long enough.
	c.mux.RLock()
	if n <= len(c.data) {
		data := c.data[0:n]
		c.mux.RUnlock()
		return data, true, nil
	}

	c.mux.RUnlock()

	// Fetch additional items.
	neededItems := n - len(c.data)
	newItems, err := c.fetcher(neededItems)
	if err != nil {
		return nil, false, err
	}

	c.mux.Lock()
	defer c.mux.Unlock()
	c.data = append(c.data, newItems...)
	return c.data, false, nil
}
