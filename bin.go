package main

import (
	"fmt"
	"regexp"
	"strconv"
)

func BinToDec(text string) string {
	re := regexp.MustCompile(`\b([0-1]+)\s*\(bin\)`)
	result := re.ReplaceAllStringFunc(text, func(match string) string {
		parts := re.FindStringSubmatch(match)
		binStr := parts[1]
		dec, err := strconv.ParseInt(binStr, 2, 64)
		if err != nil {
			return parts[1] 
		}
		return fmt.Sprintf("%d", dec)
	})

	reNotValid := regexp.MustCompile(`\(?bin\)?`)
	result = reNotValid.ReplaceAllString(result, "")

	return result
}
