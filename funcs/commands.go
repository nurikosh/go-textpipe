package helper

import (
	"regexp"
)

func ProcessCommands(str string) string {
	reParentheses := regexp.MustCompile(`\( (bin|hex) \)`)

	str = reParentheses.ReplaceAllString(str, "($1)")
		

	re := regexp.MustCompile(`(\S+?)((?:[ ]*\((hex|bin)\))+)`)

	for {
		repl := false
		str = re.ReplaceAllStringFunc(str, func(match string) string {
		parts := re.FindStringSubmatch(match)
		if len(parts) < 3 {
			return match
		}

		w := parts[1]
		commandSequence := parts[2]

		commandRe := regexp.MustCompile(`\((hex|bin)\)`)
		commands := commandRe.FindAllStringSubmatch(commandSequence, -1)

		startQuote := ""
		endQuote := ""
		if len(w) > 0 {
			firstChar := string(w[0])
			if firstChar == "\"" || firstChar == "'" {
				startQuote = firstChar
					w = w[1:]
				}
			}

			if len(w) > 0 {
				lastChar := string(w[len(w)-1])
				if lastChar == "\"" || lastChar == "'" {
					endQuote = lastChar
					w = w[:len(w)-1]
				}
			}

			result := w
			enable := true

			for _, cmd := range commands {
				switch cmd[1] {
				case "bin":
					result, enable = BinToDec(result)
				case "hex":
					result, enable = HexToDec(result)
				}
				if !enable {
					break
				}
			}

			repl = true

			finalResult := result
			if startQuote != "" {
				finalResult = startQuote + finalResult
			}
			if endQuote != "" {
				finalResult += endQuote
			}
			return finalResult
			})

		if !repl {
			break
		}
		}
		return str
}
