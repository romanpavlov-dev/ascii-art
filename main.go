package main

import (
	"ascii-art/internal/parsers"
	"ascii-art/internal/parsers/renderer"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <text>")
		return
	}
	args := os.Args[1:]

	map_of_symbols, err := parsers.FileRead("standard.txt")
	if err != nil {
		fmt.Printf("Error reading the file: %v\n", err)
		return
	}

	for _, r := range args {
		if r == "" {
			fmt.Println("An empty line, skip...")
			continue
		}

		input := strings.ReplaceAll(r, "\\n", "\n")
		str := renderer.PrintAscii(input, map_of_symbols)
		fmt.Print(str)
	}
}
