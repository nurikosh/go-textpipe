package helper

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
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
				result = capitalize(w)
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
	// 1-я группа — весь текст до скобок (минимальный жадный захват),
	// 2-я — команда, 3-я — число
	re := regexp.MustCompile(`(?i)(.*?)\s*\(\s*(up|low|cap)\s*,\s*(\d+)\s*\)`)

	for {
		changed := false
		str = re.ReplaceAllStringFunc(str, func(match string) string {
			parts := re.FindStringSubmatch(match)
			prefix := parts[1]
			cmd := strings.ToLower(parts[2])
			num, err := strconv.Atoi(parts[3])
			if err != nil {
				return match
			}

			words := strings.Fields(prefix)
			// Вместо return match при num > len(words) делаем clamp:
			if num > len(words) {
				num = len(words)
			}

			// Форматируем последние num слов
			start := len(words) - num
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
			return strings.Join(words, " ")
		})
		if !changed {
			break
		}
	}
	return str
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
