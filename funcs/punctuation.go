package helper

import (
	"regexp"
	"strings"
)

func FixPunctuation(text string) string {
	reSpaceAlot := regexp.MustCompile(`[ ]+`)
	text = reSpaceAlot.ReplaceAllString(text, " ")

	reSpaceBefore := regexp.MustCompile(`[ ]+([.,:;?!])`)
	text = reSpaceBefore.ReplaceAllString(text, "$1")

	reNoSpaceAfter := regexp.MustCompile(`([,:;!?])([^\s,.;:!?'"])`)
	text = reNoSpaceAfter.ReplaceAllString(text, "$1 $2")

	reSingleQuote := regexp.MustCompile(`'[^']*'`)

	text = reSingleQuote.ReplaceAllStringFunc(text, func(match string) string {
		content := strings.TrimSpace(match[1 : len(match)-1])
		return "'" + content + "'"
	})

	reDoubleQuotes := regexp.MustCompile(`"[^"]*"`)
	text = reDoubleQuotes.ReplaceAllStringFunc(text, func(quoted string) string {
		content := strings.TrimSpace(quoted[1 : len(quoted)-1])
		return `"` + content + `"`
	})

	return strings.TrimSpace(text)
}
