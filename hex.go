package main

import (
	"fmt"
	"regexp"
	"strconv"
)

func HexToDec(text string) string {
	re := regexp.MustCompile(`\b([0-9A-Fa-f]+)\s*\(hex\)`)
	result := re.ReplaceAllStringFunc(text, func(match string) string {
		parts := re.FindStringSubmatch(match)
		hexStr := parts[1]
		dec, err := strconv.ParseInt(hexStr, 16, 64)
		if err != nil {
			return match
		}
		return fmt.Sprintf("%d", dec)
	})
	reNotValid := regexp.MustCompile(`\(?hex\)?`)
	result = reNotValid.ReplaceAllString(result, "")
	return result
}