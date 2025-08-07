package server

import (
	"errors"
	"strconv"
)

var errNumberIsNegative = errors.New("number is negative")

// parsePositiveInt tries to parse a base 10 integer
// from the input string. If it fails it will return
// an error.
func parsePositiveInt(input string) (int, error) {
	i, err := strconv.Atoi(input)
	if err != nil {
		return 0, err
	}

	if i < 0 {
		return 0, errNumberIsNegative
	}

	return i, nil
}
