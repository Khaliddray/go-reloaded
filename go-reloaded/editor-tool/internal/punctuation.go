package internal

import (
	"regexp"
	"strings"
)

func FixPunctuation(str string) string {
	fix := regexp.MustCompile(`\s+([,.?!:;])([a-zA-Z0-9])`)
	str = fix.ReplaceAllString(str, "$1 $2")
	fix2 := regexp.MustCompile(`\s+([,.?!;:])`)
	str = fix2.ReplaceAllString(str, "$1")
	return strings.Join(strings.Fields(str), " ")
}
