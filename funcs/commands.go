package helper

import (
	"regexp"
)

func ProcessCommands(str string) string {
	re := regexp.MustCompile(`(\S+?)\s*\((?i)(hex|bin)\)`)

	for {
		repl := false

		str = re.ReplaceAllStringFunc(str, func(match string) string {
			part := re.FindStringSubmatch(match)
			w := part[1]
			command := part[2]

			var result string
			var enable bool

			switch command {
			case "bin", "BIN":
				result, enable = BinToDec(w)
			case "hex", "HEX":
				result, enable = HexToDec(w)
			default:
				return match
			}

			if !enable {
				return w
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
