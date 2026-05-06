package internal

import "strings"

func Processor(text string) string {
	words := strings.Split(text, "\n")
	for i, text := range words {
		text = BaseConverter(text)
		text = CaseModifier(text)
		text = FixArticles(text)
		text = FixQuote(text)
		text = FixPunctuation(text)
		words[i] = text
	}
	return strings.Join(words, "\n")
}
