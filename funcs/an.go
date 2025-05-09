package helper

import (
	"regexp"
	"unicode"
)

func FixArticleA(text string) string {
	re := regexp.MustCompile(`\b([Aa])\s+([a-zA-Z]+)`)
	return re.ReplaceAllStringFunc(text, func(match string) string {
		parts := re.FindStringSubmatch(match)
		aWord := parts[1]
		Word := parts[2]

		firstRune := []rune(Word)[0]
		if isVowel(firstRune) {
			if aWord == "A" {
				return "An " + Word
			}
			return "an " + Word
		}

		return match
	})
}

func isVowel(r rune) bool {
	r = unicode.ToLower(r)
	return r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' || r == 'h'
}

func FixArticleAn(text string) string {
	re := regexp.MustCompile(`\b(An|an)\s+([a-zA-Z]+)`)
	return re.ReplaceAllStringFunc(text, func(match string) string {
		parts := re.FindStringSubmatch(match)
		aWord := parts[1]
		Word := parts[2]

		firstRune := []rune(Word)[0]
		if isConsonant(firstRune) {
			if aWord == "An" {
				return "A " + Word
			}
			return "a " + Word
		}

		return match
	})
}

func isConsonant(r rune) bool {
	r = unicode.ToLower(r)
	return r >= 'a' && r <= 'z' && !(r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u')
}
