package helper

import (
	"regexp"
	"strconv"
	"strings"
)

func AllCase(str string) string {
	str = Case(str)
	str = MultipleCase(str)
	return str
}

func Case(str string) string {
	re := regexp.MustCompile(`(\S+)\s*\((?i)[ ]*(up|low|cap)\s?\)`)

	for {
		repl := false

		str = re.ReplaceAllStringFunc(str, func(match string) string {
			part := re.FindStringSubmatch(match)
			w := part[1]
			command := part[2]

			var result string

			switch command {
			case "up":
				result = toUp(w)
			case "low":
				result = toLow(w)
			case "cap":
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

func MultipleCase(text string) string {
	re := regexp.MustCompile(`(?i)(.*?)\(\s*(up|low|cap)\s*,\s*(\d+)\s*\)`)

	for {
		changed := false
		text = re.ReplaceAllStringFunc(text, func(match string) string {
			parts := re.FindStringSubmatch(match)
			prefix := parts[1]
			cmd := strings.ToLower(parts[2])
			numStr := parts[3]

			words := strings.Fields(prefix)
			n, err := strconv.Atoi(numStr)

			if err != nil || n > len(words) {
				n = len(words)
			}

			start := len(words) - n
			for i := start; i < len(words); i++ {
				switch cmd {
				case "up":
					words[i] = toUp(words[i])
				case "low":
					words[i] = toLow(words[i])
				case "cap":
					words[i] = cap(words[i])
				}
			}

			changed = true

			if prefix[0] == ' ' {
				words[0] = " " + words[0]
			}
			return strings.Join(words, " ")
		})
		if !changed {
			break
		}
	}
	return text
}

func cap(str string) string {
	res := ""
	if string(str[0]) == "'" {
		res = "'" + strings.ToUpper(string(str[1])) + strings.ToLower(string(str[2:]))
		return res
	} else if string(str[0]) == `"` {
		res = `"` + strings.ToUpper(string(str[1])) + strings.ToLower(string(str[2:]))
		return res
	}	
	if string(str[0]) == "(" {
		res = "(" + strings.ToUpper(string(str[1])) + strings.ToLower(string(str[2:]))
		return res
	} else if string(str[0]) == ")" {
		res = `)` + strings.ToUpper(string(str[1])) + strings.ToLower(string(str[2:]))
		return res
	}
	res = strings.ToUpper(string(str[0])) + strings.ToLower(string(str[1:]))
	return res
}

func toUp(str string) string {
	res := strings.ToUpper(str)
	return res
}

func toLow(str string) string {
	res := strings.ToLower(str)
	return res
}