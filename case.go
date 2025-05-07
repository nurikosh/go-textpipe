package main

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var caseRe = regexp.MustCompile(`\((up|low|cap)(?:,\s*(\d+))?\)`)

func FixCase(text string) string {
	words := strings.Fields(text)
	var result []string

	for i := 0; i < len(words); i++ {
		// Check if word is a case command
		if parts := caseRe.FindStringSubmatch(words[i]); parts != nil {
			cmd := parts[1]
			count := 1
			if parts[2] != "" {
				if n, err := strconv.Atoi(parts[2]); err == nil {
					count = n
				}
			}

			// Apply to previous `count` words
			start := len(result) - count
			if start < 0 {
				start = 0
			}
			for j := start; j < len(result); j++ {
				result[j] = applyCase(result[j], cmd)
			}
			// Skip adding the command itself
			continue
		}

		// Normal word: append to result
		result = append(result, words[i])
	}

	return strings.Join(result, " ")
}

// applyCase transforms a single word according to cmd
func applyCase(word, cmd string) string {
	r := []rune(word)
	switch cmd {
	case "up":
		return strings.ToUpper(word)
	case "low":
		return strings.ToLower(word)
	case "cap":
		if len(r) == 0 {
			return word
		}
		r[0] = unicode.ToUpper(r[0])
		for i := 1; i < len(r); i++ {
			r[i] = unicode.ToLower(r[i])
		}
		return string(r)
	}
	return word
}
