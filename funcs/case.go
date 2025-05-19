package helper

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

func AllCase(str string) string {
	str = ProcessCountedCommands(str)
	str = ProcessSingleCommands(str)
	return str
}

func ProcessSingleCommands(str string) string {
	re := regexp.MustCompile(`(\S+)\s*\((?i)(up|low|cap)\s*\)`)

	for {
		repl := false
		str = re.ReplaceAllStringFunc(str, func(match string) string {
			parts := re.FindStringSubmatch(match)
			if len(parts) < 3 {
				return match
			}

			w := parts[1]
			cmd := strings.ToLower(parts[2])
			
			// Handle quotes
			startQuote, endQuote, cleanWord := extractQuotes(w)
			
			// Process command
			switch cmd {
			case "up":
				cleanWord = toUp(cleanWord)
			case "low":
				cleanWord = toLow(cleanWord)
			case "cap":
				cleanWord = capitalize(cleanWord)
			default:
				return match
			}

			repl = true
			return formatWord(cleanWord, startQuote, endQuote)
		})
		
		if !repl {
			break
		}
	}
	return str
}

func ProcessCountedCommands(text string) string {
	re := regexp.MustCompile(`(?i)(.*?)\s*\(\s*(up|low|cap)\s*,\s*(\d+)\s*\)`)

	for {
		changed := false
		text = re.ReplaceAllStringFunc(text, func(match string) string {
			parts := re.FindStringSubmatch(match)
			if len(parts) < 4 {
				return match
			}

			prefix := parts[1]
			cmd := strings.ToLower(parts[2])
			numStr := parts[3]

			words := strings.Fields(prefix)
			n, err := strconv.Atoi(numStr)
			if err != nil || n > len(words) {
				n = len(words)
			}
			if n <= 0 {
				return match
			}

			// Handle quotes and transform words
			startIndex := len(words) - n
			if startIndex < 0 {
				startIndex = 0
			}

			for i := startIndex; i < len(words); i++ {
				word := words[i]
				sq, eq, clean := extractQuotes(word)
				switch cmd {
				case "up":
					clean = toUp(clean)
				case "low":
					clean = toLow(clean)
				case "cap":
					clean = capitalize(clean)
				}
				words[i] = formatWord(clean, sq, eq)
			}

			changed = true
			return strings.Join(words, " ")
		})

		if !changed {
			break
		}
	}
	return text
}

// Helper functions
func extractQuotes(w string) (startQuote, endQuote, clean string) {
	clean = w
	if len(w) >= 2 {
		first := rune(w[0])
		last := rune(w[len(w)-1])
		
		if (first == '"' || first == '\'') && first == last {
			startQuote = string(first)
			endQuote = string(last)
			clean = w[1 : len(w)-1]
		}
	}
	return startQuote, endQuote, clean
}

func formatWord(word, startQuote, endQuote string) string {
	if startQuote != "" {
		return startQuote + word + endQuote
	}
	return word
}

func capitalize(str string) string {
	if str == "" {
		return str
	}
	rs := []rune(str)
	rs[0] = unicode.ToUpper(rs[0])
	for i := 1; i < len(rs); i++ {
		rs[i] = unicode.ToLower(rs[i])
	}
	return string(rs)
}

func toUp(str string) string {
	return strings.ToUpper(str)
}

func toLow(str string) string {
	return strings.ToLower(str)
}