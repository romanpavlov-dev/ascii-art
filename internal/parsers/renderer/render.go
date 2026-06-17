package renderer

import "fmt"

func PrintAscii(text string, symbols map[int][]string) error {
	var lines []string
	for _, r := range text {
		if r < 32 || r > 126 {
			return fmt.Errorf("Недопустимый символ: %c", r)
		}

	}
	return nil
}
