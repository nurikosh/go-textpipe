package main

func RunPipeline(text string) string {
	for {
		prev := text
		text = ProcessCommands(text)
		text = FixArticleA(text)
		text = FixArticleAn(text)
		text = FixPunctuation(text)
		text = FixCase(text)
		if text == prev {
			break
		}
	}
	return text
}
