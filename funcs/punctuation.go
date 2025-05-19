package helper

import (
	"regexp"
	"strings"
)

func AllGrammar(text string) string {
	text = Punctuations(text)
	text = Quotes(text)
	text = Spaces(text)
	return strings.TrimSpace(text)

}
func Spaces(text string) string {
	reSpace := regexp.MustCompile(`[ ]{2,}`)
	text = reSpace.ReplaceAllString(text, " ")
	return text
}

func Punctuations(text string) string {
	reSpaceBeforePunc := regexp.MustCompile(`[ ]*([.,!?;:])`)
	text = reSpaceBeforePunc.ReplaceAllString(text, "$1")
	reSpaceAfterPunc := regexp.MustCompile(`([.,!?:])([^.,!?;:])`)
	text = reSpaceAfterPunc.ReplaceAllString(text, "$1 $2")
	return text
}

func Quotes(text string) string {
	reDoubleQuotes := regexp.MustCompile(`"([^"]*?)"`)
	text = reDoubleQuotes.ReplaceAllStringFunc(text, func(match string) string {
		inner := strings.TrimSpace(match[1 : len(match)-1])
		return ` "` + inner + `" `
	})

	reSingleQuotes := regexp.MustCompile(`'([^']*?)'`)
	text = reSingleQuotes.ReplaceAllStringFunc(text, func(match string) string {
		inner := strings.TrimSpace(match[1 : len(match)-1])
		return ` '` + inner + `' `
	})

	reSpaceBeforeQuote := regexp.MustCompile(`([ ])("[^"]*")`)
	text = reSpaceBeforeQuote.ReplaceAllString(text, "$2")

	reSpaceBeforeQuoteSingle := regexp.MustCompile(`([ ])('[^']*')`)
	text = reSpaceBeforeQuoteSingle.ReplaceAllString(text, "$2")
	return text
}
