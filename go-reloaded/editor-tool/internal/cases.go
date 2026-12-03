package internal

import (
	"strconv"
	"strings"
)

func CaseModifier(text string) string {
	words := strings.Fields(text)
	for i := 0; i < len(words); {
		command := words[i]
		consumed := 1
		if strings.HasPrefix(command, "(") && !strings.HasSuffix(command, ")") &&
			i+1 < len(words) && strings.HasSuffix(words[i+1], ")") {
			command += words[i+1]
			consumed = 2
		}

		mode, count, ok := parseCaseCommand(command)
		if !ok {
			i++
			continue
		}

		start := i - count
		if start < 0 {
			start = 0
		}
		for j := start; j < i; j++ {
			words[j] = applyCase(words[j], mode)
		}

		words = append(words[:i], words[i+consumed:]...)
	}
	return strings.Join(words, " ")
}

func parseCaseCommand(command string) (string, int, bool) {
	if len(command) < 3 || command[0] != '(' || command[len(command)-1] != ')' {
		return "", 0, false
	}

	parts := strings.SplitN(command[1:len(command)-1], ",", 2)
	switch parts[0] {
	case "up", "low", "cap":
	default:
		return "", 0, false
	}

	count := 1
	if len(parts) == 2 {
		if value, err := strconv.Atoi(strings.TrimSpace(parts[1])); err == nil {
			count = value
		}
	}
	return parts[0], count, true
}

func applyCase(word, mode string) string {
	switch mode {
	case "up":
		return strings.ToUpper(word)
	case "low":
		return strings.ToLower(word)
	case "cap":
		return strings.Title(strings.ToLower(word))
	default:
		return word
	}
}
