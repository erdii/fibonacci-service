package cache

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCacheSimple(t *testing.T) {
	t.Parallel()

	fetcher := &fetcherMock{}
	cache := New(fetcher.fetch)

	// Program mock to respond to fetch call exactly once.
	fetcher.On("fetch", 10).
		Return([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, nil).
		Once()

	// Get first 10 values from the cache.
	values, cached, err := cache.GetFirst(10)
	assert.Equal(t, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, values)
	assert.False(t, cached) // `cached` must report false.
	assert.NoError(t, err)

	// Get first 10 values from the cache again.
	values, cached, err = cache.GetFirst(10)
	assert.Equal(t, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, values)
	assert.True(t, cached) // `cached` must report true.
	assert.NoError(t, err)

	fetcher.AssertExpectations(t)
}

func TestCacheMultipleInFlight(t *testing.T) {
	t.Parallel()

	fetcher := &fetcherMock{}
	cache := New(fetcher.fetch)

	chBlockFetch := make(chan struct{})
	chBlockSecond := make(chan struct{})

	// Program mock to respond to fetch call exactly once.
	fetcher.On("fetch", 5).Run(func(_ mock.Arguments) {
		<-chBlockFetch
	}).Return([]int{0, 1, 2, 3, 4}, nil).Once()

	fetcher.On("fetch", 5).Run(func(_ mock.Arguments) {
		<-chBlockFetch
	}).Return([]int{5, 6, 7, 8, 9}, nil).Once()

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		close(chBlockSecond)
		// Get first 5 values from the cache.
		values, cached, err := cache.GetFirst(5)
		assert.Equal(t, []int{0, 1, 2, 3, 4}, values)
		assert.False(t, cached) // `cached` must report false.
		assert.NoError(t, err)
		wg.Done()
	}()

	wg.Add(1)
	go func() {
		<-chBlockSecond
		time.Sleep(time.Millisecond)

		// Get first 10 values from the cache. This means the cache must request another 5 values.
		values, cached, err := cache.GetFirst(10)
		assert.Equal(t, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, values)
		assert.False(t, cached) // `cached` must report false.
		assert.NoError(t, err)
		wg.Done()
	}()

	time.Sleep(time.Millisecond * 10)
	close(chBlockFetch)
	wg.Wait()

	fetcher.AssertExpectations(t)
}

func TestCacheMultipleInFlightReverse(t *testing.T) {
	t.Parallel()

	fetcher := &fetcherMock{}
	cache := New(fetcher.fetch)

	chBlockFetch := make(chan struct{})
	chBlockSecond := make(chan struct{})

	// Program mock to respond to fetch call exactly once.
	fetcher.On("fetch", 10).Run(func(_ mock.Arguments) {
		<-chBlockFetch
	}).Return([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, nil).Once()

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		close(chBlockSecond)

		// Get first 10 values from the cache.
		values, cached, err := cache.GetFirst(10)
		assert.Equal(t, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, values)
		assert.False(t, cached) // `cached` must report false.
		assert.NoError(t, err)
		wg.Done()
	}()

	wg.Add(1)
	go func() {
		<-chBlockSecond
		time.Sleep(time.Millisecond)

		// Get first 5 values from the cache. This means the cache should not have to request new values.
		values, cached, err := cache.GetFirst(5)
		assert.Equal(t, []int{0, 1, 2, 3, 4}, values)
		assert.True(t, cached) // `cached` must report true.
		assert.NoError(t, err)
		wg.Done()
	}()

	time.Sleep(time.Millisecond * 10)
	close(chBlockFetch)
	wg.Wait()

	fetcher.AssertExpectations(t)
}

type fetcherMock struct {
	mock.Mock
}

func (m *fetcherMock) fetch(n int) ([]int, error) {
	args := m.Called(n)
	return args.Get(0).([]int), args.Error(1)
}
