package helper

import (
	"regexp"
	"strconv"
	"strings"
)

func Case(str string) string {
	re := regexp.MustCompile(`(.+)\s*\((?i)(up|low|cap)\)`)

	for {
		repl := false

		str = re.ReplaceAllStringFunc(str, func(match string) string {
			part := re.FindStringSubmatch(match)
			w := part[1]
			command := part[2]

			var result string

			switch command {
			case "up", "UP":
				result = strings.ToUpper(w)
			case "low", "LOW":
				result = strings.ToLower(w)
			case "cap", "CAP":
				result = cap(w)
			default:
				return match
			}

			repl = true
			return result
		})
		if !repl {
			break
		}
	}
	return str
}

func MultipleCase(str string) string {
	re := regexp.MustCompile(`(?i)(.*?)\s*\((low|up|cap),\s*(\d+)\)`)

	for {
		replaced := false

		str = re.ReplaceAllStringFunc(str, func(match string) string {
			parts := re.FindStringSubmatch(match)
			if len(parts) < 4 {
				return match
			}

			text := parts[1]
			command := strings.ToLower(parts[2])
			numStr := parts[3]

			num, err := strconv.Atoi(numStr)
			if err != nil {
				return match
			}

			words := strings.Fields(text)
			if num > len(words) {
				return match // not enough words to modify
			}

			start := len(words) - num
			for i := start; i < len(words); i++ {
				switch command {
				case "up":
					words[i] = strings.ToUpper(words[i])
				case "low":
					words[i] = strings.ToLower(words[i])
				case "cap":
					words[i] = cap(words[i])
				}
			}

			replaced = true
			return strings.Join(words, " ")
		})

		if !replaced {
			break
		}
	}

	return str
}

func cap(str string) string {
	res := strings.ToUpper(string(str[0])) + string(str[1:])
	return res
}
