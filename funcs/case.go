package helper

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

func Case(str string) string {
	re := regexp.MustCompile(`(?i)(\b[^\s()]+\b)\s*\(\s*(up|low|cap)\s*\)`)

	return re.ReplaceAllStringFunc(str, func(m string) string {
		parts := re.FindStringSubmatch(m)
		word := parts[1]
		cmd := strings.ToLower(parts[2])

		switch cmd {
		case "up":
			return strings.ToUpper(word)
		case "low":
			return strings.ToLower(word)
		case "cap":
			return capitalize(word)
		}
		return word
	})
}

func MultipleCase(text string) string {
	re := regexp.MustCompile(`(?i)(.*?)\s*\(\s*(up|low|cap)\s*,\s*(\d+)\s*\)(\s*)`)

	for {
		changed := false
		text = re.ReplaceAllStringFunc(text, func(match string) string {
			parts := re.FindStringSubmatch(match)
			if len(parts) < 5 {
				return match
			}

			prefix := parts[1]
			cmd := strings.ToLower(parts[2])
			numStr := parts[3]
			trailingSpaces := parts[4]

			words := strings.Fields(prefix)
			n, err := strconv.Atoi(numStr)
			if err != nil || n > len(words) {
				n = len(words)
			}
			if n < 0 {
				return match
			}

			start := len(words) - n
			for i := start; i < len(words); i++ {
				switch cmd {
				case "up":
					words[i] = strings.ToUpper(words[i])
				case "low":
					words[i] = strings.ToLower(words[i])
				case "cap":
					words[i] = capitalize(words[i])
				}
			}

			changed = true
			return strings.Join(words, " ") + trailingSpaces
		})

		if !changed {
			break
		}
	}
	return text
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	rs := []rune(s)
	rs[0] = unicode.ToUpper(rs[0])
	for i := 1; i < len(rs); i++ {
		rs[i] = unicode.ToLower(rs[i])
	}
	return string(rs)
}
