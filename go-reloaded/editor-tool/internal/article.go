package internal

import (
	"strings"
	"unicode/utf8"
)

func FixArticles(text string) string {
	words := strings.Fields(text)
	vowel := "aeiouhAEIOUH"
	consonant := "bcdfgjklmnpqrstvwxyzBCDFGJKLMNPQRSTVWXYZ"

	for i := 0; i < len(words); i++ {
		if i+1 < len(words) {
			next, _ := utf8.DecodeRuneInString(words[i+1])
			if words[i] == "A" || words[i] == "a" {
				if strings.ContainsRune(vowel, next) {
					if words[i] == "A" {
						words[i] = "An"
					} else {
						words[i] = "an"
					}
				}
			} else if words[i] == "An" || words[i] == "an" {
				if strings.ContainsRune(consonant, next) {
					if words[i] == "An" {
						words[i] = "A"
					} else {
						words[i] = "a"
					}
				}
			}
		}
	}

	return strings.Join(words, " ")
}
