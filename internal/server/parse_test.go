package server

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	t.Parallel()

	for _, tcase := range []struct {
		input     string
		output    int
		errString string
	}{
		{"1", 1, ""},
		{"999999", 999999, ""},
		{"0x123", 0, `strconv.Atoi: parsing "0x123": invalid syntax`},
		{"-123", 0, errNumberIsNegative.Error()},
		{"0o123", 0, `strconv.Atoi: parsing "0o123": invalid syntax`},
		{"hello", 0, `strconv.Atoi: parsing "hello": invalid syntax`},
	} {
		output, err := parsePositiveInt(tcase.input)
		if tcase.errString != "" {
			require.ErrorContains(t, err, tcase.errString)
		} else {
			require.NoError(t, err)
		}
		assert.Equal(t, tcase.output, output)
	}
}
