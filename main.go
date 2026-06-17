package main

import (
	"ascii-art/internal/parsers"
	"ascii-art/internal/parsers/renderer"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <text>")
		return
	}
	args := os.Args[1:]

	map_of_symbols, err := parsers.FileRead("standard.txt")
	if err != nil {
		fmt.Printf("Ошибка при чтении файла: %v\n", err)
		return
	}

	for _, r := range args {
		if r == "" {
			fmt.Println("Пустая строка, пропуск...")
		}

		err := renderer.PrintAscii(r, map_of_symbols)
		if err != nil {
			fmt.Printf("Ошибка при печати ASCII: %v\n", err)
			return
		}
	}
}
