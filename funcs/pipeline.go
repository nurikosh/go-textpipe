package helper

func RunPipeline(text string) string {
	for {
		prev := text
		text = AllGrammar(text)
		text = FixArticleA(text)
		text = Case(text)
		text = MultipleCase(text)
		text = ProcessCommands(text)

		if text == prev {
			break
		}
	}
	return text
}
