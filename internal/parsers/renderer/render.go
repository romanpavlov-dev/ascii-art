package renderer

import "strings"

func PrintAscii(text string, symbols map[int][]string) string {
	var result string

	parts := strings.Split(text, "\n")

	for _, part := range parts {
		if part == "" {
			result += "\n"
			continue
		}

		for i := 0; i < 8; i++ {
			for _, char := range part {
				result += symbols[int(char)][i]
			}
			result += "\n"
		}
	}

	return result
}
