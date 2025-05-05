package main

import (
	"fmt"
	"strconv"
)

func HexToDec(word string) (string, bool) {
	val, err := strconv.ParseInt(word, 16, 64)
	if err != nil {
		return word, false
	}
	return fmt.Sprintf("%d", val), true
}

func BinToDec(word string) (string, bool) {
	val, err := strconv.ParseInt(word, 2, 64)
	if err != nil {
		return word, false
	}
	return fmt.Sprintf("%d", val), true
}
