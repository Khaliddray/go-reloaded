package internal

import (
	"regexp"
	"strings"
)

var (
	punctuationWithFollowingText = regexp.MustCompile(`\s+([,.?!:;])([a-zA-Z0-9])`)
	spaceBeforePunctuation       = regexp.MustCompile(`\s+([,.?!;:])`)
)

func FixPunctuation(str string) string {
	str = punctuationWithFollowingText.ReplaceAllString(str, "$1 $2")
	str = spaceBeforePunctuation.ReplaceAllString(str, "$1")
	return strings.Join(strings.Fields(str), " ")
}
