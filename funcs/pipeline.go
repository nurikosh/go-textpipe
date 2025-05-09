package helper

func RunPipeline(text string) string {
	for {
		prev := text
		text = ProcessCommands(text)
		text = FixArticleA(text)
		text = FixArticleAn(text)
		text = Case(text)
		text = MultipleCase(text)
		text = FixPunctuation(text)
		if text == prev {
			break
		}
	}
	return text
}
