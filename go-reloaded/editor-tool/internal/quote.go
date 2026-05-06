package internal

import (
	"strings"
)
func FixQuote(text string) string{
	words := strings.Split(text, "'")
	for i := range words{
		if i%2 == 1{
			words[i] = strings.TrimSpace(words[i])
		}
	}
	connect := strings.Join(words, "'")
	join := strings.Split(connect, `"`)
	for i := range join{
		if i%2 == 1{
			join[i] = strings.TrimSpace(join[i])
		}
	}
	return strings.Join(join, `"`)
}