package helper

func RunPipeline(text string) string {
	for {
		prev := text
		text = FixPunctuation(text)

		text = FixArticleA(text)
		text = FixArticleAn(text)
		text = Case(text)
		text = MultipleCase(text)
		text = ProcessCommands(text)

		if text == prev {
			break
		}
	}
	return text
}
