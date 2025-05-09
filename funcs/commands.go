package helper

import (
	"regexp"
)

var commandRe = regexp.MustCompile(`(\S+?)\s*(\((hex|bin)\))`)

func ProcessCommands(text string) string {
	for {
		changed := false
		text = commandRe.ReplaceAllStringFunc(text, func(match string) string {
			parts := commandRe.FindStringSubmatch(match)
			word := parts[1]
			cmd := parts[3]

			var result string
			var ok bool

			switch cmd {
			case "hex":
				result, ok = HexToDec(word)
			case "bin":
				result, ok = BinToDec(word)
			default:
				return match
			}

			if !ok {
				return word
			}
			changed = true
			return result
		})

		if !changed {
			break
		}
	}
	return text
}
