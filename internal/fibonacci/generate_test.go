package fibonacci

import (
	"encoding/json"
	"iter"
	"math/big"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// fibonacciFixture is initialized with a list
// of bigint numbers in the fibonacci sequence,
// read from fixture.json.
var fibonacciFixture []*big.Int

func init() {
	b, err := os.ReadFile("./fixture.json")
	must(err)
	must(json.Unmarshal(b, &fibonacciFixture))
}

// TestGenerate asks Generate() for the first n fibonacci numbers,
// where n is increased until len(fibonacciTexture).
func TestGenerate(t *testing.T) {
	t.Parallel()

	for i := range fibonacciFixture {
		require.Equal(t, fibonacciFixture[0:i+1], collectN(i+1, Generate()))
	}
}

// collectN collects the first n bigints from the passed iter.Seq into a bigint slice.
func collectN(n int, gen iter.Seq[*big.Int]) []*big.Int {
	collection := make([]*big.Int, 0, n)
	for x := range gen {
		collection = append(collection, x)
		n--
		if n == 0 {
			break
		}
	}
	return collection
}

// must panics with err if err is not nil.
func must(err error) {
	if err != nil {
		panic(err)
	}
}
