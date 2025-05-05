package main

import (
	"regexp"
	"strings"
)

func FixPunctuation(text string) string {
	reSpaceBefore := regexp.MustCompile(`\s+([.,!?;:])`)
	text = reSpaceBefore.ReplaceAllString(text, "$1")

	reNoSpaceAfter := regexp.MustCompile(`([.,!?;:])([^\s.,!?;:'"\n])`)
	text = reNoSpaceAfter.ReplaceAllString(text, "$1 $2")

	reGroupPunct := regexp.MustCompile(`([.!?]){2,}`)
	text = reGroupPunct.ReplaceAllStringFunc(text, func(match string) string {
		return strings.ReplaceAll(match, " ", "")
	})

	reSingleQuotes := regexp.MustCompile(`'[^']*'`)
	text = reSingleQuotes.ReplaceAllStringFunc(text, func(quoted string) string {
		content := strings.TrimSpace(quoted[1 : len(quoted)-1])
		return "'" + content + "'"
	})

	return text
}
