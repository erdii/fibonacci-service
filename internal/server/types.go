package server

import "math/big"

type cache interface {
	GetFirst(int) (numbers []*big.Int, cached bool, err error)
}
