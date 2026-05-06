package internal

import (
	"strconv"
	"strings"
)

func CaseModifier(text string) string {
	words := strings.Fields(text)
	for i := 0; i < len(words); i++ {
		if i == 0{
			continue
		}
		switch words[i] {
		case "(up)":
			words[i-1] = strings.ToUpper(words[i-1])
		case "(low)":
			words[i-1] = strings.ToLower(words[i-1])
		case "(cap)":
			words[i-1] = strings.ToLower(words[i-1])
			words[i-1] = strings.Title(words[i-1])
		default:
			continue
		}
		words = append(words[:i], words[i+1:]...)
		i--
	}
	connect := strings.Join(words, " ")
	joint := strings.Fields(connect)
	for i := 0; i < len(joint); i++ {
		if strings.HasPrefix(joint[i], "(") && strings.HasSuffix(joint[i+1], ")") {
			joint[i] = joint[i] + joint[i+1]
		}
		if strings.HasPrefix(joint[i], "(") {
			st := joint[i]
			st = strings.Trim(st, "()")
			part := strings.Split(st, ",")
			command := part[0]
			n := 1
			if len(part) == 2 {
				ncount := strings.TrimSpace(part[1])
				val, err := strconv.Atoi(ncount)
				if err == nil {
					n = val
				}
			}
			for j := i - n; j < i; j++ {
				if j < 0 {
					continue
				}
				switch command {
				case "up":
					joint[j] = strings.ToUpper(joint[j])
				case "low":
					joint[j] = strings.ToLower(joint[j])
				case "cap":
					joint[j] = strings.ToLower(joint[j])
					joint[j] = strings.Title(joint[j])
				}
			}
			joint = append(joint[:i], joint[i+2:]...)
			i--
		}
	}
	return strings.Join(joint, " ")
}
