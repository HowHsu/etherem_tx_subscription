package main

import (
	"math/big"
	"strconv"
	"strings"
)

func hexToUint64(h string) (uint64, error) {
	h = strings.TrimPrefix(h, "0x")
	return strconv.ParseUint(h, 16, 64)
}

func hexToBigIntString(h string) (string, error) {
	h = strings.TrimPrefix(h, "0x")
	if h == "" {
		return "0", nil
	}
	bi := new(big.Int)
	bi.SetString(h, 16)
	return bi.String(), nil
}
