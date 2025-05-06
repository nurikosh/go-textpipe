package main

import (
	"regexp"
)

func FixPunctuation(text string) string {
	reSpaceAlot := regexp.MustCompile(`[ ]{2,}`)
	text = reSpaceAlot.ReplaceAllString(text, "")

	reSpaceBefore := regexp.MustCompile(`\s+([.,:;?!])`)
	text = reSpaceBefore.ReplaceAllString(text, "$1")

	reNoSpaceAfter := regexp.MustCompile(`([,.:;!?])([^\s,.;:!?'"])`)
	text = reNoSpaceAfter.ReplaceAllString(text, "$1 $2")

	return text
}
