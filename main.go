package main

import (
	"ascii-art/fileread"
	"fmt"
)

func main() {

	map_of_symbols := fileread.FileRead("standard.txt")

	res := map_of_symbols[21]
	for _, r := range res {
		fmt.Println(r)
	}
}
