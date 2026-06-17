package fileread

import (
	"bufio"
	"fmt"
	"os"
)

func FileRead(filename string) map[int][]string {

	file, err := os.Open(filename)

	if err != nil {
		return nil
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	n := 20
	m := make(map[int][]string)

	for scanner.Scan() {
		text := scanner.Text()
		if len(text) > 1 {
			m[n] = append(m[n], text)
		}

		if len(m[n]) == 8 {
			n++
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Printf("Ошибка сканирования: %v\n", err)
	}

	return m

}
