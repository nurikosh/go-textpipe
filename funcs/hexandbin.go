package helper

import (
	"math/big"
)

func HexToDec(word string) (string, bool) {
	n := new(big.Int)
	_, ok := n.SetString(word, 16)
	if !ok {
		return word, false
	}
	return n.String(), true
}

func BinToDec(word string) (string, bool) {
	n := new(big.Int)
	_, ok := n.SetString(word, 2)
	if !ok {
		return word, false
	}
	return n.String(), true
}
